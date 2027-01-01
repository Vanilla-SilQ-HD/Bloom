"""Run a boot, installation, upgrade and routing test inside disposable OpenWrt."""
from concurrent.futures import ThreadPoolExecutor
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
import probes
import traffic


class Router:
    def __init__(self, disk, taps):
        arm = fixtures.ARCH == "aarch64"
        args = ["qemu-system-" + fixtures.ARCH, "-no-user-config", "-nodefaults",
                "-display", "none", "-serial", "stdio", "-monitor", "none",
                "-machine", "virt" if arm else "pc", "-cpu", "cortex-a57" if arm else "max",
                "-accel", "tcg,thread=multi",
                "-m", "768", "-smp", "2", "-drive", f"file={disk},format=raw,if=virtio"]
        if arm:
            args += ["-kernel", str(fixtures.ROOT / "openwrt" / fixtures.KERNEL),
                     "-append", "root=/dev/vda rootwait rw console=ttyAMA0"]
        else:
            # With QEMU 8.2 the second x86 reset can stall between GRUB and
            # the kernel. Exit on guest reboot and boot the same disk again.
            args.append("-no-reboot")
        for n, fd in enumerate(taps):
            args += ["-netdev", f"tap,id=n{n},fd={fd}", "-device",
                     f"virtio-net-pci,netdev=n{n},mac=52:54:00:11:22:0{n},romfile="]
        self.args, self.taps = args, taps
        self.launch()

    def launch(self):
        self.proc = subprocess.Popen(self.args, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                     stderr=subprocess.STDOUT, pass_fds=self.taps)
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

    def begin_shell(self, command):
        token = secrets.token_hex(5)
        self.send(f"printf 'BEGIN%s\\n' {token}; ( {command} ); printf 'END%s=%d\\n' {token} \"$?\"")
        self.wait(rb"BEGIN" + token.encode() + rb"\r*\n", 30)
        return rb"END" + token.encode() + rb"=(\d+)\r*\n"

    def shell(self, command, timeout=100, fail=False):
        body, result = self.wait(self.begin_shell(command), timeout)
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
        assert self.shell("uname -m") == fixtures.ARCH
        self.stage("bloom-port-watch.sh", Path(__file__).with_name("port-watch.sh").read_bytes())
        self.watch_ports()

    def watch_ports(self):
        self.shell("umask 077; sh /tmp/bloom-port-watch.sh watch </dev/null "
                   ">/tmp/bloom-ports 2>&1 & echo $! >/tmp/bloom-watch.pid")

    def check_ports(self):
        # A transient bind failure must also fail the run if the service recovered.
        self.shell('if test -s /tmp/bloom-ports; then echo "Check Bloom socket diagnostics"; exit 1; fi; '
                   'test -f /tmp/bloom-ports && kill -0 "$(cat /tmp/bloom-watch.pid)"')

    def diagnostics(self):
        if self.proc.poll() is not None:
            return
        try:
            print(self.shell("sh /tmp/bloom-port-watch.sh snapshot; "
                             "if test -s /tmp/bloom-ports; then sleep 3; cat /tmp/bloom-ports; fi"))
        except Exception as exc:
            print("Socket snapshot unavailable:", type(exc).__name__)

    def reboot(self):
        self.check_ports()
        self.send("sync; reboot")
        if "-no-reboot" in self.args:
            # Keep the LAN probes running across the reset. A hung guest or
            # a failed emulator must still fail the test.
            code = self.proc.wait(timeout=60)
            self.proc.stdin.close()
            self.proc.stdout.close()
            if code != 0:
                raise RuntimeError(f"QEMU exited during reboot with status {code}")
            self.launch()
        else:
            # A previous console can prompt again during shutdown.
            self.wait(rb"Linux version |kmodloader: done loading", 120)
        self.boot()

    def stage(self, name, data, *, release=False):
        assert re.fullmatch(r"[a-zA-Z0-9._~-]+", name)
        directory = "/tmp/release" if release else "/tmp"
        traffic.PAYLOAD[name] = data
        digest = hashlib.sha256(data).hexdigest()
        try:
            self.shell(f"cd {directory} && wget -q -O {name} http://{traffic.CLIENT}:8180/{name} && "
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

    def disconnect_and_check(self, cases=probes.WATCH):
        self.api("disconnect", {})
        settled = False
        for _ in range(30):
            rules = self.shell("nft list tables; nft list chain inet fw4 srcnat_wan 2>/dev/null || true")
            ready = (self.api("state")["connection"]["status"] == "off"
                     and "table inet bloom" not in rules and "masquerade" in rules)
            if ready and settled:
                break
            settled = ready
            time.sleep(1)
        else:
            raise TimeoutError("Manual disconnect or WAN NAT did not settle")
        traffic.dns()
        probes.check("direct", cases)

    def overlap_dns_and_connect(self, dns):
        # Only in the disposable guest. Slow the real first nft transaction
        # inside Bloom's private command path. Do not fake a result or replace
        # system nft. Concurrent HTTP requests bypass the browser interlock.
        self.stage("slow-nft", b"""#!/bin/sh
if [ "$1" = -f ] && mkdir /tmp/dns-pending 2>/dev/null; then sleep 5; fi
exec /usr/sbin/nft "$@"
""")
        helper = "/usr/share/bloom/route-bin/nft"
        self.shell("mkdir /tmp/dns-delay && chmod 755 /tmp/slow-nft && "
                   "ln -s /tmp/slow-nft /tmp/dns-delay/nft && "
                   f"cp -p {helper} /tmp/nft-original && "
                   f"sed -i 's|^PATH=/usr/sbin|PATH=/tmp/dns-delay:/usr/sbin|' {helper}")
        try:
            with ThreadPoolExecutor(max_workers=1) as pool:
                saved = pool.submit(self.api, "settings", {"dns": dns}, "PUT")
                self.shell("for n in $(seq 1 10); do [ -d /tmp/dns-pending ] && exit 0; "
                           "sleep 1; done; exit 1")
                assert not saved.done(), "DNS write already returned"
                result = self.api("connect", {"force": True})
                assert result["connection"]["status"] == "on"
                assert traffic.probe() != "direct", "VPN reported on while LAN used WAN"
                assert saved.result()["dns"]["remote"] == dns["remote"]
        finally:
            self.shell(f"cp -p /tmp/nft-original {helper}")

    def check_dns_refresh(self, upstream):
        # Exercise both sides of the race in a disposable guest. Hold the
        # stock procd lock so a real start script is alive without a server.
        self.stage("refresh-dns", b"""#!/bin/sh
set -e
helper=/usr/share/bloom/route-bin/killall
instance() { ubus call service list '{"name":"dnsmasq"}' | jsonfilter -e '@.dnsmasq.instances[*].pid'; }
before=$(instance)
# Short-lived helpers also have the name dnsmasq. Check the managed PID.
kill -0 "$before"
echo '198.51.100.27 refresh.test' >/tmp/hosts/refresh
$helper -HUP dnsmasq
for n in $(seq 1 10); do
    nslookup -type=A refresh.test. 127.0.0.1 | grep -Fq '198.51.100.27' && break
    sleep 1
done
nslookup -type=A refresh.test. 127.0.0.1 | grep -Fq '198.51.100.27'
test "$(instance)" = "$before"
rm /tmp/hosts/refresh
/etc/init.d/dnsmasq stop
exec 9>/var/lock/procd_dnsmasq.lock
flock 9
/etc/init.d/dnsmasq start 9>&- &
job=$!
for n in $(seq 1 10); do
    [ "$(cat /proc/$job/comm)" = dnsmasq ] && break
    sleep 1
done
test "$(cat /proc/$job/comm)" = dnsmasq
# The locked start script is now a stable target for the unmodified command.
$helper -0 dnsmasq
# ubus reports "Not found" (4) while the service has no instances.
$helper -HUP dnsmasq || test "$?" -eq 4
flock -u 9
wait "$job"
""")
        with probes.protected("DNS refresh during service start", tuple(probes.CASES)):
            self.shell("sh /tmp/refresh-dns")
            probes.wait_dns(upstream)
            probes.check("vpn", (*probes.WATCH, "external_tcp", "router6"), upstream)
        print("DNS refresh reached the running resolver and preserved the start script")

    def stop_service(self):
        # procd acknowledges the request before the old daemon exits.
        # Wait until it can no longer answer a login intended for its successor.
        self.shell("/etc/init.d/bloom stop && "
                   "for n in $(seq 1 25); do "
                   "if ! pidof bloom >/dev/null && ! /etc/init.d/bloom running; then exit 0; fi; "
                   "sleep 1; done; exit 1")

    def check_backup(self, sub):
        def post(path, body, content_type):
            conn = http.client.HTTPConnection(traffic.LAN, 8090, timeout=100)
            try:
                conn.request("POST", "/api/" + path, body, {"Content-Type": content_type,
                             "Cookie": self.cookie, "Origin": f"http://{traffic.LAN}:8090"})
                response = conn.getresponse()
                return response.status, response.read()
            finally:
                conn.close()

        def restore(data, key):
            boundary = secrets.token_hex(18)
            form = (f'--{boundary}\r\nContent-Disposition: form-data; name="file"; filename="test.bloombackup"\r\n'
                    'Content-Type: application/octet-stream\r\n\r\n').encode() + data
            form += (f'\r\n--{boundary}\r\nContent-Disposition: form-data; name="password"\r\n\r\n'
                     f'{key}\r\n--{boundary}--\r\n').encode()
            return post("restore", form, f"multipart/form-data; boundary={boundary}")[0]

        key = secrets.token_urlsafe(24)
        status, backup = post("backup", json.dumps({"password": key}).encode(), "application/json")
        assert status == 200 and backup, status
        before = self.api("settings")["theme"]
        changed = "light" if before == "dark" else "dark"
        self.api("settings", {"theme": changed}, "PUT")
        self.api(f"subscriptions/{sub}", {"name": "Temporary"}, "PATCH")
        for content, password in [(backup, key + "x"), (backup[:len(backup)//2], key)]:
            status = restore(content, password)
            assert 400 <= status < 500, status
            assert self.api("settings")["theme"] == changed
            assert self.api("state")["subscriptions"][0]["name"] == "Temporary"
        self.api(f"subscriptions/{sub}", None, "DELETE")
        assert not self.api("state")["subscriptions"]
        status = restore(backup, key)
        assert status == 200, status
        assert self.api("settings")["theme"] == before
        # The daemon caches subscription aliases. Verify the persisted name
        # along with the panel password and server alias after the next reboot.
        print("Backup restored theme, invalid password and truncated copy rejected")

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

    def stage_installer(self, folder, version, *, upgrading=False):
        package = f"bloom-{fixtures.ARCH}-fork-{version}.tar.gz"
        manifest = (folder / "SHA256SUMS").read_text("ascii")
        # Bloom's nightly cleanup removes archives directly under /tmp.
        # The same inputs are needed again after the deliberate rollback.
        self.shell("mkdir -p /tmp/release")
        for name in ["install.sh", "SHA256SUMS", package]:
            data = (folder / name).read_bytes()
            if name != "SHA256SUMS":
                assert f"{hashlib.sha256(data).hexdigest()}  {name}" in manifest.splitlines()
            self.stage(name, data, release=True)
        run = f"cd /tmp/release && sh install.sh --local {package}"
        if upgrading:
            self.shell(f"printf bad >> /tmp/release/{package}")
            failed = self.shell(run + " -y", 180, fail=True)
            assert "контрольная сумма" in failed, failed
            assert self.api("session")["version"] == fixtures.PREVIOUS
            self.shell("bloom health")
            print("Damaged archive rejected; previous installation still healthy")
            self.stage(package, (folder / package).read_bytes(), release=True)
        self.shell(run + " --dry-run", 180)
        if upgrading:
            assert self.api("session")["version"] == fixtures.PREVIOUS
        else:
            self.shell("test ! -e /usr/bin/bloom")
        return run + " -y"

    def install(self, folder, version, *, upgrading=False):
        self.shell(self.stage_installer(folder, version, upgrading=upgrading), 300)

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
    router.install(fixtures.BASELINE, fixtures.PREVIOUS)
    router.login(fixtures.PREVIOUS, "")
    # Store DNS and connection preferences for the upgrade and restore checks.
    prefs = {"autoUpdate": False, "language": "en", "theme": "dark", "autoConnect": True,
             "killSwitch": True}
    dns = {"remote": traffic.REMOTE_DNS, "interceptLan": True, "fallbacks": [], "parallel": False}
    api("settings", {**prefs, "dns": dns}, "PUT")
    sub = api("subscriptions", {"input": traffic.LINK, "name": "Demo"})["id"]
    servers = f"subscriptions/{sub}/servers"
    server = api(servers)["servers"][0]
    assert server["supported"]
    api(servers + "/" + quote(server["key"], safe=""), {"name": "Desk"}, "PATCH")
    api(f"subscriptions/{sub}", {"name": "Lab"}, "PATCH")
    api("select", {"subscriptionId": sub, "serverKey": server["key"]})
    router.login(fixtures.PREVIOUS, "")
    api("connect", {"force": True})
    # Check the real route immediately. An old dnsmasq log entry proves nothing.
    probes.wait_dns(traffic.REMOTE_DNS)
    probes.check("vpn", probes.WATCH, traffic.REMOTE_DNS)
    password = secrets.token_urlsafe(24)
    router.stage("panel-input", ((password + "\n") * 2).encode())
    shell("bloom passwd < /tmp/panel-input && rm /tmp/panel-input")

    def verify(version=current):
        router.login(version, password)
        settings = api("settings")
        assert all(settings[k] == v for k, v in prefs.items())
        assert settings["dns"]["remote"] == traffic.REMOTE_DNS, settings["dns"]["remote"]
        renamed = api(servers)["servers"][0]
        assert renamed["name"] == "Desk" and renamed["originalName"] == "Demo"
        assert api("state")["subscriptions"][0]["name"] == "Lab"
        print("Password, subscription, server name, language, theme and preferences preserved")

    with probes.protected("Upgrade with active VPN"):
        run = router.stage_installer(fixtures.ROOT.parent / "release", current, upgrading=True)
        # A broken archive fails before installation. Independently exercise
        # the post-install health check and restoration of the previous release.
        files = ("sha256sum /usr/bin/bloom /etc/init.d/bloom /etc/hotplug.d/iface/90-bloom "
                 "/usr/share/bloom/route-bin/*")
        previous = shell(files)
        shell('bloom health --wait 120 --vpn && test -n "$(find /tmp/bloom-healthy -mmin -5)" '
              '&& /etc/init.d/bloom running', 180)
        traffic.refused.clear()
        # A VPN outage before the installer snapshots the previous health
        # would test upgrading an already offline router, not rollback.
        completed = router.begin_shell(run)
        router.wait("Установка…".encode(), 180)
        print("Simulating a VPN outage after the installer checked the previous version")
        traffic.unavailable.set()
        try:
            failed, result = router.wait(completed, 450)
            assert int(result[1]) != 0, "Installer accepted a failed VPN health check"
            assert "Проверяю интернет через VPN" in failed, failed
            assert "восстановлены прежние файлы и настройки Bloom" in failed, failed
            assert traffic.refused.is_set()
            assert shell(files) == previous
            shell("test -x /usr/share/bloom/route-bin/uplink || test ! -f /var/run/bloom-wan4")
            verify(fixtures.PREVIOUS)
            probes.check("blocked", probes.WATCH)
        finally:
            traffic.unavailable.clear()
        probes.wait_dns(traffic.REMOTE_DNS)
        probes.check("vpn", probes.WATCH, traffic.REMOTE_DNS)
        assert "bloom_upgrade_" not in shell("nft list tables")
        print("Failed VPN health check rolled back scripts, binary, credentials and settings")
        shell(run, 300)
        verify()
        probes.wait_dns(traffic.REMOTE_DNS)
        probes.check("vpn", probes.WATCH, traffic.REMOTE_DNS)
        assert "bloom_upgrade_" not in shell("nft list tables")
    api("disconnect", {})
    prefs["autoConnect"] = False
    api("settings", {"autoConnect": False}, "PUT")
    router.check_backup(sub)
    router.stop_service()
    shell("/etc/init.d/bloom start")
    verify()
    print("Deleted subscription and aliases restored after service restart")
    shell("/etc/init.d/bloom disable && test ! -L /etc/rc.d/S18bloom && "
          "/etc/init.d/bloom enable && test -x /etc/rc.d/S18bloom")
    router.reboot()
    verify()
    traffic.dns()
    print("Reboot with procd and DNS OK")

    def wait_for_route(target):
        # The API and kernel rules change asynchronously. Require two consistent
        # snapshots before the single HTTP probe, including after a disconnect.
        matched = False
        for _ in range(30):
            state = api("state")["connection"]["status"]
            rules = shell("ip rule show; ip -4 route show table 177; nft list tables; "
                          "nft list chain inet bloom prerouting 2>/dev/null || true")
            if target == "on":
                ready = ("fwmark 0xb1" in rules and "tproxy ip to" in rules and
                         re.search(r"local (default|0\.0\.0\.0/0) dev lo", rules))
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
    probes.ipv6(router)
    # Adding the test LAN address can restart dnsmasq again after boot.
    # Wait for the LAN socket before the one-shot direct routing controls.
    traffic.dns()
    probes.check("direct")
    add = "-4 route add local 0.0.0.0/0 dev lo table 177"
    private_ip = "/usr/share/bloom/route-bin/ip"
    shell(f"ip {add}")
    # Identical local route without the fwmark must remain a failure.
    assert "File exists" in shell(f"{private_ip} {add}", fail=True)
    shell("ip -4 route flush table 177")

    updated = {**dns, "remote": traffic.SECOND_DNS}
    router.overlap_dns_and_connect(updated)
    wait_for_route("on")
    check_route("vpn")
    shell("tr '\\0' '\\n' </proc/$(pidof bloom | cut -d' ' -f1)/environ | "
          "grep -q '^PATH=/usr/share/bloom/route-bin:'")
    assert "File exists" in shell(f"ip {add}", fail=True)
    shell(f"{private_ip} {add}")
    check_route("vpn")
    print("Immediate connection and duplicate route handling OK")

    shell("nft list chain inet bloom dns_guard")
    probes.wait_dns(traffic.SECOND_DNS)
    probes.check("vpn", (*probes.WATCH, "external_tcp", "router6", "udp443"), traffic.SECOND_DNS)
    probes.check("blocked", ("http6", "udp6", "external6"))
    router.check_dns_refresh(traffic.SECOND_DNS)
    with probes.protected("Three DNS changes", (*probes.WATCH, "external_tcp", "udp443",
                                               "http6", "router6", "external6", "udp6")):
        for resolver in (dns, updated, dns):
            api("settings", {"dns": resolver}, "PUT")
            time.sleep(4)
            wait_for_route("on")
            probes.wait_dns(resolver["remote"])
            probes.check("vpn", probes.WATCH, resolver["remote"])

    with probes.protected("UDP/443 filter"):
        api("settings", {"blockQuic": True}, "PUT")
        time.sleep(4)
        wait_for_route("on")
        probes.wait_dns(traffic.REMOTE_DNS)
        probes.check("blocked", ("udp443",))
        probes.check("vpn", ("udp", "router"), traffic.REMOTE_DNS)
        api("settings", {"blockQuic": False}, "PUT")
        time.sleep(4)
        wait_for_route("on")
        probes.wait_dns(traffic.REMOTE_DNS)
        probes.check("vpn", ("udp443",), traffic.REMOTE_DNS)

    with probes.protected("VPN server outage"):
        traffic.refused.clear()
        traffic.unavailable.set()
        try:
            assert traffic.refused.wait(8), "missing connection to offline VPN server"
            probes.check("blocked", probes.WATCH)
        finally:
            traffic.unavailable.clear()
        time.sleep(4)
        probes.wait_dns(traffic.REMOTE_DNS)
        probes.check("vpn", probes.WATCH, traffic.REMOTE_DNS)
    with probes.protected("Reboot with Kill Switch"):
        api("settings", {"autoConnect": True}, "PUT")
        router.reboot()
        router.login(current, password)
        wait_for_route("on")
        probes.wait_dns(traffic.REMOTE_DNS)
        probes.check("vpn", probes.WATCH, traffic.REMOTE_DNS)
    api("disconnect", {})
    wait_for_route("off")
    check_route("direct")
    # The second attempt starts as soon as the settings response arrives.
    assert api("settings", {"dns": updated}, "PUT")["dns"]["remote"] == traffic.SECOND_DNS
    api("connect", {"force": True})
    wait_for_route("on")
    check_route("vpn")
    with probes.protected("Service stop with Kill Switch"):
        router.stop_service()
        check_route("blocked")
        probes.check("blocked", probes.WATCH)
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
    shell("test ! -e /usr/bin/bloom && test ! -e /etc/init.d/bloom && test ! -L /etc/rc.d/S18bloom && "
          "test ! -e /var/run/bloom-wan4 && test ! -e /var/run/bloom-wan4.pid && "
          "test ! -e /usr/share/bloom/route-bin && "
          "test -f /etc/bloom/settings.json && test -f /etc/bloom/panel-password")
    assert "table inet bloom" not in shell("nft list tables")
    traffic.route("direct")
    print("Uninstall preserved settings and removed service and interception rules")


def main(startup=False, stress=0, outage=0, conflict=False, auto=None):
    fixtures.stage(router=True, offline=True)
    version = (Path(__file__).resolve().parents[2] / "VERSION").read_text().strip()
    assert re.fullmatch(r"\d\.\d\.\d", version) and version > fixtures.PREVIOUS
    peers = None
    if auto:
        import auto_wan
        peers = auto_wan.Peers(failover=auto == "failover")
    taps = traffic.setup(diagnostics=True, second_tunnel=bool(stress), tls=startup, auto=peers)
    with tempfile.TemporaryDirectory(prefix="bloom-openwrt-") as temp:
        disk = Path(temp) / "router.img"
        # OpenWrt appends its own metadata after the single gzip stream.
        disk.write_bytes(zlib.decompress((fixtures.ROOT / "openwrt" / fixtures.IMAGE).read_bytes(), 31))
        router = Router(disk, taps)
        try:
            if stress:
                from stress import exercise_stress
                exercise_stress(router, version, stress, outage)
                result = f"stress {version}"
            elif startup:
                from startup import exercise_startup
                exercise_startup(router, version)
                result = f"startup {version}"
            elif conflict:
                from conflict import exercise_conflict
                exercise_conflict(router, version)
                result = f"port conflict {version}"
            elif peers:
                auto_wan.exercise(router, version, peers)
                result = f"Auto {auto} {version}"
            else:
                exercise(router, version)
                result = f"{fixtures.PREVIOUS} -> {version}"
            router.check_ports()
            print("PASS OpenWrt", result)
        except Exception:
            router.diagnostics()
            raise
        finally:
            router.close()
            for fd in taps:
                os.close(fd)


if __name__ == "__main__":
    import argparse
    cli = argparse.ArgumentParser(allow_abbrev=False)
    mode = cli.add_mutually_exclusive_group()
    mode.add_argument("--startup", action="store_true")
    mode.add_argument("--port-conflict", action="store_true")
    mode.add_argument("--auto", choices=("keep", "failover"))
    mode.add_argument("--stress", type=int, metavar="SECONDS")
    cli.add_argument("--outage", type=int, default=0, metavar="SECONDS")
    args = cli.parse_args()
    if args.stress is None and args.outage:
        cli.error("--outage requires --stress")
    if args.stress is not None and not 0 < args.outage < args.stress <= 28800:
        cli.error("specify 0 < --outage < --stress <= 28800 seconds")
    main(args.startup, args.stress or 0, args.outage, args.port_conflict, args.auto)
