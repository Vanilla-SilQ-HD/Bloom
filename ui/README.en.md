# Bloom · UI 2

[Русский](README.md) · [Back to Bloom](../README.en.md)

This unofficial fork updates the Russian and English dashboard in the [Bloom Router v0.1.1 release](https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1). The builder produces tar.gz archives for aarch64, armv7, mips, mipsel, riscv64 and x86_64.

## GitHub Actions

The [workflow](../.github/workflows/build.yml) checks changes to `ui/`, `install.sh`, `VERSION`, the root `.gitattributes` and the workflow itself. Pull requests to `main` build and verify packages. To test a branch manually, use **Actions → Build Bloom UI 2 → Run workflow**.

The Windows x64 runner uses Python 3.15.3 and a [pinned Zopfli wheel](requirements-ci.txt). Push and manual runs keep `Bloom-<version>` in **Artifacts** for 14 days. The Linux [installer tests](tests/installer.sh) run in an offline sandbox with simulated downloads. To repeat them on x86-64 Ubuntu with bubblewrap, run `sh tests/installer.sh` from `ui` after packaging.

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

The patch applies 542 changes from `work/plan.json` and leaves 12 entries marked “Проверить” pending review. It replaces three embedded gzip resources at their original lengths. The [fork builder](work/fork.py) sets the update repository and the fork version, including the version literals inlined by the compiler. The builder checks the original bytes at each site and verifies that reversing all replacements restores the original uncompressed tar byte for byte. The offsets and patterns are specific to the six pinned v0.1.1 archives.

Find the packages in `outputs` and compare their hashes with `reference-sha256.txt`. Compression library versions can affect archive hashes.

## Test

Stay in the `ui` directory. The test setup uses Windows, Node.js 26.15.1, Chrome in the default Program Files directory and Ubuntu on WSL 2 with Python 3, bubblewrap and namespace isolation. Place the static QEMU user-mode 10.2.1 executables in `work/usr/bin` using the names qemu-aarch64, qemu-arm, qemu-mips, qemu-mipsel, qemu-riscv64 and qemu-x86_64. Keep LF line endings in `multi.sh`.

```powershell
npm install --prefix work --no-save playwright-core@1.66.1
.\.venv\Scripts\python.exe work/test-all.py
```

The tests launch Bloom with temporary settings and a random password in a loopback-only sandbox. Run `ui2relay.py` only through `multi.sh`. The sandbox provides a sample OpenWrt 24.10.2 release label. Tests cover HTTP responses, browser screens, language switching and strings. They do not cover router installation, VPN operation or real traffic. Results go to `work/<architecture>`. The report and combined ZIP go to `outputs`.

After packaging, run `sh tests/updater.sh` on Ubuntu x86-64. A temporary older client requests a release from an offline GitHub fixture. The test uses the real installer, checksums and package, simulates the OpenWrt service manager, then checks the version, login, preserved preferences and update result. Use `auto` for a separate overnight scheduling test. Only run the Python fixture through the bubblewrap wrapper.

## Versioning and publication

1. Set [VERSION](../VERSION) without a prefix, for example `0.2.0`. The embedded five-byte literal requires three single-digit components separated by dots. The build rejects other lengths. A version bump changes all six archives, so rebuild, test and refresh the reference hashes before packaging.
2. Inspect `outputs/release/`. The `work/release.py` script copies six verified archives under versioned fork names without changing their bytes, then adds `install.sh` and `SHA256SUMS`. The manifest contains seven entries. No digital signature is provided.
3. After checking `main`, create a separate tag matching `VERSION`, for example `v0.2.0`. Pushing this tag **publishes the files in a public GitHub Release**. Branch pushes and manual builds do not create releases.

The built-in updater compares versions using `vX.Y.Z` tags. The installer also recognizes the legacy `bloom-v0.1.0` tag. Run the new `install.sh` once to migrate from that release to fork updates.

The tag must point to the current tip of `main`. The workflow rejects downgrades and does not overwrite existing releases. Only the publish job receives `contents: write`.

The [upstream maintainer distributes the service and dashboard as binaries](https://github.com/Loretiks/bloom-router/issues/4#issuecomment-7996636512). Confirm redistribution terms with the maintainer before the first public release.
