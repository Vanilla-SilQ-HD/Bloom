#!/bin/sh
# Bloom builds offline. The optional Xray bundles also require pinned Go modules.
set -eu
cd "$(dirname "$0")"
case "${1:-}" in
    --with-mips-xray) GOTOOLCHAIN=go1.27.5 GOENV=off GOWORK=off go run -buildvcs=false ./tools/mips-xray ;;
    '') ;;
    *) echo "Use sh build.sh [--with-mips-xray]" >&2; exit 1 ;;
esac
mkdir -p dist
export CGO_ENABLED=0 GOMIPS=softfloat GOARM=7
build() {
    echo "$1/$2"
    GOOS=$1 GOARCH=$2 go build -buildvcs=false -trimpath -ldflags="-s -w" -o "dist/bloom-next-$3" .
}
build linux amd64 linux-x86_64
build linux arm64 linux-aarch64
build linux arm linux-armv7
build linux mipsle linux-mipsel
build linux mips linux-mips
build linux riscv64 linux-riscv64
build windows amd64 windows-x86_64.exe
cd dist
sha256sum bloom-next-linux-x86_64 bloom-next-linux-aarch64 bloom-next-linux-armv7 \
    bloom-next-linux-mipsel bloom-next-linux-mips bloom-next-linux-riscv64 \
    bloom-next-windows-x86_64.exe > SHA256SUMS
if [ "${1:-}" = --with-mips-xray ]; then
    sha256sum Xray-linux-mips32-softfloat.zip Xray-linux-mips32le-softfloat.zip >> SHA256SUMS
fi
sha256sum -c SHA256SUMS
