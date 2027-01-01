"""Entware network regression on x86-64 Linux, with simulated NDM events and opkg.

Use unshare -Urn python3 -Bu ui/tests/entware.py [--kill-switch].
The operator, LAN client and ISP have no network route to the host.
"""

import http.client
import json
import os
import secrets
import subprocess
import sys
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path

F = Path(__file__).resolve()


def inside():
    assert Path.cwd() == Path("/tmp") and F == Path("/guest") and os.getuid() == 0
    devices = Path("/proc/net/dev").read_text().splitlines()[2:]
    assert {line.split(":")[0].strip() for line in devices} == {"lo"}
    print("ready", flush=True)
    for line in sys.stdin:
        item = json.loads(line)
        s = subprocess.run(
            ["/bin/sh", "-c", item],
            text=True,
            stdout=subprocess.PIPE,
            stderr=subprocess.STDOUT,
            timeout=60,
            check=False,
        )
        print(json.dumps([s.returncode, s.stdout]), flush=True)
    raise SystemExit(0)


if str(F) == "/guest":
    inside()
import probes
import traffic as net
from fixtures import BASELINE, PREVIOUS

tools = Path(os.environ.get("BLOOM_NET_TOOLS", "/usr")).resolve()
release = F.parents[1] / "outputs/release"
version = (F.parents[2] / "VERSION").read_text().strip()
ks = "--kill-switch" in sys.argv[1:]
password = secrets.token_hex(14) if ks else ""
auth = ""


def runrouter():
    net.isolated()
    assert os.geteuid() == 0 and int(Path("/proc/self/uid_map").read_text().split()[2]) == 1
    args = [
        "unshare",
        "-n",
        "sh",
        "-ec",
        'echo 1 >/proc/sys/net/ipv4/ip_forward; exec "$@"',
        "gate",
        "bwrap",
        "--unshare-pid",
        "--unshare-ipc",
        "--unshare-uts",
        "--die-with-parent",
        "--new-session",
        "--cap-add",
        "CAP_NET_ADMIN",
        "--cap-add",
        "CAP_NET_RAW",
        "--cap-add",
        "CAP_NET_BIND_SERVICE",
        "--ro-bind",
        "/usr",
        "/usr",
        "--symlink",
        "usr/lib",
        "/lib",
        "--symlink",
        "usr/lib64",
        "/lib64",
        "--symlink",
        "usr/bin",
        "/bin",
        "--dir",
        "/sbin",
        "--proc",
        "/proc",
        "--dev",
        "/dev",
        "--tmpfs",
        "/tmp",
        "--tmpfs",
        "/opt",
        "--dir",
        "/etc",
        "--dir",
        "/run",
        "--dir",
        "/root",
        "--dir",
        "/var",
        "--dir",
        "/sys",
        "--ro-bind",
        str(tools),
        "/deps",
        "--ro-bind",
        str(F),
        "/guest",
        "--ro-bind",
        str(release),
        "/release",
        "--ro-bind",
        str(BASELINE),
        "/previous",
        "--ro-bind",
        "/etc/alternatives",
        "/etc/alternatives",
        "--clearenv",
        "--setenv",
        "HOME",
        "/root",
        "--setenv",
        "PATH",
        "/opt/sbin:/opt/bin:/usr/bin:/usr/sbin:/sbin:/bin",
        "--setenv",
        "LD_LIBRARY_PATH",
        "/deps/lib/x86_64-linux-gnu",
        "--setenv",
        "XTABLES_LOCKFILE",
        "/run/lock",
        "--setenv",
        "XTABLES_LIBDIR",
        "/deps/lib/x86_64-linux-gnu/xtables",
        "--chdir",
        "/tmp",
        "--",
        "/usr/bin/python3",
        "-Bu",
        "/guest",
    ]
    p = subprocess.Popen(args, stdin=subprocess.PIPE, stdout=subprocess.PIPE, text=True)
    assert p.stdout.readline().strip() == "ready"
    return p


def sh(text, check=True):
    proc.stdin.write(json.dumps(text) + "\n")
    proc.stdin.flush()
    code, out = json.loads(proc.stdout.readline())
    if code and check:
        raise AssertionError((text[:65], code, out[-1390:]))
    return out.strip()


def port(name, address):
    net.isolated()
    other = "br0" if name == "client" else "wan0"
    net.ip("link", "add", name, "type", "veth", "peer", "name", other, "netns", str(proc.pid))
    net.ip("link", "set", "lo", "up")
    net.ip("addr", "add", address + "/24", "dev", name)
    net.ip("link", "set", name, "up")


def api(path, body=None, method=None):
    global auth
    con = http.client.HTTPConnection(net.LAN, 8090, timeout=7)
    try:
        con.request(
            method or ("POST" if body is not None else "GET"),
            "/api/" + path,
            None if body is None else json.dumps(body),
            {
                "Content-Type": "application/json",
                "Cookie": auth,
                "Origin": "http://" + net.LAN + ":8090",
            },
        )
        r = con.getresponse()
        data = r.read()
        if r.getheader("set-cookie"):
            auth = r.getheader("set-cookie").split(";")[0]
        if r.status not in (200, 204):
            raise AssertionError((path, r.status, data[:148]))
        return json.loads(data) if data else {}
    finally:
        con.close()


def prepare():
    net.setup(diagnostics=True, link=port)
    print(
        sh(r"""set -e
ip link set lo up
ip addr add 192.168.1.1/24 dev br0
ip link set br0 up
ip addr add 10.77.0.2/24 dev wan0
ip link set wan0 up
ip route add default via 10.77.0.1
mkdir -p /opt/sbin /opt/bin /opt/etc/bloom /opt/var/run /opt/tmp /opt/var/log
for cmd in iptables ip6tables;do
for name in '' '-save' '-restore';do ln -s "/deps/sbin/$cmd-legacy$name" "/opt/sbin/$cmd$name";done
for name in '' '-save' '-restore';do ln -s "/deps/sbin/$cmd-legacy$name" "/opt/sbin/$cmd-legacy$name";done
done
ln -s /deps/sbin/ipset /opt/sbin/ipset
ln -s /deps/bin/busybox /opt/bin/netstat
ln -s "$(command -v ip)" /opt/sbin/ip
printf '#!/bin/sh\necho "arch x86_64-3.4 100"\n' >/opt/bin/opkg
chmod 755 /opt/bin/opkg
printf 'BLOOM_LAN=br0\nBLOOM_FIREWALL=iptables\n' >/opt/etc/bloom/service.conf
printf '{"autoUpdate":false,"autoConnect":false,"language":"en"}\n' >/opt/etc/bloom/settings.json
echo nameserver 10.77.0.1 >/etc/resolv.conf
iptables -t nat -A POSTROUTING -o wan0 -j MASQUERADE
ipset create lab hash:ip
iptables -t mangle -A PREROUTING -p udp -m set --match-set lab dst -j TPROXY --on-port 19001 --tproxy-mark 1
iptables -t mangle -D PREROUTING -p udp -m set --match-set lab dst -j TPROXY --on-port 19001 --tproxy-mark 1
ipset destroy lab
iptables --version; ip -br -4 addr show; ip rule""")
    )
    probes.check("direct", ("http", "udp", "udp443", "external"))
    if ks:
        print(
            sh(
                f"sh /previous/install.sh --local /previous/bloom-x86_64-fork-{PREVIOUS}.tar.gz --arch x86_64 -y > /tmp/previous.log 2>&1 || {{ tail -10 /tmp/previous.log; exit 1; }}; bloom version"
            )
        )
        # Set the panel password in 0.2.5. The upgraded service must keep it.
        sh(f"printf '%s\\n' {password} {password} | bloom passwd >/dev/null 2>&1")
    print(
        sh(
            f"sh /release/install.sh --local /release/bloom-x86_64-fork-{version}.tar.gz --arch x86_64 -y >/tmp/install.log 2>&1 || {{ tail -18 /tmp/install.log;tail -6 /opt/var/log/bloom.log;exit 1; }}; bloom version; /opt/etc/init.d/S99bloom status"
        )
    )


def activate():
    global auth
    auth = ""
    for i in range(30):
        try:
            api("session")
            break
        except ConnectionError:
            time.sleep(0.2)
    session = api("session")
    assert session["version"] == version and session["language"] == "en"
    assert bool(session["passwordRequired"]) == bool(password)
    api("login", {"password": password})
    api(
        "settings",
        {
            "autoUpdate": False,
            "autoConnect": False,
            "killSwitch": ks,
            "blockQuic": False,
            "dns": {
                "remote": net.REMOTE_DNS,
                "interceptLan": True,
                "fallbacks": [],
                "parallel": False,
            },
        },
        "PUT",
    )
    sub = api("subscriptions", {"input": net.LINK, "name": "Lab"})["id"]
    server = api(f"subscriptions/{sub}/servers")["servers"][0]
    api("select", {"subscriptionId": sub, "serverKey": server["key"]})
    time.sleep(2)
    print("connecting")
    api("connect", {"force": True})
    for i in range(70):
        conn = api("state")["connection"]
        if conn["status"] == "on":
            break
        if conn["status"] == "error":
            raise RuntimeError("vpn failed", str(conn)[:155])
        time.sleep(0.2)
    time.sleep(2)
    assert api("state")["connection"]["status"] == "on"
    assert api("settings")["killSwitch"] == ks
    print("Connected, Kill Switch", ks)


ndm = "/opt/etc/ndm"
watch = ("http", "udp", "udp443", "external", "external_tcp", "router", "router_tcp")
streams = ("udp", "udp443", "external", "router")


def event():
    sh(f"""set -e
type=iptables table=mangle {ndm}/netfilter.d/90-bloom.sh hook
system_name=wan0 connected=yes {ndm}/ifipchanged.d/90-bloom.sh hook
{ndm}/wan.d/90-bloom.sh start
""")


def renumber(previous, new, down=False):
    sh(f"ip addr del 10.77.0.{previous}/24 dev wan0")
    if down:
        sh(f"ip link set wan0 down && {ndm}/wan.d/90-bloom.sh stop")
        time.sleep(2)
        sh("ip link set wan0 up")
    sh(f"ip addr add 10.77.0.{new}/24 dev wan0 && ip route add default via 10.77.0.1")
    event()


def settled(last):
    for _ in range(50):
        time.sleep(0.2)
        if (
            sh("test ! -L /opt/share/bloom/wan4.lock && cat /opt/share/bloom/wan4", False)
            == f"10.77.0.{last}"
        ):
            sh("! ipset list -name | grep '^bwan'")
            sh("! iptables -S | grep bwan")
            sh("iptables -C FORWARD -p tcp --dport 65432 -j DROP")
            return
    raise TimeoutError("NDM worker did not finish")


def via_vpn(case, channel):
    token, ok = probes.request(case, 0.72, channel=channel)
    dest = (net.REMOTE_DNS, 53) if case in ("external", "router") else probes.CASES[case][:2]
    routes = probes.arrivals(token)
    assert routes <= {("vpn", *dest)}, (case, routes)
    return bool(routes and ok)


def pid():
    return sh("cat /opt/var/run/bloom-daemon.pid")


def exercise():
    sh("iptables -I FORWARD -p tcp --dport 65432 -j DROP")
    # Widen the gap between removal and re-insertion of the LAN jump.
    # All actual rule changes still go to the legacy kernel backend.
    sh(r"""set -e
for f in iptables iptables-legacy; do
    rm /opt/sbin/$f
    cat > /opt/sbin/$f <<'WRAPPER'
#!/bin/sh
case "$*" in
    *"-I PREROUTING 1 -i br0 -j BLOOM_PRE") touch /tmp/slow; sleep .32 ;;
esac
exec /deps/sbin/iptables-legacy "$@"
WRAPPER
    chmod 755 /opt/sbin/$f
done
""")
    before = pid()
    event()
    settled(2)
    assert before == pid(), "duplicate events restarted a working tunnel"
    previous = 2
    with (
        probes.udp_sockets(streams) as busy,
        probes.udp_sockets(streams) as idle,
        ThreadPoolExecutor(4) as pool,
    ):
        ports = [s.getsockname() for s in (*busy.values(), *idle.values())]
        assert len(set(ports)) == 8
        for channels in (busy, idle):
            for name, sock in channels.items():
                assert via_vpn(name, sock), (name, "before")
        for index, last in enumerate((4, 6, 7, 8)):
            before = pid()
            with probes.protected(f"WAN .{previous} -> .{last}", watch):
                renumber(previous, last, down=index == 1)
                start = time.monotonic()
                streak = {key: 0 for key in busy}
                first = {}
                while min(streak.values()) < 3:
                    pending = {k: pool.submit(via_vpn, k, s) for k, s in busy.items()}
                    for k, f in pending.items():
                        if f.result():
                            streak[k] += 1
                            first.setdefault(k, round(time.monotonic() - start, 2))
                        else:
                            streak[k] = 0
                    if time.monotonic() - start > 22:
                        raise TimeoutError((last, first, streak))
                    time.sleep(0.15)
                settled(last)
                for name, sock in idle.items():
                    assert via_vpn(name, sock), (name, "idle", last)
                assert ports == [s.getsockname() for s in (*busy.values(), *idle.values())]
                probes.check("vpn", ("http", "udp", "udp443"))
                api("login", {"password": password})
                assert api("state")["connection"]["status"] == "on"
                print(
                    "8 original sockets, three consecutive replies, first (s)",
                    first,
                    "restart",
                    before != pid(),
                )
            previous = last
    sh("test -e /tmp/slow")
    before = pid()
    renumber(previous, 9)
    time.sleep(1.4)
    api("disconnect", {})
    time.sleep(2.5)
    event()
    settled(9)
    assert api("state")["connection"]["status"] == "off"
    assert pid() == before, "re-enabled a manually disabled VPN"
    sh("grep -q '\"wantOn\":[[:space:]]*false' /opt/etc/bloom/selection.json")
    print("Manual disconnect during recovery preserved")


if __name__ == "__main__":
    proc = runrouter()
    try:
        prepare()
        activate()
        exercise()
    except Exception:
        print(
            sh(
                "tail -12 /opt/var/log/bloom.log; ip rule; ipset list -name; ls -l /opt/share/bloom/wan4*",
                False,
            )
        )
        raise
    finally:
        proc.stdin.close()
        proc.wait(timeout=10)
