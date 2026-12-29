#!/bin/sh
# Run from a checkout with the release artifact and UI references from the same build.
set -eu
cd "$(dirname "$0")/.."
case "$1" in
  aarch64|armv7|mips|mipsel|riscv64|x86_64) arch="$1" ;;
  *) exit 2 ;;
esac
version=$(cat ../VERSION)
(cd outputs/release && sha256sum --strict -c SHA256SUMS)
mkdir -p "work/$arch"
tar -xOzf "outputs/release/bloom-$arch-fork-$version.tar.gz" usr/bin/bloom > "work/$arch/bloom"
chmod 755 "work/$arch/bloom"
node work/run-multi.cjs "$arch"
node --expose-internals work/check-multi.cjs "$arch"
node work/extra-multi.cjs "$arch"
