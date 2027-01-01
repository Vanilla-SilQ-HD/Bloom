"""Fetch pinned, public test inputs before entering the isolated test network."""
from concurrent.futures import ThreadPoolExecutor
from http.client import HTTPException
from pathlib import Path
import argparse
import hashlib
import os
import time
from urllib.error import HTTPError
from urllib.request import Request, urlopen

ROOT = Path(__file__).resolve().parents[1] / "outputs" / "fixtures"
ARCH = os.getenv("BLOOM_TEST_ARCH", "x86_64")
if ARCH not in ("x86_64", "aarch64"):
    raise ValueError(f"Unknown test architecture: {ARCH}")
PREVIOUS = "0.2.4"
BASELINE = ROOT / ("previous-" + PREVIOUS) / ARCH
RELEASE = f"https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v{PREVIOUS}/"
OPENWRT = "https://downloads.openwrt.org/releases/24.10.2/targets/x86/64/"
MODULES = OPENWRT + "kmods/6.6.93-1-1745ebad77278f5cdc8330d17a3f43d6/"
IMAGE = "openwrt-24.10.2-x86-64-generic-ext4-combined.img.gz"
PREVIOUS_FILES = {
    f"bloom-{ARCH}-fork-{PREVIOUS}.tar.gz": {
        "x86_64": "1427dfc081eea6680e67a0f590afd306430fea08a462f8c7e0bc593a77c12fce",
        "aarch64": "d023058d24c4ce2f08f3a8648f1a7aa23736150ecc404a6ed81f798e3f7c4620",
    }[ARCH],
    "install.sh": "d580c47568d256640e026a4cf6c733dfdcce0b6dce9bf8b547cbbbd76ec774af",
    "SHA256SUMS": "f44b9cfa0b064929b549bd267b0c075378a1a4521698e3d237ccc1f9684a05cf",
}
ROUTER_FILES = {
    IMAGE: "e6c906efee992a2c7a2029a1c8ba688933066da92251696734fe70dbad17696d",
    "kmod-nf-socket_6.6.93-r1_x86_64.ipk": "7e16fa8a5ca2fe0e37ee89fc94a78c4b769f79a78527078d2faecf38d2fa5e18",
    "kmod-nf-tproxy_6.6.93-r1_x86_64.ipk": "b9dfe0f4919f3b71fa031e047d1ebd6453e64902b8f012418fbd786952019d6a",
    "kmod-nft-socket_6.6.93-r1_x86_64.ipk": "c9d1d15729ebe20a9faf01451c865e90a9eadd914417a1a8340e8c06ae90ebe5",
    "kmod-nft-tproxy_6.6.93-r1_x86_64.ipk": "77f91c9f202bc5cb9a9601fc7d1dde13c755ccde8b76b00715cbffcaa966c7d7",
}


SIZES = {IMAGE: 13_656_195}
KERNEL = None
if ARCH == "aarch64":
    OPENWRT = "https://downloads.openwrt.org/releases/24.10.2/targets/armsr/armv8/"
    MODULES = OPENWRT + "kmods/6.6.93-1-b388b781da4bc000e0f3f3a5a1a34eac/"
    IMAGE = "openwrt-24.10.2-armsr-armv8-generic-ext4-rootfs.img.gz"
    KERNEL = "openwrt-24.10.2-armsr-armv8-generic-kernel.bin"
    SIZES = {IMAGE: 5_672_715, KERNEL: 20_457_984}
    ROUTER_FILES = {
        IMAGE: "7b41fa2e536b1fc2e261d786e0fcc5b3ed80854de48a4a0598c9f4dacb584001",
        KERNEL: "a16d0b7439fbec7b971635e3ce699b32f845ba60e48e7ddd1587fbf27610dc82",
        "kmod-nf-socket_6.6.93-r1_aarch64_generic.ipk": "cb96800ffdfeca27357c29a0598a4c7fb1afe9ad4fea437c933791523edb2d47",
        "kmod-nf-tproxy_6.6.93-r1_aarch64_generic.ipk": "d09b21c08b6501b078ea4b450f2124f64c16119e9bee9212b26c4706f05c3a19",
        "kmod-nft-socket_6.6.93-r1_aarch64_generic.ipk": "0c1097453097f073ff756fb21faa8d7b43d5c44df6e61a42d1f22c925956e88e",
        "kmod-nft-tproxy_6.6.93-r1_aarch64_generic.ipk": "f1ab2f15f68a4406c0bb3dbca6f43da371319d7a3840662df18e9e763885c0f8",
    }


def download(base, name, size=None):
    """Retry a truncated range without using or caching an unchecked file."""
    chunk = 1 << 20

    def fetch(start, end=None):
        half = end is not None
        headers = {"Accept-Encoding": "identity"}
        if size:
            if not half:
                end = min(start + chunk, size) - 1
            headers["Range"] = f"bytes={start}-{end}"
        for attempt in range(3):
            host = base if attempt != 1 else base.replace("downloads.openwrt.org/", "downloads.cdn.openwrt.org/")
            try:
                request = Request(host + name, headers=headers)
                with urlopen(request, timeout=30 if half else 60) as response:
                    if size and response.status == 206:
                        expected = f"bytes {start}-{end}/{size}"
                        if response.headers.get("Content-Range") != expected:
                            raise OSError(f"Unexpected Content-Range, expected {expected}")
                        length = end - start + 1
                    elif start == 0 and not half and response.status == 200:
                        # Some mirrors ignore Range and send the full file.
                        length = size or response.headers.get("Content-Length")
                        length = int(length) if length is not None else None
                    else:
                        raise OSError(f"Unexpected HTTP status {response.status}")
                    data = response.read(24_000_001)
                    if len(data) > 24_000_000 or (length is not None and len(data) != length):
                        raise OSError(f"Received {len(data)} bytes, expected {length}")
                    return data
            except (OSError, HTTPException) as exc:
                if isinstance(exc, HTTPError):
                    exc.close()
                if attempt == 2:
                    # A specific range can keep timing out on both mirrors.
                    # Split it at most once and verify each new range normally.
                    transient = (isinstance(getattr(exc, "reason", exc), TimeoutError)
                                 or 500 <= getattr(exc, "code", 0) <= 599)
                    if transient and size and not half and end - start + 1 >= 128 * 1024:
                        middle = (start + end) // 2
                        print(f"Splitting {name} bytes {start}-{end}: {exc}", flush=True)
                        return fetch(start, middle) + fetch(middle + 1, end)
                    raise
                print(f"Retrying {name} at byte {start}: {exc}", flush=True)
                time.sleep(2**attempt)

    first = fetch(0)
    if not size or len(first) == size:
        return first
    with ThreadPoolExecutor(max_workers=4) as pool:
        return first + b"".join(pool.map(fetch, range(chunk, size, chunk)))


def stage(router=False, offline=False):
    for group, files in [("previous", PREVIOUS_FILES), ("openwrt", ROUTER_FILES if router else {})]:
        folder = BASELINE if group == "previous" else ROOT / group
        for name, digest in files.items():
            dest = folder / name
            if dest.exists() or offline:
                data = dest.read_bytes()
            else:
                base = RELEASE if group == "previous" else (OPENWRT if name in (IMAGE, KERNEL) else MODULES)
                data = download(base, name, SIZES.get(name))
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
