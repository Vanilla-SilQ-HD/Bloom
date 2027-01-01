"""Exercise WAN changes without recreating a single client UDP socket."""
from concurrent.futures import ThreadPoolExecutor
import threading
import time

import probes
import traffic


CASES = ("udp", "udp443", "external", "router")


def change_address(router, address):
    assert address not in (traffic.PROVIDER, traffic.TUNNEL, traffic.SECOND_TUNNEL)
    router.shell(f"uci set network.wan.ipaddr={address} && uci commit network && "
                 "/etc/init.d/network reload && ifup wan")
    router.shell(f"for i in $(seq 1 40); do ip route get {traffic.PROVIDER} | grep -q 'src {address}' "
                 "&& exit 0; sleep 1; done; exit 1")
    probes.ipv6(router)


def wait_for_uplink(router, address):
    # After a long outage the old transport may already be gone. In that case
    # replies can resume before the hotplug worker finishes its eight samples.
    router.shell("for i in $(seq 1 45); do "
                 f"if grep -Fxq '{address}' /var/run/bloom-wan4 && "
                 "[ ! -e /var/run/bloom-wan4.pid ]; then "
                 "tables=$(nft list tables) || exit 1; "
                 "! echo \"$tables\" | grep -q '^table inet bloom_recovery_' && exit 0; "
                 "fi; sleep 1; done; "
                 "cat /var/run/bloom-wan4 /var/run/bloom-wan4.pid 2>/dev/null; nft list tables; exit 1")


def check_cached_lease(router):
    # Reproduce a missed observation. The network fingerprint is current
    # but the worker still has the address from before the last renewal.
    router.shell("for n in $(seq 1 30); do [ ! -e /tmp/bloom/hotplug.lock ] && exit 0; "
                 "sleep 1; done; exit 1")
    router.shell("grep -Fq '10.77.0.4/' /tmp/bloom/uplink.fp && "
                 "grep -Fxq '10.77.0.4' /var/run/bloom-wan4 && "
                 "echo 10.77.0.2 >/var/run/bloom-wan4 && "
                 "ACTION=ifupdate INTERFACE=wan sh /etc/hotplug.d/iface/90-bloom")
    wait_for_uplink(router, "10.77.0.4")
    print("Reconciled the stale WAN address despite a cached network fingerprint")


def outage(router, seconds, resolver, check, address="10.77.0.4", *, transient=False, on_down=None):
    """Keep sending before, during and after the outage, including through any service restart."""
    stop = threading.Event()
    lock = threading.Lock()
    streaks = {}
    counts = {}

    def send(case, channel):
        host, port, _ = probes.CASES[case]
        if case == "router":
            host = resolver
        count = 0
        streak = []
        while not stop.is_set():
            start = time.monotonic()
            token, ok = probes.request(case, .8, channel=channel)
            path = probes.arrivals(token)
            assert path <= {("vpn", host, port)}, (case, path)
            assert not ok or path, case
            count += 1
            if ok:
                streak.append((start, time.monotonic()))
                streak = streak[-3:]
            else:
                streak.clear()
            with lock:
                streaks[case] = streak.copy()
                counts[case] = count
            stop.wait(.15)

    def verify():
        check()
        for task in tasks:
            if task.done():
                task.result()

    def wait(start, timeout):
        confirmed = {}
        while time.monotonic() - start < timeout:
            verify()
            with lock:
                for case, rows in streaks.items():
                    if len(rows) == 3 and rows[0][0] >= start:
                        confirmed.setdefault(case, round(rows[0][1] - start, 2))
                    else:
                        confirmed.pop(case, None)
            if len(confirmed) == len(CASES):
                return confirmed
            time.sleep(.15)
        raise TimeoutError(("No sustained replies on original ports", sorted(set(CASES) - confirmed.keys())))

    with probes.udp_sockets(CASES) as busy, probes.udp_sockets(CASES) as idle:
        ports = [s.getsockname() for group in (busy, idle) for s in group.values()]
        assert len(set(ports)) == len(ports) == 8
        for group in (busy, idle):
            probes.check("vpn", CASES, resolver, channels=group)
        with ThreadPoolExecutor(max_workers=len(CASES)) as pool:
            tasks = [pool.submit(send, case, sock) for case, sock in busy.items()]
            try:
                wait(time.monotonic(), 20)
                router.shell("ifdown wan && sleep 3 && ! ip route show | grep -q '^default via'")
                lost = time.monotonic()
                if on_down is not None:
                    on_down()
                with lock:
                    baseline = counts.copy()
                while True:
                    probes.check("blocked", probes.WATCH)
                    verify()
                    assert router.api("session")["authenticated"]
                    remaining = seconds - (time.monotonic() - lost)
                    if remaining <= 0:
                        break
                    time.sleep(min(30, remaining))
                assert not router.shell("ip route show | grep '^default via' || true")
                with lock:
                    assert all(counts[k] > baseline[k] for k in CASES)
                start = time.monotonic()
                print("Restoring WAN after", int(start - lost), "seconds")
                if transient:
                    # The intermediate lease can expire while hotplug is still debouncing.
                    change_address(router, "10.77.0.6")
                change_address(router, address)
                recovered = wait(start, 120)
                wait_for_uplink(router, address)
                # A local DNS reply during the first few seconds may precede
                # reconfiguration. Require another sustained series afterwards.
                wait(time.monotonic(), 40)
                router.shell(f"grep -Fxq '{address}' /var/run/bloom-wan4")
                print("First replies in sustained UDP runs (seconds)", recovered)
            finally:
                stop.set()
                for task in tasks:
                    task.result()
        for group in (busy, idle):
            probes.check("vpn", CASES, resolver, channels=group)
        assert ports == [s.getsockname() for group in (busy, idle) for s in group.values()]
        check()
        print("Verified original ports on 4 active and 4 idle sockets", counts)
        return start
