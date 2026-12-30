"""Exercise the daemon's GitHub client, package selection and installer without a real router."""
import hashlib
import http.client
import http.server
import json
import os
from pathlib import Path
import secrets
import subprocess
import sys
import tarfile
import threading
import time

if not __debug__ or Path.cwd() != Path("/tmp") or Path(__file__) != Path("/release/updater.py"):
    raise SystemExit("Run via tests/updater.sh in an isolated sandbox")
assert {x.split(":")[0].strip() for x in Path("/proc/net/dev").read_text().splitlines()[2:]} == {"lo"}
release = Path("/release")
assert sys.argv[1:] in ([], ["auto"], ["rollback"])
auto = "auto" in sys.argv
rollback = "rollback" in sys.argv
arch = "x86_64"
package, = release.glob(f"bloom-{arch}-fork-*.tar.gz")
version = package.name.split("-fork-")[1].removesuffix(".tar.gz")
tag = "v" + version
repo = "Vanilla-SilQ-HD/Bloom"
root = f"/{repo}/releases/download/{tag}/"
feed = f"/testrepos/{repo}/releases?per_page=20"
binfile = Path("/usr/bin/bloom")
conf = Path("/etc/bloom")
marker = Path("/usr/share/bloom/fork-version")
settings = {"language": "en", "autoUpdate": auto, "theme": "dark"}
secret = secrets.token_urlsafe(24)
requests = []
cookie = ""

with tarfile.open(package) as archive:
    actual = archive.extractfile("usr/bin/bloom").read()
assert actual.count(repo.encode()) == 1 and b"Loretiks/bloom-router" not in actual
# Redirect just the two GitHub endpoints in an in-memory copy of the previous
# published client. Its version, the candidate and the installer are unchanged.
baseline, = (release / "previous").glob(f"bloom-{arch}-fork-*.tar.gz")
previous = baseline.name.split("-fork-")[1].removesuffix(".tar.gz")
assert tuple(map(int, previous.split("."))) < tuple(map(int, version.split(".")))
with tarfile.open(baseline) as archive:
    client = archive.extractfile("usr/bin/bloom").read()
assert client.count(repo.encode()) == 1
marker.write_text(previous+"\n")
for old, new in [
    (b"https://api.github.com/repos/", b"http://127.1:19090/testrepos/"),
    (b"https://github.com/", b"http://127.1:19090/"),
]:
    assert len(old) == len(new) and old in client
    client = client.replace(old, new)
binfile.write_bytes(client)
binfile.chmod(0o755)
Path("/etc/openwrt_release").write_text("DISTRIB_RELEASE=24.10.2\nDISTRIB_ARCH=x86_64\n")
Path("/usr/share/bloom/arch").write_text("x86_64\n")
if auto:
    # OpenWrt provides POSIX TZ (e.g. UTC-8), separate from the zoneinfo name.
    zone = os.environ["ZONE"]
    offset = os.environ["TZ"].removeprefix("UTC")
    Path("/etc/TZ").write_text("UTC"+offset+"\n")
    Path("/etc/timezone").write_text(zone+"\n")
    Path("/etc/config").mkdir()
    Path("/etc/config/system").write_text(f"config system\n option timezone 'UTC{offset}'\n option zonename '{zone}'\n")
    assert 3 <= time.localtime().tm_hour < 6
(conf / "settings.json").write_text(json.dumps(settings))
# Implement only OpenWrt's service start/stop interface. The actual installer
# and 'bloom health' still run, and the newly installed daemon must answer.
init = Path("/etc/init.d/bloom")
init.write_text("#!/bin/sh /etc/rc.common\n")
init.chmod(0o755)
Path("/etc/rc.common").write_text("""case "$2" in
  enable) mkdir -p /etc/rc.d
          action=enable
          . "$1" ;;
  running) test -e /proc/$(cat /tmp/daemon.pid)/exe ;;
  stop) kill "$(cat /tmp/daemon.pid)" 2>/dev/null || true
        for n in $(seq 1 60); do
          test -e /proc/$(cat /tmp/daemon.pid)/exe || break
          sleep .1
        done ;;
  start) if test -f /tmp/fail-once; then
           test -x /etc/rc.d/S18bloom || exit 1
           /usr/bin/bloom version > /tmp/failed-version
           echo '{}' > /etc/bloom/settings.json
           echo new > /etc/bloom/new-only
           rm -f /etc/bloom/panel-password
           rm /tmp/fail-once
           exit 1
         fi
         /usr/bin/bloom daemon </dev/null >> /tmp/daemon.log 2>&1 &
         echo $! >/tmp/daemon.pid ;;
esac
""")
files = {p.name: p.read_bytes() for p in (release / "install.sh", release / "SHA256SUMS", package)}
def payload(t, prerelease=False):
    return {"name": "Bloom "+t, "tag_name": t, "draft": False, "prerelease": prerelease,
            "body": "Update test", "html_url": f"https://github.com/{repo}/releases/tag/{t}",
            "published_at": "2025-01-02T03:04:05Z",
            "assets": [{"name": k, "size": len(v), "browser_download_url": "http://127.1:19090"+root+k,
                        "digest": "sha256:"+hashlib.sha256(v).hexdigest()} for k,v in files.items()]}

class Github(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        requests.append(self.path)
        print(time.strftime("%T"), "GET", self.path)
        if self.path == feed:
            data = json.dumps([payload("v9.9.9-beta.1", True), payload(tag), payload("bloom-v0.1.0")]).encode()
        elif self.path.startswith(root):
            data = files.get(self.path[len(root):])
        else:
            data = None
        self.send_response(200 if data else 404)
        self.send_header("Content-Length", str(len(data or b"")))
        self.send_header("Content-Type","application/json" if self.path == feed else "application/octet-stream")
        self.end_headers()
        if data:
            self.wfile.write(data)
    def log_message(self, *args):
        pass

def api(path, body=None):
    global cookie
    c = http.client.HTTPConnection("127.0.0.1", 8090, timeout=30)
    c.request("POST" if body is not None else "GET", "/api/"+path,
              None if body is None else json.dumps(body),
              {"Content-Type":"application/json","Cookie":cookie,"Origin":"http://127.0.0.1:8090"})
    r = c.getresponse()
    content = r.read()
    c.close()
    if r.getheader("set-cookie"):
        cookie = r.getheader("set-cookie").split(";")[0]
    assert r.status in (200, 204), (path, r.status, content[:300])
    return json.loads(content) if content else None

def login(v):
    global cookie
    cookie = ""
    for _ in range(150):
        try:
            session = api("session")
            break
        except ConnectionRefusedError:
            time.sleep(.1)
    else:
        raise RuntimeError("No API")
    assert session["version"] == v and session["passwordRequired"], session
    api("login", {"password": secret})
    assert api("diagnostics")["version"] == v
    prefs = api("settings")
    for k, expected in settings.items():
        assert prefs[k] == expected
    state = api("update")
    assert state["current"] == v and state["autoUpdate"] == auto
    print(time.strftime("%T"), "Bloom", v, "settings OK")
    return state

server = http.server.ThreadingHTTPServer(("127.0.0.1", 19090), Github)
threading.Thread(target=server.serve_forever, daemon=True).start()
subprocess.run([binfile, "passwd"], input=(secret+"\n"+secret+"\n").encode(), check=True,
               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
proc = subprocess.Popen([binfile, "daemon"], stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL)
Path("/tmp/daemon.pid").write_text(str(proc.pid))
try:
    if rollback:
        login(previous)
        restore = marker.with_name("restore.sh")
        restore.write_text("#!/bin/sh\n# previous release\n")
        original = {p: p.read_bytes() for p in (init, restore, marker, conf / "panel-password")}
        Path("/tmp/fail-once").touch()
        run = subprocess.Popen(["sh", release / "install.sh", "--local", package, "-y"])
        # Reap the original daemon while the installer tests the failed start.
        proc.wait(timeout=45)
        assert run.wait(timeout=110) != 0
        assert Path("/tmp/failed-version").read_text().split()[1] == version
        assert binfile.read_bytes() == client and marker.read_text().strip() == previous
        for path, content in original.items():
            assert path.read_bytes() == content, path
        assert not (conf / "new-only").exists()
        assert not (marker.parent / "route-bin").exists()
        assert not Path("/etc/rc.d/S18bloom").is_symlink()
        assert not Path("/etc/hotplug.d/iface/90-bloom").exists()
        assert not list(Path("/tmp").glob("bloom-rollback.*"))
        assert not list(Path("/etc").glob("bloom.rollback.*"))
        login(previous)
        subprocess.run([binfile, "health"], check=True, timeout=15)
        print("Recovered previous files, init script, password and settings after a failed start", previous)
        sys.exit(0)
    if auto:
        print(time.strftime("%T"), "waiting for scheduled update, no active panel sessions")
    else:
        login(previous)
        check = api("update/check", {})
        assert check["available"] and check["latest"]["tag"] == tag, check
        started = api("update/install", {})
        assert started["installing"]["from"] == previous, started
    deadline = time.monotonic() + (1500 if auto else 75)
    state_file = conf / "update-state.json"
    while time.monotonic() < deadline:
        proc.poll()
        if proc.returncode is None and state_file.is_file() and json.loads(state_file.read_text()).get("result"):
            break
        if marker.is_file() and marker.read_text().strip() == version:
            break
        time.sleep(.25 if not auto or len(requests)>1 else 3)
    assert marker.is_file() and marker.read_text().strip() == version, "Installation did not complete"
    assert binfile.read_bytes() == actual
    # The scheduler refreshes the release list again just before installation.
    lookups = [feed, feed] if auto else [feed]
    assert requests == lookups + [root+"install.sh", root+"SHA256SUMS", root+package.name], requests
    final = login(version)
    for _ in range(90):
        if not final["installing"]:
            break
        time.sleep(1)
        final = api("update")
    print(time.strftime("%T"), "status after restart",final["result"])
    assert not final["available"] and not final["installing"]
    assert final["result"]["ok"] and final["result"]["auto"] == auto
    assert final["result"]["version"] == version and final["result"]["from"] == previous
    assert final["latest"]["tag"] == tag
    assert final["latest"]["url"] == f"https://github.com/{repo}/releases/tag/{tag}"
    print("Update, restart and preserved settings verified", previous, "->", version, "auto", auto)
except Exception:
    for log in ["bloom-update/output.log", "bloom-install.log", "daemon.log", "/etc/bloom/update-state.json"]:
        p = Path(log)
        if p.is_file():
            print(log, p.read_text(errors="replace")[-1400:])
    raise
finally:
    server.shutdown()
    if proc.poll() is None:
        proc.terminate()
