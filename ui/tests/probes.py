"""Trace fresh LAN requests at both simulated destinations throughout router transitions."""
from concurrent.futures import ThreadPoolExecutor
from contextlib import ExitStack, contextmanager, nullcontext
import secrets
import socket
import struct
import threading
import time

import traffic as net

# The port 443 echo checks UDP filtering, not a QUIC handshake.
CASES = {
    "http": (net.SITE, 80, "tcp"),
    "udp": (net.SITE, 19090, "udp"),
    "udp443": (net.SITE, 443, "udp"),
    "router": (net.LAN, 53, "udp"),
    "router_tcp": (net.LAN, 53, "tcp"),
    "external": (net.SECOND_DNS, 53, "udp"),
    "external_tcp": (net.SECOND_DNS, 53, "tcp"),
    "http6": (net.SITE6, 80, "tcp"),
    "udp6": (net.SITE6, 19090, "udp"),
    "external6": (net.SITE6, 53, "udp"),
    "router6": (net.LAN6, 53, "udp"),
}
WATCH = ("http", "udp", "external", "router", "router_tcp")


def ipv6(router):
    # A WAN reload can leave some of the lab addresses in place.
    router.shell(f'wan=$(uci get network.wan.device) && '
                 f'(ip -6 addr show dev "$wan" | grep -Fq "{net.WAN6}/64" || '
                 f'ip -6 addr add {net.WAN6}/64 dev "$wan") && '
                 f'(ip -6 addr show dev br-lan | grep -Fq "{net.LAN6}/64" || '
                 f'ip -6 addr add {net.LAN6}/64 dev br-lan) && sleep 3 && '
                 f'(ip -6 route show | grep -Fq "default via {net.PROVIDER6} dev $wan" || '
                 f'ip -6 route add default via {net.PROVIDER6} dev "$wan")')


def request(case, timeout, *, channel=None):
    host, port, proto = CASES[case]
    token = b"b23" + secrets.token_hex(6).encode()
    message = token
    if port == 53:
        message = (secrets.token_bytes(2) + struct.pack("!5H", 0x100, 1, 0, 0, 0)
                   + bytes([len(token)]) + token + b"\x07example\x03net\0\0\1\0\1")
    udp = proto == "udp"
    try:
        family = socket.AF_INET6 if ":" in host else socket.AF_INET
        kind = socket.SOCK_DGRAM if udp else socket.SOCK_STREAM
        with (socket.socket(family, kind) if channel is None else nullcontext(channel)) as sock:
            sock.settimeout(timeout)
            if channel is None:
                if family == socket.AF_INET6:
                    # The simulated ISP has a return route for this client /128.
                    # Do not let an address learned from router advertisements win.
                    sock.bind((net.CLIENT6, 0))
                sock.connect((host, port))
            if port == 80:
                sock.sendall(b"GET /demo/" + token + b" HTTP/1.1\r\nHost: " + host.encode() + b"\r\nConnection: close\r\n\r\n")
                ok = sock.makefile("rb").readline(128).startswith(b"HTTP/1.1 200 ")
            else:
                sock.sendall(message if udp else net.frame(message))
                if udp:
                    # A queued late reply must not keep a continuously reused
                    # socket one response behind for the rest of the test.
                    deadline = time.monotonic() + timeout
                    while True:
                        data = sock.recv(512)
                        if channel is None or token in data.lower():
                            break
                        left = deadline - time.monotonic()
                        if left <= 0:
                            return token, False
                        sock.settimeout(left)
                else:
                    data = net.read_exact(sock, int.from_bytes(net.read_exact(sock, 2), "big"))
                if port == 53:
                    ok = (data[:2] == message[:2] and token in data.lower() and not data[3] & 15
                          and data.endswith(socket.inet_aton(net.SITE)))
                else:
                    ok = data == message
    except (OSError, EOFError):
        ok = False
    return token, ok


def arrivals(token):
    with net.packet_lock:
        return net.received.get(token, set()).copy()


def wait_dns(upstream):
    # The kernel and API can be ready before dnsmasq has finished restarting.
    # Require two fresh answers from the chosen resolver. Never retry a leak.
    deadline = time.monotonic() + 45
    matched = False
    while time.monotonic() < deadline:
        token, ok = request("router", 1)
        actual = arrivals(token)
        assert all(path == "vpn" for path, _, _ in actual), ("DNS reached WAN", actual)
        ready = ok and actual == {("vpn", upstream, 53)}
        if ready and matched:
            return
        matched = ready
        time.sleep(.5)
    raise TimeoutError(("DNS did not recover", upstream, actual))


def check(path, cases=CASES, upstream=None, *, channels=None):
    """Require a working positive control or an unanswered probe with no arrival."""
    def send(name):
        return request(name, 3, channel=channels[name] if channels else None)

    with ThreadPoolExecutor(max_workers=len(cases)) as pool:
        results = list(pool.map(send, cases))
    for name, (token, ok) in zip(cases, results):
        host, port, _ = CASES[name]
        if name.startswith("router"):
            host = upstream or net.PROVIDER
        expected = set() if path == "blocked" else {(path, host, port)}
        actual = arrivals(token)
        assert actual == expected and ok == bool(expected), (name, path, expected, actual, ok)
    print("LAN", ", ".join(cases), "->", path, flush=True)


@contextmanager
def udp_sockets(cases):
    with ExitStack() as stack:
        channels = {}
        for case in cases:
            host, port, _ = CASES[case]
            sock = stack.enter_context(socket.socket(socket.AF_INET, socket.SOCK_DGRAM))
            sock.connect((host, port))
            channels[case] = sock
        yield channels


def disconnect_with_udp(router):
    """Keep the original UDP source ports open when WAN NAT takes over."""
    with udp_sockets(("udp", "udp443", "external")) as channels:
        check("vpn", channels, channels=channels)
        router.disconnect_and_check(CASES)
        check("direct", channels, channels=channels)
    print("Existing UDP and DNS sockets work after manual disconnect")


@contextmanager
def protected(label, cases=WATCH):
    """A timeout is allowed while reconfiguring. Direct delivery is always a failure."""
    stop = threading.Event()
    observed = {name: [] for name in cases}

    def loop(name):
        probes = observed[name]
        while not stop.is_set():
            token, _ = request(name, .8)
            probes.append(token)
            stop.wait(.15)
        return probes

    with ThreadPoolExecutor(max_workers=len(cases)) as pool:
        tasks = {name: pool.submit(loop, name) for name in cases}
        try:
            yield observed
        finally:
            stop.set()
    counts = {}
    for name, task in tasks.items():
        tokens = task.result()
        assert tokens, (label, name, "no probes")
        for token in tokens:
            for path, host, port in arrivals(token):
                assert path == "vpn", (label, name, "reached WAN", host, port)
        counts[name] = len(tokens)
    print(label, "no direct delivery", counts, flush=True)
