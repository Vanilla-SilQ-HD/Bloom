<p align="center"><img src="docs/logo.svg" width="72" alt=""></p>
<h1 align="center">Bloom</h1>
<p align="center">
  Russian and English dashboard for Bloom Router · UI 2
</p>
<p align="center">
  <a href="README.md">Русский</a> · <strong>English</strong> ·
  <a href="https://github.com/Vanilla-SilQ-HD/Bloom/releases">Releases</a> ·
  <a href="https://github.com/Vanilla-SilQ-HD/Bloom/actions">Builds</a> ·
  <a href="ui/README.en.md">Build locally</a>
</p>

Bloom lets you manage your router’s VPN from a browser. This unofficial fork of [Bloom Router 0.1.1](https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1) improves the Russian and English translations, routing profile descriptions and diagnostic messages.

**To change the language**, open **Appearance → Language** and choose **English** or **Русский**. In the Russian dashboard, look for **Оформление → Язык**.

![Bloom dashboard in English showing rule priority, exceptions and routing profiles](docs/screenshots/ui2-routing-en.png)

## What changed in UI 2

- The [translation plan](ui/work/plan.json) covers 554 edits. The dashboard explains the order in which Bloom checks rules and where each routing profile sends traffic.
- Built-in profile names, diagnostic messages and list descriptions follow the dashboard language. Custom profiles keep their original names.
- Version 0.2.1 clarifies 12 more messages in both languages. The Kill Switch description distinguishes a VPN failure from a manual disconnect. DNS diagnostics now take the VPN connection state into account.

## 0.2.6 · Keenetic with Entware (beta)

After a WAN IPv4 change, existing UDP sessions could stop receiving replies even after DNS recovered. Bloom now handles KeeneticOS events in `wan.d` and `ifipchanged.d`. If Bloom still has connections bound to a vanished address, it asks the service to reconnect first. It restarts the service only if those connections persist. Routine firewall refreshes and a manual disconnect do not turn the VPN on.

Internet and DNS access may pause briefly during recovery. You may need to sign in again after a restart. Automatic recovery requires `iptables` with TPROXY, `ipset` with timeouts and access to `/proc`. If the temporary firewall cannot be installed, Bloom skips the restart. In that case select **Reconnect** once the network is back.

The service was tested in QEMU on MIPSEL, MIPS and ARM64. Network tests use [an isolated Linux lab](ui/README.en.md#entware) with simulated NDM events. A physical Keenetic has yet to be tested. The download links below still point to the published 0.2.5 packages.

## Changes in 0.2.5

- On OpenWrt, Bloom now [recovers existing UDP traffic](ui/README.en.md#wan-udp) when a VPN connection is still bound to a previous WAN IPv4 address. Leave the VPN on while the connection recovers. A service restart may briefly interrupt other connections and require you to sign in again. If you switched the VPN off, it stays off.
- Select **Reconnect** on the overview screen to start a new VPN session with your current server selection or Auto mode. The dashboard shows **Checking access…** at the start of the session.
- If you select **Disconnect** while the VPN is starting, the dashboard checks the result and warns you if it cannot confirm the disconnect.
- Fixed an OpenWrt issue that could leave the router unable to answer DNS queries after a server or DNS change, even while the VPN was working.
- If another service briefly claims a VPN port while OpenWrt applies new rules, Bloom [retries once](ui/README.en.md#port-conflict) after the port becomes available. If the conflict persists, keep Kill Switch on and check which service owns the port.
- **Diagnostics** explains up to five recent network problems. When direct and VPN access fail together, the open dashboard can add a VPN failure to the router’s list. These extra entries stay in the tab’s memory until you reload the page or sign out.
- The dashboard reads existing probe results every 5 seconds while checking access or responding to a failure, and every 15 seconds after success. The router runs checks on its own schedule. Results from a previous connection or older than 90 seconds are ignored. A brief outage between checks may go undetected.
- The overview shows the current DNS server. For faster replies when one resolver goes offline, open **Tunnel and DNS → Backup DNS servers**, add a backup and enable **Query two DNS servers at once**. The primary server and the first backup will both receive queries. Without this option, switching to a backup can take about two minutes.

**If an app still does not receive replies** after a WAN change, wait for the link to return and select **Reconnect**. In 0.2.4, select the active row again in **Servers**.

Keep **Kill Switch** enabled to prevent direct traffic. The `bloom on` command restarts the service. With Kill Switch off, traffic can bypass the VPN during a manual restart.

<details>
<summary>Where to reconnect on a phone if the VPN check fails</summary>

<p><img src="docs/screenshots/ui2-reconnect-en.png" width="340" alt="The home screen shows a failed VPN check, the backup DNS server and the Reconnect button"></p>

</details>

## Changes in 0.2.4

- **VPN on** means the service is running. The dashboard shows **Connected** and the exit IP only after a successful connectivity check through the current tunnel. If the check fails, the dashboard shows **VPN check failed**. You can still disconnect.
- When OpenWrt needs the VPN server’s IP address to bring up the tunnel on boot, you can [configure a startup DNS resolver](ui/README.en.md#bootstrap). This option is off by default. It requires SSH access and a single-server subscription. The resolver will see the server hostname. Client DNS rules stay in place.
- After you manually disconnect the VPN on OpenWrt, apps can receive replies on the same UDP port again. This covers IPv4 traffic, including queries to external DNS servers. The fix applies to new flows on systems that [support conntrack zones](ui/README.en.md#udp).

If you see `Address in use` on OpenWrt, you can [start port diagnostics](ui/README.en.md#ports) before trying again. The script shows which processes are listening on each port when the error occurs and two seconds later. On a physical router, run the script manually.

## OpenWrt network protection in 0.2.3

- If the VPN was on and Kill Switch is enabled, Bloom temporarily blocks forwarded internet traffic before the network starts. This applies to all devices until Bloom loads the individual device rules. You can still open the router panel. Manually disconnecting the VPN clears the block.
- With **DNS via VPN** enabled, the standard OpenWrt `dnsmasq` service can still reach Bloom on loopback. While Bloom reloads or Kill Switch is holding connections, requests may briefly fail instead of going to the ISP’s DNS server. The rule covers TCP and UDP port 53 for the `dnsmasq` account.
- When upgrading from 0.2.2 with the VPN, Kill Switch and **DNS via VPN** enabled, the installer protects DNS while it replaces the files. The new service then takes over.
- If you select **Direct** for IPv6 or turn off DNS interception, those connections can use the regular internet connection. Entware uses a separate startup script and does not include these OpenWrt protections.

## Changes in 0.2.2

- While DNS settings are being applied, the dashboard temporarily blocks connection attempts. If you see the notice, try connecting again in a few seconds. You can still disconnect.
- On OpenWrt, Bloom applies nftables changes one at a time. A duplicate local IPv4 route is accepted only when the route and the firewall mark rule match. The system `ip` and `nft` commands remain unchanged.
- Archive upgrades need free space for a temporary copy of Bloom files and settings. If there is insufficient space, the installer stops before replacing files. If the new service fails to start, it restores the copy.
- After importing a `.bloombackup` file, restart the Bloom service to apply changes to subscriptions. On OpenWrt, run `/etc/init.d/bloom restart`. This briefly interrupts the connection.

## Version and updates

**About** lists the installed fork version, the upstream Bloom Router release and the VPN engine version separately. The sign-in screen and Diagnostics also show the fork version.

Starting with **Bloom 0.2.0**, the dashboard checks [Vanilla-SilQ-HD/Bloom releases](https://github.com/Vanilla-SilQ-HD/Bloom/releases). Select **Check for updates** to check manually. To install updates overnight, enable **Install updates automatically**. The installation window runs from 03:00 to 06:00 in the router’s local time. Updates preserve your preference.

<details>
<summary>About on a phone</summary>
<p><img src="docs/screenshots/ui2-about-en.png" width="340" alt="Fork, Bloom Router and VPN core versions, the automatic update setting and the releases link"></p>
</details>

> **Coming from upstream or Bloom 0.1.0?** Run the new installer once using the steps below. The built-in updater in those versions still checks the upstream repository.

## Install or update the fork

The build in [VERSION](VERSION) is based on Bloom Router **0.1.1**. The manual installation instructions below use [Bloom 0.2.5](https://github.com/Vanilla-SilQ-HD/Bloom/releases/tag/v0.2.5). If this release is still pending, use the [latest stable release](https://github.com/Vanilla-SilQ-HD/Bloom/releases/latest). The online installer selects it automatically.

Back up your settings and connect to the router over SSH as root. The following commands download the [latest stable installer](https://github.com/Vanilla-SilQ-HD/Bloom/releases/latest/download/install.sh) and check compatibility without installing anything.

```sh
cd /tmp &&
wget -O bloom-install.sh https://github.com/Vanilla-SilQ-HD/Bloom/releases/latest/download/install.sh &&
sh /tmp/bloom-install.sh --dry-run
```

If the check succeeds and the architecture is correct, run the installer.

```sh
sh /tmp/bloom-install.sh
```

- To install a specific release, add `--version 0.2.5` to both `sh` commands.
- Find the last installed fork version in `/usr/share/bloom/fork-version` on OpenWrt or `/opt/share/bloom/fork-version` on Entware.
- To remove Bloom and keep your settings, run `sh /tmp/bloom-install.sh --uninstall` while the script is available.

> The fork installs from a tar archive. When migrating from an OpenWrt package, the installer removes that package with apk or opkg and preserves your settings.

## Choose a package manually

For **Bloom 0.2.5**, download [install.sh](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/install.sh), [SHA256SUMS](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/SHA256SUMS) and one archive from the table. For another version, get all three files from [the same release](https://github.com/Vanilla-SilQ-HD/Bloom/releases). The fork ships as `.tar.gz` archives.

| Processor | Archive |
| --- | --- |
| ARM64 / AArch64 | [bloom-aarch64-fork-0.2.5.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/bloom-aarch64-fork-0.2.5.tar.gz) |
| ARMv7 (32-bit) | [bloom-armv7-fork-0.2.5.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/bloom-armv7-fork-0.2.5.tar.gz) |
| MIPS, big-endian | [bloom-mips-fork-0.2.5.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/bloom-mips-fork-0.2.5.tar.gz) |
| MIPS, little-endian | [bloom-mipsel-fork-0.2.5.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/bloom-mipsel-fork-0.2.5.tar.gz) |
| RISC-V (64-bit) | [bloom-riscv64-fork-0.2.5.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/bloom-riscv64-fork-0.2.5.tar.gz) |
| x86-64 / AMD64 | [bloom-x86_64-fork-0.2.5.tar.gz](https://github.com/Vanilla-SilQ-HD/Bloom/releases/download/v0.2.5/bloom-x86_64-fork-0.2.5.tar.gz) |

**For MIPS**, check your firmware documentation for the byte order. The diagnostics screen can show `mips` for both variants.

Copy all three files into a separate directory on the router, such as `/tmp/release`. Bloom’s nightly cleanup may remove archives stored directly in `/tmp` between the dry run and installation.

From that directory run `sh install.sh --dry-run --local ./bloom-x86_64-fork-0.2.5.tar.gz` with your archive name. If the check succeeds, repeat without `--dry-run`. The installer checks the archive’s SHA-256 and architecture. Use `sha256sum -c SHA256SUMS` on your computer to check a complete set.

## Build and verification

[GitHub Actions](.github/workflows/build.yml) compares all six archives against the [reference hashes](ui/reference-sha256.txt). Full runs check both languages in Chrome on all six dashboard binaries, including sign-in, navigation, updates and all 256 assets. Branch pushes outside `main` run shorter checks. Automatic publication needs a matching tag and a successful full run. See the [build and release guide](ui/README.en.md).

Two virtual routers running OpenWrt 24.10.2 (x86-64 and ARM64) test the upgrade from 0.2.5, backup recovery, reboot and uninstall. A LAN client sends HTTP, UDP and DNS traffic to an isolated test network. The test records delivery at both the simulated provider and the local VLESS server. It checks IPv6 blocking, DNS changes, loss of the VPN server and Kill Switch during a reboot or service stop. Physical routers and external VPN providers are outside the scope of these tests. The tests also check rollback when the VPN health check fails and a VLESS/TLS connection with an explicitly pinned test certificate.

During the [switching test](ui/README.en.md#stress), the client keeps sending requests while the router changes VPN servers, DNS and rules. The test takes the WAN link down and checks that the tunnel recovers when the router gets a new IP address. For a longer run, you can set the test duration and outage length independently. Four active and four idle UDP sockets must receive replies again on their original ports, both with and without Kill Switch.

## Upstream project and licenses

The [upstream v0.1.1 guide](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.en.md) covers router compatibility, setup and removal. Its [license section](https://github.com/Loretiks/bloom-router/blob/v0.1.1/README.en.md#license) lists components and data sources, including [xray-rust](https://github.com/Loretiks/xray-rust/tree/openwrt-tproxy), [geo databases](https://github.com/runetfreedom/russia-v2ray-rules-dat) and [xterm.js](https://github.com/xtermjs/xterm.js).

[Upstream project by Loretiks](https://github.com/Loretiks/bloom-router) · [Source archives and SHA-256 hashes](ui/work/sources.json) · [Dashboard tests](ui/work/test-all.py)
