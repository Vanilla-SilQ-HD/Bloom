"""Offline test. Run only inside a fresh unshare -Urn, including in CI."""

import contextlib
import http.client
import http.server
import json
import os
import signal
import socket
import socketserver
import ssl
import subprocess
import sys
import tempfile
import threading
import time
import urllib.parse
import uuid
from pathlib import Path

SITE = "198.51.100.42"
DNS = "198.51.100.53"
BACKUP = "198.51.100.54"
FAIL_DNS = "198.51.100.55"
FAIL_DNS2 = "198.51.100.56"
V6 = "2001:db8:2::1"
CLIENT = "192.168.9.2"
ROUTER = "192.168.9.1"
PEER = "10.77.0.1"
# An address classified as public, assigned only inside the isolated peer.
# There is no physical or virtual connection to the host network.
FEED = "11.200.200.201"
RU_IP = "77.88.55.55"
TELEGRAM_IP = "149.154.167.51"
APP = os.environ["BLOOM_TEST_APP"]
XRAY = os.environ["BLOOM_TEST_XRAY"]
TRANSPORTS = [
    ("ws", "tls", ""),
    ("httpupgrade", "tls", ""),
    ("grpc", "tls", "gun"),
    ("grpc", "tls", "multi"),
    ("grpc", "reality", "gun"),
    ("xhttp", "tls", "packet-up"),
    ("xhttp", "tls", "stream-up"),
    ("xhttp", "tls", "stream-one"),
    ("xhttp", "reality", "auto"),
]
TIMEOUT = 0.65
QUERY = (
    bytes.fromhex("b10001000001000000000000") + b"\x05bloom\x04test\x00\x00\x01\x00\x01"
)


def answer(host, source):
    header = bytes.fromhex("b10081800001000100000000")
    if host in (FAIL_DNS, FAIL_DNS2):
        return bytes.fromhex("b10081820001000000000000") + QUERY[12:]
    record = bytes.fromhex("c00c00010001000000050004")
    # The answer identifies both the resolver and whether it saw the client directly.
    code = 53 if host == source == DNS else 1 if host == ROUTER else 42
    if host == source == BACKUP:
        code = 54
    return header + QUERY[12:] + record + socket.inet_aton(f"192.0.2.{code}")


def packet(data, tcp):
    return len(data).to_bytes(2, "big") + data if tcp else data


def receive(sock, tcp):
    if not tcp:
        return sock.recv(256)
    size = int.from_bytes(sock.recv(2, socket.MSG_WAITALL), "big")
    return sock.recv(min(size, 256), socket.MSG_WAITALL)


def isolated():
    ids = Path("/proc/self/uid_map").read_text().split()
    if not __debug__ or len(ids) != 3 or ids[0] != "0" or ids[2] != "1":
        raise RuntimeError("Run with unshare -Urn, without Python -O")
    if socket.if_nameindex() != [(1, "lo")]:
        raise RuntimeError("Use a new, empty network namespace")


def run(line):
    return subprocess.check_output(line.split(), text=True, timeout=4)


def emit(result):
    print(json.dumps(result), flush=True)


def exchange(proto, host, port):
    family = socket.AF_INET6 if ":" in host else socket.AF_INET
    kind = socket.SOCK_DGRAM if proto == "udp" else socket.SOCK_STREAM
    try:
        with socket.socket(family, kind) as s:
            s.settimeout(TIMEOUT)
            s.connect((host, port))
            if port == 53:
                tcp = proto == "tcp"
                s.sendall(packet(QUERY, tcp))
                reply = receive(s, tcp)
                if not reply:
                    return "blocked"
                if reply == answer(FAIL_DNS, FAIL_DNS):
                    return "servfail"
                assert reply[:-4] == answer(DNS, DNS)[:-4]
                return socket.inet_ntoa(reply[-4:])
            if proto.startswith("http:"):
                name = proto.split(":", 1)[1]
                s.sendall(
                    f"GET / HTTP/1.1\r\nHost: {name}\r\nConnection: close\r\n\r\n".encode()
                )
            else:
                s.sendall(b"bloom")
            return s.recv(64).decode() or "blocked"
    except OSError:
        return "blocked"


def client():
    run(f"ip addr add {CLIENT}/24 dev eth0")
    run("ip -6 addr add 2001:db8:1::2/64 dev eth0 nodad")
    run(f"ip route add default via {ROUTER}")
    run("ip -6 route add default via 2001:db8:1::1")
    emit("ready")
    # Keep one client port open across the WAN change. Each reply must echo
    # the current token so that an old queued datagram cannot pass the test.
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as channel:
        channel.connect((SITE, 8000))
        channel.settimeout(TIMEOUT)
        for line in sys.stdin:
            args = json.loads(line)
            if args[0] != "stream":
                emit(exchange(*args))
                continue
            nonce = os.urandom(16)
            channel.sendall(b"bloom" + nonce)
            try:
                data = channel.recv(128)
                assert data[:16] == nonce
                emit(data[16:].decode())
            except OSError:
                emit("blocked")


class Echo(socketserver.BaseRequestHandler):
    def handle(self):
        if self.server.server_address[1] == 53:
            tcp = not isinstance(self.request, tuple)
            incoming = receive(self.request, True) if tcp else self.request[0]
            if incoming == QUERY:
                response = packet(
                    answer(self.server.server_address[0], self.client_address[0]), tcp
                )
                if tcp:
                    self.request.sendall(response)
                else:
                    self.request[1].sendto(response, self.client_address)
            return
        reply = f"{self.server.server_address[0]} {self.client_address[0]}".encode()
        if isinstance(self.request, tuple):
            if self.request[0].startswith(b"bloom"):
                self.request[1].sendto(self.request[0][5:] + reply, self.client_address)
        elif self.request.recv(512).startswith((b"bloom", b"GET /")):
            self.request.sendall(reply)


class IPv6(socketserver.ThreadingTCPServer):
    address_family = socket.AF_INET6


def serve(server):
    threading.Thread(target=server.serve_forever, daemon=True).start()


def echo(host, ports):
    for port in ports:
        for cls in (socketserver.ThreadingTCPServer, socketserver.ThreadingUDPServer):
            serve(cls((host, port), Echo))


class Web(http.server.BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def do_GET(self):
        if self.path == "/check" and self.client_address[0] == SITE:
            self.send_response(204)
            self.end_headers()
        elif self.path == "/feed/private":
            self.send_response(200)
            self.send_header("Profile-Update-Interval", "6")
            self.end_headers()
            self.wfile.write(self.server.feed.encode())
        else:
            self.send_error(404)


def web(address, port, cert, key, feed="", target=False):
    listener = http.server.ThreadingHTTPServer((address, port), Web)
    listener.feed = feed
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.load_cert_chain(cert, key)
    if target:
        context.set_alpn_protocols(["h2", "http/1.1"])
        # REALITY sends a number of probes that don't issue an HTTP request.
        listener.handle_error = lambda *_: None
    listener.socket = context.wrap_socket(
        listener.socket, server_side=True, do_handshake_on_connect=False
    )
    serve(listener)


def xray_inbound(port, user, security, settings):
    return {
        "listen": PEER,
        "port": port,
        "protocol": "vless",
        "settings": {"users": [user], "decryption": "none"},
        "streamSettings": {
            "network": "raw",
            "security": security,
            security + "Settings": settings,
        },
    }


@contextlib.contextmanager
def process(args, **opts):
    with subprocess.Popen(args, **opts) as p:
        try:
            yield p
        finally:
            p.terminate()
            try:
                p.wait(timeout=6)
            except subprocess.TimeoutExpired:
                p.kill()
                p.wait(timeout=2)
                raise


def provider(cert, key):
    run(f"ip addr add {PEER}/24 dev eth0")
    run(f"ip -6 addr add {V6}/64 dev eth0 nodad")
    run("ip route add 192.168.9.0/24 via 10.77.0.2")
    run("ip -6 route add 2001:db8:1::/64 via 2001:db8:2::2")
    for host in (SITE, DNS, BACKUP, FAIL_DNS, FAIL_DNS2, FEED, RU_IP, TELEGRAM_IP):
        run(f"ip addr add {host}/32 dev lo")
    echo(SITE, [443, 8000, 53])
    echo(RU_IP, [8000])
    echo(TELEGRAM_IP, [8000])
    echo(PEER, [8000])
    echo(DNS, [53])
    echo(BACKUP, [53])
    echo(FAIL_DNS, [53])
    echo(FAIL_DNS2, [53])
    serve(IPv6((V6, 8000), Echo))
    web("127.0.0.1", 21443, cert, key, target=True)
    web(SITE, 7443, cert, key)

    ident = str(uuid.uuid4())
    keys = subprocess.check_output([XRAY, "x25519"], text=True).splitlines()
    private, public = [line.split(": ")[1] for line in keys[:2]]
    tls = {"certificates": [{"certificateFile": cert, "keyFile": key}]}
    reality = {
        "target": "127.0.0.1:21443",
        "privateKey": private,
        "shortIds": ["23aa"],
        "serverNames": ["example.com"],
    }
    config = {
        "log": {"loglevel": "none"},
        "inbounds": [
            xray_inbound(8443, {"id": ident}, "tls", tls),
            xray_inbound(
                8444, {"id": ident, "flow": "xtls-rprx-vision"}, "reality", reality
            ),
        ],
        "outbounds": [
            {
                "protocol": "freedom",
                "settings": {
                    "firewall": [
                        {
                            "action": "allow",
                            "ip": [
                                host + "/32"
                                for host in (
                                    SITE,
                                    DNS,
                                    BACKUP,
                                    FAIL_DNS,
                                    FAIL_DNS2,
                                    RU_IP,
                                    TELEGRAM_IP,
                                )
                            ],
                        },
                        {"action": "block"},
                    ]
                },
            }
        ],
    }
    feed = (
        f"vless://{ident}@{PEER}:8443?security=tls&sni=example.com#Lab-TLS\n"
        f"vless://{ident}@{PEER}:8444?security=reality&sni=example.com"
        f"&flow=xtls-rprx-vision-udp443&pbk={public}&sid=23aa#Lab-REALITY\n"
        f"vless://{ident}@{PEER}:8443?security=tls&sni=wrong.test#Bad-TLS\n"
    )
    web(FEED, 7443, cert, key, feed)
    variants = []
    for port, (network, security, mode) in enumerate(TRANSPORTS, 8450):
        inbound = xray_inbound(
            port, {"id": ident}, security, tls if security == "tls" else reality
        )
        stream = inbound["streamSettings"]
        stream["network"] = network
        params = {"type": network, "security": security, "sni": "example.com"}
        if security == "reality":
            params.update(pbk=public, sid="23aa")
        elif network in ("ws", "httpupgrade") or mode in ("multi", "stream-up"):
            params["fp"] = "chrome"
        if network == "grpc":
            stream["grpcSettings"] = {"serviceName": "bloom.lab"}
            params.update(serviceName="bloom.lab", authority="edge.test", mode=mode)
        else:
            stream[network + "Settings"] = {
                "path": "/private-route",
                "host": "edge.test",
            }
            params.update(path="/private-route", host="edge.test")
            if network == "xhttp":
                params.update(mode=mode)
            if network == "ws":
                params.update(path="/private-route?ed=2048")
        config["inbounds"].append(inbound)
        variants.append(
            f"vless://{ident}@{PEER}:{port}?{urllib.parse.urlencode(params)}#Route-{port}"
        )
    # Keep the working XHTTP endpoint and change only the certificate name.
    stream_up = variants[TRANSPORTS.index(("xhttp", "tls", "stream-up"))]
    variants.append(stream_up.replace("sni=example.com", "sni=wrong.test"))
    web(FEED, 7444, cert, key, "\n".join(variants))
    with process(
        [XRAY, "run", "-format", "json", "-c", "stdin:"],
        stdin=subprocess.PIPE,
        stdout=subprocess.DEVNULL,
        text=True,
    ) as xray:
        xray.stdin.write(json.dumps(config))
        xray.stdin.close()
        emit("ready")
        sys.stdin.read()


@contextlib.contextmanager
def node(interface, mode, *args):
    with subprocess.Popen(
        ["unshare", "-n", sys.executable, "-Bu", __file__, mode, *map(str, args)],
        stdin=subprocess.PIPE,
        stdout=subprocess.PIPE,
        text=True,
    ) as p:

        def send(value):
            p.stdin.write(json.dumps(value) + "\n")
            p.stdin.flush()
            return json.loads(p.stdout.readline())

        try:
            assert json.loads(p.stdout.readline()) == "isolated"
            run(f"ip link add {interface} type veth peer name eth0 netns {p.pid}")
            run(f"ip link set {interface} up")
            assert send("configure") == "ready"
            yield send
        finally:
            p.stdin.close()
            try:
                p.wait(timeout=4)
            except subprocess.TimeoutExpired:
                p.kill()
                p.wait(timeout=2)
                raise


def api(p, state=None):
    if state:
        assert "LAN lan0" in p.stdout.readline()
        key = (state / "access.key").read_text().strip()
    else:
        assert "127.0.0.1:8765" in p.stdout.readline()
        key = p.stdout.readline().strip().split()[-1]
    headers = {"Content-Type": "application/json", "Origin": "http://127.0.0.1:8765"}

    def request(action, expected=200, **data):
        c = http.client.HTTPConnection("127.0.0.1", 8765, timeout=20)
        try:
            post = action != "state"
            c.request(
                "POST" if post else "GET",
                "/api/" + action,
                json.dumps(data) if post else None,
                headers,
            )
            reply = c.getresponse()
            raw = reply.read().decode()
            assert (
                "/feed/private" not in raw
                and "vless://" not in raw
                and key not in raw
                and "private-route" not in raw
                and "bloom.lab" not in raw
                and "edge.test" not in raw
            )
            result = json.loads(raw)
            assert reply.status == expected, (action, reply.status, result.get("error"))
            return result
        finally:
            c.close()

    headers["Authorization"] = "Bearer " + request("login", key=key)["session"]
    return request


def kill_proxy(pid):
    children = set()
    for path in Path(f"/proc/{pid}/task").glob("*/children"):
        children.update(path.read_text().split())
    assert len(children) == 1
    child = children.pop()
    assert Path(f"/proc/{child}/exe").resolve() == Path(XRAY).resolve()
    os.kill(int(child), signal.SIGKILL)


def browser_test(state):
    # Give Chromium an unprivileged user inside a second user namespace.
    # The browser never receives the Xray key or the API session via argv.
    args = [
        "unshare",
        "-U",
        "--map-user",
        "1000",
        "--map-group",
        "1000",
        os.environ.get("NODE_EXE", "node"),
        str(Path(__file__).with_name("lan-dashboard.cjs")),
    ]
    with process(
        [APP, "-service", "-state", state], stdout=subprocess.PIPE, text=True
    ) as bloom:
        assert "LAN lan0" in bloom.stdout.readline()
        key = (state / "access.key").read_text().strip()
        with process(
            args, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True
        ) as browser:
            browser.stdin.write(
                json.dumps({"key": key, "feed": f"https://{FEED}:7443/feed/private"})
                + "\n"
            )
            browser.stdin.flush()
            assert browser.stdout.readline().strip() == "conflict"
            foreign = " pref 10562 fwmark 0x8888 lookup 22222"
            run("ip -4 rule add" + foreign)
            try:
                browser.stdin.write("reserved\n")
                browser.stdin.flush()
                assert browser.stdout.readline().strip() == "verified"
            finally:
                run("ip -4 rule del" + foreign)
            browser.stdin.write("released\n")
            browser.stdin.flush()
            assert browser.stdout.readline().strip() == "crash"
            kill_proxy(bloom.pid)
            browser.stdin.write("stopped\n")
            browser.stdin.close()
            assert browser.stdout.readline().strip() == "passed"
            assert browser.wait(timeout=6) == 0
    print(
        "LAN browser, subscriptions, manual refresh and guard controls OK", flush=True
    )


def exercise(backend, folder):
    cert = str(folder / "cert.pem")
    key = str(folder / "key.pem")
    subprocess.run(
        [
            "openssl",
            "req",
            "-newkey",
            "rsa:2048",
            "-nodes",
            "-x509",
            "-days",
            "1",
            "-subj",
            "/CN=example.com",
            "-addext",
            f"subjectAltName=DNS:example.com,IP:{SITE},IP:{FEED}",
            "-keyout",
            key,
            "-out",
            cert,
        ],
        check=True,
        capture_output=True,
    )
    os.environ["SSL_CERT_FILE"] = cert
    os.environ["XTABLES_LOCKFILE"] = str(folder / "xtables.lock")
    Path("/proc/sys/net/ipv4/ip_forward").write_text("1")
    Path("/proc/sys/net/ipv6/conf/all/forwarding").write_text("1")
    with (
        node("lan0", "client") as ask,
        node("wan0", "provider", cert, key),
        contextlib.ExitStack() as tasks,
    ):
        run(f"ip addr add {ROUTER}/24 dev lan0")
        run("ip -6 addr add 2001:db8:1::1/64 dev lan0 nodad")
        run("ip addr add 10.77.0.2/24 dev wan0")
        run("ip -6 addr add 2001:db8:2::2/64 dev wan0 nodad")
        run(f"ip route add default via {PEER}")
        run("ip -4 rule add pref 20123 fwmark 0x1234 lookup 22222")
        echo(ROUTER, [53, 8080])
        before = run("ip -4 rule show")
        before6 = run("ip -6 rule show")
        if backend == "iptables":
            # Only the fresh lab namespace created by isolated() is ever replayed.
            clean_tables = [
                run(f"iptables-legacy-save -t {name}")
                for name in ("filter", "nat", "mangle")
            ]
        cmd = [
            APP,
            "-xray",
            XRAY,
            "-lan",
            "lan0",
            "-dns",
            DNS,
            "-firewall",
            backend,
            "-system-ca",
            "-check-every",
            "3s",
            "-state",
            str(folder / "data"),
            "-probe-url",
            f"https://{SITE}:7443/check",
        ]

        def check(proto, host, port, want):
            result = ask([proto, host, port])
            assert result == want, (backend, proto, host, port, result, want)

        def wait_for(predicate, seconds=6):
            end = time.monotonic() + seconds
            while time.monotonic() < end:
                snapshot = request("state")
                if predicate(snapshot):
                    return snapshot
                time.sleep(0.1)
            raise RuntimeError(
                ("monitor timeout", snapshot.get("failure"), snapshot.get("monitor"))
            )

        def policies():
            domain = {"kind": "domain", "target": "local.test", "action": "block"}
            subnet = {"kind": "ip", "target": "198.51.100.0/24", "action": "direct"}
            device = {"kind": "device", "target": CLIENT, "action": "vpn"}
            assert request("rules", rules=[domain, subnet, device])["running"]
            check("http:sub.local.test", SITE, 8000, "blocked")
            check("http:other.test", SITE, 8000, f"{SITE} 10.77.0.2")
            check("udp", SITE, 8000, f"{SITE} 10.77.0.2")
            assert request("rules", rules=[device, domain, subnet])["running"]
            check("http:sub.local.test", SITE, 8000, f"{SITE} {SITE}")
            check("udp", SITE, 8000, f"{SITE} {SITE}")
            device["action"] = "direct"
            assert request("rules", rules=[device])["running"]
            check("tcp", SITE, 8000, f"{SITE} 10.77.0.2")
            check("tcp", PEER, 8000, "blocked")
            check("udp", PEER, 8000, "blocked")
            check("udp", ROUTER, 53, "192.0.2.53")
            assert request("diagnose")["diagnostic"] == "https"
            assert (
                request("rules", 409, rules=[device, device])["error"]
                == "duplicate_rule"
            )
            assert request("state")["rules"] == [device]
            assert request("rules", rules=[])["running"]
            tunnel()
            print(
                backend,
                "domain, subnet, device, precedence and protected DNS OK",
                flush=True,
            )

        def direct():
            check("tcp", SITE, 8000, f"{SITE} {CLIENT}")
            check("tcp", PEER, 8000, f"{PEER} {CLIENT}")
            check("udp", PEER, 8000, f"{PEER} {CLIENT}")
            check("udp", ROUTER, 53, "192.0.2.1")
            check("udp", SITE, 53, "192.0.2.42")
            check("tcp", V6, 8000, f"{V6} 2001:db8:1::2")

        def tunnel():
            assert request("diagnose")["diagnostic"] == "https"
            check("tcp", ROUTER, 8080, f"{ROUTER} {CLIENT}")
            for proto in ("tcp", "udp"):
                check(proto, SITE, 8000, f"{SITE} {SITE}")
                for dest in (SITE, ROUTER):
                    check(proto, dest, 53, "192.0.2.53")
            check("udp", SITE, 443, f"{SITE} {SITE}")

        def regional_profiles():
            saved = run("ip -4 rule show")
            via = f"{SITE} {SITE}"
            local = f"{SITE} 10.77.0.2"

            def use(region, entries=(), rules=()):
                s = request(
                    "rules",
                    rules=rules,
                    region=region,
                    vpnList=entries,
                    confirmDirect=True,
                )
                assert (
                    s["region"] == region and s["gateway"]["guarded"] and s["running"]
                )
                assert request("diagnose")["diagnostic"] == "https"
                for proto in ("tcp", "udp"):
                    check(proto, SITE, 53, "192.0.2.53")

            assert (
                request("rules", 409, rules=[], region="russia")["error"]
                == "confirm_region"
            )
            assert (
                request(
                    "rules", 409, rules=[], region="lists-only", confirmDirect=True
                )["error"]
                == "empty_vpn_list"
            )
            check("http:sample.ru", SITE, 8000, via)
            use("russia")
            check("http:sample.ru", SITE, 8000, local)
            check("http:sample.test", SITE, 8000, via)
            check("udp", RU_IP, 8000, f"{RU_IP} 10.77.0.2")
            use(
                "russia-noads",
                ["*.keep.ru"],
                [{"kind": "domain", "target": "secure.ru", "action": "vpn"}],
            )
            check("http:sample.ru", SITE, 8000, local)
            check("http:secure.ru", SITE, 8000, via)
            check("http:sub.keep.ru", SITE, 8000, via)
            check("http:ad.doubleclick.net", SITE, 8000, "blocked")
            use("blocked-only")
            check("http:sample.test", SITE, 8000, local)
            for name in ("www.youtube.com", "t.me"):
                check("http:" + name, SITE, 8000, via)
            check("udp", TELEGRAM_IP, 8000, f"{TELEGRAM_IP} {TELEGRAM_IP}")
            use("lists-only", ["sample.test", RU_IP])
            check("http:sub.sample.test", SITE, 8000, via)
            check("http:other.test", SITE, 8000, local)
            check("udp", RU_IP, 8000, f"{RU_IP} {RU_IP}")
            check("udp", PEER, 8000, "blocked")
            use("vpn")
            tunnel()
            assert run("ip -4 rule show") == saved
            print(
                backend,
                "regional profiles, exceptions, ad blocking, VPN lists and protected DNS OK",
                flush=True,
            )

        def resolver_changes():
            saved = run("ip -4 rule show")
            assert (
                request("dns", 409, dns={"primary": DNS, "fallbacks": [DNS]})["error"]
                == "bad_dns"
            )
            for parallel in (False, True):
                settings = {
                    "primary": FAIL_DNS,
                    "fallbacks": [BACKUP],
                    "parallel": parallel,
                }
                state = request("dns", dns=settings)
                assert state["gateway"]["guarded"] and state["running"]
                for proto in ("tcp", "udp"):
                    for target in (SITE, ROUTER):
                        check(proto, target, 53, "192.0.2.54")
                assert request("state")["gateway"]["lastDNS"] == BACKUP
                assert request("reconnect")["gateway"]["guarded"]
                check("udp", ROUTER, 53, "192.0.2.54")
            request("dns", dns={"primary": FAIL_DNS, "fallbacks": [FAIL_DNS2]})
            for proto in ("tcp", "udp"):
                for target in (SITE, ROUTER):
                    check(proto, target, 53, "servfail")
            assert not request("state")["gateway"].get("lastDNS")
            assert request("dns", dns={"primary": BACKUP})["gateway"]["dns"] == BACKUP
            check("udp", SITE, 53, "192.0.2.54")
            # Fail the save after Xray has already switched to the new relay.
            # The private file check must reject the change even as root.
            catalog = folder / "data" / "catalog.json"
            original = catalog.read_bytes()
            catalog.chmod(0o640)
            try:
                rejected = request(
                    "dns", 409, dns={"primary": DNS, "fallbacks": [BACKUP]}
                )
                assert rejected["error"] == "dns_failed"
            finally:
                catalog.chmod(0o600)
            assert catalog.read_bytes() == original
            restored = request("state")
            assert restored["running"] and restored["gateway"]["guarded"]
            assert restored["gateway"]["dns"] == BACKUP
            for proto in ("tcp", "udp"):
                check(proto, ROUTER, 53, "192.0.2.54")
            assert request("dns", dns={"primary": DNS})["gateway"]["dns"] == DNS
            assert request("quic", blockQUIC=True)["blockQUIC"]
            check("udp", SITE, 443, "blocked")
            check("udp", SITE, 8000, f"{SITE} {SITE}")
            assert not request("quic", blockQUIC=False)["blockQUIC"]
            assert saved == run("ip -4 rule show")
            tunnel()
            print(
                backend,
                "protected DNS change, single and total failure, fallback, rollback, reconnect and UDP/443 OK",
                flush=True,
            )

        # Duplicate address detection for the automatic link-local address
        # can delay the first neighbor advertisement on a fresh veth.
        for _ in range(5):
            if ask(["tcp", V6, 8000]) != "blocked":
                break
        direct()
        print(backend, "baseline and local services OK", flush=True)
        if os.environ.get("BLOOM_TEST_POLICY") == "1":
            # Use a binary built without the nftables socket owner. The guest
            # router has working local resolvers on both families.
            class UDP6(socketserver.ThreadingUDPServer):
                address_family = socket.AF_INET6

            router6 = "2001:db8:1::1"
            for cls in (IPv6, UDP6):
                serve(cls((router6, 53), Echo))
            for proto in ("tcp", "udp"):
                check(proto, router6, 53, "192.0.2.42")
            original = run("ip -4 -d rule show"), run("ip -6 -d rule show")
            with process(cmd, stdout=subprocess.PIPE, text=True) as bloom:
                request = api(bloom)
                request("subscribe", link=f"https://{FEED}:7443/feed/private")
                foreign = " pref 0 fwmark 0x8888 lookup 22222"
                run("ip -4 rule add" + foreign)
                try:
                    snapshot = run("ip -4 -d rule show")
                    assert request("connect", 409)["error"] == "dns_fence_failed"
                    assert not request("state")["running"]
                    assert snapshot == run("ip -4 -d rule show")
                finally:
                    run("ip -4 rule del" + foreign)
                assert request("connect")["gateway"]["resetGuard"]
                assert "bloom_hold_" not in run("nft list tables")
                tunnel()
                os.kill(bloom.pid, signal.SIGSTOP)
                try:
                    if backend == "nft":
                        run("nft flush ruleset")
                    else:
                        for table in clean_tables:
                            subprocess.run(
                                ["iptables-legacy-restore"],
                                input=table,
                                text=True,
                                timeout=4,
                                check=True,
                            )
                    for proto in ("tcp", "udp"):
                        for host in (ROUTER, router6, SITE):
                            check(proto, host, 53, "blocked")
                    check("tcp", ROUTER, 8080, f"{ROUTER} {CLIENT}")
                finally:
                    os.kill(bloom.pid, signal.SIGCONT)
                wait_for(
                    lambda s: s["gateway"]["repairs"] > 0 and s["gateway"]["guarded"]
                )
                tunnel()
                run(
                    "ip -4 rule del pref 0 iif lan0 ipproto udp dport 53 type blackhole protocol 197"
                )
                assert request("diagnose")["gateway"]["repairs"] >= 2
                tunnel()
                assert not request("disconnect")["gateway"]["resetGuard"]
            assert original == (run("ip -4 -d rule show"), run("ip -6 -d rule show"))
            direct()
            print(
                backend,
                "legacy DNS, full flush, conflict, repair and local routing restored OK",
                flush=True,
            )
            return
        # A separate, nonpersistent catalog keeps the three failover fixtures
        # below unchanged while exercising the same LAN firewall and DNS path.
        transient = cmd.copy()
        start = transient.index("-state")
        del transient[start : start + 2]
        with process(transient, stdout=subprocess.PIPE, text=True) as bloom:
            request = api(bloom)
            imported = request("subscribe", link=f"https://{FEED}:7444/feed/private")
            *servers, bad_tls = imported["servers"]
            for idx, (server, (network, security, mode)) in enumerate(
                zip(servers, TRANSPORTS, strict=True)
            ):
                assert server["transport"] == network and server["security"] == security
                assert server.get("transportMode", "") == mode
                state = (
                    request("select", id=server["key"]) if idx else request("connect")
                )
                assert (
                    state["gateway"]["guarded"]
                    and state["profile"]["key"] == server["key"]
                )
                tunnel()
                print(
                    backend,
                    network,
                    security,
                    mode,
                    "HTTPS, TCP, UDP and DNS OK",
                    flush=True,
                )
            assert request("select", 409, id=bad_tls["key"])["error"] == "switch_failed"
            restored = request("state")
            assert restored["gateway"]["guarded"] and restored["running"]
            assert restored["profile"]["key"] == servers[-1]["key"]
            tunnel()
            print(
                backend,
                "XHTTP invalid certificate rejected and previous route restored",
                flush=True,
            )
            assert not request("disconnect")["gateway"]["guarded"]
        assert before == run("ip -4 rule show")
        with process(cmd, stdout=subprocess.PIPE, text=True) as bloom:
            request = api(bloom)
            s = request("subscribe", link=f"https://{FEED}:7443/feed/private")
            assert len(s["servers"]) == 3 and s["persistent"]
            # Run a second instance with one overdue feed while the gateway
            # tests run. It must refresh over HTTPS without a UI or a tunnel.
            target = folder / "refresh" / "catalog.json"
            target.parent.mkdir(mode=0o700)
            saved = json.loads((folder / "data" / "catalog.json").read_bytes())
            saved["schedule"] = {"enabled": True, "hours": 12}
            saved["sources"][0].update(updated=1, refreshHours=1, providerHours=0)
            saved["servers"] = [
                s for s in saved["servers"] if s["key"] == saved["active"]
            ]
            target.write_text(json.dumps(saved))
            target.chmod(0o600)
            worker = tasks.enter_context(
                process(
                    [
                        APP,
                        "-state",
                        str(target.parent),
                        "-port",
                        "18766",
                        "-socks",
                        "18808",
                    ],
                    stdout=subprocess.DEVNULL,
                )
            )
            refresh_deadline = time.monotonic() + 22
            with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as busy:
                busy.bind((ROUTER, 19453))
                assert request("connect", 409)["error"] == "route_failed"
                assert not request("state")["gateway"]["guarded"]
                assert before == run("ip -4 rule show")
            run("ip -4 rule add pref 10561 fwmark 0x8888 lookup 22222")
            try:
                conflicting = run("ip -4 rule show")
                assert request("connect", 409)["error"] == "route_failed"
                assert conflicting == run("ip -4 rule show")
            finally:
                run("ip -4 rule del pref 10561 fwmark 0x8888 lookup 22222")
            assert request("connect")["gateway"]["guarded"]
            tunnel()
            policies()
            regional_profiles()
            resolver_changes()
            check("tcp", V6, 8000, "blocked")
            print(
                backend, "TLS, HTTPS feed, LAN TCP/UDP, DNS, IPv6 guard OK", flush=True
            )
            selected = s["servers"][1]["key"]
            assert request("select", id=selected)["profile"]["security"] == "reality"
            assert (
                request("refresh", id=s["sources"][0]["key"])["profile"]["key"]
                == selected
            )
            tunnel()
            print(backend, "REALITY Vision and UDP/443 OK", flush=True)
            assert (
                request("select", 409, id=s["servers"][2]["key"])["error"]
                == "switch_failed"
            )
            assert request("state")["profile"]["key"] == selected
            tunnel()
            kill_proxy(bloom.pid)
            for _ in range(50):
                if not request("state")["running"]:
                    break
                time.sleep(0.02)
            s = request("state")
            assert not s["running"] and s["gateway"]["guarded"]
            for proto, dst, port in [
                ("tcp", SITE, 8000),
                ("udp", SITE, 443),
                ("udp", ROUTER, 53),
            ]:
                check(proto, dst, port, "blocked")
            check("tcp", ROUTER, 8080, f"{ROUTER} {CLIENT}")
            print(backend, "switch rollback and crash guard OK", flush=True)
            assert request("connect")["running"]
            tunnel()
            assert not request("disconnect")["gateway"]["guarded"]
            assert request("reconnect", 409)["error"] == "not_running"
            direct()
        with process(cmd, stdout=subprocess.PIPE, text=True) as bloom:
            request = api(bloom)
            restored = request("state")
            assert not restored["running"] and restored["profile"]["key"] == selected
            assert request("connect")["running"]
            tunnel()
            request(
                "options", options={"recover": True, "restore": True, "auto": False}
            )
            kill_proxy(bloom.pid)
            wait_for(lambda s: s["running"] and s["monitor"]["restarts"] == 1)
            tunnel()
            check("stream", SITE, 8000, f"{SITE} {SITE}")
            run("ip addr del 10.77.0.2/24 dev wan0")
            run("ip addr add 10.77.0.4/24 dev wan0")
            run(f"ip route replace default via {PEER}")
            restarted = wait_for(
                lambda s: s["running"] and s["monitor"]["wanChanges"] == 1
            )
            assert (
                restarted["gateway"]["guarded"]
                and restarted["monitor"]["restarts"] == 2
            )
            check("stream", SITE, 8000, f"{SITE} {SITE}")
            tunnel()
            print(backend, "reused UDP port after WAN change OK", flush=True)
        # The provider's route back to the client uses the original address.
        run("ip addr del 10.77.0.4/24 dev wan0")
        run("ip addr add 10.77.0.2/24 dev wan0")
        run(f"ip route replace default via {PEER}")
        data = folder / "data"
        config = data / "service.json"
        config.write_text(
            json.dumps(
                {
                    "port": 8765,
                    "socks": 10808,
                    "xray": XRAY,
                    "lan": "lan0",
                    "dns": DNS,
                    "firewall": backend,
                    "guardID": "0123456789abcdef",
                    "systemCA": True,
                    "probe": f"https://{SITE}:7443/check",
                    "intervalNs": 3_000_000_000,
                }
            )
        )
        config.chmod(0o600)
        arm = [APP, "-guard-start", "-state", data]
        service = [APP, "-service", "-state", data]
        # A saved active connection must be protected even without the daemon.
        for _ in range(2):
            subprocess.run(arm, check=True, timeout=6)
        check("tcp", SITE, 8000, "blocked")
        check("tcp", V6, 8000, "blocked")
        check("udp", PEER, 8000, "blocked")
        check("udp", ROUTER, 53, "blocked")
        check("tcp", ROUTER, 53, "blocked")
        check("tcp", ROUTER, 8080, f"{ROUTER} {CLIENT}")
        with process(service, stdout=subprocess.PIPE, text=True) as bloom:
            request = api(bloom, data)
            assert wait_for(lambda s: s["running"])["gateway"]["armed"]
            tunnel()
            # Freeze only the lab service so that no repair can race the checks
            # of the independent routing policy. The guest Xray remains alive.
            os.kill(bloom.pid, signal.SIGSTOP)
            try:
                if backend == "nft":
                    # This namespace was empty before the lab started. A full
                    # flush must leave only the socket-owned fallback.
                    run("nft flush ruleset")
                    tables = run("nft list tables").splitlines()
                    assert len(tables) == 1 and tables[0].startswith(
                        "table inet bloom_hold_"
                    )
                else:
                    for table in clean_tables:
                        assert "bloom" not in table.lower()
                        subprocess.run(
                            ["iptables-legacy-restore"],
                            input=table,
                            text=True,
                            timeout=4,
                            check=True,
                        )
                check("tcp", SITE, 8000, "blocked")
                check("udp", SITE, 8000, "blocked")
                check("udp", SITE, 53, "blocked")
                check("udp", ROUTER, 53, "blocked")
                check("tcp", ROUTER, 53, "blocked")
                check("tcp", V6, 8000, "blocked")
                # Even if the policy fallback disappears in the same outage,
                # the socket-owned filter must still protect this LAN.
                run("ip -4 rule del pref 10562 iif lan0 type blackhole")
                run("ip -6 rule del pref 10562 iif lan0 type blackhole")
                check("udp", SITE, 8000, "blocked")
                check("tcp", V6, 8000, "blocked")
                check("tcp", ROUTER, 8080, f"{ROUTER} {CLIENT}")
            finally:
                os.kill(bloom.pid, signal.SIGCONT)
            restored = wait_for(
                lambda s: s["gateway"]["repairs"] > 0 and s["gateway"]["guarded"]
            )
            assert restored["gateway"]["armed"] and restored["monitor"]["restarts"] == 0
            assert restored["gateway"]["resetGuard"]
            for family in ("-4", "-6"):
                assert "10562:" in run(f"ip {family} rule show")
            tunnel()
            # Simulate lost policy routing and a collision with a different
            # service. A healthy local HTTPS probe cannot clear a LAN warning.
            run("ip -4 rule del pref 10561 fwmark 0x424c lookup 213")
            assert request("reconnect")["gateway"]["guarded"]
            tunnel()
            foreign = " pref 10562 fwmark 0x8888 lookup 22222"
            run("ip -4 rule add" + foreign)
            try:
                snapshot = run("ip -4 rule show")
                assert request("diagnose", 409)["error"] == "route_unverified"
                unhealthy = request("state")
                assert (
                    unhealthy["running"]
                    and unhealthy["gateway"]["routeError"]
                    and not unhealthy["gateway"]["guarded"]
                )
                assert snapshot == run("ip -4 rule show")
            finally:
                run("ip -4 rule del" + foreign)
            tunnel()
            assert request("state")["gateway"]["guarded"]
            print(
                backend,
                "firewall reset, independent forwarding block, recovery and conflict OK",
                flush=True,
            )
        check("udp", ROUTER, 53, "blocked")
        check("tcp", SITE, 8000, "blocked")
        with process(service, stdout=subprocess.PIPE, text=True) as bloom:
            request = api(bloom, data)
            wait_for(lambda s: s["running"] and s["profile"]["key"] == selected)
            tunnel()
            assert not request("disconnect")["gateway"]["armed"]
            assert "bloom_hold_" not in run("nft list tables")
            subprocess.run(arm, check=True, timeout=6)
            direct()
            print(backend, "boot guard, restart and manual release OK", flush=True)
            profiles = request("state")["servers"]
            request("select", id=profiles[2]["key"])
            request("options", options={"recover": True, "restore": True, "auto": True})
            request("connect")
            state = wait_for(lambda s: s["monitor"]["switches"] == 1, seconds=22)
            assert state["profile"]["key"] == profiles[0]["key"]
            assert state["gateway"]["guarded"]
            tunnel()
            request("disconnect")
            print(
                backend, "recovery, restart and automatic HTTPS failover OK", flush=True
            )
        while True:
            assert worker.poll() is None
            refreshed = json.loads(target.read_bytes())
            if refreshed["sources"][0]["updated"] > 1:
                break
            assert time.monotonic() < refresh_deadline, (
                "overdue HTTPS subscription not refreshed"
            )
            time.sleep(0.1)
        assert len(refreshed["servers"]) == 3 and refreshed["active"] == saved["active"]
        assert refreshed["sources"][0]["providerHours"] == 6
        assert refreshed["sources"][0]["refreshHours"] == 1
        print(backend, "scheduled HTTPS refresh after restart OK", flush=True)
        broken = cmd.copy()
        broken[broken.index("-xray") + 1] = "/bin/false"
        with process(broken, stdout=subprocess.PIPE, text=True) as bloom:
            request = api(bloom)
            assert not request("state")["monitor"]["wanted"]
            assert request("connect", 409)["error"] == "engine_failed"
            assert request("state")["gateway"]["guarded"]
            check("udp", ROUTER, 53, "blocked")
            check("tcp", SITE, 8000, "blocked")
            assert not request("disconnect")["gateway"]["guarded"]
        print(backend, "port and route conflicts, failed launch guard OK", flush=True)
        if os.environ.get("BLOOM_LAN_UI") == "1":
            ui = folder / "ui"
            ui.mkdir(mode=0o700)
            ui_cfg = ui / "service.json"
            ui_cfg.write_bytes(config.read_bytes())
            ui_cfg.chmod(0o600)
            browser_test(ui)
        direct()
        assert before == run("ip -4 rule show")
        assert before6 == run("ip -6 rule show")
        assert "table 213" not in run("ip -4 route show table all")
        assert "bloom_hold_" not in run("nft list tables")
        if backend == "nft":
            assert "bloom_next" not in run("nft list tables")
            assert "bloom_boot_" not in run("nft list tables")
        else:
            for cmd in (
                "iptables -S",
                "ip6tables -S",
                "iptables -t mangle -S",
                "iptables -t nat -S",
            ):
                assert "bloom_next" not in run(cmd).lower()
                assert "bloom_boot_" not in run(cmd).lower()
        print(backend, "restart, disconnect and SIGTERM cleanup OK", flush=True)


if __name__ == "__main__":
    isolated()
    run("ip link set lo up")
    mode = sys.argv[1]
    if mode in {"client", "provider"}:
        emit("isolated")
        assert json.loads(sys.stdin.readline()) == "configure"
        run("ip link set eth0 up")
        if mode == "client":
            client()
        else:
            provider(*sys.argv[2:])
    elif mode in {"nft", "iptables"}:
        with tempfile.TemporaryDirectory() as workdir:
            exercise(mode, Path(workdir))
    else:
        raise SystemExit("Expected nft or iptables")
