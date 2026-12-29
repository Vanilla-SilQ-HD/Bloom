#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
(cd outputs/release && sha256sum --strict -c SHA256SUMS)
python3 -B tests/fixtures.py --router --offline
exec timeout -k 15 900 unshare -Urn python3 -Bu tests/router.py
