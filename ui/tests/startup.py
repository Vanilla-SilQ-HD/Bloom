"""First connection and cold boot on a disposable OpenWrt router."""
import time

import fixtures
import probes
import recovery
import stress
import tls_peer
import traffic


def parallel_dns(router, original):
    pair = (traffic.REMOTE_DNS, traffic.SECOND_DNS)
    desired = {**original, "fallbacks": [pair[1]], "parallel": True}
    both = {("vpn", address, 53) for address in pair}

    def replies(silent, timeout):
        started = time.monotonic()
        confirmed = 0
        sent = set()
        while time.monotonic() - started < timeout:
            token, ok = probes.request("router" if not confirmed else "router_tcp", 2)
            sent.add(token)
            time.sleep(.2)
            paths = probes.arrivals(token)
            assert paths <= both, ("Unexpected DNS path", paths)
            ready = paths == both if silent is None else bool(paths - {("vpn", silent, 53)})
            if ok and ready:
                confirmed += 1
                if confirmed >= 2:
                    if silent:
                        # Only router DNS probes count. An external DNS check
                        # targeting the same address cannot prove failover.
                        clients = sent.union(background["router"], background["router_tcp"])
                        with traffic.packet_lock:
                            if traffic.withheld_dns[silent].isdisjoint(clients):
                                continue
                    elapsed = time.monotonic() - started
                    assert elapsed <= timeout
                    print("Parallel DNS replies over UDP and TCP, silent", silent, "after", round(elapsed, 2), "s")
                    return
            else:
                confirmed = 0
        raise TimeoutError(("Parallel DNS did not recover", silent, confirmed))

    with probes.protected("Parallel DNS failover") as background:
        assert router.api("settings", {"dns": desired}, "PUT")["dns"] == desired
        replies(None, 45)
        for address, hold in traffic.silent_dns.items():
            with traffic.packet_lock:
                traffic.withheld_dns[address].clear()
            hold.set()
            try:
                replies(address, 10)
            finally:
                hold.clear()
            # Each independent outage starts with two working paths. Clearing
            # the flag cannot release requests already stalled for 12 seconds.
            replies(None, 45)
        assert router.api("settings", {"dns": original}, "PUT")["dns"] == original
        probes.wait_dns(original["remote"])


def exercise_startup(router, version):
    api, shell = router.api, router.shell
    router.boot()
    router.configure()
    router.install(fixtures.ROOT.parent / "release", version)
    router.login(version, "")
    dns = {"remote": traffic.REMOTE_DNS, "interceptLan": True, "fallbacks": [], "parallel": False}
    api("settings", {"autoUpdate": False, "language": "en", "autoConnect": True,
                     "killSwitch": True, "blockQuic": False, "dns": dns}, "PUT")
    saved = time.monotonic()

    def select(host, link=traffic.LINK):
        sub = api("subscriptions", {"input": link, "name": host})["id"]
        server = api(f"subscriptions/{sub}/servers")["servers"][0]
        assert server["supported"]
        api("select", {"subscriptionId": sub, "serverKey": server["key"]})

    def connected():
        probes.wait_dns(traffic.REMOTE_DNS)
        probes.check("vpn", (*probes.WATCH, "external_tcp"), traffic.REMOTE_DNS)

    def wait_probe(expected, after):
        deadline = time.monotonic() + 105
        while time.monotonic() < deadline:
            sample = (api("netprobe").get("last") or {}).get("sample") or {}
            if sample.get("at", 0) >= after and sample.get("vpn") is expected:
                print("Router connectivity probe", expected, "node", sample.get("node"))
                return
            time.sleep(2)
        raise TimeoutError(("VPN check did not change", expected, sample))

    select(traffic.TUNNEL)
    # Reproduce the panel's interlock. The upgrade test separately exercises
    # a direct API client that overlaps DNS changes and connection requests.
    time.sleep(max(0, 1.5 - (time.monotonic() - saved)))
    for i in range(2):
        assert api("connect", {"force": True})["connection"]["status"] == "on"
        started = time.monotonic()
        with probes.protected(f"Fresh connect {i+1}", (*probes.WATCH, "external_tcp")):
            probes.wait_dns(traffic.REMOTE_DNS)
            elapsed = time.monotonic() - started
            print("Two fresh protected DNS replies after connect in", round(elapsed, 2), "s")
            assert elapsed <= 10, "Excessive DNS startup delay"
            probes.check("vpn", (*probes.WATCH, "external_tcp"), traffic.REMOTE_DNS)
            shell("nft list chain inet bloom dns_guard")
            time.sleep(3)
        if i == 0:
            router.disconnect_and_check()

    wait_probe(True, api("state")["connection"]["since"])
    with probes.protected("VPN health and recovery"):
        traffic.refused.clear()
        traffic.unavailable.set()
        try:
            assert traffic.refused.wait(8)
            probes.check("blocked", probes.WATCH)
            wait_probe(False, api("state")["now"])
        finally:
            traffic.unavailable.clear()
        connected()
        wait_probe(True, api("state")["now"])

    parallel_dns(router, dns)
    with probes.protected("WAN loss and new address", (*probes.WATCH, "external_tcp")):
        shell("ifdown wan && sleep 3 && ! ip route show | grep -q '^default via'")
        probes.check("blocked", probes.WATCH)
        shell("uci set network.wan.ipaddr=10.77.0.4 && uci commit network && "
              "/etc/init.d/network reload && ifup wan")
        shell("for i in $(seq 1 40); do ip route get 10.77.0.1 | grep -q 'src 10.77.0.4' && exit 0; "
              "sleep 1; done; exit 1")
        connected()
    router.disconnect_and_check()

    # Start with an IP known only to the running guest. /tmp is empty on reboot.
    # .test is a local zone. Only the explicit bootstrap resolver knows gateway.test.
    name = tls_peer.HOST
    record = "/tmp/hosts/bloom-endpoint"
    config = "/etc/bloom/bootstrap-dns"
    helper = "/usr/share/bloom/route-bin/bootstrap"
    shell(f"echo '{traffic.TUNNEL} {name}' >/tmp/hosts/warm && killall -HUP dnsmasq && sleep 1")
    select(name, tls_peer.link())
    # First present a different leaf for the same DNS name. A successful
    # handshake here would invalidate the positive test after the reboot.
    assert api("connect", {"force": True})["connection"]["status"] == "on"
    with probes.protected("Wrong VLESS certificate"):
        assert tls_peer.rejected.wait(30) and tls_peer.seen_name.is_set()
        probes.check("blocked", probes.WATCH)
        assert not tls_peer.accepted.is_set()
        print("VLESS rejected a replacement certificate for the same hostname")
        tls_peer.present_trusted()
        assert api("connect", {})["connection"]["status"] == "on"
        connected()
        assert tls_peer.accepted.is_set() and tls_peer.seen_name.is_set()
        print("VLESS with an explicitly pinned TLS leaf verified")
    shell(f"echo '# user' >{record} && {helper} stop && grep -Fxq '# user' {record} && rm {record}")
    shell(f"echo '{name} {traffic.SECOND_DNS}' >{config} && {helper} start && test ! -f {record} && rm {config}")
    shell(f"rm /tmp/hosts/warm && {helper} start && test ! -f {record}")
    shell(f"echo '{name} 10.77.0.999' >{config} && {helper} start && test ! -f {record}")
    shell(f"echo 'other.test {traffic.PROVIDER}' >{config} && {helper} start && test ! -f {record}")
    assert not traffic.bootstrap_queries, traffic.bootstrap_queries
    shell(f"echo '{name} {traffic.SECOND_DNS}' >{config} && sync")
    with probes.protected("Cold boot with a server name", (*probes.WATCH, "external_tcp")):
        router.reboot()
        tls_peer.accepted.clear()
        tls_peer.seen_name.clear()
        router.login(version, "")
        shell(f"test ! -f /tmp/hosts/warm && grep -Fxq '{traffic.TUNNEL} {name}' {record}")
        connected()
        assert tls_peer.accepted.is_set() and tls_peer.seen_name.is_set()
        print("Pinned TLS and SNI verified after cold boot")
    expected = {(False, traffic.SECOND_DNS, b"\0\1")}
    assert set(traffic.bootstrap_queries) == expected, traffic.bootstrap_queries
    print("Approved endpoint resolved with A queries only", len(traffic.bootstrap_queries))

    # A transport restart with a hostname must still respect the explicit
    # bootstrap choice and certificate pin. Check before logging in again.
    probes.ipv6(router)
    with stress.observe() as check:
        tls_peer.accepted.clear()
        tls_peer.seen_name.clear()
        recovery.outage(router, 8, traffic.REMOTE_DNS, check, address="10.77.0.2")
        assert tls_peer.accepted.is_set() and tls_peer.seen_name.is_set()
        assert set(traffic.bootstrap_queries) == expected, traffic.bootstrap_queries
        router.login(version, "")
        connected()
    print("Pinned TLS and client UDP sockets recovered after WAN renumbering")

    with probes.protected("Unanswered bootstrap"):
        traffic.dns_failure.set()
        try:
            router.stop_service()
            shell(f"test ! -f {record}")
            traffic.bootstrap_queries.clear()
            shell("/etc/init.d/bloom start")
            router.login(version, "")
            shell(f"test ! -f {record}")
            assert set(traffic.bootstrap_queries) == expected, traffic.bootstrap_queries
            probes.check("blocked", probes.WATCH)
        finally:
            traffic.dns_failure.clear()
        router.stop_service()
        shell("/etc/init.d/bloom start")
        router.login(version, "")
        connected()
    router.disconnect_and_check()
    router.stop_service()
    traffic.bootstrap_queries.clear()
    shell(f"/etc/init.d/bloom start && test ! -f {record}")
    router.login(version, "")
    assert not traffic.bootstrap_queries
    probes.check("direct", probes.WATCH)
    print("Manual disconnect preserved without bootstrap")
