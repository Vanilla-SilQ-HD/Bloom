#!/bin/sh
# Verify the selected binary before executing it.
set -eu
cd "$(dirname "$0")"
case "${1:-}" in
    --dry-run|--install|--uninstall|--migrate|--version|--check-update|--update|--release-guard) ;;
    *) echo "Use sh install-next.sh --dry-run|--install [options], --migrate DIR_OR_FILE -state DIR [--dry-run] [-allow-partial], --version, --check-update, --update, --release-guard or --uninstall" >&2; exit 2 ;;
esac
machine=$(uname -m)
if [ -f /etc/openwrt_release ]; then
    arch=$(sed -n "s/^DISTRIB_ARCH=['\"]*\\([[:alnum:]_-]*\\).*/\\1/p" /etc/openwrt_release)
elif [ -x /opt/bin/opkg ]; then
    PATH=/opt/sbin:/opt/bin:$PATH
    export PATH
    arch=$(/opt/bin/opkg print-architecture | awk '$1=="arch" && $2!="all" && $2!="noarch" && $3+0>=p {p=$3+0; a=$2} END {print a}')
else
    echo "Expected OpenWrt or Entware on the router." >&2
    exit 1
fi
case "${arch:-$machine}" in
    x86_64*|amd64*|x64-*) arch=x86_64 ;;
    aarch64*|arm64*) arch=aarch64 ;;
    armv7*|arm_cortex-a[579]*|arm_cortex-a1[257]*) arch=armv7 ;;
    mipsel*|mipsle*) arch=mipsel ;;
    mips_*|mips-*|mipssf-*) arch=mips ;;
    riscv64*) arch=riscv64 ;;
    *) echo "Unsupported or ambiguous CPU type." >&2; exit 1 ;;
esac
file=bloom-next-linux-$arch
hash=$(awk -v file="$file" '$2==file {print $1}' dist/SHA256SUMS)
[ "${#hash}" = 64 ] && [ -f "dist/$file" ] && [ ! -L "dist/$file" ] || exit 1
actual=$(sha256sum "dist/$file")
[ "${actual%% *}" = "$hash" ] || { echo "SHA-256 mismatch." >&2; exit 1; }
[ -x "dist/$file" ] || { echo "Make dist/$file executable before running this installer." >&2; exit 1; }
if [ "$1" = --dry-run ]; then
    shift
    set -- --install "$@" --dry-run
fi
exec "./dist/$file" "$@"
