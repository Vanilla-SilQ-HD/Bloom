"""Limited /opt compatibility check: isolated Linux + qemu-user, not KeeneticOS."""

import hashlib
import http.client
import json
import os
import secrets
import socket
import subprocess
import sys
import tarfile
import time
from pathlib import Path

sha = lambda b: hashlib.sha256(b).hexdigest()
archs = {"mipsel": "mipsel-3.4", "mips": "mips-3.4", "aarch64": "aarch64-3.10"}
if (
    __name__ == "__main__"
    and len(sys.argv) == 2
    and sys.argv[1] in archs
    and str(Path(__file__)) == "/check.py"
):
    a = sys.argv[1]
    if not __debug__:
        raise RuntimeError("Assertions required")
    assert Path.cwd() == Path("/tmp") and Path("/proc/1").exists()
    assert {
        l.split(":")[0].strip() for l in Path("/proc/net/dev").read_text().splitlines()[2:]
    } == {"lo"}
    assert not Path("/etc/openwrt_release").exists()
    for f in (
        "/opt/bin",
        "/opt/etc/bloom",
        "/opt/etc/init.d",
        "/opt/etc/ndm/netfilter.d",
        "/opt/share/bloom",
        "/opt/sbin",
        "/opt/var/run",
        "/opt/var/log",
        "/opt/tmp",
        "/tmp/tools",
    ):
        Path(f).mkdir(parents=True, exist_ok=True)

    def write(path, stuff, mode=0o755):
        p = Path(path)
        p.write_bytes(stuff if isinstance(stuff, bytes) else stuff.encode())
        p.chmod(mode)

    write(
        "/opt/bin/opkg",
        '#!/bin/sh\ncase "$1" in print-architecture) echo "arch all 1";echo "arch '
        + archs[a]
        + ' 100";; *) exit 1;; esac\n',
    )
    write("/tmp/tools/df", '#!/bin/sh\necho "disk 100000 59000 41000 59% /"\n')
    current = Path("/version").read_text().strip()
    pkg = f"/release/bloom-{a}-fork-{current}.tar.gz"
    run = subprocess.run(
        ["/bin/sh", "/release/install.sh", "--dry-run", "--local", pkg],
        stdout=subprocess.PIPE,
        stderr=subprocess.STDOUT,
        text=True,
        timeout=27,
        check=False,
    )
    assert (
        run.returncode == 0
        and "Проверка (--dry-run) прошла" in run.stdout
        and "Entware" in run.stdout
    ), run.stdout[-850:]
    assert not Path("/opt/sbin/bloom").exists()
    print(
        "PASS",
        a,
        "Entware metadata dry-run with simulated opkg and low disk, no target executed by installer",
    )
    Path("/tmp/tools/df").unlink()
    control = "/opt/etc/init.d/S99bloom"
    hook = "/opt/etc/ndm/netfilter.d/90-bloom.sh"
    wan = "/opt/etc/ndm/wan.d/90-bloom.sh"
    Path(wan).parent.mkdir()
    with tarfile.open(pkg) as f:

        def read(name):
            return f.extractfile(name).read()

        write(control, read("usr/share/bloom/entware/S99bloom"))
        write(hook, read("usr/share/bloom/entware/netfilter.sh"))
        write(wan, read("usr/share/bloom/entware/wan.sh"))
        write("/opt/share/bloom/bloom", read("usr/bin/bloom"))
        for fn in ("geoip.dat", "geosite.dat", "arch", "restore.sh", "uninstall.sh"):
            if "usr/share/bloom/" + fn in f.getnames():
                write("/opt/share/bloom/" + fn, read("usr/share/bloom/" + fn))
    write("/opt/sbin/bloom", '#!/bin/sh\nexec /qemu /opt/share/bloom/bloom "$@"\n')
    write("/opt/share/bloom/fork-version", current + "\n", 0o644)
    write(
        "/opt/etc/bloom/settings.json",
        json.dumps({"language": "en", "autoUpdate": False, "autoConnect": False}),
        0o600,
    )

    def cmd(*args, env=None):
        p = subprocess.run(args, text=True, capture_output=True, env=env, timeout=35, check=False)
        assert p.returncode == 0, (
            args[0],
            args[1:] if args[0] == control else "",
            p.returncode,
            p.stdout[-150:],
            p.stderr[-140:],
        )
        return p.stdout.strip()

    version = cmd("/opt/sbin/bloom", "version")
    assert version.startswith("bloom " + current), version
    password = secrets.token_urlsafe(24)
    subprocess.run(
        ["/opt/sbin/bloom", "passwd"],
        input=(password + "\n" + password + "\n").encode(),
        check=True,
        timeout=20,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    assert Path("/opt/etc/bloom/panel-password").is_file(), "No password saved in /opt/etc/bloom"

    port = 8090

    def session(lang="en"):
        for _ in range(90):
            conn = http.client.HTTPConnection("127.0.0.1", port, timeout=4)
            try:
                conn.request("GET", "/api/session")
                r = conn.getresponse()
                s = json.loads(r.read())
                assert r.status == 200 and s["language"] == lang and s["version"] == current
                assert s["passwordRequired"] and not s["authenticated"]
                return
            except (ConnectionError, TimeoutError):
                time.sleep(0.13)
            finally:
                conn.close()
        raise TimeoutError("No valid session from /opt service")

    def check_settings(lang, change=False):
        auth = ""

        def api(method, path, changes=None):
            nonlocal auth
            c = http.client.HTTPConnection("127.0.0.1", port, timeout=10)
            c.request(
                method,
                "/api/" + path,
                body=json.dumps(changes) if changes is not None else None,
                headers={
                    "Origin": f"http://127.0.0.1:{port}",
                    "Content-Type": "application/json",
                    "Cookie": auth,
                },
            )
            r = c.getresponse()
            body = r.read()
            auth = (r.getheader("set-cookie") or auth).split(";")[0]
            c.close()
            assert r.status in (200, 204), (method, path, r.status)
            return json.loads(body) if body else {}

        api("POST", "login", {"password": password})
        assert auth and api("GET", "session")["authenticated"]
        settings = api("GET", "settings")
        assert settings["language"] == lang and not settings["autoUpdate"]
        assert api("GET", "update")["current"] == current
        if change:
            target = "ru" if lang == "en" else "en"
            api("PUT", "settings", {"language": target})
            assert api("GET", "settings")["language"] == target
            assert (
                json.loads(Path("/opt/etc/bloom/settings.json").read_text())["language"] == target
            )

    pidpath = Path("/opt/var/run/bloom-daemon.pid")
    try:
        cmd(control, "start")
        assert cmd(control, "status") == "running"
        session()
        pid = int(pidpath.read_text())
        assert b"bloom\0daemon" in Path(f"/proc/{pid}/cmdline").read_bytes()
        print(
            "PASS",
            a,
            "S99bloom started real daemon under qemu; password, version, en and /api/session via loopback",
        )
        for table in ("mangle", "filter", "nat"):
            cmd(hook, env={**os.environ, "type": "iptables", "table": table})
            time.sleep(0.26)
            session()
            assert pidpath.read_text().strip() == str(pid)
        cmd(wan, "stop")
        cmd(wan, "start")
        cmd(wan, "hook")
        cmd(control, "reload")
        time.sleep(1)
        session()
        assert cmd(control, "status") == "running" and pidpath.read_text().strip() == str(pid)
        print("PASS", a, "same VPN-off daemon after synthetic netfilter events and service reload")
        check_settings("en", True)
        print("PASS", a, "logged in and saved RU via the settings API in /opt")
    except BaseException:
        log = Path("/opt/var/log/bloom.log")
        if log.exists():
            print("Startup notices", log.read_text()[-450:].replace(password, "<redacted>"))
        raise
    finally:
        cmd(control, "stop")
    # QEMU precedes the guest command on the host. The helper matches the
    # PID file but its all_daemons() process-name scan cannot wait for QEMU.
    start = time.monotonic()
    process = Path(f"/proc/{pid}")
    immediately = process.exists()
    states = set()
    while process.exists() and time.monotonic() - start < 10:
        try:
            states.add((process / "stat").read_text().split(") ")[1].split(" ")[0])
        except (FileNotFoundError, ProcessLookupError):
            break
        time.sleep(0.05)
    print(
        "After stop",
        a,
        "initial PID present",
        immediately,
        "states",
        sorted(states),
        "exit in",
        round(time.monotonic() - start, 2),
        "s",
        "pidfile",
        pidpath.exists(),
    )
    assert not pidpath.exists() and not process.exists()
    assert (
        subprocess.run([control, "status"], capture_output=True, timeout=4, check=False).returncode
        == 1
    )
    with socket.socket() as stopped:
        stopped.settimeout(1)
        assert stopped.connect_ex(("127.0.0.1", 8090)) == 111
    print("PASS", a, "S99bloom stopped, no listener")
    other = socket.socket()
    other.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    other.bind(("127.0.0.1", 8090))
    other.listen()
    port = 8091
    try:
        cmd(control, "start")
        session("ru")
        assert int(Path("/tmp/bloom-panel-port").read_text().split()[0]) == port
        assert other.getsockname()[1] == 8090
        print("PASS", a, "existing listener kept port 8090, dashboard opened on 8091")
        assert int(pidpath.read_text()) != pid
        check_settings("ru", True)
        session("en")
        print("PASS", a, "new daemon, password and RU persisted, saved EN again")
    finally:
        cmd(control, "stop")
        other.close()
    assert not pidpath.exists()
    print("PASS", a, "second stop")
elif __name__ == "__main__":
    if not __debug__:
        raise SystemExit("Run python3 without -O")
    if len(sys.argv) != 2:
        raise SystemExit("Usage: python3 ui/tests/entware_qemu.py /path/to/qemu/binaries")
    root = Path(__file__).resolve().parents[1]
    out = root / "outputs/release"
    emulators = Path(sys.argv[1]).resolve()
    ver = root.parent / "VERSION"
    current = ver.read_text().strip()
    expected = {
        f: v
        for v, f in (s.split("  ", 1) for s in (out / "SHA256SUMS").read_text("ascii").splitlines())
    }
    assert len(expected) == 7
    assert sha((out / "install.sh").read_bytes()) == expected["install.sh"]
    rc = []
    for a in archs:
        pkg = out / f"bloom-{a}-fork-{current}.tar.gz"
        assert sha(pkg.read_bytes()) == expected[pkg.name]
        qemu = next(
            (
                emulators / ("qemu-" + a + suffix)
                for suffix in ("-static", "")
                if (emulators / ("qemu-" + a + suffix)).is_file()
            ),
            None,
        )
        assert qemu, f"No QEMU for {a} under {emulators}"
        run = subprocess.run(
            [
                "timeout",
                "-k",
                "5",
                "94",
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
                "--ro-bind",
                "/etc/alternatives",
                "/etc/alternatives",
                "--dev",
                "/dev",
                "--proc",
                "/proc",
                "--tmpfs",
                "/tmp",
                "--tmpfs",
                "/opt",
                "--dir",
                "/sys",
                "--dir",
                "/root",
                "--dir",
                "/var",
                "--dir",
                "/run",
                "--ro-bind",
                str(out),
                "/release",
                "--ro-bind",
                str(Path(__file__).resolve()),
                "/check.py",
                "--ro-bind",
                str(qemu),
                "/qemu",
                "--ro-bind",
                str(ver),
                "/version",
                "--clearenv",
                "--setenv",
                "HOME",
                "/root",
                "--setenv",
                "PATH",
                "/tmp/tools:/usr/bin:/usr/sbin:/bin:/sbin",
                "--chdir",
                "/tmp",
                "--",
                "/usr/bin/python3",
                "-Bu",
                "/check.py",
                a,
            ],
            check=False,
        )
        print("RESULT", a, run.returncode)
        rc.append(run.returncode)
    assert rc == [0, 0, 0], rc
