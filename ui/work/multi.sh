#!/bin/sh
set -eu
case "$1" in armv7) cpu=arm ;; aarch64|mipsel|riscv64|x86_64|mips) cpu="$1" ;; *) exit 2 ;; esac
emulator="$PWD/usr/bin/qemu-$cpu"
if [ ! -x "$emulator" ]; then
  emulator=$(command -v "qemu-$cpu-static" || command -v "qemu-$cpu")
fi

binary="$PWD/$1/bloom"
relay="$PWD/ui2relay.py"
lang=$2
set -- bwrap
if [ "${GITHUB_ACTIONS:-}" = true ]; then
  # The runner's private checkout is not traversable from bwrap's user namespace.
  stage=$(mktemp -d /tmp/bloom-ui.XXXXXXXX)
  trap 'rm -f -- "$stage/bloom" "$stage/relay.py"; rmdir "$stage"' EXIT
  install -m 755 "$binary" "$stage/bloom"
  install -m 644 "$relay" "$stage/relay.py"
  chmod 711 "$stage"
  binary="$stage/bloom"
  relay="$stage/relay.py"
  cd "$stage"
  set -- sudo -n bwrap
fi

timeout 240 "$@" --unshare-all --die-with-parent --new-session --uid 0 --gid 0 \
  --ro-bind /usr /usr --symlink usr/lib /lib --symlink usr/lib64 /lib64 \
  --symlink usr/bin /bin --symlink usr/sbin /sbin --proc /proc --dev /dev \
  --tmpfs /tmp --dir /etc/bloom --dir /run --dir /var --dir /root --dir /sys \
  --ro-bind "$emulator" /qemu --ro-bind "$binary" /bloom --ro-bind "$relay" /relay.py \
  --clearenv --setenv PATH /usr/bin:/usr/sbin --setenv HOME /root --chdir /tmp \
  -- /usr/bin/python3 -u /relay.py "$lang"
