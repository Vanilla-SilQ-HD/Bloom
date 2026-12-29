set -eu
case "$1" in armv7) cpu=arm ;; aarch64|mipsel|riscv64|x86_64|mips) cpu="$1" ;; *) exit 2 ;; esac
emulator="usr/bin/qemu-$cpu"
if [ ! -x "$emulator" ]; then
  emulator=$(command -v "qemu-$cpu-static" || command -v "qemu-$cpu")
fi
# Hosted Ubuntu runners restrict unprivileged user namespaces.
arch=$1
lang=$2
set -- bwrap
if [ "${GITHUB_ACTIONS:-}" = true ]; then set -- sudo -n bwrap; fi
exec timeout 240 "$@" --unshare-all --die-with-parent --new-session --uid 0 --gid 0 --ro-bind /usr /usr --symlink usr/lib /lib --symlink usr/lib64 /lib64 --symlink usr/bin /bin --symlink usr/sbin /sbin --proc /proc --dev /dev --tmpfs /tmp --dir /etc/bloom --dir /run --dir /var --dir /root --dir /sys --ro-bind "$emulator" /qemu --ro-bind "$arch"/bloom /bloom --clearenv --setenv PATH /usr/bin:/usr/sbin --setenv HOME /root --chdir /tmp --ro-bind ui2relay.py /relay.py -- /usr/bin/python3 -u /relay.py "$lang"
