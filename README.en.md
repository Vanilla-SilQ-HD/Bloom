<p align="center"><img src="docs/logo.svg" width="72" alt=""></p>
<h1 align="center">Bloom</h1>
<p align="center">
  Russian and English dashboard for Bloom Router · UI 2
</p>
<p align="center">
  <a href="README.md">Русский</a> · <strong>English</strong> ·
  <a href="https://github.com/Vanilla-SilQ-HD/Bloom/actions">Builds</a> ·
  <a href="ui/README.en.md">Build locally</a>
</p>

Bloom lets you manage your router’s VPN from a browser. This unofficial fork of [Bloom Router 0.1.1](https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1) improves the Russian and English translations, routing profile descriptions and diagnostic messages.

**To change the language**, open **Appearance → Language** and choose **English** or **Русский**. In the Russian dashboard, look for **Оформление → Язык**.

![Bloom dashboard in English showing rule priority, exceptions and routing profiles](docs/screenshots/ui2-routing-en.png)

## What changed in UI 2

- We made 540 edits. For example, the dashboard now explains the order in which Bloom checks rules and where each routing profile sends traffic.
- Built-in profile names, diagnostic messages and list descriptions follow the dashboard language. Custom profiles keep their original names.
- We left 12 strings unchanged pending review. The [translation plan](ui/work/plan.json) records each decision.

The builder replaces only `app.js`, `index.html` and `i18n/en.json` in the upstream packages. The service and VPN core stay intact. The dashboard still reports version `0.1.1`.

> The [installer](install.sh) downloads upstream Bloom. For UI 2, download a fork build or [build it locally](ui/README.en.md). An upstream update may restore the original dashboard.

## Download a build

1. Sign in to GitHub and find **Build Bloom UI 2** under [Actions](https://github.com/Vanilla-SilQ-HD/Bloom/actions).
2. Pick a successful push or manual run for your branch. Under **Artifacts**, download **Bloom-0.1.1-ui2**. Artifacts expire after 14 days.
3. Extract the ZIP and choose the matching `.tar.gz` archive for your router. This build does not include `.ipk` or `.apk` packages.

| Processor | Archive |
| --- | --- |
| ARM64 / AArch64 | `bloom-aarch64-0.1.1-ui2.tar.gz` |
| ARMv7 (32-bit) | `bloom-armv7-0.1.1-ui2.tar.gz` |
| MIPS, big-endian | `bloom-mips-0.1.1-ui2.tar.gz` |
| MIPS, little-endian | `bloom-mipsel-0.1.1-ui2.tar.gz` |
| RISC-V (64-bit) | `bloom-riscv64-0.1.1-ui2.tar.gz` |
| x86-64 / AMD64 | `bloom-x86_64-0.1.1-ui2.tar.gz` |

**For MIPS**, check your firmware documentation for the byte order. The diagnostics screen can show `mips` for both variants.

To verify all six packages, run `sha256sum -c SHA256SUMS-ui2.txt` in the extracted ZIP directory using Linux or Git Bash. The [reference checksums](ui/reference-sha256.txt) are also in the repository.

## Build and verification

[GitHub Actions](.github/workflows/build.yml) builds the packages when files in `ui/` or the workflow itself change. Pull requests to `main` run the checks without uploading artifacts. The builder verifies the SHA-256 hashes of the original archives and checks that every byte outside the three dashboard resources in each unpacked archive is unchanged. GitHub Actions then compares all six packages with the reference builds.

The reference builds passed [QEMU and Chrome tests](ui/README.en.md) in both languages. These tests cover login, language switching, navigation and all 256 dashboard resources. They do not cover installation on a physical router or live VPN traffic.

## Upstream project and licenses

The [upstream v0.1.1 guide](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.en.md) covers router compatibility, setup and removal. Its [license section](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.en.md#license) lists components and data sources, including [xray-rust](https://github.com/Loretiks/xray-rust/tree/openwrt-tproxy), [geo databases](https://github.com/runetfreedom/russia-v2ray-rules-dat) and [xterm.js](https://github.com/xtermjs/xterm.js).

[Upstream project by Loretiks](https://github.com/Loretiks/bloom-router) · [Source archives and SHA-256 hashes](ui/work/sources.json) · [Dashboard tests](ui/work/test-all.py)
