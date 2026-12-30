#!/bin/sh
# A private OpenWrt filesystem and loopback network. Never run the Python fixture outside bwrap.
set -eu
cd "$(dirname "$0")"
stage=$(mktemp -d /tmp/bloom-update-test.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
trap 'exit 1' HUP INT TERM
cp ../outputs/release/bloom-*-fork-*.tar.gz ../outputs/release/install.sh ../outputs/release/SHA256SUMS updater.py "$stage/"
mkdir "$stage/previous"
previous=$(BLOOM_TEST_ARCH=x86_64 python3 -B -c 'import fixtures; print(fixtures.BASELINE)')
cp "$previous"/bloom-x86_64-fork-*.tar.gz "$previous/SHA256SUMS" "$previous/install.sh" "$stage/previous/"
cd "$stage"
(cd previous && sha256sum --ignore-missing -c SHA256SUMS >/dev/null)
sha256sum -c SHA256SUMS >/dev/null
zone=Etc/UTC
offset=0
limit=190
if [ "$#" -gt 0 ] && [ "$1" = auto ]; then
  hour=$(date -u +%H | sed 's/^0//')
  # The Etc/GMT sign is reversed. Choose the zone in which it is 04:xx.
  offset=$(( (hour-4+36) % 24 - 12 ))
  zone=$(printf 'Etc/GMT%+d' "$offset")
  limit=1600
fi
timeout "$limit" bwrap --unshare-all --die-with-parent --new-session --uid 0 --gid 0 \
  --ro-bind /usr/lib /usr/lib --ro-bind /usr/lib64 /usr/lib64 --symlink usr/lib64 /lib64 \
  --ro-bind /usr/lib/x86_64-linux-gnu /lib/x86_64-linux-gnu --ro-bind /usr/bin /bin \
  --symlink /usr/lib/cargo /lib/cargo --dir /usr/bin --dir /usr/sbin --dir /usr/share/bloom --dir /etc/bloom --dir /etc/init.d \
  --ro-bind /usr/bin/true /sbin/fw4 --symlink /bin/mawk /usr/bin/awk \
  --symlink /bin/true /usr/bin/uci --symlink /bin/true /usr/bin/nft \
  --ro-bind /usr/share/zoneinfo /usr/share/zoneinfo --ro-bind /usr/share/zoneinfo/"$zone" /etc/localtime \
  --dev /dev --proc /proc --tmpfs /tmp --dir /var --dir /run --dir /root \
  --dir /sys/module/nft_tproxy --dir /sys/module/nft_socket --ro-bind "$PWD" /release \
  --clearenv --setenv TZ "UTC$offset" --setenv ZONE "$zone" --setenv PATH /usr/bin:/usr/sbin:/bin:/sbin --setenv HOME /root \
  --chdir /tmp -- /bin/python3 -u /release/updater.py "$@"
