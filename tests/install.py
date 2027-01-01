"""Verify the offline installer only in disposable Bubblewrap roots."""

import hashlib
import http.client
import json
import os
import socket
import subprocess
import sys
import time
import uuid
from pathlib import Path


def sandbox():
    repo = Path(__file__).resolve().parents[1]
    engine = Path(os.environ["BLOOM_TEST_XRAY"]).resolve()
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


def exercise(platform):
    assert __debug__ and Path(__file__) == Path("/check.py") and os.geteuid() == 0
    assert socket.if_nameindex() == [(1, "lo")] and Path.cwd() == Path("/tmp")
    assert not list(Path("/etc").iterdir()) and not list(Path("/opt").iterdir())
    entware = platform == "entware"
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
    installer(*legacy)
    installer(*legacy, fail=True)
    installer("--install", *options)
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
    original = init.read_bytes()
    init.write_bytes(original + b"\n# modified\n")
    installer("--uninstall", fail=True)
    assert binary.exists()
    init.write_bytes(original)
    installer("--uninstall")
    assert not binary.exists() and not init.exists()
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
