"""Fetch pinned, public test inputs before entering the isolated test network."""
from pathlib import Path
import argparse
import hashlib
import time
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parents[1] / "outputs" / "fixtures"
PREVIOUS = "0.2.0"
RELEASE = f"https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v{PREVIOUS}/"
OPENWRT = "https://downloads.openwrt.org/releases/24.10.2/targets/x86/64/"
MODULES = OPENWRT + "kmods/6.6.93-1-1745ebad77278f5cdc8330d17a3f43d6/"
IMAGE = "openwrt-24.10.2-x86-64-generic-ext4-combined.img.gz"
PREVIOUS_FILES = {
    f"bloom-x86_64-fork-{PREVIOUS}.tar.gz": "474252c1801f39c3b4b9963ee178c3ce99b3724f8d1945f07b06c3e6ae1186d0",
    "install.sh": "6eed88ed62ffc2249e5c0991977f7236c791056b36591a3b6db9731690a06902",
    "SHA256SUMS": "a657486eb8869b29f1a38d25f58047b47799fe8d300351799c2970996cc6d973",
}
ROUTER_FILES = {
    IMAGE: "e6c906efee992a2c7a2029a1c8ba688933066da92251696734fe70dbad17696d",
    "kmod-nf-socket_6.6.93-r1_x86_64.ipk": "7e16fa8a5ca2fe0e37ee89fc94a78c4b769f79a78527078d2faecf38d2fa5e18",
    "kmod-nf-tproxy_6.6.93-r1_x86_64.ipk": "b9dfe0f4919f3b71fa031e047d1ebd6453e64902b8f012418fbd786952019d6a",
    "kmod-nft-socket_6.6.93-r1_x86_64.ipk": "c9d1d15729ebe20a9faf01451c865e90a9eadd914417a1a8340e8c06ae90ebe5",
    "kmod-nft-tproxy_6.6.93-r1_x86_64.ipk": "77f91c9f202bc5cb9a9601fc7d1dde13c755ccde8b76b00715cbffcaa966c7d7",
}


def stage(router=False, offline=False):
    for group, files in [("previous", PREVIOUS_FILES), ("openwrt", ROUTER_FILES if router else {})]:
        folder = ROOT / group
        for name, digest in files.items():
            dest = folder / name
            if dest.exists() or offline:
                data = dest.read_bytes()
            else:
                base = RELEASE if group == "previous" else (OPENWRT if name == IMAGE else MODULES)
                for attempt in range(3):
                    try:
                        with urlopen(base + name, timeout=90) as response:
                            data = response.read(20_000_000)
                        break
                    except OSError:
                        if attempt == 2:
                            raise
                        time.sleep(2**attempt)
            if hashlib.sha256(data).hexdigest() != digest:
                raise ValueError(f"SHA-256 mismatch for {name}")
            if not dest.exists():
                folder.mkdir(parents=True, exist_ok=True)
                dest.write_bytes(data)
            print("Verified", name, flush=True)


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--router", action="store_true", help="also stage OpenWrt and four kernel modules")
    cli.add_argument("--offline", action="store_true", help="verify locally staged files only")
    stage(**vars(cli.parse_args()))
