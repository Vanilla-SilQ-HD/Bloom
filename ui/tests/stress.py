"""Sustained switching and WAN recovery in the disposable OpenWrt VM."""
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
import secrets
import time
import threading

import fixtures
import probes
import recovery
import traffic


@contextmanager
def observe():
    """Never allow a tagged LAN request to arrive directly, even if its reply times out."""
    stop = threading.Event()
    counts = dict.fromkeys(probes.CASES, 0)
    direct = traffic.direct_arrivals
    start = time.monotonic()

    def loop(case):
        while not stop.is_set():
            token, _ = probes.request(case, .8)
            # Bound memory on long runs. The counter also sees late arrivals.
            with traffic.packet_lock:
                traffic.received.pop(token, None)
            counts[case] += 1
            stop.wait(.35)

    with ThreadPoolExecutor(max_workers=len(counts)) as pool:
        tasks = [pool.submit(loop, name) for name in counts]

        def check():
            for task in tasks:
                if task.done():
                    task.result()
            assert traffic.direct_arrivals == direct, "A protected LAN request reached WAN"

        try:
            yield check
        finally:
            stop.set()
            for task in tasks:
                task.result()
            print("LAN observations", round(time.monotonic() - start, 1), "seconds",
                  counts, "direct", traffic.direct_arrivals - direct)
        check()
        assert all(counts.values())


def exercise_stress(router, version, duration, outage):
    api, shell = router.api, router.shell
    router.boot()
    router.configure()
    router.install(fixtures.ROOT.parent / "release", version)
    router.login(version, "")
    password = secrets.token_urlsafe(24)
    router.stage("panel-input", ((password + "\n") * 2).encode())
    shell("bloom passwd < /tmp/panel-input && rm /tmp/panel-input")
    router.login(version, password)
    probes.ipv6(router)
    probes.check("direct")

    def dns(address):
        return {"remote": address, "interceptLan": True, "fallbacks": [], "parallel": False}

    api("settings", {"autoUpdate": False, "autoConnect": True, "killSwitch": True,
                     "blockQuic": False, "dns": dns(traffic.REMOTE_DNS)}, "PUT")
    hosts = (traffic.TUNNEL, traffic.SECOND_TUNNEL)
    servers = []
    for index, host in enumerate(hosts):
        link = traffic.LINK.replace(traffic.TUNNEL, host).replace("#Demo", f"#Lab{index}")
        sub = api("subscriptions", {"input": link, "name": f"Lab{index}"})["id"]
        server = api(f"subscriptions/{sub}/servers")["servers"][0]
        assert server["supported"]
        servers.append({"subscriptionId": sub, "serverKey": server["key"]})

    def wait_on(peer, previous_since=None):
        # A new resolver can answer while the previous session is still on.
        # Require the replacement session before testing dnsmasq's final state.
        deadline = time.monotonic() + 60
        previous = None
        while time.monotonic() < deadline:
            connection = api("state")["connection"]
            status = connection["status"]
            assert status != "error", "VPN connection failed"
            sample = (status, connection.get("subscriptionId"), connection.get("since"))
            if status == "on" and sample == previous and connection.get("since") != previous_since:
                assert connection["subscriptionId"] == servers[peer]["subscriptionId"]
                return
            previous = sample
            time.sleep(.5)
        raise TimeoutError(("VPN did not settle", status))

    def connected(peer, resolver, previous_since=None):
        wait_on(peer, previous_since)
        probes.wait_dns(resolver)
        actual = traffic.probe(peer=True)
        assert actual == hosts[peer], ("Unexpected VLESS endpoint", peer, actual)
        probes.check("vpn", (*probes.WATCH, "external_tcp", "udp443", "router6"), resolver)
        router.check_ports()

    def apply(peer, block):
        key = "userBlock" if block else "userProxy"
        rules = {k: [traffic.SITE] if k == key else [] for k in ("userProxy", "userBlock", "userDirect")}
        api("routing", rules, "PUT")
        assert api("routing/apply", {})[key] == [traffic.SITE]
        wait_on(peer)
        probes.check("blocked" if block else "vpn", ("http", "udp"))
        router.check_ports()

    api("select", servers[0])
    api("connect", {"force": True})
    connected(0, traffic.REMOTE_DNS)
    probes.check("blocked", ("http6", "udp6", "external6"))
    start = time.monotonic()

    def elapsed():
        return int(time.monotonic() - start)

    with observe() as check:
        cycles = 0
        restored = False
        while True:
            peer = (cycles + 1) % 2
            previous = (traffic.REMOTE_DNS, traffic.SECOND_DNS)[1 - peer]
            resolver = (traffic.REMOTE_DNS, traffic.SECOND_DNS)[peer]
            print("Switching", cycles + 1, "at", elapsed(), "s, endpoint", peer)
            api("select", servers[peer])
            connected(peer, previous)
            check()
            since = api("state")["connection"]["since"]
            assert api("settings", {"dns": dns(resolver)}, "PUT")["dns"]["remote"] == resolver
            connected(peer, resolver, since)
            check()
            apply(peer, True)
            check()
            apply(peer, False)
            connected(peer, resolver)
            check()
            cycles += 1
            print("Cycle", cycles, "verified at", elapsed(), "seconds")
            if not restored and elapsed() >= (duration - outage) / 2:
                print("Disconnecting WAN", elapsed())
                started = recovery.outage(router, outage, resolver, check)
                # Recovery must work with a password and a closed dashboard.
                # Reauthenticate only after the client sockets work again.
                router.login(version, password)
                connected(peer, resolver)
                assert api("state")["connection"]["serverKey"] == servers[peer]["serverKey"]
                settings = api("settings")
                assert settings["killSwitch"] and settings["autoConnect"] and settings["dns"] == dns(resolver)
                probes.check("blocked", ("http6", "udp6", "external6"))
                print("WAN recovery verified after", round(time.monotonic() - started, 1), "seconds")
                since = api("state")["connection"]["since"]
                shell("ACTION=ifupdate INTERFACE=wan sh /etc/hotplug.d/iface/90-bloom")
                time.sleep(6)
                assert api("state")["connection"]["since"] == since, "Lease renewal restarted VPN"
                recovery.check_cached_lease(router)
                connected(peer, resolver)
                check()
                restored = True
            elif restored and elapsed() >= duration:
                break
        # A manually started VPN must recover even without boot auto-connect.
        # Keep watching the LAN during the gap where Kill Switch cannot help.
        print("Repeating WAN recovery with Kill Switch and boot auto-connect off")
        settings = api("settings", {"killSwitch": False, "autoConnect": False}, "PUT")
        assert not settings["killSwitch"] and not settings["autoConnect"]
        time.sleep(4)
        connected(peer, resolver)
        started = recovery.outage(router, 8, resolver, check, address="10.77.0.2", transient=True)
        router.login(version, password)
        connected(peer, resolver)
        assert api("state")["connection"]["serverKey"] == servers[peer]["serverKey"]
        settings = api("settings")
        assert not settings["killSwitch"] and not settings["autoConnect"]
        assert settings["dns"] == dns(resolver)
        print("Manual VPN recovery verified after", round(time.monotonic() - started, 1), "seconds")
    # Repeat the direct controls outside the protected window. An IPv6 path
    # lost during the WAN reload could otherwise look like a successful block.
    probes.disconnect_with_udp(router)
    # Explicit off during an outage wins even when boot auto-connect is enabled.
    api("settings", {"killSwitch": True, "autoConnect": True}, "PUT")
    time.sleep(2)
    api("connect", {"force": True})
    connected(peer, resolver)
    shell("ifdown wan && sleep 3 && ! ip route show | grep -q '^default via'")
    probes.check("blocked", probes.WATCH)
    api("disconnect", {})
    assert api("state")["connection"]["status"] == "off"
    recovery.change_address(router, "10.77.0.4")
    time.sleep(6)
    assert api("state")["connection"]["status"] == "off"
    assert "table inet bloom" not in shell("nft list tables")
    shell("grep -Fxq '10.77.0.4' /var/run/bloom-wan4")
    # A new default route does not mean dnsmasq has rebound its LAN socket.
    traffic.dns()
    probes.check("direct")
    print("Manual disconnect during an outage preserved after WAN returned")
    print("Stress complete", cycles, "server changes,", cycles, "DNS changes,", 2 * cycles, "rule changes")
