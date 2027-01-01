"""Verify the offline installer only in disposable Bubblewrap roots."""

import hashlib
import http.client
import http.server
import json
import os
import socket
import ssl
import subprocess
import sys
import threading
import time
import uuid
from pathlib import Path


def sandbox():
    repo = Path(__file__).resolve().parents[1]
    engine = Path(os.environ["BLOOM_TEST_XRAY"]).resolve()
    fixtures = []
    for var, name in (
        ("BLOOM_TEST_BUNDLE", "/fixture.zip"),
        ("BLOOM_TEST_UPGRADE", "/upgrade"),
    ):
        if var in os.environ:
            fixtures.extend(["--ro-bind", str(Path(os.environ[var]).resolve()), name])
    for platform in ("entware", "openwrt"):
        subprocess.run(
            [
                "bwrap",
                "--unshare-all",
                "--die-with-parent",
                "--new-session",
                "--uid",
                "0",
                "--gid",
                "0",
                "--cap-add",
                "CAP_NET_BIND_SERVICE",
                "--ro-bind",
                "/usr",
                "/usr",
                "--ro-bind",
                "/usr/bin",
                "/bin",
                "--ro-bind",
                "/usr/sbin",
                "/sbin",
                "--tmpfs",
                "/usr/bin",
                "--ro-bind",
                str(Path("/usr/bin/awk").resolve()),
                "/usr/bin/awk",
                "--symlink",
                "usr/lib",
                "/lib",
                "--symlink",
                "usr/lib64",
                "/lib64",
                "--proc",
                "/proc",
                "--dev",
                "/dev",
                "--tmpfs",
                "/opt",
                "--tmpfs",
                "/etc",
                "--tmpfs",
                "/tmp",
                "--dir",
                "/run",
                "--dir",
                "/var",
                "--dir",
                "/root",
                "--ro-bind",
                str(engine),
                "/engine",
                "--ro-bind",
                str(repo / "dist/bloom-next-linux-x86_64"),
                "/app",
                "--ro-bind",
                str(repo / "install-next.sh"),
                "/install.sh",
                "--ro-bind",
                str(Path(__file__).resolve()),
                "/check.py",
                *fixtures,
                "--clearenv",
                "--setenv",
                "HOME",
                "/root",
                "--setenv",
                "PATH",
                "/usr/bin:/usr/sbin:/bin:/sbin",
                "--chdir",
                "/tmp",
                "--",
                "/bin/python3",
                "-Bu",
                "/check.py",
                platform,
            ],
            timeout=65,
            check=True,
        )


def release_server():
    # Everything below runs inside the isolated test root with loopback only.
    # Use the normal downloader, trust checks and archive parser unchanged.
    names = ("api.github.com", "github.com", "release-assets.githubusercontent.com")
    Path("/etc/hosts").write_text("127.0.0.1 localhost " + " ".join(names) + "\n")
    roots = Path("/etc/ssl/certs")
    roots.mkdir(parents=True)
    cert = roots / "test.pem"
    config = Path("/tmp/openssl.cnf")
    config.write_text("[req]\ndistinguished_name=dn\n[dn]\n")
    subprocess.run(
        [
            "openssl",
            "req",
            "-config",
            str(config),
            "-newkey",
            "rsa:2048",
            "-nodes",
            "-x509",
            "-days",
            "1",
            "-subj",
            "/CN=fixture",
            "-addext",
            "subjectAltName=" + ",".join("DNS:" + name for name in names),
            "-keyout",
            "/tmp/test.key",
            "-out",
            str(cert),
        ],
        capture_output=True,
        check=True,
    )
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.load_cert_chain(cert, "/tmp/test.key")
    next_app = Path("/upgrade").read_bytes()
    repo = "Vanilla-SilQ-HD/Bloom"
    name = "bloom-next-linux-x86_64"
    path = f"/{repo}/releases/download/v99.0.0/{name}"
    asset = {
        "name": name,
        "state": "uploaded",
        "size": len(next_app),
        "browser_download_url": "https://github.com" + path,
        "digest": "sha256:" + hashlib.sha256(next_app).hexdigest(),
    }

    class Handler(http.server.BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def do_GET(self):
            route = (self.headers["Host"], self.path)
            if route == (names[0], f"/repos/{repo}/releases/latest"):
                data = json.dumps(
                    {
                        "tag_name": "v99.0.0",
                        "draft": False,
                        "prerelease": False,
                        "assets": [asset],
                    }
                ).encode()
            elif route == (names[1], path):
                data = (
                    next_app
                    if self.server.valid
                    else next_app[:-1] + bytes([next_app[-1] ^ 1])
                )
            elif route == (
                names[1],
                "/XTLS/Xray-core/releases/download/v26.12.31/Xray-linux-64.zip",
            ):
                self.send_response(302)
                self.send_header("Location", "https://" + names[2] + "/engine.zip")
                self.end_headers()
                return
            elif route == (names[2], "/engine.zip"):
                data = Path("/fixture.zip").read_bytes()
            else:
                self.send_error(404)
                return
            self.send_response(200)
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

    server = http.server.ThreadingHTTPServer(("127.0.0.1", 443), Handler)
    server.socket = context.wrap_socket(server.socket, server_side=True)
    server.valid = False
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


def exercise(platform):
    assert __debug__ and Path(__file__) == Path("/check.py") and os.geteuid() == 0
    assert socket.if_nameindex() == [(1, "lo")] and Path.cwd() == Path("/tmp")
    assert not list(Path("/etc").iterdir()) and not list(Path("/opt").iterdir())
    entware = platform == "entware"
    service_test = (
        entware and Path("/fixture.zip").exists() and Path("/upgrade").exists()
    )
    if service_test:
        server = release_server()
    root = Path("/opt" if entware else "/")
    state = root / "etc/bloom-next"
    init = root / ("etc/init.d/S99bloom-next" if entware else "etc/init.d/bloom-next")
    binary = root / ("sbin/bloom-next" if entware else "usr/bin/bloom-next")
    old = root / "etc/bloom"
    for d in (old, init.parent, binary.parent, Path("/dist")):
        d.mkdir(parents=True, exist_ok=True)
    if entware:
        opkg = Path("/opt/bin/opkg")
        opkg.parent.mkdir()
        opkg.write_text("#!/bin/sh\necho 'arch all 100'\necho 'arch x64-3.2 160'\n")
        opkg.chmod(0o755)
    else:
        Path("/etc/openwrt_release").write_text("DISTRIB_ARCH='x86_64'\n")
        # A small rc.common test double, only for the procd argument contract.
        Path("/etc/rc.common").write_text("""#!/bin/sh
procd_open_instance(){ :; }
procd_set_param(){
 case "$1" in
 command) shift; "$@" </dev/null >/dev/null 2>&1 & ;;
 esac
}
procd_close_instance(){ :; }
. "$1"
test "$USE_PROCD" = 1 || exit 1
case "$2" in
 start) start_service ;;
 stop) if [ -f /etc/bloom-next/service.pid ]; then kill -TERM "$(cat /etc/bloom-next/service.pid)"; fi ;;
 enable) touch /tmp/enabled ;;
 disable) rm -f /tmp/enabled ;;
 *) exit 1;;
esac
""")
    name = "bloom-next-linux-x86_64"
    app = Path("/dist") / name
    data = Path("/app").read_bytes()
    app.write_bytes(data)
    app.chmod(0o755)
    digest = hashlib.sha256(data).hexdigest()
    manifest = Path("/dist/SHA256SUMS")
    manifest.write_text("0" * 64 + "  " + name + "\n")

    def installer(*args, fail=False):
        p = subprocess.run(
            ["/bin/sh", "/install.sh", *args],
            check=False,
            capture_output=True,
            text=True,
            timeout=44,
        )
        assert bool(p.returncode) == fail, (
            platform,
            args[0],
            p.returncode,
            p.stderr[:175],
        )
        assert "Access key" not in p.stdout + p.stderr

    options = ["-xray", "/engine"]
    if entware:
        # Use a harmless shell fixture to identify which executable the
        # launcher would run. smoke.py runs the real binaries in QEMU.
        original_opkg = opkg.read_text()
        for arch, suffix in (
            ("mipsel-3.4", "mipsel"),
            ("mips-3.4", "mips"),
            ("aarch64-3.10", "aarch64"),
            ("armv7-3.2", "armv7"),
        ):
            opkg.write_text(
                f"#!/bin/sh\necho 'arch all 100'\necho 'arch {arch} 160'\necho 'arch generic 1'\n"
            )
            variant = app.with_name("bloom-next-linux-" + suffix)
            variant.write_text(
                '#!/bin/sh\ntest "$1" = --install && test "$2" = --dry-run\n'
            )
            variant.chmod(0o755)
            manifest.write_text(
                hashlib.sha256(variant.read_bytes()).hexdigest()
                + "  "
                + variant.name
                + "\n"
            )
            installer("--dry-run")
            variant.unlink()
        opkg.write_text("#!/bin/sh\necho 'arch armv5-3.2 160'\n")
        installer("--dry-run", fail=True)
        opkg.write_text(original_opkg)
        manifest.write_text("0" * 64 + "  " + name + "\n")
    installer("--install", *options, fail=True)
    assert not binary.exists() and not state.exists()
    manifest.write_text(digest + "  " + name + "\n")
    installer("--dry-run", *options)
    assert not binary.exists() and not state.exists()
    old_data = old / "subscriptions.json"
    ident = str(uuid.uuid4())
    link = "vless://" + ident + "@127.0.0.1:28443?security=tls&sni=site.test#Lab"
    sample = json.dumps(
        [{"kind": "single", "id": "example", "servers": [{"rawLink": link}]}]
    )
    old_data.write_text(sample)
    legacy = ["--migrate", str(old), "-state", str(state)]
    installer(*legacy, "--dry-run")
    assert not state.exists()
    if entware:
        # A partial import from an old dashboard export requires separate approval.
        export = old / "original.bloombackup"
        content = (
            b"BLOOMRB1\x00"
            + json.dumps(
                {
                    "app": "0.2.6",
                    "version": 1,
                    "format": "bloom-router-backup",
                    "files": {
                        "subscriptions.json": json.loads(sample),
                        "settings.json": {
                            "killSwitch": False,
                            "localProxy": {"enabled": True},
                            "antiDPI": {"muxEnabled": True},
                            "autoUpdate": True,
                        },
                        "routing.json": {"userDirect": ["bypass.test"]},
                    },
                }
            ).encode()
        )
        export.write_bytes(content)
        legacy[1] = str(export)
        installer(*legacy, "--dry-run")
        installer(*legacy, fail=True)
        assert not state.exists()
        installer(*legacy, "-allow-partial")
        assert export.read_bytes() == content
        assert not json.loads((state / "catalog.json").read_bytes()).get("rules")
    else:
        installer(*legacy)
    installer(*legacy, fail=True)
    if service_test:
        options = []
        installer("--dry-run", "-xray-zip", "/fixture.zip")
        installer("--install", "-xray-zip", "/app", fail=True)
        assert not binary.exists() and not (state / "xray").exists()
    installer("--install", *options)
    if service_test:
        assert (state / "xray").read_bytes() == Path("/engine").read_bytes()
        alias = state / "xray-link"
        alias.symlink_to(state / "xray")
        installer("--install", "-xray", str(alias), fail=True)
        alias.unlink()
        (state / "xray").unlink()
        installer("--install", "-xray-zip", "/fixture.zip")
        assert (state / "xray").read_bytes() == Path("/engine").read_bytes()
        with (state / "xray").open("ab") as f:
            f.write(b"x")
        installer("--install", "-xray", "auto", fail=True)
        assert (state / "xray").stat().st_size == Path("/engine").stat().st_size + 1
        (state / "xray").unlink()
        installer("--install")
        assert (state / "xray").read_bytes() == Path("/engine").read_bytes()
    assert binary.read_bytes() == data and init.is_file()
    assert entware or Path("/tmp/enabled").exists()
    session = ""

    def request(action, **payload):
        nonlocal session
        c = http.client.HTTPConnection("127.0.0.1", 8765, timeout=5)
        try:
            headers = {
                "Origin": "http://127.0.0.1:8765",
                "Content-Type": "application/json",
                "Authorization": "Bearer " + session,
            }
            c.request(
                "GET" if action == "state" else "POST",
                "/api/" + action,
                None if action == "state" else json.dumps(payload),
                headers,
            )
            r = c.getresponse()
            raw = r.read().decode()
            assert r.status == 200 and ident not in raw, (action, r.status)
            return json.loads(raw)
        finally:
            c.close()

    def login():
        nonlocal session
        key = state / "access.key"
        assert key.stat().st_mode & 0o777 == 0o600
        session = request("login", key=key.read_text().strip())["session"]
        s = request("state")
        assert s["profile"]["name"] == "Lab" and s["persistent"]
        return s

    assert not login()["running"]
    assert request("state")["updates"]["managed"]
    assert not request("state")["updates"]["auto"]
    assert request("auto-update", enabled=True, confirm=True)["auto"]
    assert not request("auto-update", enabled=False)["auto"]
    assert request("connect")["running"]
    assert not request("disconnect")["running"]
    first = (state / "access.key").read_bytes()
    installer("--install", *options)
    assert (state / "access.key").read_bytes() != first
    assert not login()["running"]
    if entware:
        with socket.socket() as busy:
            busy.bind(("127.0.0.1", 0))
            busy.listen()
            installer(
                "--install", *options, "-port", str(busy.getsockname()[1]), fail=True
            )
        for _ in range(40):
            if (state / "access.key").exists():
                break
            time.sleep(0.1)
        assert not login()["running"]
    if service_test:
        assert request("check-update")["available"] == "v99.0.0"
        initial = (state / "access.key").read_bytes()
        installer("--update", fail=True)
        assert (
            binary.read_bytes() == data
            and (state / "access.key").read_bytes() == initial
        )
        server.valid = True
        assert (
            request("update", version="v99.0.0", confirm=True)["state"] == "installing"
        )
        for _ in range(150):
            if (state / "access.key").exists() and (
                state / "access.key"
            ).read_bytes() != initial:
                break
            time.sleep(0.1)
        else:
            raise RuntimeError("upgrade timeout")
        assert login()["version"] == "99.0.0"
        assert binary.read_bytes() == Path("/upgrade").read_bytes()
        assert request("check-update")["state"] == "current"
        assert request("connect")["running"]
        assert not request("disconnect")["running"]
        for _ in range(60):
            if not (state / ".installing").exists():
                break
            time.sleep(0.1)
        server.shutdown()
        server.server_close()
        print(
            "Verified Xray download, corrupt update refusal, managed update and version check",
            flush=True,
        )
    original = init.read_bytes()
    init.write_bytes(original + b"\n# modified\n")
    installer("--uninstall", fail=True)
    assert binary.exists()
    init.write_bytes(original)
    installer("--uninstall")
    assert not binary.exists() and not init.exists()
    assert not (state / "xray").exists()
    assert not (state / "access.key").exists() and not (state / "service.pid").exists()
    assert not Path("/tmp/enabled").exists()
    assert old_data.read_text() == sample and (state / "catalog.json").is_file()
    print(
        platform,
        "isolated install, legacy import, service restart and removal passed",
        flush=True,
    )


if __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Run without -O")
    if len(sys.argv) == 1:
        sandbox()
    elif Path(__file__) == Path("/check.py") and sys.argv[1] in ("openwrt", "entware"):
        exercise(sys.argv[1])
    else:
        raise SystemExit("Run without arguments")
