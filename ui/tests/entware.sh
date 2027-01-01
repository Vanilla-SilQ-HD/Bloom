#!/bin/sh
# GitHub's runner requires elevated namespace creation. Expose only test
# scripts and public release files to namespace root, never the checkout.
set -eu
cd "$(dirname "$0")/.."
stage=$(mktemp -d /tmp/bloom-entware.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
trap 'exit 1' HUP INT TERM
mkdir -p "$stage/ui/tests" "$stage/ui/outputs/release"
cp ../VERSION "$stage/"
cp tests/entware*.py tests/fixtures.py tests/probes.py tests/traffic.py "$stage/ui/tests/"
cp outputs/release/install.sh outputs/release/SHA256SUMS outputs/release/bloom-*-fork-*.tar.gz \
    "$stage/ui/outputs/release/"
case "$1" in
    service) ;;
    network)
        mkdir "$stage/ui/outputs/fixtures"
        previous=$(cd tests && /usr/bin/python3 -B -c 'import fixtures; print(fixtures.BASELINE.parent)')
        cp -R "$previous" "$stage/ui/outputs/fixtures/"
        ;;
    *) exit 2 ;;
esac
mode=$1
qemu=${2:-/usr/bin}
chmod -R a+rX "$stage/ui"
chmod 644 "$stage/VERSION"
chmod 711 "$stage"
cd "$stage/ui"
(cd outputs/release && sha256sum --strict -c SHA256SUMS)
set --
if [ "${GITHUB_ACTIONS:-}" = true ]; then set -- sudo -n; fi
if [ "$mode" = service ]; then
    "$@" /usr/bin/python3 -Bu tests/entware_qemu.py "$qemu"
else
    /usr/bin/python3 -B tests/fixtures.py --offline
    timeout -k 5 150 "$@" unshare -Urn /usr/bin/python3 -Bu tests/entware.py
    timeout -k 5 150 "$@" unshare -Urn /usr/bin/python3 -Bu tests/entware.py --kill-switch
fi
