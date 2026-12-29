"""Version and GitHub source for the six SHA-256 pinned Bloom Router 0.1.1 ELFs."""
from pathlib import Path
import re
import struct

REPO = b"Vanilla-SilQ-HD/Bloom"
UPSTREAM = b"Loretiks/bloom-router"
VERSION = (Path(__file__).resolve().parents[2] / "VERSION").read_text("ascii").strip()
if not re.fullmatch(r"[0-9]\.[0-9]\.[0-9]", VERSION):
    raise ValueError("The fixed-size version in Bloom Router 0.1.1 requires one digit per component")


def version_fields(arch, elf, version=VERSION):
    """Yield (file offset, original bytes, replacement) only for known fields."""
    if not re.fullmatch(r"[0-9]\.[0-9]\.[0-9]", version):
        raise ValueError("Expected a five-byte version")
    value = version.encode("ascii")

    def occurrences(pattern, count):
        positions = [m.start() for m in re.finditer(re.escape(pattern), elf)]
        if len(positions) != count:
            raise ValueError(f"{arch}: expected {count} copies of {pattern!r}, found {len(positions)}")
        return positions

    for pos in occurrences(UPSTREAM, 1):
        yield pos, UPSTREAM, REPO
    # The installer/comparison constant, CLI banners and user agents. Leave library
    # versions, source paths and the separate VPN engine version untouched.
    suffix = b"engineVersion" if arch in ("mips", "mipsel") else b"install.sh"
    for pattern, count in [(b"0.1.1"+suffix, 1), (b"bloom 0.1.1 ", 2),
                           (b"Bloom/0.1.1", 2 if arch in ("armv7", "x86_64") else 3)]:
        for pos in occurrences(pattern, count):
            yield pos + pattern.index(b"0.1.1"), b"0.1.1", value

    # Rust also inlined six copies of the five-byte string for JSON responses
    # and update state. MIPS uses the shared constant above for these too.
    major, minor, patch = value[::2]
    if arch in ("mips", "mipsel"):
        return
    if arch == "x86_64":
        # The fifth byte is stored first. A global search for "0.1.1" would
        # overwrite the first byte of the instruction after the literal.
        site = bytes.fromhex("c6400431c700302e312e")
        for pos in occurrences(site, 6):
            yield pos+3, b"1", value[4:]
            yield pos+6, b"0.1.", value[:4]
    elif arch == "armv7":
        # MOV (last digit), MOVW and MOVT (two characters each).
        for pos in [0x4c6478, 0x7dd584, 0x8c6f08, 0x904508, 0x909ae0, 0xa36c74]:
            first = pos == 0x4c6478
            reg = 0 if first else 0x10
            off = pos - (8 if first else 12)
            yield off, bytes([49, reg, 160, 227]), bytes([patch, reg, 160, 227])
            for i, digit in enumerate([major, minor]):
                tail = bytes([reg | 14, 2 | i << 6, 227])
                yield pos+i*4, bytes([48+i])+tail, bytes([digit])+tail
    elif arch == "aarch64":
        # Offsets of the MOVZ, MOVK and final byte MOVZ relative to each site.
        for pos, hi, last in [(0x69c174,12,8), (0x970a10,12,-4), (0x9f664c,16,-4),
                              (0xa2c690,8,-4), (0xa3155c,12,-4), (0xb36620,8,-4)]:
            for delta, word, old, new in [(0,0x5285c609,48,major), (hi,0x72a5c629,49,minor),
                                          (last,0x52800628,49,patch)]:
                yield pos+delta, struct.pack("<I", word), struct.pack("<I", word + ((new-old) << 5))
    elif arch == "riscv64":
        # The compiler shared one register for both '1' digits. Use two
        # compressed ADDI constants so all three digits can be independent.
        # Each 32-byte literal still stores exactly five bytes at offsets 0..4.
        for code, count, base, tmp in [
            ("130510039305e002130600032382ab002380cb00a380bb002381ab00a381bb00", 1, 23, 10),
            ("930510031306e002930600032302b5002300d500a300c5002301b500a301c500", 4, 10, 11),
            ("93051003130600032302b5009306e0022300c500a300d5002301b500a301d500", 1, 10, 11),
        ]:
            original = bytes.fromhex(code)
            replacement = riscv_literal(base, tmp, major, minor, patch)
            for pos in occurrences(original, count):
                yield pos, original, replacement
    else:
        raise ValueError(f"Unknown architecture {arch}")


def riscv_literal(base, tmp, major, minor, patch):
    def load(byte):
        return struct.pack("<I", (byte << 20) | (tmp << 7) | 0x13)

    def store(index):
        return struct.pack("<I", (tmp << 20) | (base << 15) | (index << 7) | 0x23)

    def add(delta):
        return struct.pack("<H", ((delta & 32) << 7) | (tmp << 7) | ((delta & 31) << 2) | 1)

    dot = ord(".")
    return (load(major) + store(0) + add(dot-major) + store(1) + store(3) +
            add(minor-dot) + store(2) + load(patch) + store(4))
