"""Sustained switching and WAN recovery in the disposable OpenWrt VM."""
from concurrent.futures import ThreadPoolExecutor
from contextlib import contextmanager
import time
import threading

import fixtures
import probes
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

    def wait_on(peer):
        # A new resolver can already answer during the asynchronous reconnect.
        deadline = time.monotonic() + 60
        previous = None
        while time.monotonic() < deadline:
            connection = api("state")["connection"]
            status = connection["status"]
            assert status != "error", "VPN connection failed"
            sample = (status, connection.get("subscriptionId"), connection.get("since"))
            if status == "on" and sample == previous:
                assert connection["subscriptionId"] == servers[peer]["subscriptionId"]
                return
            previous = sample
            time.sleep(.5)
        raise TimeoutError(("VPN did not settle", status))

    def connected(peer, resolver):
        probes.wait_dns(resolver)
        wait_on(peer)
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
            assert api("settings", {"dns": dns(resolver)}, "PUT")["dns"]["remote"] == resolver
            connected(peer, resolver)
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
                shell("ifdown wan && sleep 3 && ! ip route show | grep -q '^default via'")
                lost = time.monotonic()
                while True:
                    probes.check("blocked", probes.WATCH)
                    check()
                    assert api("session")["authenticated"]
                    remaining = outage - (time.monotonic() - lost)
                    if remaining <= 0:
                        break
                    time.sleep(min(30, remaining))
                assert not shell("ip route show | grep '^default via' || true")
                print("Restoring WAN after", int(time.monotonic() - lost), "seconds")
                recovery = time.monotonic()
                shell("uci set network.wan.ipaddr=10.77.0.4 && uci commit network && "
                      "/etc/init.d/network reload && ifup wan")
                shell("for i in $(seq 1 40); do ip route get 10.77.0.1 | grep -q 'src 10.77.0.4' && exit 0; "
                      "sleep 1; done; exit 1")
                probes.ipv6(router)
                connected(peer, resolver)
                probes.check("blocked", ("http6", "udp6", "external6"))
                print("WAN recovery verified after", round(time.monotonic() - recovery, 1), "seconds")
                restored = True
            elif restored and elapsed() >= duration:
                break
    # Repeat the direct controls outside the protected window. An IPv6 path
    # lost during the WAN reload could otherwise look like a successful block.
    probes.disconnect_with_udp(router)
    print("Stress complete", cycles, "server changes,", cycles, "DNS changes,", 2 * cycles, "rule changes")
