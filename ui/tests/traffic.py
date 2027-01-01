"""Two local TAP networks for a disposable router. No bridges, forwarding or outbound sockets."""
import fcntl
import http.server
import http.client
import os
import re
import socket
import socketserver
import struct
import subprocess
import threading
import time
import uuid

LAN = "192.168.1.1"
CLIENT = "192.168.1.2"
PROVIDER = "10.77.0.1"
TUNNEL = "10.77.0.3"
SECOND_TUNNEL = "10.77.0.5"
# The engine exempts documentation and private IPs from its normal routing
# rules. The public-looking addresses below exist only in the isolated lab.
REMOTE_DNS = "9.9.9.9"
SECOND_DNS = "1.1.1.1"
LAN6 = "2001:4860:ffff:88::1"
CLIENT6 = "2001:4860:ffff:88::2"
PROVIDER6 = "2001:4860:ffff:77::1"
WAN6 = "2001:4860:ffff:77::2"
SITE6 = "2001:4860:4860::8844"
SITE = "8.8.4.4"
ID = uuid.uuid4()
LINK = f"vless://{ID}@{TUNNEL}:8443?encryption=none&security=none&type=tcp#Demo"
PAYLOAD = {}
via_vpn = threading.Event()
unavailable = threading.Event()
refused = threading.Event()
packet_lock = threading.Lock()
received = {}
direct_arrivals = 0


def ip(*args):
    subprocess.run(["ip", *args], check=True)


def isolated():
    names = {line.split(":")[0].strip() for line in open("/proc/net/dev").readlines()[2:]}
    if names != {"lo"}:
        raise RuntimeError("Run in a new network namespace with only loopback")


def tap(name, address):
    isolated()
    fd = os.open("/dev/net/tun", os.O_RDWR)
    # Linux TUNSETIFF, IFF_TAP | IFF_NO_PI. The device dies with its last fd.
    fcntl.ioctl(fd, 0x400454ca, struct.pack("16sH", name.encode(), 0x1002))
    ip("link", "set", "lo", "up")
    ip("addr", "add", address + "/24", "dev", name)
    ip("link", "set", name, "up")
    return fd


class Packages(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        data = PAYLOAD.get(self.path[1:])
        if data is None:
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


QUESTION = b"\x04demo\x07example\x03net\0\0\1\0\1"
GATEWAY = b"\x07gateway\x04test\0"
bootstrap_queries = []
dns_failure = threading.Event()
silent_dns = {host: threading.Event() for host in (REMOTE_DNS, SECOND_DNS)}
withheld_dns = {host: set() for host in silent_dns}


def observe(message, tunnel, host, port):
    global direct_arrivals
    # Record arrival, including packets whose replies never reach the client.
    if port == 53 and message[12:].lower().startswith(GATEWAY):
        with packet_lock:
            bootstrap_queries.append((tunnel, host, message[12 + len(GATEWAY):12 + len(GATEWAY) + 2]))
    match = re.search(rb"b23[0-9a-f]{12}", message.lower())
    if match:
        with packet_lock:
            if not tunnel:
                direct_arrivals += 1
            received.setdefault(match[0], set()).add(("vpn" if tunnel else "direct", host, port))


def answer(query):
    if len(query) < 17 or b"\0" not in query[12:]:
        return
    q = query[12:query.index(b"\0", 12) + 5].lower()
    if q.startswith(GATEWAY) and not dns_failure.is_set():
        # A-only host. An AAAA question must return NOERROR with no answer.
        ipv4 = q == GATEWAY + b"\0\1\0\1"
        head = query[:2] + struct.pack("!5H", 0x8180, 1, int(ipv4), 0, 0)
        rr = b"\xc0\x0c" + struct.pack("!HHIH", 1, 1, 5, 4) + socket.inet_aton(TUNNEL)
        return head + query[12:12+len(q)] + (rr if ipv4 else b"")
    # Accept a fresh name per probe so neither dnsmasq nor Bloom can answer from cache.
    found = q == QUESTION or re.fullmatch(rb"\x0fb23[0-9a-f]{12}\x07example\x03net\0\0\x01\0\x01", q)
    header = query[:2] + struct.pack("!5H", 0x8180 if found else 0x8183, 1, int(bool(found)), 0, 0)
    record = b"\xc0\x0c" + struct.pack("!HHIH", 1, 1, 1, 4) + socket.inet_aton(SITE) if found else b""
    return header + query[12:12+len(q)] + record


def frame(message):
    return struct.pack("!H", len(message)) + message


def read_exact(conn, n):
    data = bytearray()
    while len(data) < n:
        chunk = conn.recv(n - len(data))
        if not chunk:
            raise EOFError
        data.extend(chunk)
    return bytes(data)


class Datagram(socketserver.BaseRequestHandler):
    def handle(self):
        data, udp = self.request
        host, port = udp.getsockname()[:2]
        observe(data, False, host, port)
        reply = answer(data) if port == 53 else data
        if reply:
            udp.sendto(reply, self.client_address)


class Endpoint(socketserver.BaseRequestHandler):
    """Fixed test responses on the direct and private VLESS paths. Never relay to another host."""
    def handle(self):
        with self.request as conn:
            conn.settimeout(4)
            host, port = conn.getsockname()[:2]
            tunnel = host in (TUNNEL, SECOND_TUNNEL)
            command = 1
            header = b""

            def read(n):
                return read_exact(conn, n)

            def length():
                return int.from_bytes(read(2), "big")

            try:
                if tunnel:
                    if unavailable.is_set():
                        refused.set()
                        return
                    if read(17) != b"\0" + ID.bytes:
                        return
                    read(read(1)[0])
                    command = read(1)[0]
                    header = b"\0\0"
                    if command == 3:
                        # One XUDP session to a fixed IPv4 destination per stream.
                        meta = read(length())
                        if len(meta) < 12 or meta[2:5] != b"\1\1\2" or meta[7] != 1:
                            return
                        port = int.from_bytes(meta[5:7], "big")
                        host = socket.inet_ntoa(meta[8:12])
                        header += frame(meta[:2] + b"\2\1" + meta[4:12])
                    elif command in (1, 2):
                        port = length()
                        kind = read(1)[0]
                        if kind == 1:
                            host = socket.inet_ntoa(read(4))
                        elif kind == 2 and port == 80:
                            # The network monitor and Auto use different HTTP checks.
                            # These are names inside VLESS. Never resolve or forward them.
                            host = read(read(1)[0])
                            if host != b"cp.cloudflare.com" and not (
                                    host == b"www.gstatic.com" and hasattr(self.server, "auto_probe")):
                                return
                        else:
                            return
                    else:
                        return
                if command in (2, 3) or port == 53:
                    while True:
                        data = read(length())
                        # A tunnel that was already open must go offline too.
                        if tunnel and unavailable.is_set():
                            refused.set()
                            return
                        observe(data, tunnel, host, port)
                        if tunnel and port == 53 and host in silent_dns and silent_dns[host].is_set():
                            # Capture the actual withheld question. A concurrent
                            # LAN probe may use the stalled upstream stream first.
                            match = re.search(rb"b23[0-9a-f]{12}", data.lower())
                            if match:
                                with packet_lock:
                                    withheld_dns[host].add(match[0])
                            # Leave the query unanswered. Closing immediately would
                            # turn a resolver timeout into a much faster TCP error.
                            time.sleep(12)
                            return
                        reply = answer(data) if port == 53 else data
                        if not reply:
                            return
                        conn.sendall(header + frame(reply))
                        header = b""
                        if command == 3:
                            # Closing after each reply would mask stale transports
                            # on WAN changes. Only accept updates to this session.
                            update = read(length())
                            if (update[:4] != meta[:2] + b"\2\1" or
                                    (len(update) != 4 and update[4:12] != meta[4:12])):
                                return
                            header = frame(meta[:2] + b"\2\1" + meta[4:12])
                if port != 80:
                    return
                first = conn.makefile("rb").readline(1024)
                if not first.startswith((b"GET ", b"HEAD ")):
                    return
                if host == b"www.gstatic.com" and not first.startswith(b"GET /generate_204 HTTP/1."):
                    return
                observe(first, tunnel, host, port)
                if b" /demo " in first or b" /demo/" in first:
                    if tunnel and host != SITE:
                        return
                    data = b"vpn" if tunnel else b"direct"
                    if tunnel and b" /demo/peer " in first:
                        data = conn.getsockname()[0].encode()
                    if tunnel:
                        via_vpn.set()
                    response = (b"HTTP/1.1 200 OK\r\nContent-Length: " + str(len(data)).encode()
                                + b"\r\nConnection: close\r\n\r\n" + data)
                else:
                    response = b"HTTP/1.1 204 No Content\r\nConnection: close\r\n\r\n"
                conn.sendall(header + response)
                if host == b"www.gstatic.com":
                    self.server.auto_probe.set()
            except (OSError, EOFError):
                return


class TCP6(socketserver.ThreadingTCPServer):
    address_family = socket.AF_INET6


class UDP6(socketserver.ThreadingUDPServer):
    address_family = socket.AF_INET6


def serve(server):
    threading.Thread(target=server.serve_forever, daemon=True).start()


def check_dns_stream():
    # Exercise the lab responder before the VM starts. The router can pipeline
    # DNS queries on a single VLESS TCP stream to the chosen upstream.
    connect = b"\0" + ID.bytes + b"\0\1" + struct.pack("!HB", 53, 1) + socket.inet_aton(REMOTE_DNS)
    queries = [struct.pack("!6H", n, 0x100, 1, 0, 0, 0) + QUESTION for n in (1, 2)]
    with socket.create_connection((TUNNEL, 8443), timeout=4) as sock:
        sock.sendall(connect + b"".join(frame(q) for q in queries))
        expected = b"\0\0" + b"".join(frame(answer(q)) for q in queries)
        assert read_exact(sock, len(expected)) == expected, "Incomplete DNS stream"


def check_udp_streams():
    endpoint = struct.pack("!HB", 19090, 1) + socket.inet_aton(SITE)
    prefix = b"\0" + ID.bytes + b"\0"
    new = b"\0\1\1\1\2" + endpoint
    update = b"\0\1\2\1"
    reply = frame(update + new[4:])
    for request, start, follow, response in (
            (prefix + b"\2" + endpoint, b"", b"", b""),
            (prefix + b"\3", frame(new), frame(update), reply)):
        with socket.create_connection((TUNNEL, 8443), timeout=4) as sock:
            sock.sendall(request + start + frame(b"one") + follow + frame(b"two"))
            expected = b"\0\0" + response + frame(b"one") + response + frame(b"two")
            assert read_exact(sock, len(expected)) == expected, "Incomplete UDP stream"


def setup(*, diagnostics=False, second_tunnel=False, tls=False, auto=None, link=tap):
    if not __debug__ or os.geteuid() != 0 or int(open("/proc/self/uid_map").read().split()[2]) != 1:
        raise RuntimeError("Use unshare -Urn python3 tests/router.py")
    lan_net = os.open("/proc/self/ns/net", os.O_RDONLY)
    client = link("client", CLIENT)
    ip("route", "add", "default", "via", LAN)
    ip("-6", "addr", "add", CLIENT6 + "/64", "dev", "client", "nodad")
    ip("-6", "route", "add", "default", "via", LAN6)
    os.unshare(os.CLONE_NEWNET)
    try:
        provider = link("provider", PROVIDER)
        for address in (SITE, TUNNEL, REMOTE_DNS, SECOND_DNS):
            ip("addr", "add", address + "/32", "dev", "lo")
        if diagnostics:
            # The daemon tests these TCP sockets to distinguish WAN loss from VPN loss.
            # Accept and close on the simulated ISP only. Never contact an external host.
            for address in (SECOND_DNS, "8.8.8.8", "77.88.8.8", "87.250.250.242"):
                if address != SECOND_DNS:
                    ip("addr", "add", address + "/32", "dev", "lo")
                serve(socketserver.ThreadingTCPServer((address, 443), Endpoint))
        ip("-6", "addr", "add", PROVIDER6 + "/64", "dev", "provider", "nodad")
        ip("-6", "addr", "add", SITE6 + "/128", "dev", "lo", "nodad")
        ip("-6", "route", "add", CLIENT6 + "/128", "via", WAN6)
        for host in (PROVIDER, REMOTE_DNS, SECOND_DNS, SITE6):
            serve((UDP6 if ":" in host else socketserver.ThreadingUDPServer)((host, 53), Datagram))
            serve((TCP6 if ":" in host else socketserver.ThreadingTCPServer)((host, 53), Endpoint))
        for host in (SITE, SITE6):
            for port in (443, 19090):
                serve((UDP6 if ":" in host else socketserver.ThreadingUDPServer)((host, port), Datagram))
            serve((TCP6 if ":" in host else socketserver.ThreadingTCPServer)((host, 80), Endpoint))
        if second_tunnel or auto is not None:
            ip("addr", "add", SECOND_TUNNEL + "/32", "dev", "lo")
        if auto is not None:
            auto.start()
        else:
            serve(socketserver.ThreadingTCPServer((TUNNEL, 8443), Endpoint))
            if second_tunnel:
                serve(socketserver.ThreadingTCPServer((SECOND_TUNNEL, 8443), Endpoint))
        check_dns_stream()
        check_udp_streams()
        if tls:
            import tls_peer
            tls_peer.start()
    finally:
        os.setns(lan_net, 0)
        os.close(lan_net)
    serve(http.server.ThreadingHTTPServer((CLIENT, 8180), Packages))
    return client, provider


def dns_query():
    with socket.socket(socket.AF_INET, socket.SOCK_DGRAM) as sock:
        sock.settimeout(3)
        sock.bind((CLIENT, 0))
        sock.connect((LAN, 53))
        token = os.urandom(2)
        sock.send(token + struct.pack("!5H", 0x100, 1, 0, 0, 0) + QUESTION)
        answer = sock.recv(512)
        assert answer[:2] == token and answer[2] & 0x80 and not answer[3] & 15, answer
        assert answer[6:8] == b"\0\1" and answer.endswith(socket.inet_aton(SITE)), answer


def dns():
    # netifd can finish before dnsmasq binds the LAN socket. Never retry
    # an incorrect answer or an HTTP routing assertion.
    deadline = time.monotonic() + 40
    while True:
        try:
            return dns_query()
        except (TimeoutError, ConnectionRefusedError):
            if time.monotonic() >= deadline:
                raise
            print("Waiting for LAN DNS to accept requests", flush=True)
            time.sleep(1)


def probe(timeout=5, *, peer=False):
    via_vpn.clear()
    conn = http.client.HTTPConnection(SITE, 80, timeout=timeout)
    try:
        conn.request("GET", "/demo/peer" if peer else "/demo")
        response = conn.getresponse()
        assert response.status == 200
        result = response.read().decode()
    except (OSError, http.client.HTTPException):
        result = "blocked"
    finally:
        conn.close()
    return result


def route(expected):
    result = probe()
    assert result == expected and via_vpn.is_set() == (expected == "vpn"), (expected, result)
    print("LAN HTTP ->", result, flush=True)
