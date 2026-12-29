# Bloom · UI 2

[Русский](README.md) · [Back to Bloom](../README.en.md)

This unofficial fork updates the Russian and English dashboard in the [Bloom Router v0.1.1 release](https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1). The builder produces tar.gz archives for aarch64, armv7, mips, mipsel, riscv64 and x86_64.

## GitHub Actions

The [workflow](../.github/workflows/build.yml) runs on pushes that change `ui/` or the workflow itself and on pull requests to `main` with those changes. Once the file is on the default branch, you can [start it manually](https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow) under **Actions → Build Bloom UI 2 → Run workflow**.

The Windows x64 runner uses Python 3.15.3 and a [pinned Zopfli wheel](requirements-ci.txt). Successful push and manual runs keep **Bloom-0.1.1-ui2** under **Artifacts** for 14 days. Pull requests only build and verify the packages. The workflow does not publish releases.

After editing translations, test the new packages locally in QEMU before updating the [reference hashes](reference-sha256.txt) from `outputs/SHA256SUMS-ui2.txt`. Any mismatch fails the workflow.

## Build

Run these commands in PowerShell from the repository root. The reference build used Python 3.15.3.

```powershell
Set-Location ui
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install zopfli==0.4.3
.\.venv\Scripts\python.exe work/build.py
```

The script downloads the six upstream archives listed in `work/sources.json` and verifies their SHA-256 hashes. To build offline, install the dependency first and save each original archive as `work/bloom-<architecture>.tar.gz`. The builder rejects unexpected hashes and overwrites previous build results.

The patch applies 540 changes from `work/plan.json` and leaves 12 entries marked “Проверить” pending review. It replaces three embedded gzip resources at their original lengths. Restoring those resources must reproduce the original uncompressed tar byte for byte. Check resource offsets and formats before adapting the scripts to another release.

Find the packages in `outputs` and compare their hashes with `reference-sha256.txt`. Compression library versions can affect archive hashes. Bloom still reports version 0.1.1. An upstream update may replace the modified dashboard.

## Test

Stay in the `ui` directory. The test setup uses Windows, Node.js 26.15.1, Chrome in the default Program Files directory and Ubuntu on WSL 2 with Python 3, bubblewrap and namespace isolation. Place the static QEMU user-mode 10.2.1 executables in `work/usr/bin` using the names qemu-aarch64, qemu-arm, qemu-mips, qemu-mipsel, qemu-riscv64 and qemu-x86_64. Keep LF line endings in `multi.sh`.

```powershell
npm install --prefix work --no-save playwright-core@1.66.1
.\.venv\Scripts\python.exe work/test-all.py
```

The tests launch Bloom with temporary settings and a random password in a loopback-only sandbox. Run `ui2relay.py` only through `multi.sh`. The sandbox provides a sample OpenWrt 24.10.2 release label. Tests cover HTTP responses, browser screens, language switching and strings. They do not cover router installation, VPN operation or real traffic. Results go to `work/<architecture>`. The report and combined ZIP go to `outputs`.

## Distribution

The [upstream maintainer distributes the service and dashboard as binaries](https://github.com/Loretiks/bloom-router/issues/4#issuecomment-7996636512). Check redistribution terms with the maintainer before publishing modified packages. The build scripts do not publish artifacts.
