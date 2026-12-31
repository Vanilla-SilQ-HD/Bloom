"""A VLESS endpoint with a disposable identity and a same-name replacement certificate."""
import hashlib
from pathlib import Path
import socketserver
import ssl
import subprocess
import tempfile
import threading

import traffic

HOST = "gateway.test"
PORT = 9443
accepted = threading.Event()
rejected = threading.Event()
seen_name = threading.Event()
peer = None


def identity():
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)

    def verify_sni(sock, name, ctx):
        if name != HOST:
            return ssl.ALERT_DESCRIPTION_UNRECOGNIZED_NAME
        seen_name.set()

    context.set_servername_callback(verify_sni)
    with tempfile.TemporaryDirectory() as folder:
        subprocess.run(["openssl", "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-days", "1",
                        "-subj", "/CN=" + HOST, "-addext", "subjectAltName=DNS:" + HOST,
                        "-addext", "basicConstraints=critical,CA:FALSE", "-addext", "extendedKeyUsage=serverAuth",
                        "-keyout", "key", "-out", "cert"], cwd=folder, capture_output=True, check=True, timeout=30)
        cert = Path(folder) / "cert"
        context.load_cert_chain(cert, Path(folder) / "key")
        digest = hashlib.sha256(ssl.PEM_cert_to_DER_cert(cert.read_text("ascii"))).hexdigest()
    return context, digest


class SecureEndpoint(traffic.Endpoint):
    def handle(self):
        self.request.settimeout(5)
        try:
            with self.server.context.wrap_socket(self.request, server_side=True) as conn:
                accepted.set()
                self.request = conn
                super().handle()
        except ssl.SSLError as exc:
            if "ALERT" in (exc.reason or "") and seen_name.is_set():
                rejected.set()
        except OSError:
            pass


def start():
    global peer
    peer = socketserver.ThreadingTCPServer((traffic.TUNNEL, PORT), SecureEndpoint)
    peer.trusted, peer.digest = identity()
    peer.context, other = identity()
    assert peer.digest != other
    traffic.serve(peer)


def link():
    return (f"vless://{traffic.ID}@{HOST}:{PORT}?encryption=none&security=tls&sni={HOST}"
            f"&type=tcp&pinSHA256={peer.digest}#TLS")


def present_trusted():
    accepted.clear()
    seen_name.clear()
    peer.context = peer.trusted
