# Bloom · next

[Русский](README.md) · [Stable branch](https://github.com/Vanilla-SilQ-HD/Bloom/tree/main) · [Preview builds](https://github.com/Vanilla-SilQ-HD/Bloom/actions/workflows/next.yml)

Bloom manages VLESS servers, subscriptions and traffic for individual apps or a dedicated network. The Go service and English and Russian dashboard build from this branch without Bloom Router archives. Traffic goes through a separate [Xray-core](https://github.com/XTLS/Xray-core/releases/tag/v26.12.31) process.

**Preview `0.3.0-preview.6`.** The default mode provides local SOCKS5. The optional router mode has been tested on OpenWrt 21.02.7 and 22.03.7 (x86-64), 24.10.2 (x86-64, MIPS and MIPSEL) in QEMU and isolated Linux with simulated Entware and `opkg`. Physical OpenWrt and Keenetic routers have yet to be tested. The 0.2.x updater does not install `next` previews. Keep your existing installation in place. Back up your data before upgrading from another `next` preview. Older builds may reject the new catalog fields.

![Bloom server list with a REALITY profile selected](docs/desktop-en.png)

## First run

Download `bloom-next-preview` from a successful [GitHub Actions run](https://github.com/Vanilla-SilQ-HD/Bloom/actions/workflows/next.yml). Extract the archive and the enclosed `bloom-next.tar.gz`. The `dist` directory contains Linux x86-64, ARM64, ARMv7, MIPSEL, MIPS, RISC-V 64 and Windows x64 builds. On Linux, verify the files with `(cd dist && sha256sum -c SHA256SUMS)`.

Run the appropriate executable without arguments to try the dashboard. For a manual start, supply an absolute path to a verified Xray build to connect. The package includes Xray for MIPS and MIPSEL. For other supported router architectures, the installer can download Xray automatically.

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

- **Link** accepts a `vless://` URL with a UUID, host and port. Use `security=tls` or `security=reality`. If present, `encryption` must be `none`. REALITY requires `sni` and `pbk` and accepts `sid`, `fp` and `spx`. For TCP, choose `xtls-rprx-vision` or `xtls-rprx-vision-udp443` to match your server. The Vision test for UDP port 443 uses the latter. Links cannot disable TLS verification. See [VLESS settings](https://xtls.github.io/en/config/outbounds/vless.html) and [transport options](https://xtls.github.io/en/config/transport.html).
- **List** accepts one link per line or a Base64 list. The text is visible as you type. Bloom skips duplicates and unsupported entries. The limits are 512 KiB per list and 256 servers in total.
- **Subscription** fetches a public HTTPS URL directly from the device running Bloom. The provider can see the device's external IP. Bloom rejects redirects, local addresses and special-use ranges. Only add trusted sources. You can have up to 16 subscriptions. Click **Refresh** to fetch an update.
- Search servers, filter by subscription and switch while connected. Switching restarts Xray and interrupts existing connections. If startup or the configured HTTPS check fails, Bloom tries to restart the previous profile. Without `-probe-url` the check only covers the local listener.
- Failed refreshes preserve the old list. If the active server has changed or disappeared, switch or disconnect before refreshing. Providers manage entries in subscriptions. Removing a subscription removes only its own servers.
- Star a server and choose the **Favorites** filter. Automatic selection tries favorites in the same group first. Click the pencil to rename a server. Clear the name to restore the original. You can hide an unselected subscription server if the subscription has other servers. To bring back hidden entries, click **Show hidden servers on refresh** and refresh the subscription.

### VLESS transports

The `type` parameter in a [VLESS link](https://github.com/XTLS/Xray-core/discussions/716) selects the transport. When your catalog contains multiple transports, a [filter](docs/transports-en.png) appears next to the search box. You can search for either `ws` or `WebSocket`.

| Transport | Security | Link parameters |
| --- | --- | --- |
| TCP | TLS or REALITY | `type=tcp`, `type=raw` or omit `type`. Vision requires TCP |
| [WebSocket](https://xtls.github.io/en/config/transports/websocket.html) | TLS | `type=ws`, `host` and `path`. ALPN is `http/1.1` |
| [HTTPUpgrade](https://xtls.github.io/en/config/transports/httpupgrade.html) | TLS | `type=httpupgrade`, `host` and `path`. ALPN is `http/1.1` |
| [gRPC](https://xtls.github.io/en/config/transports/grpc.html) | TLS or REALITY | `type=grpc`, `serviceName` and `authority`. Choose `mode=gun` (default) or `multi`. For TLS, `h2` must come first in ALPN |
| [XHTTP](https://xtls.github.io/en/config/transports/xhttp.html) | TLS or REALITY | `type=xhttp` or `splithttp`, `host` and `path`. Choose `mode=auto` (default), `packet-up`, `stream-up` or `stream-one` |

Use the settings in your provider’s link. The default `path` is `/`. For XHTTP streaming over TLS, put `h2` first if you specify ALPN. Omit `alpn` for REALITY. Bloom rejects custom headers and advanced `extra` settings. It accepts an empty `{}` object for compatibility with XHTTP exports. During configuration checks, [Xray 26.12.31](https://github.com/XTLS/Xray-core/releases/tag/v26.12.31) marks WebSocket, HTTPUpgrade and gRPC as deprecated. They still work in this version.

After a list import or subscription refresh, the dashboard shows how many entries it skipped and why. A failed refresh has its own error breakdown beside the report for the saved list. Reports omit original links, paths and gRPC service names. Different paths identify distinct connections even when the server address and display name match.

### Automatic subscription refresh

Under **Subscriptions**, open [Schedule](docs/schedule-en.png) and enable **Refresh automatically**. The default is manual refresh. Enabling the schedule also covers new subscriptions. While Bloom is running, it contacts providers over HTTPS directly from the device, even when the VPN is off. Providers see the device's public IP.

- Choose 1, 3, 6, 12 or 24 hours as the default interval. The initial setting is 12 hours.
- For each subscription, choose **Auto**, a fixed interval or **Manual only**. **Auto** honors the provider's `Profile-Update-Interval` header for whole hours from 1 through 168. Otherwise the default interval applies.
- Bloom checks the local schedule every 15 seconds and refreshes one overdue subscription at a time. On failure it tries again after 15 minutes, then 30 minutes and then once per hour. Restarting Bloom resets the retry delay.
- If the provider removes the selected server or changes its connection settings, background refresh keeps the old list even when the VPN is off. Review the source and refresh manually. The dashboard shows the next check and any errors.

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
- For troubleshooting, inspect the `inet bloom_next` table or chains starting with `BLOOM_NEXT_` and comments starting with `bloom_next_`, mark `0x424c`, priorities `10561` and `10562`, route table `213` and ports `19451` and `19453`. If cleanup fails, retry from the dashboard. After an abrupt shutdown check the lab state before restarting. Avoid flushing shared chains.

[Router dashboard in the isolated lab](docs/lan-en.png)

### LAN rule recovery

Starting with `0.3.0-preview.5`, Bloom compares firewall and routing rules with those it installed at connection time. It checks every two seconds, on reconnect and when you click **Check**. If the kernel sends [Netlink notifications](https://man7.org/linux/man-pages/man7/netlink.7.html) for changes to Bloom’s nftables tables, the service checks sooner. Bloom restores missing entries independently of automatic server selection, without restarting Xray. The **Recovery** section counts verified repairs until Bloom exits.

If Bloom cannot read, restore or verify the rules, the dashboard shows [LAN protection unverified](docs/routing-warning-en.png). Pause traffic from this LAN. Check for conflicting priorities and firewall permissions, then click **Check**. Bloom also retries automatically. A successful request through the local SOCKS5 proxy alone cannot confirm LAN protection.

A fallback [Linux routing rule](https://man7.org/linux/man-pages/man8/ip-rule.8.html) at priority `10562` blocks forwarding from the selected interface if interception rules disappear. This requires `ip rule` support for `iif` and `type blackhole`, including IPv6 when enabled. Local router services and the [TPROXY route](https://docs.kernel.org/networking/tproxy.html) take precedence.

If the kernel supports [socket-owned nftables tables](https://github.com/torvalds/linux/blob/v6.6/net/netfilter/nf_tables_api.c#L1428), Bloom adds an `inet bloom_hold_<id>` table for the selected LAN. It blocks direct forwarding and keeps port 53 queries away from the router’s DNS service while Bloom restores interception. A full nftables flush skips this table. The kernel removes it on disconnect or process exit. This also works with iptables as the main firewall if the kernel supports the required nftables feature.

**On kernels without this feature**, Bloom installs routing rules for TCP and UDP port 53 on the selected LAN. They block queries that lose their VPN redirection during a firewall reset. This was tested on OpenWrt with kernels 5.4 and 5.10. The rules precede the default priority `0` `lookup local` rule. Bloom verifies that both copies of the local lookup are present before moving it to the end of the same priority group. Disconnecting leaves the original local routing in place.

**If neither method is available, Bloom refuses to connect in LAN mode.** For example, an older kernel may lack port selectors in `ip rule`, or custom rules may already use priority `0`. Local SOCKS5 remains available. Resetting both firewall and routing rules at once can still allow leaks. Keep flow offloading disabled. Clicking **Disconnect** deliberately removes protection.

### DNS changes and reconnection

In **Network and DNS**, set the primary DNS IPv4 address and up to three backups. Settings saved in the dashboard or imported from a backup take priority over the initial `-dns` value. Use addresses reachable from the VPN server. With one resolver, Xray handles TCP and UDP requests.

With backups configured, Bloom sends queries using [DNS over TCP](https://www.rfc-editor.org/rfc/rfc7766) through its local [SOCKS5](https://www.rfc-editor.org/rfc/rfc1928) connection to the VPN. A timeout, connection error or `SERVFAIL` triggers the next resolver. `NXDOMAIN` ends the search. Parallel mode sends every query to the first two resolvers at once. Both see the requested name. If both fail, the remaining resolvers are tried in order. If all fail, the client gets `SERVFAIL` or a timeout. These requests never fall back to the system resolver. The dashboard shows the last responding server.

**Reconnect**, DNS changes and toggling **Block UDP/443** restart the active connection with LAN protection in place. Existing connections may be interrupted. If startup or the configured HTTPS check fails after a settings change, Bloom attempts to restore the previous configuration. The HTTPS check alone cannot confirm DNS availability. The UDP/443 block takes precedence over direct exceptions. QUIC on other ports is unaffected.

## Install on OpenWrt or Keenetic with Entware

The standalone `bloom-next` service keeps separate settings. Back up your 0.2.x installation. For a command-line migration, follow the instructions below **before installing**. An empty dashboard can import a legacy export after installation. Before enabling LAN mode, stop the old service, disable its startup and make sure its rules and event handlers are inactive. The installer will refuse LAN mode if it finds standard startup entries for 0.2.x.

Use a trusted archive. The installer checks the selected program against `dist/SHA256SUMS`. Verify the archive’s origin separately. You need root, `sh`, `awk`, `sed`, `sha256sum`, an executable filesystem and enough space for installation and rollback. For GitHub downloads, check the router clock and system trust roots.

| Platform | Service | Settings | Default LAN firewall |
| --- | --- | --- | --- |
| OpenWrt with procd | `/etc/init.d/bloom-next` | `/etc/bloom-next` | nftables |
| Keenetic with [Entware](https://bin.entware.net/) | `/opt/etc/init.d/S99bloom-next` | `/opt/etc/bloom-next` | iptables |

On Keenetic, use an executable `/opt` filesystem with Unix permissions, a working `/opt/bin/opkg` and [rc.unslung](https://github.com/Entware/rtndev/blob/master/entware-opt/files/rc.unslung) configured to run when the volume mounts. Check kernel support for TPROXY separately. Run `ip -4 addr` to find your LAN interface. Its name depends on the device. To save space, copy `install-next.sh`, `dist/SHA256SUMS` and the selected executable in `dist/` to your router. For MIPS and MIPSEL, also copy the matching Xray ZIP from the table below to `dist/`. Run commands from the extracted directory.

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

## Moving from Bloom 0.2.x

Use this comparison with [0.2.6 for Keenetic and Entware](https://github.com/Vanilla-SilQ-HD/Bloom/tree/518b58c9b83b18df92e855344b77a449708c73e4) to plan a trial. Keep your working 0.2.x installation if you rely on a feature in the last column.

| Feature | What next imports | What to review |
| --- | --- | --- |
| Servers | VLESS over TCP, WebSocket, HTTPUpgrade, gRPC and XHTTP, custom names, favorites, hidden entries and the selected server | Unsupported transports are skipped. Select a server manually if the previous choice is ambiguous |
| Subscriptions | Cached servers and public HTTPS URLs | Compatible intervals are retained. Enable the schedule separately. Device IDs, usage data and provider branding are excluded |
| Rules | Block and VPN rules for domains and IPv4. Direct exceptions require a separate choice | Choose a routing profile again. Lists and sections from 0.2.x are excluded. Unmatched LAN traffic uses the VPN by default |
| Devices | Rules for reserved IPv4 addresses using your MAC address mapping | Review quotas, individual servers, linked profiles and per-device ISP DNS |
| Network | A primary DNS server, up to three backups, parallel queries and UDP/443 blocking | LAN mode intercepts port 53 and blocks IPv6 forwarding. Hosts entries, AntiDPI, multiplexing and automatic bypass settings are excluded |
| Startup and access | Language and the startup connection preference. The browser language selection takes priority | Connect manually the first time. The dashboard has a new key. Legacy passwords, terminal access, scheduled reboots and automatic updates are excluded |

### Before switching

1. Keep the old installer and a protected backup. Use a separate copy for migration. Open password-protected legacy backups in 0.2.x.
2. Check the copy on your computer in the new dashboard or use `--dry-run`. An export lets you do this while the production router continues to operate.
3. Before switching services, keep local console access and isolate clients. Normal forwarding may be open while both services are off. Stop 0.2.x, disable its startup and check for leftover rules and WAN handlers. Save them for rollback. Run only one LAN interceptor at a time.

### Using the dashboard

Choose **Import from Bloom 0.2.x** in an empty installation. Select a `.bloombackup` file of up to 8 MiB exported **without a password** from the old dashboard. The file contains readable credentials. Use the dashboard locally or through SSH and delete the temporary copy after checking the import. To avoid a plaintext export, use the stopped service's data directory on the command line.

The [import preview](docs/migration-en.png) shows what will be imported, DNS settings, direct destinations and omissions. Direct exceptions are skipped by default. A partial import requires a separate acknowledgment. The confirmation is valid once, for ten minutes, for the reviewed file, direct routing choice and current session. If the dashboard already has data, use a separate state directory. Without `-state` the changes last only until Bloom stops.

### Using the command line

Check the data **before installing** the `next` service. Use a local copy of the stopped 0.2.x directory or the absolute path to a password-free export. On Entware substitute `/opt/etc/bloom` and `/opt/etc/bloom-next`. For device rules, reserve each address in DHCP first. Add `-device-map /root/devices-map.json` to both commands with a mapping such as `{"02:22:33:44:55:66":"192.168.9.2"}`. To allow direct access, add `-import-direct` to both commands.

```sh
sh install-next.sh --migrate /etc/bloom -state /etc/bloom-next --dry-run
sh install-next.sh --migrate /etc/bloom -state /etc/bloom-next
```

With `partial=true` the write is refused. If you accept all reported differences, add `-allow-partial` to the second command. The importer reads `subscriptions.json` and, if present, `selection.json`, `settings.json`, `routing.json` and `devices.json`. It leaves source files intact, makes no subscription requests and refuses to replace an existing `next` catalog or service.

### Verification and rollback

The VPN stays off after import. Verify the server, DNS and rule order. Device rules come first, followed by block, VPN and direct rules. Connect manually. Check the public IP, DNS and expected routes from a separate client. Save an encrypted `.bloom` backup. Also make a backup before upgrading a previous `next` build. Older builds may reject the new catalog fields.

To return to 0.2.x, isolate clients, click **Disconnect**, run `sh install-next.sh --uninstall` and check that the `bloom-next` rules and startup handlers are gone. Restore the 0.2.x startup entries and event handlers, start it with its original data and check connectivity. Keep the separate `bloom-next` directory out of the 0.2.x data directory.

## Routing and recovery

### Routing profile

In router mode select a **Routing profile** and apply your changes. Each profile that allows direct connections requires confirmation. Profiles apply only to intercepted LAN traffic.

| Profile | Where traffic goes unless a custom rule matches |
| --- | --- |
| All traffic through VPN | VPN. This is the initial setting |
| Russia direct | Russian domains and IPv4 networks connect directly. Other traffic uses the VPN |
| Russia direct with ad blocking | Listed advertising and tracking domains are blocked. Russia direct applies to the rest |
| VPN for blocked services only | Listed destinations, including YouTube and Telegram, use the VPN. Other traffic connects directly |
| VPN for my lists only | Destinations in your VPN list and VPN rules use the tunnel. Other traffic connects directly. At least one entry or VPN rule is required |

**Direct connections expose your public IP to the destination.** In the last two modes, traffic can connect directly if the site name is hidden or the address is missing from the list. Unrelated sites may share an IP address. The [built-in lists and sources](docs/REGIONAL-DATA.md) are a snapshot from January 1, 2027. Bloom does not fetch them on startup. Actual site availability can vary.

UDP/443 blocking takes priority, followed by your ordered rules, **My VPN list** and finally the routing profile. Intercepted DNS on port 53 stays in the VPN. Enter one domain, IPv4 address or network per line, such as `example.org`, `192.0.2.5` or `198.51.100.0/24`. Both `*.example.org` and `example.org` match the domain and its subdomains. Blank lines and lines starting with `#` are ignored. The limit is 4,096 lines and 256 KiB.

Check available memory on the router. In one OpenWrt 24.10.2 x86-64 QEMU run, `MemAvailable` with **VPN for blocked services only** was about 42 MiB lower than after switching back to **All traffic through VPN**. Actual usage varies with architecture, Xray version and traffic.

### Rules and connection recovery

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

**MIPS without a hardware FPU.** Bloom builds Xray from [source](https://github.com/XTLS/Xray-core/tree/b1ed35bdafa1625a8764fe8df95009fc66df0841) with `GOMIPS=softfloat` for both byte orders. This fixes the `Illegal instruction` failure on our MIPS 24Kc guest. Keep the matching ZIP beside the Bloom executable in `dist/` or pass an absolute path via `-xray-zip`. The ZIP includes licenses and a source link.

| Bloom executable | Xray archive |
| --- | --- |
| `bloom-next-linux-mips` | `Xray-linux-mips32-softfloat.zip` |
| `bloom-next-linux-mipsel` | `Xray-linux-mips32le-softfloat.zip` |

When upgrading from `preview.5`, the installer recognizes the previous managed MIPS or MIPSEL build by its digest and replaces it. It runs `xray version` on the new build before stopping the service. An external `-xray` executable stays under your control.

- For offline installation, add `-xray-zip /tmp/Xray-linux-64.zip`, using the exact archive for your CPU. This example is for x86‑64.
- To manage Xray yourself, supply `-xray /opt/sbin/xray` or your own absolute path. You remain responsible for this executable.
- Otherwise, reinstalling keeps the selected Xray. Pass `-xray auto` to use the version pinned by this installer. Reinstalling can recover a missing managed executable. If its digest has changed, investigate the change and preserve the file separately before recovery.

For LAN mode, the default protection applies to a saved active VPN connection with **Connect on startup** enabled. Separate rules block IPv4 and IPv6 forwarding from the selected LAN and DNS requests to the router on TCP and UDP port 53. They remain in place during a normal service stop or restart. SOCKS5 mode and installations with `-boot-guard=false` omit these rules.

On OpenWrt, `S17bloom-next` starts the guard. On Entware, `/opt/etc/init.d/S00bloom-next-guard` runs before `S99bloom-next`. **Direct traffic is possible before the script runs**, including before Keenetic mounts `/opt`. Flow offloading, external firewall resets and changes by KeeneticOS require separate testing. Traffic generated by the router itself, including GitHub requests, uses the system route.

To resume direct access, click **Disconnect** or **Remove block**. If the service is already stopped, run `sh install-next.sh --release-guard` as root. This cancels automatic reconnection for the saved connection and releases the startup guard. After an abrupt termination, check for leftover Bloom rules.

## Backups and updates

**Create backup** saves servers, favorites, aliases, hidden entries, subscription credentials, DNS, UDP/443 blocking, routing profile, VPN list, refresh intervals, rules and recovery settings to a `.bloom` file. Use a separate password of at least 12 characters and at most 256 bytes. The format uses AES‑256‑GCM and PBKDF2‑HMAC‑SHA256 with 600,000 iterations and a random salt. Keep the password separately. The live `catalog.json` stays unencrypted. Backups exclude the dashboard key, Xray, service files and service configuration.

**Restore** first shows counts of servers, subscriptions, rules and direct exceptions. Disconnect the VPN before replacing the catalog. Profiles that allow direct connections require a separate confirmation. Restoring a backup disables automatic subscription refresh. After confirmation, review the rules, connect manually and enable automatic server selection again if needed. Without `-state`, restored data stays in memory only. Use the 0.2.x importer for legacy data.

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

To build Bloom itself, use Go 1.25 or newer, a POSIX shell and `sha256sum`. The dashboard is embedded. The build has no external Go module dependencies.

```sh
go test ./...
go build -trimpath -o bloom-next .
sh build.sh
```

Run `sh build.sh --with-mips-xray` to also build both Xray archives and add them to `dist/SHA256SUMS`. This option downloads Go 1.27.5 and Xray dependencies on first use. CI builds Bloom itself with Go 1.26.8.

Additional Linux x86-64 tests use Python 3, Bubblewrap, QEMU user mode, Chrome, Node.js 24 and a separate Xray binary. Only point `BLOOM_TEST_XRAY` at an executable you trust. The browser test requires free ports 28561 and 28562.

```sh
export BLOOM_TEST_XRAY=/usr/local/bin/xray
go test -race -v -count=1 ./...
python3 tests/smoke.py --qemu-dir /usr/bin
python3 -Bu tests/install.py
npm ci --prefix tests --ignore-scripts
npm --prefix tests test
```

The network test uses `unshare`, OpenSSL, iproute2 and the selected firewall. A client, router and provider run in separate Linux network namespaces. All addresses and certificates are test fixtures. It covers scheduled HTTPS refresh after restart, regional profiles, ad blocking, the VPN list, TLS, REALITY Vision, TCP, UDP, DNS, IPv6, rule order, startup protection, restart, UDP port reuse after WAN changes and automatic server selection. The test also checks HTTPS, TCP, UDP and DNS across nine combinations of transport, mode and security for WebSocket, HTTPUpgrade, gRPC and XHTTP. When an XHTTP certificate names the wrong host, the test verifies that Bloom rejects the switch, restores the previous connection and keeps the network guard active. The test pauses Bloom to check the independent forwarding block during a firewall reset. After resuming Bloom it verifies rule and DNS recovery and tests a priority conflict. DNS coverage includes sequential and parallel queries and failure of all configured resolvers. The browser test covers both languages, previewing, canceling and confirming a legacy import, favorites and backup restoration. To exercise Xray downloads and updates in Bubblewrap, set `BLOOM_TEST_BUNDLE` and `BLOOM_TEST_UPGRADE` as in CI. The test HTTPS server is reachable only over the lab’s loopback interface.

To verify the regional snapshot separately, run `python3 tools/regions.py --check` from the source tree. This downloads the input files and verifies their checksums. Pass `--cache PATH` to reuse local input files. Bloom builds use the verified data in the repository.

```sh
export BLOOM_TEST_APP="$PWD/dist/bloom-next-linux-x86_64"
timeout 65 unshare -Urn python3 -Bu tests/lan.py nft
timeout 65 unshare -Urn python3 -Bu tests/lan.py iptables
```

[GitHub Actions](https://github.com/Vanilla-SilQ-HD/Bloom/blob/next/.github/workflows/next.yml) retains the preview artifact for seven days. The startup and API tests run on all six Linux builds. The network test runs on Linux x86-64. This workflow does not publish releases.
