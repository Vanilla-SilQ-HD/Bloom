"""Rebuild the reviewed routing snapshot. Neither building nor running Bloom needs Python."""

import argparse
import gzip
import hashlib
import io
import ipaddress
import json
import re
import tarfile
import urllib.request
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "regional"
DATE = "2027-01-01"
DLC = "6b562c47662274fd1c274e0ff6add469d31e3d14"
IPVERSE = "fb7e0ec0b31775074eb1c5c6e663561a657ce99c"
REFILTER = "73881ba9343b7add5b2ad3e5bd2f975a8b3d17f6"
REF = f"https://raw.githubusercontent.com/1andrevich/Re-filter-lists/{REFILTER}/"
SNAPSHOTS = {
    "dlc.tar.gz": (
        f"https://codeload.github.com/v2fly/domain-list-community/tar.gz/{DLC}",
        "8d848d0239e3a9b392b4a79a2052e1f9382d13331ca473c7a97124a8bb73bae3",
    ),
    "ru.txt": (
        f"https://raw.githubusercontent.com/ipverse/country-ip-blocks/{IPVERSE}/country/ru/ipv4-aggregated.txt",
        "692f7a8f637d04f200bd32f991d1d01c4fd41377bd42effc31723354b641b5d0",
    ),
    "domains_all.lst": (
        REF + "domains_all.lst",
        "6a3b4540a6bb280b7a5170c5659e9bb66832eadfe1d09592feffb6e8385109ab",
    ),
    "ipsum.lst": (
        REF + "ipsum.lst",
        "5812c97fd18e82e9df9ed259f3204d02542ede8d7db3467895f665451f550eab",
    ),
    "LICENSE": (
        REF + "LICENSE",
        "de33de3ad1990c02d46d9320074e89a74facfe8c9592948c263f2484254d8a07",
    ),
    "telegram.txt": (
        "https://core.telegram.org/resources/cidr.txt",
        "3ecd072cedf72eceee6961b18a51e37f905d5ce4a656a5d24cf5fea63e6ec651",
    ),
}


def inputs(cache):
    result = {}
    for name, (url, expected) in SNAPSHOTS.items():
        path = cache / name if cache else None
        if path and path.is_file():
            content = path.read_bytes()
        else:
            with urllib.request.urlopen(url, timeout=30) as resp:
                content = resp.read(8 << 20)
        if hashlib.sha256(content).hexdigest() != expected:
            raise ValueError(
                f"{name} changed. Review the input before updating its pinned digest."
            )
        result[name] = content
    return result


def lines(raw):
    for line in raw.decode("utf-8").splitlines():
        content = line.partition("#")[0].strip()
        if content:
            yield content


def ipv4(*files):
    nets = set()
    for raw in files:
        for line in lines(raw):
            net = ipaddress.ip_network(line)
            if net.version == 4:
                if not net.is_global or net.prefixlen < 8:
                    raise ValueError(f"Unexpected network {net}")
                nets.add(net)
    return [str(n) for n in ipaddress.collapse_addresses(nets)]


def domains(db, categories, additional=()):
    seen = set()
    suffix, exact = set(), set()

    def add(host, full=False, tld=False):
        host = host.lower().rstrip(".")
        if (
            not host
            or len(host) > 253
            or not all(
                re.fullmatch(r"[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?", label)
                for label in host.split(".")
            )
            or (not tld and "." not in host)
            or host.replace(".", "").isdecimal()
        ):
            return
        (exact if full else suffix).add(host)

    def visit(category, required):
        if (category, required) in seen:
            return
        seen.add((category, required))
        for line in lines(db[category]):
            word, *attrs = line.split()
            kind, sep, value = word.partition(":")
            if not sep:
                kind, value = "domain", word
            if kind == "include":
                visit(value, required.union(attrs))
            elif kind in ("domain", "full") and required.issubset(attrs):
                add(value, kind == "full", category in {"tld-ru", "youtube"})

    for name in categories:
        visit(name, frozenset())
    for name in additional:
        add(name)

    def covered(host):
        while "." in host:
            host = host.split(".", 1)[1]
            if host in suffix:
                return True
        return False

    items = ["domain:" + h for h in suffix if not covered(h)]
    items.extend("full:" + h for h in exact - suffix if not covered(h))
    return sorted(items)


def build(files):
    db = {}
    with tarfile.open(fileobj=io.BytesIO(files["dlc.tar.gz"])) as archive:
        for item in archive:
            parts = item.name.split("/")
            if item.isfile() and (
                parts[1:] == ["LICENSE"] or len(parts) == 3 and parts[1] == "data"
            ):
                db[parts[-1]] = archive.extractfile(item).read()
    groups = {
        "ru-domains": domains(db, ["category-ru"]),
        "ru-ip": ipv4(files["ru.txt"]),
        "ads": domains(db, ["category-ads-and-telemetry"]),
        "vpn-domains": domains(
            db,
            ["category-media-ru-blocked", "youtube", "telegram"],
            lines(files["domains_all.lst"]),
        ),
        "vpn-ip": ipv4(files["ipsum.lst"], files["telegram.txt"]),
    }
    manifest = {"date": DATE, "sets": {}}
    output = {}
    for name, values in groups.items():
        raw = json.dumps(values, separators=(",", ":")).encode()
        record = {"count": len(values), "sha256": hashlib.sha256(raw).hexdigest()}
        manifest["sets"][name] = record
        print(name, len(values), len(raw), record["sha256"][:12])
        output[OUT / (name + ".json.gz")] = raw
    output[OUT / "manifest.json"] = (
        json.dumps(manifest, indent=2, sort_keys=True) + "\n"
    ).encode()
    notes = f"""# Bloom · Regional routing data · Региональные списки

{DATE}

The lists are a fixed snapshot. An allocated network can serve sites outside the country. The VPN list is an approximation and can miss sites or include unrelated addresses on shared networks. No registry is queried at runtime.

Это снимок на указанную дату. Регистрация сети не определяет страну каждого сайта. Список для VPN может пропускать ресурсы и включать соседние сайты на общих адресах. При запуске Bloom не обращается к реестрам.

- [IPverse](https://github.com/ipverse/country-ip-blocks/tree/{IPVERSE}) · CC0-1.0 · RU IPv4 allocations
- [V2Fly domain-list-community](https://github.com/v2fly/domain-list-community/tree/{DLC}) · MIT · category-ru, category-ads-and-telemetry, category-media-ru-blocked, youtube, telegram
- [Re-filter](https://github.com/1andrevich/Re-filter-lists/tree/{REFILTER}) · MIT · domains_all.lst, ipsum.lst
- [Telegram](https://core.telegram.org/resources/cidr.txt) · published IPv4 ranges

Only plain DNS suffixes, exact names and public IPv4 prefixes are used. Redundant entries are removed. Rules containing regular expressions, keywords or invalid names are omitted. No code or remote configuration from the lists is executed.

Включены доменные суффиксы, точные имена и публичные сети IPv4. Удалены дубликаты и вложенные записи. Регулярные выражения, ключевые слова и некорректные имена пропущены.

[Snapshot builder and SHA-256 pins](https://github.com/Vanilla-SilQ-HD/Bloom/blob/next/tools/regions.py) · python3 tools/regions.py --check

## V2Fly

{db["LICENSE"].decode().strip()}

## Re-filter

{files["LICENSE"].decode().strip()}
"""
    output[ROOT / "docs" / "REGIONAL-DATA.md"] = notes.encode()
    return output


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--check",
        action="store_true",
        help="compare normalized data without rewriting it",
    )
    parser.add_argument(
        "--cache", type=Path, help="directory with the original named input files"
    )
    args = parser.parse_args()
    output = build(inputs(args.cache))
    for path, raw in output.items():
        if args.check:
            data = path.read_bytes()
            if (gzip.decompress(data) if path.suffix == ".gz" else data) != raw:
                raise ValueError(f"Snapshot differs: {path.name}")
            continue
        path.parent.mkdir(exist_ok=True, parents=True)
        if path.suffix == ".gz":
            with (
                path.open("wb") as file,
                gzip.GzipFile(filename="", mode="wb", fileobj=file, mtime=0) as writer,
            ):
                writer.write(raw)
        else:
            path.write_bytes(raw)


if __name__ == "__main__":
    main()
