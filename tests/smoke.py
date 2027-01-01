"""Run a private dashboard with no engine and exercise the embedded UI and API."""

import argparse
import http.client
import json
import os
import socket
import subprocess
import threading
import uuid
from pathlib import Path

DIST = Path(__file__).resolve().parents[1] / "dist"


def exercise(name, emulator=None):
    cmd = [str(emulator)] if emulator else []
    cmd.append(str(DIST / ("bloom-next-" + name)))
    with socket.socket() as a, socket.socket() as b:
        a.bind(("127.0.0.1", 0))
        b.bind(("127.0.0.1", 0))
        port, socks = a.getsockname()[1], b.getsockname()[1]
    cmd.extend(["-port", str(port), "-socks", str(socks)])
    url = f"http://127.0.0.1:{port}"
    session = ""
    uid = str(uuid.uuid4())

    def request(method, path, status, data=None):
        h = {"Content-Type": "application/json", "Origin": url}
        if session:
            h["Authorization"] = "Bearer " + session
        c = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
        try:
            c.request(method, path, None if data is None else json.dumps(data), h)
            resp = c.getresponse()
            raw = resp.read().decode()
            assert resp.status == status and uid not in raw and key not in raw, (
                name,
                path,
                resp.status,
            )
            return json.loads(raw) if path.startswith("/api/") else raw
        finally:
            c.close()

    with subprocess.Popen(cmd, stdout=subprocess.PIPE, text=True) as service:
        deadline = threading.Timer(18, service.kill)
        deadline.start()
        try:
            assert url in service.stdout.readline()
            key = service.stdout.readline().strip().split()[-1]
            assert len(key) == 32
            assert 'id="login"' in request("GET", "/", 200)
            assert "Вход в Bloom" in request("GET", "/app.js", 200)
            request("GET", "/api/state", 401)
            session = request("POST", "/api/login", 200, {"key": key})["session"]
            link = f"vless://{uid}@gateway.test:443?security=tls&type=tcp#Demo"
            state = request("POST", "/api/profile", 200, {"link": link})
            assert not state["engine"] and state["profile"]["name"] == "Demo"
            assert "gateway" not in state and not state["persistent"]
            original = state["profile"]["key"]
            assert not state["monitor"]["wanted"] and not any(state["options"].values())
            rule = {"kind": "domain", "target": "example.org", "action": "block"}
            assert request("POST", "/api/rules", 200, {"rules": [rule]})["rules"] == [
                rule
            ]
            assert (
                request("POST", "/api/rules", 409, {"rules": [rule, rule]})["error"]
                == "duplicate_rule"
            )
            assert (
                request("POST", "/api/options", 409, {"options": {"restore": True}})[
                    "error"
                ]
                == "need_state"
            )
            assert request("GET", "/api/state", 200)["rules"] == [rule]
            reality = (
                f"vless://{uid}@edge.test:443?security=reality&sni=site.test&sid=aa"
                "&pbk=KQpbt6A1Zguxnq6a-7FaSE7VnBX-1H4_ubEKtsneH1w#Preview"
            )
            group = request("POST", "/api/import", 200, {"link": link + "\n" + reality})
            assert group["changed"] == {
                "added": 1,
                "skipped": 1,
                "reasons": {"duplicate": 1},
            }
            assert group["profile"]["security"] == "reality"
            state = request("POST", "/api/select", 200, {"id": original})
            assert state["profile"]["name"] == "Demo" and len(state["servers"]) == 2
            variants = [
                link.replace("type=tcp", "type=" + network)
                for network in (
                    "ws&path=%2Fsecret-path",
                    "httpupgrade&host=secret-host.test",
                    "grpc&serviceName=secret-service",
                    "xhttp&mode=stream-up",
                    "bad",
                )
            ]
            result = request("POST", "/api/import", 200, {"link": "\n".join(variants)})
            assert result["changed"] == {
                "added": 4,
                "skipped": 1,
                "reasons": {"transport": 1},
            }
            assert [s["transport"] for s in result["servers"]] == [
                "tcp",
                "tcp",
                "ws",
                "httpupgrade",
                "grpc",
                "xhttp",
            ]
            assert "secret-" not in json.dumps(result)
            assert (
                request("POST", "/api/subscribe", 409, {"link": "https://127.0.0.1/"})[
                    "error"
                ]
                == "invalid_url"
            )
            assert request("POST", "/api/connect", 409, {})["error"] == "no_engine"
            request("POST", "/api/logout", 200, {})
            request("GET", "/api/state", 401)
        finally:
            service.terminate()
            service.wait(timeout=6)
            deadline.cancel()
        if os.name != "nt":
            assert service.returncode == 0
    print(name, "passed")


if __name__ == "__main__":
    if not __debug__:
        raise RuntimeError("Run without -O")
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("--qemu-dir", type=Path)
    folder = args.parse_args().qemu_dir
    if os.name == "nt":
        exercise("windows-x86_64.exe")
    else:
        exercise("linux-x86_64")
        if folder:
            for cpu in ("aarch64", "mipsel", "mips", "arm", "riscv64"):
                qemu = folder / ("qemu-" + cpu + "-static")
                if not qemu.exists():
                    qemu = folder / ("qemu-" + cpu)
                exercise("linux-" + ("armv7" if cpu == "arm" else cpu), qemu)
