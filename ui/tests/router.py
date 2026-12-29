"""Run a boot, installation, upgrade and routing test inside disposable OpenWrt."""
import hashlib
import http.client
import json
import os
from pathlib import Path
import re
import secrets
import select
import subprocess
import tempfile
import time
from urllib.parse import quote
import zlib

import fixtures
import traffic


class Router:
    def __init__(self, disk, taps):
        args = ["qemu-system-x86_64", "-no-user-config", "-nodefaults",
                "-display", "none", "-serial", "stdio", "-monitor", "none",
                "-machine", "pc", "-cpu", "max", "-accel", "tcg,thread=multi",
                "-m", "768", "-smp", "2", "-drive", f"file={disk},format=raw,if=virtio"]
        for n, fd in enumerate(taps):
            args += ["-netdev", f"tap,id=n{n},fd={fd}", "-device",
                     f"virtio-net-pci,netdev=n{n},mac=52:54:00:11:22:0{n},romfile="]
        self.proc = subprocess.Popen(args, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                     stderr=subprocess.STDOUT, pass_fds=taps)
        self.buffer = b""
        self.cookie = ""

    def wait(self, pattern, seconds):
        deadline = time.monotonic() + seconds
        while time.monotonic() < deadline:
            match = re.search(pattern, self.buffer)
            if match:
                body = self.buffer[:match.start()]
                self.buffer = self.buffer[match.end():]
                return body.decode(errors="replace").replace("\r", "").strip(), match
            if select.select([self.proc.stdout], [], [], 1)[0]:
                part = os.read(self.proc.stdout.fileno(), 65536)
                if not part:
                    break
                self.buffer += part
        raise RuntimeError(f"OpenWrt serial timeout or exit waiting for {pattern}: {self.buffer[-750:]!r}")

    def send(self, command):
        self.proc.stdin.write((command + "\n").encode())
        self.proc.stdin.flush()

    def shell(self, command, timeout=100, fail=False):
        token = secrets.token_hex(5)
        self.send(f"printf 'BEGIN%s\\n' {token}; ( {command} ); printf 'END%s=%d\\n' {token} \"$?\"")
        self.wait(rb"BEGIN" + token.encode() + rb"\r*\n", 30)
        body, result = self.wait(rb"END" + token.encode() + rb"=(\d+)\r*\n", timeout)
        if bool(int(result[1])) != fail:
            raise RuntimeError(f"Unexpected shell result {result[1]}: {body[-850:]}")
        return body

    def boot(self):
        self.wait(b"Please press Enter to activate this console", 180)
        self.send("")
        self.wait(rb"root@[^:]+:.*?# ", 45)
        # Boot logs can interrupt the first console command. Repeat only this
        # idempotent handshake and require a complete reply before running tests.
        for _ in range(8):
            nonce = secrets.token_hex(4)
            self.send(f"echo 1 > /proc/sys/kernel/printk; echo OK{nonce}--")
            try:
                self.wait(rb"\r*\nOK" + nonce.encode() + rb"--\r*\n", 4)
                break
            except RuntimeError:
                if self.proc.poll() is not None:
                    raise
        else:
            raise TimeoutError("OpenWrt serial handshake")
        for _ in range(110):
            if (traffic.LAN + "/" in self.shell("ip addr show br-lan || true")
                    and self.shell("logread | grep -F 'procd: - init complete -' || true")):
                break
            time.sleep(1)
        else:
            raise TimeoutError("OpenWrt startup and LAN setup")
        print(self.shell('. /etc/openwrt_release; echo "$DISTRIB_DESCRIPTION"; uname -r'))
        assert self.shell("uname -r") == "6.6.93"

    def stage(self, name, data):
        assert re.fullmatch(r"[a-zA-Z0-9._~-]+", name)
        traffic.PAYLOAD[name] = data
        digest = hashlib.sha256(data).hexdigest()
        try:
            self.shell(f"cd /tmp && wget -q -O {name} http://{traffic.CLIENT}:8180/{name} && "
                       f"echo '{digest}  {name}' | sha256sum -c -", 150)
        finally:
            del traffic.PAYLOAD[name]

    def configure(self):
        self.shell("uci set network.wan.proto=static; uci set network.wan.ipaddr=10.77.0.2; "
                   "uci set network.wan.netmask=255.255.255.0; uci set network.wan.gateway=10.77.0.1; "
                   "uci set network.wan.dns=10.77.0.1; uci commit network; "
                   "/etc/init.d/network reload; sleep 4; ip route | grep -q 'default via 10.77.0.1'")
        for filename in fixtures.ROUTER_FILES:
            if filename.endswith(".ipk"):
                self.stage(filename, (fixtures.ROOT / "openwrt" / filename).read_bytes())
        self.shell("opkg install /tmp/*.ipk && test -d /sys/module/nft_tproxy && test -d /sys/module/nft_socket")
        traffic.dns()
        traffic.route("direct")
        print("OpenWrt firewall modules and LAN DNS OK")

    def api(self, path, body=None, method=None):
        conn = http.client.HTTPConnection(traffic.LAN, 8090, timeout=60)
        try:
            conn.request(method or ("GET" if body is None else "POST"), "/api/" + path,
                         json.dumps(body).encode() if body is not None else None,
                         {"Content-Type": "application/json", "Cookie": self.cookie,
                          "Origin": f"http://{traffic.LAN}:8090"})
            response = conn.getresponse()
            data = response.read()
            if response.getheader("set-cookie"):
                self.cookie = response.getheader("set-cookie").split(";")[0]
            assert response.status in (200, 204), (path, response.status, data[:240])
            return json.loads(data) if data else None
        finally:
            conn.close()

    def login(self, version, password):
        self.cookie = ""
        for _ in range(70):
            try:
                status = self.api("session")
                break
            except (OSError, http.client.HTTPException):
                time.sleep(1)
        else:
            raise TimeoutError("Waiting for the panel")
        assert status["version"] == version and status["passwordRequired"] == bool(password), status
        assert not status["authenticated"]
        self.api("login", {"password": password})
        assert self.api("session")["authenticated"]
        assert self.api("update")["current"] == version
        assert self.shell("cat /usr/share/bloom/fork-version") == version
        self.shell("bloom health && /etc/init.d/bloom enabled")
        print(f"Login, version, health and autostart OK for Bloom {version}")

    def install(self, folder, version, *, upgrading=False):
        package = f"bloom-x86_64-fork-{version}.tar.gz"
        manifest = (folder / "SHA256SUMS").read_text("ascii")
        for name in ["install.sh", "SHA256SUMS", package]:
            data = (folder / name).read_bytes()
            if name != "SHA256SUMS":
                assert f"{hashlib.sha256(data).hexdigest()}  {name}" in manifest.splitlines()
            self.stage(name, data)
        run = f"cd /tmp && sh install.sh --local {package}"
        if upgrading:
            self.shell(f"printf bad >> /tmp/{package}")
            failed = self.shell(run + " -y", 180, fail=True)
            assert "контрольная сумма" in failed, failed
            assert self.api("session")["version"] == fixtures.PREVIOUS
            self.shell("bloom health")
            print("Damaged archive rejected; previous installation still healthy")
            self.stage(package, (folder / package).read_bytes())
        self.shell(run + " --dry-run", 180)
        if upgrading:
            assert self.api("session")["version"] == fixtures.PREVIOUS
        else:
            self.shell("test ! -e /usr/bin/bloom")
        self.shell(run + " -y", 300)

    def close(self):
        if self.proc.poll() is None:
            self.proc.terminate()
            try:
                self.proc.wait(10)
            except subprocess.TimeoutExpired:
                self.proc.kill()
                self.proc.wait()


def exercise(router, current):
    api = router.api
    shell = router.shell
    router.boot()
    router.configure()
    router.install(fixtures.ROOT / "previous", fixtures.PREVIOUS)
    router.login(fixtures.PREVIOUS, "")
    # Store DNS and connection preferences before upgrading. An active settings
    # reload must not overlap a manual VPN connection in the following test.
    prefs = {"autoUpdate": False, "language": "en", "theme": "dark", "autoConnect": False,
             "killSwitch": True}
    dns = {"remote": traffic.PROVIDER, "interceptLan": True, "fallbacks": [], "parallel": False}
    api("settings", {**prefs, "dns": dns}, "PUT")
    sub = api("subscriptions", {"input": traffic.LINK, "name": "Demo"})["id"]
    servers = f"subscriptions/{sub}/servers"
    server = api(servers)["servers"][0]
    assert server["supported"]
    api(servers + "/" + quote(server["key"], safe=""), {"name": "Desk"}, "PATCH")
    api(f"subscriptions/{sub}", {"name": "Lab"}, "PATCH")
    api("select", {"subscriptionId": sub, "serverKey": server["key"]})
    router.login(fixtures.PREVIOUS, "")
    password = secrets.token_urlsafe(24)
    router.stage("panel-input", ((password + "\n") * 2).encode())
    shell("bloom passwd < /tmp/panel-input && rm /tmp/panel-input")
    router.install(fixtures.ROOT.parent / "release", current, upgrading=True)

    def verify():
        router.login(current, password)
        settings = api("settings")
        assert all(settings[k] == v for k, v in prefs.items())
        assert settings["dns"]["remote"] == traffic.PROVIDER, settings["dns"]["remote"]
        renamed = api(servers)["servers"][0]
        assert renamed["name"] == "Desk" and renamed["originalName"] == "Demo"
        assert api("state")["subscriptions"][0]["name"] == "Lab"
        print("Password, subscription, server name, language, theme and preferences preserved")

    verify()
    router.send("sync; reboot")
    router.boot()
    verify()
    traffic.dns()
    print("Reboot with procd and DNS OK")

    def wait_for_route(target):
        # The API and kernel rules change asynchronously. Require two consistent
        # snapshots before the single HTTP probe, including after a disconnect.
        matched = False
        for _ in range(30):
            state = api("state")["connection"]["status"]
            rules = shell("ip rule show; nft list tables; "
                          "nft list chain inet bloom prerouting 2>/dev/null || true")
            if target == "on":
                ready = "fwmark 0xb1" in rules and "tproxy ip to" in rules
            else:
                ready = "fwmark 0xb1" not in rules and "table inet bloom" not in rules
            if state == target and ready:
                if matched:
                    return
                matched = True
            else:
                matched = False
            time.sleep(1)
        print(shell("logread | grep -iE 'bloom|firewall' | tail -15"))
        raise TimeoutError(("VPN or kernel routing not ready", target, state, rules))

    def check_route(expected):
        try:
            traffic.route(expected)
        except AssertionError:
            print("Connection:", api("state")["connection"]["status"], "profile:", api("routing")["activeProfileId"])
            print(shell("ip rule show; nft list tables; nft list chain inet bloom prerouting 2>/dev/null || true"))
            raise

    wait_for_route("off")
    api("connect", {"force": True})
    wait_for_route("on")
    check_route("vpn")
    api("disconnect", {})
    wait_for_route("off")
    check_route("direct")
    api("connect", {"force": True})
    wait_for_route("on")
    check_route("vpn")
    shell("/etc/init.d/bloom stop; sleep 2")
    check_route("blocked")
    print("Kill Switch distinguishes manual disconnect and service stop")

    shell("/etc/init.d/bloom start")
    router.login(current, password)
    api("disconnect", {})
    assert not api("settings", {"killSwitch": False}, "PUT")["killSwitch"]
    wait_for_route("off")
    check_route("direct")
    api("routing", {"profileId": "lists-only"}, "PUT")
    assert api("routing/apply", {})["activeProfileId"] == "lists-only"
    api("connect", {"force": True})
    wait_for_route("on")
    check_route("direct")
    for action, expected in [("userProxy", "vpn"), ("userBlock", "blocked"), ("userDirect", "direct")]:
        rules = {key: [traffic.SITE] if key == action else [] for key in ("userProxy", "userBlock", "userDirect")}
        api("routing", rules, "PUT")
        assert api("routing/apply", {})[action] == [traffic.SITE]
        wait_for_route("on")
        check_route(expected)
    print("Lists-only default and three explicit rules OK")
    api("disconnect", {})
    wait_for_route("off")
    router.stage("install.sh", (fixtures.ROOT.parent / "release" / "install.sh").read_bytes())
    shell("sh /tmp/install.sh --uninstall -y")
    shell("test ! -e /usr/bin/bloom && test ! -e /etc/init.d/bloom && "
          "test -f /etc/bloom/settings.json && test -f /etc/bloom/panel-password")
    assert "table inet bloom" not in shell("nft list tables")
    traffic.route("direct")
    print("Uninstall preserved settings and removed service and interception rules")


def main():
    fixtures.stage(router=True, offline=True)
    version = (Path(__file__).resolve().parents[2] / "VERSION").read_text().strip()
    assert re.fullmatch(r"\d\.\d\.\d", version) and version > fixtures.PREVIOUS
    taps = traffic.setup()
    with tempfile.TemporaryDirectory(prefix="bloom-openwrt-") as temp:
        disk = Path(temp) / "router.img"
        # OpenWrt appends its own metadata after the single gzip stream.
        disk.write_bytes(zlib.decompress((fixtures.ROOT / "openwrt" / fixtures.IMAGE).read_bytes(), 31))
        router = Router(disk, taps)
        try:
            exercise(router, version)
            print("PASS OpenWrt", fixtures.PREVIOUS, "->", version)
        finally:
            router.close()
            for fd in taps:
                os.close(fd)


if __name__ == "__main__":
    main()
