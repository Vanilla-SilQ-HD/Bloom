#!/bin/sh
# Build from the checked-out Go sources and embedded web files only.
set -eu
cd "$(dirname "$0")"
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
sha256sum -c SHA256SUMS
