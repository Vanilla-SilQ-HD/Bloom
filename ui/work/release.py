"""Package the verified UI 2 builds for the fork without changing their bytes."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import tempfile

ROOT = Path(__file__).resolve().parents[2]
UI = ROOT / "ui"
OUT = UI / "outputs"
ARCHS = ("aarch64", "armv7", "mips", "mipsel", "riscv64", "x86_64")


def package(tag=None):
    version = (ROOT / "VERSION").read_text(encoding="ascii").strip()
    if not re.fullmatch(r"(?:0|[1-9][0-9]*)(?:\.(?:0|[1-9][0-9]*)){2}", version):
        raise ValueError("VERSION must be a stable MAJOR.MINOR.PATCH")
    if tag is not None and tag != f"bloom-v{version}":
        raise ValueError(f"Expected tag bloom-v{version}, got {tag!r}")

    packages = json.loads((UI / "work/packages.json").read_text(encoding="utf-8"))
    reference = (UI / "reference-sha256.txt").read_text(encoding="ascii").splitlines()
    if set(packages) != set(ARCHS) or len(reference) != len(ARCHS):
        raise ValueError("Expected all six reference packages")

    destination = OUT / "release"
    with tempfile.TemporaryDirectory(dir=OUT) as tmp:
        stage = Path(tmp)
        installer = (ROOT / "install.sh").read_bytes()
        if not installer.startswith(b"#!/bin/sh\n") or b"\r" in installer:
            raise ValueError("install.sh requires LF line endings")
        (stage / "install.sh").write_bytes(installer)
        sums = []
        for arch in ARCHS:
            source = packages[arch]["name"]
            if source != f"bloom-{arch}-0.1.1-ui2.tar.gz":
                raise ValueError(f"Unexpected input for {arch}")
            name = f"bloom-{arch}-fork-{version}.tar.gz"
            path = stage / name
            shutil.copyfile(OUT / source, path)
            digest = hashlib.sha256(path.read_bytes()).hexdigest()
            if f"{digest}  {source}" not in reference:
                raise ValueError(f"Package differs from reference for {arch}")
            sums.append(f"{digest}  {name}")
        sums.append(f"{hashlib.sha256(installer).hexdigest()}  install.sh")
        (stage / "SHA256SUMS").write_bytes(("\n".join(sums) + "\n").encode("ascii"))

        destination.mkdir(exist_ok=True)
        for old in destination.glob("bloom-*-fork-*.tar.gz"):
            old.unlink()
        for path in stage.iterdir():
            path.replace(destination / path.name)
    print(f"Bloom {version} · {len(ARCHS)} packages · {destination}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--tag", help="Require a matching fork release tag")
    package(parser.parse_args().tag)
