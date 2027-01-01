#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
(cd outputs/release && sha256sum --strict -c SHA256SUMS)
python3 -B tests/fixtures.py --router --offline
limit=1800
for arg in "$@"; do
  case "$arg" in --stress|--stress=*) limit=30600 ;; esac
done
if [ "${GITHUB_ACTIONS:-}" = true ]; then
  # The hosted runner restricts unprivileged user namespaces. Stage only public
  # inputs so namespace root need not traverse the runner's private checkout.
  stage=$(mktemp -d /tmp/bloom-openwrt.XXXXXXXX)
  trap 'rm -rf -- "$stage"' EXIT
  mkdir -p "$stage/ui/tests" "$stage/ui/outputs/release"
  cp ../VERSION "$stage/"
  cp tests/fixtures.py tests/router.py tests/traffic.py tests/probes.py tests/startup.py \
    tests/port-watch.sh tests/stress.py tests/recovery.py tests/tls_peer.py tests/conflict.py \
    tests/auto_wan.py "$stage/ui/tests/"
  cp -R outputs/fixtures "$stage/ui/outputs/"
  arch=${BLOOM_TEST_ARCH:-x86_64}
  cp outputs/release/install.sh outputs/release/SHA256SUMS outputs/release/bloom-"$arch"-fork-*.tar.gz \
    "$stage/ui/outputs/release/"
  chmod -R a+rX "$stage/ui"
  chmod 644 "$stage/VERSION"
  chmod 711 "$stage"
  cd "$stage/ui"
  timeout -k 15 "$limit" sudo -n unshare -Urn env BLOOM_TEST_ARCH="$arch" /usr/bin/python3 -Bu tests/router.py "$@"
else
  exec timeout -k 15 "$limit" unshare -Urn python3 -Bu tests/router.py "$@"
fi
