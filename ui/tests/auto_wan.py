"""Verify automatic VLESS selection with real listeners inside the simulated provider network."""
import base64
import os
import secrets
import socketserver
import threading
import time

import fixtures
import probes
import recovery
import stress
import traffic


class Peers:
    def __init__(self, *, failover):
        self.failover = failover

    def start(self):
        # Create both sockets in the provider namespace. Keep the second one
        # bound but unable to accept any connection until the primary is lost.
        self.primary = socketserver.ThreadingTCPServer((traffic.TUNNEL, 8443), traffic.Endpoint)
        self.alternate = socketserver.ThreadingTCPServer((traffic.SECOND_TUNNEL, 8443), traffic.Endpoint,
                                                        bind_and_activate=False)
        self.alternate.server_bind()
        self.primary.auto_probe = threading.Event()
        self.alternate.auto_probe = threading.Event()
        traffic.serve(self.primary)
        if not self.failover:
            self.start_alternate()

    def start_alternate(self):
        self.alternate.server_activate()
        traffic.serve(self.alternate)

    def switch(self):
        self.primary.shutdown()
        self.primary.server_close()
        assert self.primary.socket.fileno() == -1 and not self.alternate.auto_probe.is_set()
        self.start_alternate()
        print("Closed selected test endpoint 0 during WAN outage")


def exercise(router, version, peers):
    router.boot()
    router.configure()
    router.install(fixtures.ROOT.parent / "release", version)
    router.login(version, "")
    password = secrets.token_urlsafe(24)
    router.stage("panel-input", ((password + "\n") * 2).encode())
    router.shell("bloom passwd < /tmp/panel-input && rm /tmp/panel-input")
    router.login(version, password)
    probes.ipv6(router)
    probes.check("direct")

    api = router.api
    dns = {"remote": traffic.REMOTE_DNS, "interceptLan": True, "fallbacks": [], "parallel": False}
    kill = {"0": False, "1": True}[os.getenv("BLOOM_TEST_KILL_SWITCH", "0")]
    prefs = {"autoUpdate": False, "autoConnect": False, "killSwitch": kill, "blockQuic": False, "dns": dns}
    api("settings", prefs, "PUT")
    hosts = (traffic.TUNNEL, traffic.SECOND_TUNNEL)
    data = "".join(traffic.LINK.replace(traffic.TUNNEL, host).replace("#Demo", f"#Relay{index}") + "\n"
                   for index, host in enumerate(hosts))
    traffic.PAYLOAD["profile.txt"] = base64.b64encode(data.encode())
    source = f"http://{traffic.CLIENT}:8180/profile.txt"
    sub = api("subscriptions", {"input": source, "name": "Auto"})["id"]
    servers = api(f"subscriptions/{sub}/servers")["servers"]
    assert len({s["key"] for s in servers if s["supported"]}) == 2

    def verify():
        state = api("state")["connection"]
        assert state["status"] == "on" and state["auto"] and state["subscriptionId"] == sub
        saved = api("settings")
        assert all(saved[key] == value for key, value in prefs.items())
        probes.wait_dns(traffic.REMOTE_DNS)
        peer = traffic.probe(peer=True)
        assert peer in hosts
        probes.check("vpn", (*probes.WATCH, "external_tcp", "udp443", "router6"), traffic.REMOTE_DNS)
        probes.check("blocked", ("http6", "udp6", "external6"))
        router.check_ports()
        print("Subscription retained in Auto mode; verified peer", hosts.index(peer), "KS", kill)
        return hosts.index(peer)

    time.sleep(2)
    api("select", {"subscriptionId": sub, "serverKey": None})
    assert api("connect", {"force": True})["connection"]["status"] == "on"
    old = verify()
    if peers.failover:
        assert old == 0
    with stress.observe() as check:
        started = recovery.outage(router, 8, traffic.REMOTE_DNS, check, transient=True,
                                  on_down=peers.switch if peers.failover else None)
        router.login(version, password)
        new = verify()
        if peers.failover:
            assert new == 1 and peers.alternate.auto_probe.is_set()
            print("Alternate VLESS server answered the Auto HTTP 204 probe")
        check()
        print("Auto WAN verified after", round(time.monotonic() - started, 2), "seconds")
        print("Verified peers", old, new)
    probes.disconnect_with_udp(router)
