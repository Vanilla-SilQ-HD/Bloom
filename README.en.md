# Bloom · next

[Русский](README.md) · [Stable Bloom for routers](https://github.com/Vanilla-SilQ-HD/Bloom/tree/main) · [Preview builds](https://github.com/Vanilla-SilQ-HD/Bloom/actions/workflows/next.yml)

This preview runs on one device. The Go service and the English and Russian dashboard build from this branch without Bloom Router archives. Bloom launches a separate [Xray-core](https://github.com/XTLS/Xray-core/releases/tag/v26.12.31) process for traffic.

**Only apps configured to use SOCKS5 use this proxy.** Device routes, router DNS and firewall rules stay intact. The 0.2.x updater does not install this branch. Keep your existing router service in place.

![Bloom with a demonstration profile and a running local SOCKS5 proxy](docs/desktop-en.png)

## First run

Download `bloom-next-preview` from a successful run of this branch and extract the archive and the enclosed `bloom-next.tar.gz`. The `dist` directory contains Linux builds for x86-64, ARM64, ARMv7, MIPSEL, MIPS and RISC-V 64, plus Windows x64. On Linux, run `(cd dist && sha256sum -c SHA256SUMS)` to verify the files.

To explore the dashboard without a connection, run Bloom in a terminal. On Windows, use PowerShell.

```powershell
.\dist\bloom-next-windows-x86_64.exe
```

On Linux x86-64, use this command.

```sh
./dist/bloom-next-linux-x86_64
```

For a working connection, supply the absolute path to your own Xray executable at startup. The archive excludes Xray. Verify its origin before running it. The tests use Xray 26.12.31.

```powershell
.\dist\bloom-next-windows-x86_64.exe -xray "C:\Tools\Xray\xray.exe"
```

```sh
./dist/bloom-next-linux-x86_64 -xray /usr/local/bin/xray
```

1. Open `http://127.0.0.1:8765/` on the same computer. Paste the Access key printed by Bloom. Each start generates a new key.
2. Enter one `vless://` link with a UUID, host, port and `security=tls`. Bloom accepts `type=tcp` or `type=raw`, `encryption=none`, `headerType=none` and optional `sni`. Unsupported parameters are rejected.
3. Select **Connect**. In the client app choose SOCKS5, set the host to `127.0.0.1` and port to `10808`, and enable DNS resolution through the proxy. **Proxy ready** confirms a local SOCKS5 handshake. Check remote connectivity separately.

Select **Disconnect** to stop Xray and release the port. Signing out ends the dashboard session and leaves the proxy running. Press `Ctrl+C` in the original terminal to stop Bloom. Re-enter the profile after a restart.

## Startup options

| Option | Effect |
| --- | --- |
| `-port 8765` | Dashboard port on `127.0.0.1`. |
| `-socks 10808` | A separate local SOCKS5 port. Bloom leaves occupied ports alone. |
| `-xray` | Absolute Xray executable path. Omit for sign-in and profile preview only. |
| `-probe-url` | Your HTTPS test URL without credentials, query or fragment. **Check** sends a GET through SOCKS5 and expects a 2xx response. Redirects are disabled. The default check makes no external request. |
| `-system-ca` | Use system trust roots for Xray TLS. Certificate chain and host name validation remain enabled. |

## Preview limitations

- SOCKS5 listens on `127.0.0.1` without a password. Other local processes can use it. Run this preview on a trusted device. Xray may use the system resolver for the server’s own hostname.
- Bloom passes the configuration to Xray on standard input. The API omits the original link and UUID. The browser remembers the language and holds a session token in the current tab for up to 12 hours. A new login revokes the previous session.
- The current scope is one profile and TCP. Subscriptions, REALITY, UDP, transparent routing, Kill Switch, migrating 0.2.x settings and OpenWrt and Keenetic services are future work. A matching CPU build alone does not establish firmware compatibility.
- Tests cover sign-in and profile import across all six Linux builds. HTTPS over VLESS with TLS and rejection of an incorrect server name are tested on Linux x86-64. [Mobile dashboard](docs/mobile-en.png).

## Build and test

Use Go 1.25 or newer. The application uses the standard library only. Run these commands from the repository root.

```sh
go test ./...
go build -trimpath -o bloom-next .
sh build.sh
```

Cross-compiling all seven targets requires a POSIX shell and `sha256sum`. Additional tests on Linux x86-64 use Python 3, QEMU user mode, Chrome, Node.js 24 and a separate Xray binary. Only point `BLOOM_TEST_XRAY` at an executable you trust.

```sh
export BLOOM_TEST_XRAY=/usr/local/bin/xray
go test -race -v -count=1 ./...
python3 tests/smoke.py --qemu-dir /usr/bin
npm ci --prefix tests --ignore-scripts
npm --prefix tests test
```

The HTTPS test uses loopback addresses and a temporary certificate. The browser test needs ports 28561 and 28562. [GitHub Actions](.github/workflows/next.yml) retains the preview artifact for seven days. It does not publish releases or modify the stable branch.
