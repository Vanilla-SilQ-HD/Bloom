"""Two local TAP networks for a disposable router. No bridges, forwarding or outbound sockets."""
import fcntl
import http.server
import http.client
import os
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
SECOND_DNS = "10.77.0.4"
TUNNEL = "10.77.0.3"
# The engine exempts documentation and private IPs from its normal routing
# rules. This public-looking IP exists only on the provider namespace's loopback.
SITE = "8.8.4.4"
ID = uuid.uuid4()
LINK = f"vless://{ID}@{TUNNEL}:8443?encryption=none&security=none&type=tcp#Demo"
PAYLOAD = {}
via_vpn = threading.Event()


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


class Resolver(socketserver.BaseRequestHandler):
    def handle(self):
        query, udp = self.request
        if len(query) < 17 or b"\0" not in query[12:]:
            return
        q = query[12:query.index(b"\0", 12) + 5]
        # A forwarding resolver may vary the case of labels in the query.
        found = q.lower() == QUESTION
        header = query[:2] + struct.pack("!5H", 0x8180 if found else 0x8183, 1, int(found), 0, 0)
        answer = b"\xc0\x0c" + struct.pack("!HHIH", 1, 1, 1, 4) + socket.inet_aton(SITE) if found else b""
        udp.sendto(header + q + answer, self.client_address)


class Endpoint(socketserver.BaseRequestHandler):
    """Fixed test responses on the direct and private VLESS paths. Never relay to another host."""
    def handle(self):
        with self.request as conn:
            conn.settimeout(4)
            tunnel = conn.getsockname()[0] == TUNNEL

            def read(n):
                data = conn.recv(n, socket.MSG_WAITALL)
                if len(data) != n:
                    raise EOFError
                return data

            try:
                if tunnel:
                    if read(17) != b"\0" + ID.bytes:
                        return
                    read(read(1)[0])
                    command, port, address_type = struct.unpack("!BHB", read(4))
                    if command != 1 or port != 80:
                        return
                    if address_type not in (1, 2, 3):
                        return
                    address = read({1: 4, 3: 16}.get(address_type) or read(1)[0])
                first = conn.makefile("rb").readline(1024)
                if not first.startswith((b"GET ", b"HEAD ")):
                    return
                if b" /demo " in first:
                    if tunnel and address != socket.inet_aton(SITE):
                        return
                    data = b"vpn" if tunnel else b"direct"
                    if tunnel:
                        via_vpn.set()
                    response = (b"HTTP/1.1 200 OK\r\nContent-Length: " + str(len(data)).encode()
                                + b"\r\nConnection: close\r\n\r\n" + data)
                else:
                    response = b"HTTP/1.1 204 No Content\r\nConnection: close\r\n\r\n"
                conn.sendall((b"\0\0" if tunnel else b"") + response)
            except (OSError, EOFError):
                return


def serve(server):
    threading.Thread(target=server.serve_forever, daemon=True).start()


def setup():
    if not __debug__ or os.geteuid() != 0 or int(open("/proc/self/uid_map").read().split()[2]) != 1:
        raise RuntimeError("Use unshare -Urn python3 tests/router.py")
    lan_net = os.open("/proc/self/ns/net", os.O_RDONLY)
    client = tap("client", CLIENT)
    ip("route", "add", "default", "via", LAN)
    os.unshare(os.CLONE_NEWNET)
    try:
        provider = tap("provider", PROVIDER)
        for address in (SITE, TUNNEL, SECOND_DNS):
            ip("addr", "add", address + "/32", "dev", "lo")
        for dns_address in (PROVIDER, SECOND_DNS):
            serve(socketserver.ThreadingUDPServer((dns_address, 53), Resolver))
        for address in [(TUNNEL, 8443), (SITE, 80)]:
            serve(socketserver.ThreadingTCPServer(address, Endpoint))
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
    for attempt in range(1, 6):
        try:
            return dns_query()
        except (TimeoutError, ConnectionRefusedError):
            if attempt == 5:
                raise
            print("Waiting for LAN DNS, attempt", attempt, flush=True)
            time.sleep(1)


def probe(timeout=5):
    via_vpn.clear()
    conn = http.client.HTTPConnection(SITE, 80, timeout=timeout)
    try:
        conn.request("GET", "/demo")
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
