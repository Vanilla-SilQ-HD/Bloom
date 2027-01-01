#!/bin/sh
# Linux x86_64. Run only the staged release installer in a disposable, offline namespace.
set -eu
cd "$(dirname "$0")/../outputs/release"
# The sandbox's root cannot traverse the runner's private home directory.
stage=$(mktemp -d /tmp/bloom-release.XXXXXXXX)
trap 'rm -rf -- "$stage"' EXIT
trap 'exit 1' HUP INT TERM
cp SHA256SUMS install.sh bloom-*-fork-*.tar.gz "$stage/"
cd "$stage"
sha256sum -c SHA256SUMS
bwrap --unshare-all --die-with-parent --new-session --uid 0 --gid 0 \
  --ro-bind /usr /usr --symlink usr/lib /lib --symlink usr/lib64 /lib64 --symlink usr/bin /bin \
  --dir /sbin --ro-bind /usr/bin/true /sbin/fw4 --ro-bind /etc/alternatives /etc/alternatives --dev /dev --proc /proc \
  --tmpfs /tmp --tmpfs /opt --dir /sys --ro-bind "$PWD" /release \
  --clearenv --setenv PATH /tmp/tools:/usr/bin:/usr/sbin --chdir /tmp -- /bin/sh -eu <<'TEST'
mkdir tools
for cmd in nft uci; do ln -s /usr/bin/true tools/$cmd; done
cat >tools/uclient-fetch <<'FETCH'
#!/bin/sh
set -eu
test "$4" = "-O"
echo "$6" >> /tmp/requests
cp "/release/${6##*/}" "$5"
FETCH
chmod +x tools/uclient-fetch
version=$(awk -F'fork-' '/bloom-x86_64-/ { sub(/\.tar\.gz$/, "", $2); print $2 }' /release/SHA256SUMS)
pkg="bloom-x86_64-fork-$version.tar.gz"
base=https://github.com/Vanilla-SilQ-HD/Bloom/releases
run() {
  sh /release/install.sh --dry-run "$@" > /tmp/log 2>&1 || { cat /tmp/log; exit 1; }
  grep -Fq 'Проверка (--dry-run) прошла' /tmp/log
  test ! -f /usr/bin/bloom
}
reject() {
  reason=$1
  shift
  if sh /release/install.sh --dry-run "$@" > /tmp/log 2>&1; then
    echo "Unexpected acceptance of $*" >&2
    exit 1
  fi
  grep -Fq "$reason" /tmp/log || { cat /tmp/log; exit 1; }
}
echo DISTRIB_ARCH=x86_64 >/etc/openwrt_release
run
grep -Fq "Пробный запуск: bloom $version " /tmp/log
grep -Fxq "$base/latest/download/SHA256SUMS" requests
grep -Fxq "$base/download/v$version/$pkg" requests
run --version "$version"
grep -Fxq "$base/download/v$version/SHA256SUMS" requests
run --local "/release/$pkg" --version "v$version"
# Simulate nightly cleanup unlinking the input after checksum verification.
cp /release/SHA256SUMS "/release/$pkg" .
cat >tools/sha256sum <<'CHECKSUM'
#!/bin/sh
set -eu
/usr/bin/sha256sum "$@"
case "$1" in
  */bloom-x86_64-fork-*.tar.gz)
    src="/tmp/${1##*/}"
    if test -L "$src"; then
      test ! -L "$1"
      rm "$src"
    else
      test "$src" -ef "$1"
      mv "$src" /tmp/expired
    fi ;;
esac
CHECKSUM
chmod +x tools/sha256sum
run --local "/tmp/$pkg"
test ! -f "$pkg"
cmp /tmp/expired "/release/$pkg"
ln -s /tmp/expired "$pkg"
run --local "/tmp/$pkg"
test ! -L "$pkg"
cmp /tmp/expired "/release/$pkg"
test -z "$(find /tmp -maxdepth 1 -type d -name 'bloom-install.*')"
rm tools/sha256sum /tmp/expired SHA256SUMS
echo 'Local archive survived cleanup after verification'
reject 'версия пакета' --version bloom-v0.1.0
grep -Fxq "$base/download/bloom-v0.1.0/SHA256SUMS" requests
reject 'Ожидается версия' --version "bloom-v$version"
reject 'Ожидается версия' --version '../invalid'
reject 'версия пакета' --version 999.0.0
reject 'не совпадает с архитектурой' --arch mips
reject 'ожидается bloom-x86_64' --local "/release/bloom-mips-fork-$version.tar.gz"
printf 'broken' > "$pkg"
reject 'нет SHA256SUMS' --local "/tmp/$pkg"
cp /release/SHA256SUMS .
reject 'контрольная сумма' --local "/tmp/$pkg"
cat /release/SHA256SUMS >> SHA256SUMS
reject 'нужна одна сборка' --local "/tmp/$pkg"
# A valid digest and a matching architecture alone cannot identify the release.
renamed=bloom-x86_64-fork-99.0.0.tar.gz
cp "/release/$pkg" "$renamed"
sha256sum "$renamed" > SHA256SUMS
reject 'версия программы не совпадает' --local "/tmp/$renamed"

# On low-memory routers the installer checks package metadata without executing the target CPU binary.
printf '#!/bin/sh\necho "disk 100000 59000 41000 59%% /"\n' > tools/df
chmod +x tools/df
for arch in aarch64 armv7 mips mipsel riscv64 x86_64; do
  case "$arch" in armv7) cpu=arm_cortex-a7_neon ;; mips) cpu=mips_24kc ;; *) cpu=$arch ;; esac
  echo "DISTRIB_ARCH=$cpu" >/etc/openwrt_release
  run
  grep -Fxq "$base/download/v$version/bloom-$arch-fork-$version.tar.gz" requests
done
rm /etc/openwrt_release
mkdir -p /opt/bin /opt/etc
printf '#!/bin/sh\necho "arch mipsel-3.4 100"\n' >/opt/bin/opkg
chmod +x /opt/bin/opkg
run --local "/release/bloom-mipsel-fork-$version.tar.gz"
grep -q 'Entware' /tmp/log
test ! -f /opt/sbin/bloom

# Exercise the Entware copy path in disposable /opt with a native binary and service startup disabled.
rm tools/df
printf '#!/bin/sh\necho "arch x86_64-3.4 100"\n' >/opt/bin/opkg
mkdir -p /opt/etc/bloom
printf 'ENABLED=no\n' > /opt/etc/bloom/service.conf
printf '{"autoUpdate":false,"language":"en"}\n' > /opt/etc/bloom/settings.json
printf '{"latest":{"url":"https://github.com/Loretiks/bloom-router/releases/tag/v9.9.9"}}\n' > /opt/etc/bloom/update-state.json
sh /release/install.sh --arch x86_64 --local "/release/$pkg" -y >log 2>&1 || { cat log; exit 1; }
test "$(cat /opt/share/bloom/fork-version)" = "$version"
wan=/opt/etc/ndm/wan.d/90-bloom.sh
addr=/opt/etc/ndm/ifipchanged.d/90-bloom.sh
test -x "$wan" && test -x "$addr"
cmp "$wan" "$addr"
"$wan" stop
"$addr" hook
sleep 2
test ! -e /opt/var/run/bloom-daemon.pid
test "$(cat /opt/etc/bloom/settings.json)" = '{"autoUpdate":false,"language":"en"}'
test ! -e /opt/etc/bloom/update-state.json
test "$(/opt/sbin/bloom version | cut -d' ' -f2)" = "$version"
printf '{"latest":{"url":"%s/tag/v%s"}}\n' "$base" "$version" > /tmp/expected
cp /tmp/expected /opt/etc/bloom/update-state.json
sh /release/install.sh --arch x86_64 --local "/release/$pkg" --version "v$version" -y >log 2>&1 || { cat log; exit 1; }
cmp /tmp/expected /opt/etc/bloom/update-state.json
# Preserve a disabled service, existing hook, settings and password
# during failed media writes and when neither volume can hold a snapshot.
hook=/opt/etc/ndm/netfilter.d/90-bloom.sh
echo '# previous hook' >> "$hook"
echo '# previous init' >> /opt/etc/init.d/S99bloom
echo previous > /opt/share/bloom/fork-version
echo previous > /opt/etc/bloom/panel-password
echo '# previous WAN' >> "$wan"
echo '# previous address' >> "$addr"
sha256sum "$hook" "$wan" "$addr" /opt/etc/init.d/S99bloom /opt/sbin/bloom /opt/share/bloom/* /opt/etc/bloom/* > /tmp/original
failed_upgrade() {
  if sh /release/install.sh --arch x86_64 --local "/release/$pkg" -y >log 2>&1; then
    echo "Expected failed upgrade" >&2
    exit 1
  fi
  grep -Fq "$1" log || { cat log; exit 1; }
  sha256sum --quiet -c /tmp/original
  test -z "$(find /opt /tmp -name 'bloom-rollback.*' -o -name 'bloom.rollback.*')"
}
printf '#!/bin/sh\necho "disk 100000 82000 18000 82%% /"\n' > tools/df
chmod +x tools/df
failed_upgrade 'Обновление отменено до замены файлов'
rm tools/df
cat >tools/cp <<'COPY'
#!/bin/sh
if [ "$2" = /opt/etc/ndm/ifipchanged.d/90-bloom.sh ]; then
  echo damaged > "$2"
  echo damaged > /opt/etc/bloom/settings.json
  exit 1
fi
exec /usr/bin/cp "$@"
COPY
chmod +x tools/cp
failed_upgrade 'восстановлены прежние файлы и настройки Bloom'
echo "Entware rollback and low storage checks passed"
rm tools/cp
sh /release/install.sh --uninstall -y >log 2>&1 || { cat log; exit 1; }
test ! -e "$addr"
test ! -e "$wan"
test ! -e "$hook"
test -f /opt/etc/bloom/panel-password
echo "Installer checks passed for Bloom $version"
TEST
