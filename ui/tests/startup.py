"""First connection and cold boot on a disposable OpenWrt router."""
import time

import fixtures
import probes
import traffic


def exercise_startup(router, version):
    api, shell = router.api, router.shell
    router.boot()
    router.configure()
    router.install(fixtures.ROOT.parent / "release", version)
    router.login(version, "")
    dns = {"remote": traffic.REMOTE_DNS, "interceptLan": True, "fallbacks": [], "parallel": False}
    api("settings", {"autoUpdate": False, "language": "en", "autoConnect": True,
                     "killSwitch": True, "dns": dns}, "PUT")

    def select(host):
        link = traffic.LINK.replace(traffic.TUNNEL, host)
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

    def off():
        api("disconnect", {})
        for _ in range(30):
            if api("state")["connection"]["status"] == "off" and "table inet bloom" not in shell("nft list tables"):
                break
            time.sleep(1)
        else:
            raise TimeoutError("Manual disconnect")
        traffic.dns()
        probes.check("direct", probes.WATCH)

    select(traffic.TUNNEL)
    for i in range(2):
        assert api("connect", {"force": True})["connection"]["status"] == "on"
        with probes.protected(f"Fresh connect {i+1}", (*probes.WATCH, "external_tcp")):
            connected()
            shell("nft list chain inet bloom dns_guard")
            time.sleep(3)
        if i == 0:
            off()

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

    with probes.protected("WAN loss and new address", (*probes.WATCH, "external_tcp")):
        shell("ifdown wan && sleep 3 && ! ip route show | grep -q '^default via'")
        probes.check("blocked", probes.WATCH)
        shell("uci set network.wan.ipaddr=10.77.0.4 && uci commit network && "
              "/etc/init.d/network reload && ifup wan")
        shell("for i in $(seq 1 40); do ip route get 10.77.0.1 | grep -q 'src 10.77.0.4' && exit 0; "
              "sleep 1; done; exit 1")
        connected()
    off()

    # Start with an IP known only to the running guest. /tmp is empty on reboot.
    # .test is a local zone. Only the explicit bootstrap resolver knows gateway.test.
    name = "gateway.test"
    record = "/tmp/hosts/bloom-endpoint"
    config = "/etc/bloom/bootstrap-dns"
    helper = "/usr/share/bloom/route-bin/bootstrap"
    shell(f"echo '{traffic.TUNNEL} {name}' >/tmp/hosts/warm && killall -HUP dnsmasq && sleep 1")
    select(name)
    assert api("connect", {"force": True})["connection"]["status"] == "on"
    connected()
    shell(f"echo '# user' >{record} && {helper} stop && grep -Fxq '# user' {record} && rm {record}")
    shell(f"echo '{name} {traffic.SECOND_DNS}' >{config} && {helper} start && test ! -f {record} && rm {config}")
    shell(f"rm /tmp/hosts/warm && {helper} start && test ! -f {record}")
    shell(f"echo '{name} 10.77.0.999' >{config} && {helper} start && test ! -f {record}")
    shell(f"echo 'other.test {traffic.PROVIDER}' >{config} && {helper} start && test ! -f {record}")
    assert not traffic.bootstrap_queries, traffic.bootstrap_queries
    shell(f"echo '{name} {traffic.SECOND_DNS}' >{config} && sync")
    with probes.protected("Cold boot with a server name", (*probes.WATCH, "external_tcp")):
        router.reboot()
        router.login(version, "")
        shell(f"test ! -f /tmp/hosts/warm && grep -Fxq '{traffic.TUNNEL} {name}' {record}")
        connected()
    expected = {(False, traffic.SECOND_DNS, b"\0\1")}
    assert set(traffic.bootstrap_queries) == expected, traffic.bootstrap_queries
    print("Approved endpoint resolved with A queries only", len(traffic.bootstrap_queries))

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
    off()
    router.stop_service()
    traffic.bootstrap_queries.clear()
    shell(f"/etc/init.d/bloom start && test ! -f {record}")
    router.login(version, "")
    assert not traffic.bootstrap_queries
    probes.check("direct", probes.WATCH)
    print("Manual disconnect preserved without bootstrap")
