# Bloom · next

[Русский](README.md) · [Stable branch](https://github.com/Vanilla-SilQ-HD/Bloom/tree/main) · [Preview builds](https://github.com/Vanilla-SilQ-HD/Bloom/actions/workflows/next.yml)

Bloom manages VLESS servers, subscriptions and traffic for individual apps or a dedicated network. The Go service and English and Russian dashboard build from this branch without Bloom Router archives. Traffic goes through a separate [Xray-core](https://github.com/XTLS/Xray-core/releases/tag/v26.12.31) process.

**This is a preview.** The default mode provides local SOCKS5. The optional router mode has been tested on isolated Linux networks. Physical OpenWrt and Keenetic routers have yet to be tested. The 0.2.x updater does not install `next`. Keep your existing installation in place.

![Bloom server list with a REALITY profile selected](docs/desktop-en.png)

## First run

Download `bloom-next-preview` from a successful [GitHub Actions run](https://github.com/Vanilla-SilQ-HD/Bloom/actions/workflows/next.yml). Extract the archive and the enclosed `bloom-next.tar.gz`. The `dist` directory contains Linux x86-64, ARM64, ARMv7, MIPSEL, MIPS, RISC-V 64 and Windows x64 builds. On Linux, verify the files with `(cd dist && sha256sum -c SHA256SUMS)`.

Run the appropriate executable without arguments to try the dashboard. To connect, supply the absolute path to a verified Xray build. Obtain Xray separately. The tests use version 26.12.31.

```powershell
.\dist\bloom-next-windows-x86_64.exe -xray "C:\Tools\Xray\xray.exe"
```

```sh
./dist/bloom-next-linux-x86_64 -xray /usr/local/bin/xray
```

1. Open `http://127.0.0.1:8765/` on the same device. Enter the `Access key` printed in the terminal. The key changes each time Bloom starts.
2. Add a server or subscription. Choose a server and click **Connect**.
3. For local mode, configure your app to use SOCKS5 at `127.0.0.1:10808` with DNS through the proxy. This listener supports TCP. Other applications keep their existing routes.
4. **Proxy ready** means the local SOCKS5 listener responded. To check the remote connection, set `-probe-url` at startup and click **Check**.

Signing out ends the dashboard session. To stop the proxy, click **Disconnect**. To stop Bloom, press `Ctrl+C` in the original terminal. [Mobile view](docs/mobile-en.png).

## Servers and subscriptions

- **Link** accepts a `vless://` URL with a UUID, host and port. Supported options include `type=tcp` or `raw`, `encryption=none`, and `security=tls` or `reality`. REALITY requires `sni` and `pbk` and accepts `sid`, `fp` and `spx`. Choose `xtls-rprx-vision` or `xtls-rprx-vision-udp443` to match your server. The Vision test for UDP port 443 uses the latter. Links cannot disable TLS verification. See [VLESS settings](https://xtls.github.io/en/config/outbounds/vless.html) and [transport options](https://xtls.github.io/en/config/transport.html).
- **List** accepts one link per line or a Base64 list. The text is visible as you type. Bloom skips duplicates and unsupported entries. The limits are 512 KiB per list and 256 servers in total.
- **Subscription** fetches a public HTTPS URL directly from the device running Bloom. The provider can see the device's external IP. Bloom rejects redirects, local addresses and special-use ranges. Only add trusted sources. You can have up to 16 subscriptions. Click **Refresh** to fetch an update.
- Search servers, filter by subscription and switch while connected. Switching restarts Xray and interrupts existing connections. If startup or the configured HTTPS check fails, Bloom tries to restart the previous profile. Without `-probe-url` the check only covers the local listener.
- Failed refreshes preserve the old list. If the active server has changed or disappeared, switch or disconnect before refreshing. Providers manage entries in subscriptions. Removing a subscription removes only its own servers.

## Options and storage

| Option | Effect |
| --- | --- |
| `-port 8765`, `-socks 10808` | Local dashboard and SOCKS5 ports. Other processes on this device can use SOCKS5 without authentication. |
| `-xray` | Absolute path to the Xray executable. Without it you can still manage and inspect profiles. |
| `-probe-url` | HTTPS test URL without credentials, query or fragment. Bloom sends a GET through SOCKS5 and requires a 2xx response. Redirects are disabled. |
| `-system-ca` | Use system trust roots for Xray TLS. Hostname and chain verification remain enabled. |
| `-state` | Absolute path to a dedicated private directory. Bloom restores the list, subscriptions and selection after restart. Connect manually. |

By default, the list stays in memory until Bloom exits. **With `-state`, complete links and credentials are written to `catalog.json` without encryption.** On Linux the service user must own the directory and file. Use `0700` for the directory and `0600` for the file. On Windows restrict the directory ACL. Give each instance its own directory. Keep the file, sign-in key and links private.

Bloom passes the configuration to Xray on standard input. The dashboard receives server names and subscription hosts without the original URLs, UUIDs or credentials. The browser remembers the language. A dashboard session lasts up to 12 hours in the current tab. A new sign-in ends the previous session.

## Linux router mode

**Use a separate test network with local console access.** You need privileges for network administration and transparent sockets, iproute2's `ip`, [Linux TPROXY support](https://docs.kernel.org/networking/tproxy.html), NAT, and nftables or iptables. Choose a dedicated incoming LAN interface with IPv4. Disable hardware and software flow offload in the lab. Accelerated flows can bypass these rules. Avoid running other traffic interceptors or Bloom 0.2.x at the same time.

This example uses a test network on `br-lan`. Supply your LAN interface name and the IPv4 address of a resolver reachable from the VPN server.

```sh
./dist/bloom-next-linux-x86_64 -xray /usr/local/bin/xray \
  -lan br-lan -dns 9.9.9.9 -firewall nft
```

For iptables, replace `nft` with `iptables`. When the kernel supports IPv6, ip6tables is also required. The dashboard listens on `127.0.0.1` only. To reach it remotely, forward its port over SSH from your computer, for example `ssh -N -L 8765:127.0.0.1:8765 user@router`.

- **Connect** installs rules for traffic entering the selected interface. Outbound IPv4 TCP and UDP go through VLESS. DNS on TCP and UDP port 53 goes to the chosen resolver through VLESS, including requests to the router itself. Clients see replies from the address they queried. DoH and DoT travel as ordinary connections.
- Direct forwarding from that interface is blocked, including IPv6 and ICMP. This also affects other routed subnets. Local router services other than DNS remain subject to the existing rules. Traffic originating on the router, including subscription downloads and VPN server name resolution, uses the system network.
- Once rules are installed, an Xray failure leaves the block in place. Reconnect or click **Remove block**. **Disconnect**, `Ctrl+C` and SIGTERM remove the rules and restore normal routing. Killing Bloom itself with SIGKILL can leave rules behind. An external firewall reload can remove them. This preview does not protect system startup or external rule changes.
- For troubleshooting, inspect the `inet bloom_next` table or `BLOOM_NEXT` chain and `bloom_next` comments, mark `0x424c`, priority `10561`, route table `20971` and ports `19451` and `19453`. If cleanup fails, retry from the dashboard. After an abrupt shutdown check the lab state before restarting. Avoid flushing shared chains.

[Router dashboard in the isolated lab](docs/lan-en.png). This build has no OpenWrt or Keenetic startup services, installer or migration from 0.2.x.

## Build and test

Use Go 1.25 or newer, a POSIX shell and `sha256sum`. The dashboard is embedded. The build has no external Go module dependencies.

```sh
go test ./...
go build -trimpath -o bloom-next .
sh build.sh
```

Additional Linux x86-64 tests use Python 3, QEMU user mode, Chrome, Node.js 24 and a separate Xray binary. Only point `BLOOM_TEST_XRAY` at an executable you trust. The browser test requires free ports 28561 and 28562.

```sh
export BLOOM_TEST_XRAY=/usr/local/bin/xray
go test -race -v -count=1 ./...
python3 tests/smoke.py --qemu-dir /usr/bin
npm ci --prefix tests --ignore-scripts
npm --prefix tests test
```

The network test uses `unshare`, OpenSSL, iproute2 and the selected firewall. A client, router and provider run in separate Linux network namespaces. All addresses and certificates are test fixtures. It covers HTTPS subscriptions, TLS, REALITY Vision, TCP, UDP, DNS, IPv6 blocking, Xray failure and cleanup.

```sh
export BLOOM_TEST_APP="$PWD/dist/bloom-next-linux-x86_64"
timeout 65 unshare -Urn python3 -Bu tests/lan.py nft
timeout 65 unshare -Urn python3 -Bu tests/lan.py iptables
```

[GitHub Actions](https://github.com/Vanilla-SilQ-HD/Bloom/blob/next/.github/workflows/next.yml) retains the preview artifact for seven days. The startup and API tests run on all six Linux builds. The network test runs on Linux x86-64. This workflow does not publish releases.
