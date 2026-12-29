#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
(cd outputs/release && sha256sum --strict -c SHA256SUMS)
python3 -B tests/fixtures.py --router --offline
if [ "${GITHUB_ACTIONS:-}" = true ]; then
  # Map namespace root to the runner account. Only unshare needs elevated privileges.
  exec timeout -k 15 900 sudo -n unshare --net --user \
    --map-users="0:$(id -u):1" --map-groups="0:$(id -g):1" --setgid 0 --setuid 0 \
    /usr/bin/python3 -Bu tests/router.py
fi
exec timeout -k 15 900 unshare -Urn python3 -Bu tests/router.py
