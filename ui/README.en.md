# Bloom · UI 2

[Русский](README.md) · [Back to Bloom](../README.en.md)

This unofficial fork updates the Russian and English dashboard in the [Bloom Router v0.1.1 release](https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1). The builder produces tar.gz archives for aarch64, armv7, mips, mipsel, riscv64 and x86_64.

## GitHub Actions

The [workflow](../.github/workflows/build.yml) checks changes to `ui/`, `install.sh`, `VERSION`, the root `.gitattributes` and the workflow itself. Pull requests to `main` build and verify packages. To test a branch manually, use **Actions → Build Bloom UI 2 → Run workflow**.

The Windows x64 runner uses Python 3.15.3 and a [pinned Zopfli wheel](requirements-ci.txt). Push and manual runs keep `Bloom-<version>` in **Artifacts** for 14 days. Separate Linux jobs test the [dashboard on all six architectures](tests/dashboard.sh), [installer](tests/installer.sh), [dashboard updates](tests/updater.sh) and [virtual OpenWrt router](tests/router.sh).

After changing VERSION or the package contents, test the new packages locally in QEMU before updating the [reference hashes](reference-sha256.txt) from `outputs/SHA256SUMS-ui2.txt`. Any mismatch fails the workflow.

## Build

Run these commands in PowerShell from the repository root. The reference build used Python 3.15.3.

```powershell
Set-Location ui
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install zopfli==0.4.3
.\.venv\Scripts\python.exe work/build.py
.\.venv\Scripts\python.exe work/release.py
```

The script downloads the six upstream archives listed in `work/sources.json` and verifies their SHA-256 hashes. To build offline, install the dependency first and save each original archive as `work/bloom-<architecture>.tar.gz`. The builder rejects unexpected hashes and overwrites previous build results.

The patch applies 554 edits from the [translation plan](work/plan.json), including 12 clarifications in 0.2.1. It replaces three embedded gzip resources at their original lengths. The [fork builder](work/fork.py) sets the update repository and the fork version, including the version literals inlined by the compiler. The builder checks the original bytes at each site and verifies that reversing all replacements restores the original uncompressed tar byte for byte. The offsets and patterns are specific to the six pinned v0.1.1 archives.

Find the packages in `outputs` and compare their hashes with `reference-sha256.txt`. Compression library versions can affect archive hashes.

## Test

Stay in the `ui` directory. The test setup uses Windows, Node.js 26.15.1, Chrome in the default Program Files directory and Ubuntu on WSL 2 with Python 3, bubblewrap and namespace isolation. Place the static QEMU user-mode 10.2.1 executables in `work/usr/bin` using the names qemu-aarch64, qemu-arm, qemu-mips, qemu-mipsel, qemu-riscv64 and qemu-x86_64. Keep LF line endings in `multi.sh`.

```powershell
npm ci --ignore-scripts --no-audit --no-fund
.\.venv\Scripts\python.exe work/test-all.py
```

The tests launch Bloom with temporary settings and a random password in a loopback-only sandbox. Run `ui2relay.py` only through `multi.sh`. The sandbox provides a sample OpenWrt 24.10.2 release label. Tests cover HTTP responses, browser screens, language switching and strings. Results go to `work/<architecture>`. The report and combined ZIP go to `outputs`.

### Installation and routing on OpenWrt

After packaging, open `ui` on x86-64 Ubuntu with Python 3.12 or later. You need `bubblewrap`, `qemu-system-x86`, `seabios`, `iproute2`, access to `/dev/net/tun` and support for user and network namespaces. The first command downloads the previous release, OpenWrt image and four kernel modules and verifies their SHA-256 hashes.

```sh
python3 tests/fixtures.py --router
sh tests/installer.sh
sh tests/updater.sh
sh tests/updater.sh rollback
sh tests/updater.sh auto
sh tests/router.sh
```

Installer and updater tests run in bubblewrap with local GitHub and service manager fixtures. The default updater test starts the update through the dashboard API. The `rollback` test simulates a failed startup and checks that the previous executable is restored. The `auto` test checks overnight installation without an active session. Use the shell wrappers to run these tests.

The router test boots OpenWrt 24.10.2 in QEMU with separate virtual LAN and WAN networks and runs procd and nftables inside the guest. It checks rejection of a damaged archive, upgrade with password and settings retention, reboot, DNS, the “VPN only for selected lists and custom rules” profile, manual VPN disconnect, service stop and uninstall. A local VLESS server answers test requests. The virtual router has no internet access.

To change the upgrade baseline, update `PREVIOUS` and `PREVIOUS_FILES` in [tests/fixtures.py](tests/fixtures.py). Use verified hashes for the x86-64 archive, installer and manifest of an existing release.

## Versioning and publication

1. Set [VERSION](../VERSION) without a prefix, for example `0.2.1`. The embedded five-byte literal requires three single-digit components separated by dots. The build rejects other lengths. A version bump changes all six archives, so rebuild, test and refresh the reference hashes before packaging.
2. Inspect `outputs/release/`. The `work/release.py` script copies six verified archives under versioned fork names without changing their bytes, then adds `install.sh` and `SHA256SUMS`. The manifest contains seven entries. No digital signature is provided.
3. After checking `main`, create a separate tag matching `VERSION`, for example `v0.2.1`. Pushing this tag **publishes the files in a public GitHub Release**. Branch pushes and manual builds do not create releases.

The built-in updater compares versions using `vX.Y.Z` tags. The installer also recognizes the legacy `bloom-v0.1.0` tag. Run the new `install.sh` once to migrate from that release to fork updates.

The tag must point to the current tip of `main`. The workflow rejects downgrades and does not overwrite existing releases. Only the publish job receives `contents: write`.

The [upstream maintainer distributes the service and dashboard as binaries](https://github.com/Loretiks/bloom-router/issues/4#issuecomment-7996636512). Confirm redistribution terms with the maintainer before the first public release.
