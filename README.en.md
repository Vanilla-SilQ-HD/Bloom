# Bloom · next

[Русский](README.md) · [Stable branch](https://github.com/Vanilla-SilQ-HD/Bloom/tree/main) · [Preview builds](https://github.com/Vanilla-SilQ-HD/Bloom/actions/workflows/next.yml)

Bloom manages VLESS servers, subscriptions and traffic for individual apps or a dedicated network. The Go service and English and Russian dashboard build from this branch without Bloom Router archives. Traffic goes through a separate [Xray-core](https://github.com/XTLS/Xray-core/releases/tag/v26.12.31) process.

**Preview `0.3.0-preview.1`.** The default mode provides local SOCKS5. The optional router mode has been tested on OpenWrt 24.10.2 x86-64 in QEMU and isolated Linux with simulated Entware and `opkg`. Physical OpenWrt and Keenetic routers have yet to be tested. The 0.2.x updater does not install `next` previews. Keep your existing installation in place.

![Bloom server list with a REALITY profile selected](docs/desktop-en.png)

## First run

Download `bloom-next-preview` from a successful [GitHub Actions run](https://github.com/Vanilla-SilQ-HD/Bloom/actions/workflows/next.yml). Extract the archive and the enclosed `bloom-next.tar.gz`. The `dist` directory contains Linux x86-64, ARM64, ARMv7, MIPSEL, MIPS, RISC-V 64 and Windows x64 builds. On Linux, verify the files with `(cd dist && sha256sum -c SHA256SUMS)`.

Run the appropriate executable without arguments to try the dashboard. For a manual start, supply an absolute path to a verified Xray build to connect. The archive excludes Xray. The router service installer can download it automatically.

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
| `-xray` | For a manual start, provide the absolute path to Xray. Without it you can still manage and inspect profiles. The service installer also accepts `auto`. |
| `-probe-url` | HTTPS test URL without credentials, query or fragment. Bloom sends a GET through SOCKS5 and requires a 2xx response. Redirects are disabled. |
| `-system-ca` | Use system trust roots for Xray TLS. Hostname and chain verification remain enabled. |
| `-state` | Absolute path to a dedicated private directory. Stores servers, subscriptions, selection, rules and recovery settings. Connect manually the first time. |

By default, the list stays in memory until Bloom exits. **With `-state`, complete links and credentials are written to `catalog.json` without encryption.** On Linux the service user must own the directory and file. Use `0700` for the directory and `0600` for the file. On Windows restrict the directory ACL. Give each instance its own directory. Keep the file, sign-in key and links private.

Bloom passes the configuration to Xray on standard input. The dashboard receives server names and subscription hosts without the original URLs, UUIDs or credentials. The browser remembers the language. A dashboard session lasts up to 12 hours in the current tab. A new sign-in ends the previous session.

## Linux router mode

**Use a separate test network with local console access.** You need privileges for network administration and transparent sockets, `ip` with policy routing support, [Linux TPROXY support](https://docs.kernel.org/networking/tproxy.html), NAT, and nftables or iptables. Choose a dedicated incoming LAN interface with IPv4. Disable hardware and software flow offload in the lab. Accelerated flows can bypass these rules. Avoid running other traffic interceptors or Bloom 0.2.x at the same time.

This example uses a test network on `br-lan`. Supply your LAN interface name and the IPv4 address of a resolver reachable from the VPN server.

```sh
./dist/bloom-next-linux-x86_64 -xray /usr/local/bin/xray \
  -lan br-lan -dns 9.9.9.9 -firewall nft
```

For iptables, replace `nft` with `iptables`. When the kernel supports IPv6, ip6tables is also required. The dashboard listens on `127.0.0.1` only. To reach it remotely, forward its port over SSH from your computer, for example `ssh -N -L 8765:127.0.0.1:8765 user@router`.

- **Connect** installs rules for traffic entering the selected interface. Outbound IPv4 TCP and UDP go through VLESS by default, subject to your rules. DNS on TCP and UDP port 53 goes to the chosen resolver through VLESS, including requests to the router itself. Clients see replies from the address they queried. DoH and DoT travel as ordinary connections.
- Direct forwarding from that interface is blocked, including IPv6 and ICMP. This also affects other routed subnets. Local router services other than DNS remain subject to the existing rules. Traffic originating on the router, including subscription downloads and VPN server name resolution, uses the system network.
- Once the rules are installed, an Xray failure leaves the block in place. Reconnect or click **Remove block**. **Disconnect** restores normal routing. For a manual start, `Ctrl+C` and SIGTERM also remove the rules. SIGKILL may leave rules behind. The installed service has additional startup protection.
- For troubleshooting, inspect the `inet bloom_next` table or `BLOOM_NEXT` chain and `bloom_next` comments, mark `0x424c`, priority `10561`, route table `213` and ports `19451` and `19453`. If cleanup fails, retry from the dashboard. After an abrupt shutdown check the lab state before restarting. Avoid flushing shared chains.

[Router dashboard in the isolated lab](docs/lan-en.png)

## Install on OpenWrt or Keenetic with Entware

The standalone `bloom-next` service leaves the Bloom 0.2.x installation in place. Back up your existing settings. If you want to migrate them, follow the instructions below **before installing**. Before enabling LAN mode, stop the old service, disable its startup and make sure its rules and event handlers are inactive. The installer will refuse LAN mode if it finds standard startup entries for 0.2.x.

Use a trusted archive. The installer checks the selected program against `dist/SHA256SUMS`. Verify the archive’s origin separately. You need root, `sh`, `awk`, `sed`, `sha256sum`, an executable filesystem and enough space for installation and rollback. For GitHub downloads, check the router clock and system trust roots.

| Platform | Service | Settings | Default LAN firewall |
| --- | --- | --- | --- |
| OpenWrt with procd | `/etc/init.d/bloom-next` | `/etc/bloom-next` | nftables |
| Keenetic with [Entware](https://bin.entware.net/) | `/opt/etc/init.d/S99bloom-next` | `/opt/etc/bloom-next` | iptables |

On Keenetic, use an executable `/opt` filesystem with Unix permissions, a working `/opt/bin/opkg` and [rc.unslung](https://github.com/Entware/rtndev/blob/master/entware-opt/files/rc.unslung) configured to run when the volume mounts. Check kernel support for TPROXY separately. Run `ip -4 addr` to find your LAN interface. Its name depends on the device. To save space, copy only `install-next.sh`, `dist/SHA256SUMS` and the selected executable in `dist/` to your router. Run commands from the extracted directory.

```sh
# OpenWrt
sh install-next.sh --dry-run -lan br-lan -dns 9.9.9.9
sh install-next.sh --install -lan br-lan -dns 9.9.9.9
cat /etc/bloom-next/access.key

# Keenetic with Entware
sh install-next.sh --dry-run -lan br0 -dns 9.9.9.9
sh install-next.sh --install -lan br0 -dns 9.9.9.9
cat /opt/etc/bloom-next/access.key
```

Choose one block and adjust the LAN interface and DNS address. For local SOCKS5, omit `-lan` and `-dns`. For automatic selection, add `-probe-url` with your HTTPS endpoint. `--dry-run` checks arguments and required programs without installing or downloading anything. Bloom tests the actual firewall rules when you connect.

The service starts immediately on `--install`. On first use, open the dashboard through the SSH tunnel, sign in with the key and connect manually. The key changes on every start. To reconfigure the service, repeat the installation with all desired options. To change the protected interface or firewall or turn off startup protection, click **Disconnect**, uninstall and install again. Both init scripts accept `start`, `stop`, `restart` and `status`.

```sh
sh install-next.sh --uninstall --dry-run
sh install-next.sh --uninstall
```

Removal stops the service and keeps `catalog.json`. This file still contains secrets and the saved connection state. Reinstalling can resume a previously active connection. Click **Disconnect** before removing Bloom to prevent this.

## Import from 0.2.x

Use a local copy of the data from a stopped 0.2.x service. The example uses `/etc/bloom` for OpenWrt. On Entware substitute `/opt/etc/bloom` and `/opt/etc/bloom-next`. If a catalog or a `next` service already exists, use a fresh destination for a test import.

```sh
sh install-next.sh --migrate /etc/bloom -state /etc/bloom-next --dry-run
sh install-next.sh --migrate /etc/bloom -state /etc/bloom-next
```

- Bloom reads `subscriptions.json` and, if present, `selection.json`, `settings.json`, `routing.json` and `devices.json`. It imports supported VLESS links, cached public HTTPS subscriptions, names, selection, language, IPv4 DNS and the connection startup preference. Check the selected server if the original one could not be imported. A language chosen in the browser takes priority. An explicit `-dns` overrides the imported resolver.
- Review the skip counts first. The importer stays offline, leaves the VPN disconnected, preserves source files and refuses to replace an existing `catalog.json`. It skips encrypted backups, the old dashboard password, system lists, update jobs and incompatible profiles.
- For device rules, add `-device-map /root/devices-map.json` to both commands. Reserve the address in DHCP first. A sample file contains `{"02:22:33:44:55:66":"192.168.9.2"}`. Explicit exceptions to VPN routing require `-import-direct` and are skipped by default. Review the rule order before connecting.

## Routing and recovery

Rules apply only to the selected LAN interface. Add up to 256 conditions and arrange them in order. **The first match wins**. Choose VPN, block or direct access for each condition. Direct access exposes your network’s public IP to the destination. Applying rules in active LAN mode restarts Xray and interrupts existing connections. If startup or the configured HTTPS check fails, Bloom attempts to restore the previous rules.

- A domain includes its subdomains and requires a visible name in HTTP, TLS or QUIC. Encrypted names may not match. Name detection preserves the original destination. See [Xray routing](https://xtls.github.io/en/config/routing.html).
- Use a destination IPv4 address or network prefix such as `198.51.100.0/24`. Device rules match a fixed source IPv4 address. A client can change its IP.
- Intercepted DNS on port 53, the local proxy and HTTPS checks stay on the VPN. Direct routing is intended for external IPv4 addresses. Private ranges are blocked on the direct outbound.

**Recovery** has three settings. A fresh service installation enables the first two. Without a state directory all three start off.

1. **Restart Xray** retries after a crash with increasing delays. In LAN mode Bloom also watches the main IPv4 default route. After a WAN interface, gateway or address change, or a detected outage, it waits for two identical samples before restarting Xray with forwarding still blocked. This recovers stalled UDP sessions and interrupts active TCP connections. Policy routes in other tables and brief outages between samples may go unnoticed.
2. **Connect on startup** requires `-state`. Bloom remembers whether the VPN was on. Disconnecting manually cancels automatic reconnection and disarms startup protection.
3. **Automatic server selection** includes Xray recovery and requires `-probe-url`. The default `-check-every` interval is 45 seconds. Values from `3s` to `1h` are accepted. After two failed checks, Bloom tests another server from the same subscription in a separate Xray process. Manually added servers form their own group. Bloom switches only after an HTTPS success. If the test site itself is down, the current server stays selected.

## Xray and startup protection

On first installation the service installer selects the [Xray-core 26.12.31](https://github.com/XTLS/Xray-core/releases/tag/v26.12.31) archive for your CPU. It checks the archive size and SHA‑256, extracts only `xray` and checks the executable SHA‑256 before placing it in the settings directory. The filenames and digests are pinned in [artifacts.go](https://github.com/Vanilla-SilQ-HD/Bloom/blob/next/artifacts.go). Allow room for the ZIP in the temporary directory and the extracted program on persistent storage.

- For offline installation, add `-xray-zip /tmp/Xray-linux-64.zip`, using the exact archive for your CPU. This example is for x86‑64.
- To manage Xray yourself, supply `-xray /opt/sbin/xray` or your own absolute path. You remain responsible for this executable.
- Reinstalling keeps the selected Xray. Pass `-xray auto` to use the version pinned by this installer. Reinstalling can recover a missing managed executable. If its digest has changed, investigate the change and preserve the file separately before recovery.

For LAN mode, the default protection applies to a saved active VPN connection with **Connect on startup** enabled. Separate rules block IPv4 and IPv6 forwarding from the selected LAN and DNS requests to the router on TCP and UDP port 53. They remain in place during a normal service stop or restart. SOCKS5 mode and installations with `-boot-guard=false` omit these rules.

On OpenWrt, `S17bloom-next` starts the guard. On Entware, `/opt/etc/init.d/S00bloom-next-guard` runs before `S99bloom-next`. **Direct traffic is possible before the script runs**, including before Keenetic mounts `/opt`. Flow offloading, external firewall resets and changes by KeeneticOS require separate testing. Traffic generated by the router itself, including GitHub requests, uses the system route.

To resume direct access, click **Disconnect** or **Remove block**. If the service is already stopped, run `sh install-next.sh --release-guard` as root. This cancels automatic reconnection for the saved connection and releases the startup guard. After an abrupt termination, check for leftover Bloom rules.

## Backups and updates

**Create backup** saves servers, subscription credentials, rules and recovery settings to a `.bloom` file. Use a separate password of at least 12 characters and at most 256 bytes. The format uses AES‑256‑GCM and PBKDF2‑HMAC‑SHA256 with 600,000 iterations and a random salt. Keep the password separately. The live `catalog.json` stays unencrypted. Backups exclude the dashboard key, Xray, service files and service configuration.

**Restore** first shows counts of servers, subscriptions, rules and direct exceptions. Disconnect the VPN before replacing the catalog. After confirmation, review the rules, connect manually and enable automatic server selection again if needed. Without `-state`, restored data stays in memory only. Use the 0.2.x importer for legacy data.

The dashboard displays your version and can check [stable Bloom releases](https://github.com/Vanilla-SilQ-HD/Bloom/releases). The router service can install updates. **Automatic updates are off by default.** Enable them in the dashboard or pass `-auto-update` during installation. The first check occurs about one minute after startup, then once a day. To check the version and install an available update manually, use the installed program.

```sh
# OpenWrt. On Entware use /opt/sbin/bloom-next
/usr/bin/bloom-next -version
/usr/bin/bloom-next -check-update
/usr/bin/bloom-next -update
```

Bloom accepts a newer stable `vX.Y.Z` tag starting with `v0.3.0`. Publish the individual `dist/bloom-next-linux-*` assets with their original filenames. The updater verifies the filename, URL, size and [SHA‑256 from the GitHub API](https://docs.github.com/en/rest/releases/assets), then checks the target platform, project path and program version. Trust depends on HTTPS and repository access. Releases have no independent signature yet.

Upgrading briefly interrupts connections, retains settings and Xray, and rotates the dashboard key. If startup fails, the installer tries to restore the previous files and service. Make a backup and ensure SSH access before upgrading. Check the connection after restart.

## Build and test

Use Go 1.25 or newer, a POSIX shell and `sha256sum`. The dashboard is embedded. The build has no external Go module dependencies.

```sh
go test ./...
go build -trimpath -o bloom-next .
sh build.sh
```

Additional Linux x86-64 tests use Python 3, Bubblewrap, QEMU user mode, Chrome, Node.js 24 and a separate Xray binary. Only point `BLOOM_TEST_XRAY` at an executable you trust. The browser test requires free ports 28561 and 28562.

```sh
export BLOOM_TEST_XRAY=/usr/local/bin/xray
go test -race -v -count=1 ./...
python3 tests/smoke.py --qemu-dir /usr/bin
python3 -Bu tests/install.py
npm ci --prefix tests --ignore-scripts
npm --prefix tests test
```

The network test uses `unshare`, OpenSSL, iproute2 and the selected firewall. A client, router and provider run in separate Linux network namespaces. All addresses and certificates are test fixtures. It covers subscriptions, TLS, REALITY Vision, TCP, UDP, DNS, IPv6, rule order, startup protection, restart, UDP port reuse after WAN changes and automatic server selection. The browser test checks both languages and backup restoration. To exercise Xray downloads and updates in Bubblewrap, set `BLOOM_TEST_BUNDLE` and `BLOOM_TEST_UPGRADE` as in CI. The test HTTPS server is reachable only over the lab’s loopback interface.

```sh
export BLOOM_TEST_APP="$PWD/dist/bloom-next-linux-x86_64"
timeout 65 unshare -Urn python3 -Bu tests/lan.py nft
timeout 65 unshare -Urn python3 -Bu tests/lan.py iptables
```

[GitHub Actions](https://github.com/Vanilla-SilQ-HD/Bloom/blob/next/.github/workflows/next.yml) retains the preview artifact for seven days. The startup and API tests run on all six Linux builds. The network test runs on Linux x86-64. This workflow does not publish releases.
