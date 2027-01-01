"""Reproduce a transient bind failure during a routing update in a disposable guest."""
import re
import time

import fixtures
import probes
import stress
import traffic


# Do not alter the daemon. A second loopback-only process can start only once
# Bloom actually closes its TCP listener while applying new rules.
CLAIM = b"""#!/bin/sh
for i in $(seq 1 240); do
    uhttpd -f -p 127.0.0.1:12345 -h /www >/dev/null 2>&1 &
    pid=$!
    echo "$pid" >/tmp/claim.pid
    wait "$pid" && exit 0
    [ ! -e /tmp/claim.done ] || exit 0
    sleep .1
done
"""


def exercise_conflict(router, version):
    shell, api = router.shell, router.api
    router.boot()
    router.configure()
    router.install(fixtures.ROOT.parent / "release", version)
    router.login(version, "")
    probes.ipv6(router)
    probes.check("direct")

    resolver = traffic.REMOTE_DNS
    dns = dict(remote=resolver, interceptLan=True, fallbacks=[], parallel=False)
    api("settings", dict(dns=dns, killSwitch=False, blockQuic=False,
                         autoConnect=False, autoUpdate=False), "PUT")
    sub = api("subscriptions", dict(input=traffic.LINK, name="Lab"))["id"]
    key = api(f"subscriptions/{sub}/servers")["servers"][0]["key"]
    api("select", dict(subscriptionId=sub, serverKey=key))
    time.sleep(1.7)
    assert api("connect", {"force": True})["connection"]["status"] == "on"
    probes.wait_dns(resolver)
    probes.check("vpn", (*probes.WATCH, "udp443"), resolver)
    router.stage("claim.sh", CLAIM)
    router.check_ports()
    owner = shell("pidof bloom")
    assert owner.isdigit()

    def apply(target):
        rules = dict(userBlock=[], userDirect=[], userProxy=[])
        rules[target] = [traffic.SITE]
        api("routing", rules, "PUT")
        assert api("routing/apply", {})[target] == rules[target]

    def wait_on(previous=None):
        # A new listener may precede the daemon's final connection status.
        last = None
        for _ in range(90):
            state = api("state")["connection"]
            status, since = state["status"], state.get("since")
            assert status != "error", status
            if status == "on" and since and since == last and since != previous:
                assert state["subscriptionId"] == sub and state["serverKey"] == key
                return since
            last = since if status == "on" else None
            time.sleep(.5)
        raise TimeoutError(("VPN did not settle", status))

    with stress.observe() as check:
        shell("sh /tmp/claim.sh </dev/null >/tmp/claim.log 2>&1 & echo $! >/tmp/claim-worker")
        apply("userBlock")
        for _ in range(60):
            conn = api("state")["connection"]
            if conn["status"] == "error":
                break
            time.sleep(.5)
        assert "os error 98" in (conn.get("error") or ""), conn["status"]
        holder = shell("cat /tmp/claim.pid")
        assert holder.isdigit()
        shell(f"netstat -lntp 2>/dev/null | grep -F '127.0.0.1:12345 ' | grep -F '{holder}/uhttpd'")
        assert "bloom_recovery_" in shell("nft list tables")
        check()
        print("Observed temporary port conflict with Kill Switch and boot auto-connect off")
        shell(f"touch /tmp/claim.done && test \"$(cat /proc/{holder}/comm)\" = uhttpd && kill {holder}")
        start = time.monotonic()
        shell("for i in $(seq 1 110); do nft list tables | grep -q '^table inet bloom_recovery_' || "
              "exit 0; sleep 1; done; exit 1", timeout=130)
        current = shell("pidof bloom")
        assert current.isdigit() and current != owner
        router.login(version, "")
        since = wait_on()
        settings = api("settings")
        assert not settings["killSwitch"] and not settings["autoConnect"]
        probes.wait_dns(resolver)
        probes.check("blocked", ("http", "udp"))
        check()
        print("Recovered with the new blocking rule after", round(time.monotonic() - start, 2), "seconds")

        # Consume exactly the expected observation and rearm the normal check.
        marker = shell("cat /tmp/bloom-ports")
        assert marker.count("Bloom: socket address in use") == 1
        assert re.search(rf"tcp v4 loopback port=12345 owner={holder}/uhttpd\b", marker)
        assert shell("logread | grep -cF 'Recovering VPN after a temporary port conflict'") == "1"
        assert shell("logread | grep -cF 'io error: Address in use (os error 98)'") == "2"
        shell("mv /tmp/bloom-ports /tmp/expected-conflict")
        router.watch_ports()
        apply("userProxy")
        wait_on(since)
        probes.wait_dns(resolver)
        probes.check("vpn", (*probes.WATCH, "udp443", "router6"), resolver)
        assert shell("pidof bloom") == current
        router.check_ports()
    router.disconnect_and_check(probes.CASES)
    print("Explicit disconnect restored direct traffic")
