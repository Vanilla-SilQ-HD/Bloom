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

The patch applies 554 edits from the [translation plan](work/plan.json) and replaces three embedded gzip resources at their original lengths. The [fork builder](work/fork.py) sets the update repository and the fork version, including literals inlined by the compiler. It verifies that reversing these changes restores the upstream archive byte for byte before adding the OpenWrt files.

In 0.2.2 the OpenWrt init script adds [two commands](openwrt) to the daemon's private `PATH`. They serialize nftables operations and check for a duplicate route in table 177. The builder checks their contents separately and verifies that other files are unchanged. Entware uses its own startup script without these changes.

OpenWrt runs [boot-guard](openwrt/boot-guard) through `S18bloom` before starting the network. The guard checks `killSwitch` and the saved `wantOn` flag. The regular service at `S99bloom` replaces its temporary forwarding rules. With `dns.interceptLan` enabled, [nft](openwrt/nft) adds an output chain to the same `inet bloom` transaction. It rejects TCP and UDP to port 53 from the standard non-root `dnsmasq` UID on interfaces other than loopback. Deleting the table also removes the guard. Custom resolvers and DNS on other ports are outside its scope.

Find the packages in `outputs` and compare their hashes with `reference-sha256.txt`. Compression library versions can affect archive hashes.

## Test

Stay in the `ui` directory. The test setup uses Windows, Node.js 26.15.1, Chrome in the default Program Files directory and Ubuntu on WSL 2 with Python 3, bubblewrap and namespace isolation. Place the static QEMU user-mode 10.2.1 executables in `work/usr/bin` using the names qemu-aarch64, qemu-arm, qemu-mips, qemu-mipsel, qemu-riscv64 and qemu-x86_64. Keep LF line endings in `multi.sh`.

```powershell
npm ci --ignore-scripts --no-audit --no-fund
.\.venv\Scripts\python.exe work/test-all.py
```

The tests launch Bloom with temporary settings and a random password in a loopback-only sandbox. Run `ui2relay.py` only through `multi.sh`. The sandbox provides a sample OpenWrt 24.10.2 release label. Tests cover HTTP responses, browser screens, language switching and strings. Results go to `work/<architecture>`. The report and combined ZIP go to `outputs`.

<a id="bootstrap"></a>
### Startup DNS for a VPN server hostname

When client DNS travels through the VPN, Bloom may need the server address before the tunnel can carry DNS queries. If the server has a fixed IP, you can add its address and hostname to the router’s `/etc/hosts`. Update this entry manually if the address changes.

**What the ISP can see before the VPN connects.** In OpenWrt 24.10.2 tests, manually selecting and connecting to a server still triggered AAAA queries to the ISP’s DNS resolver when we had entered only an IPv4 address in the dashboard. The router was looking up the VPN server’s IPv6 address. With an entry in `/etc/hosts`, we observed no external lookups for that hostname on x86-64 or ARM64. This observation concerns the VPN server hostname before the tunnel is up.

For a dynamic hostname, OpenWrt supports [an optional startup lookup](openwrt/bootstrap). No external resolver is built in.

To enable it over SSH, create `/etc/bloom/bootstrap-dns` with a single line. Replace both example values with the lowercase server hostname and the IPv4 address of a trusted DNS resolver reachable before the VPN connects.

```text
vpn.example.net 192.0.2.53
```

Run `/etc/init.d/bloom restart` to apply the change. This briefly interrupts connectivity. Bloom performs the lookup when auto-connect and **DNS via VPN** are enabled, the VPN was left on, and the selected subscription contains a single server matching that hostname. Local records take priority.

**What the resolver sees.** The router requests the A record over plain DNS outside the tunnel. The network operator may see the hostname. The helper does not forward client queries to that resolver. It writes the first IPv4 address to `/tmp/hosts/bloom-endpoint` for the standard OpenWrt `dnsmasq`. This record applies to the LAN until the service stops. Restart Bloom if the address changes. If the lookup fails, the dashboard remains available. To disable the lookup, remove the configuration file and restart the service.

### Installation and routing on OpenWrt

After packaging, open `ui` on x86-64 Ubuntu with Python 3.12 or later. You need `bubblewrap`, `qemu-system-x86`, `qemu-system-arm`, `seabios`, `iproute2`, access to `/dev/net/tun` and support for user and network namespaces. The first two commands download the previous release, OpenWrt images and kernel modules and verify their SHA-256 hashes.

```sh
python3 tests/fixtures.py --router
BLOOM_TEST_ARCH=aarch64 python3 tests/fixtures.py --router
sh tests/installer.sh
sh tests/updater.sh
sh tests/updater.sh rollback
sh tests/updater.sh auto
sh tests/router.sh
BLOOM_TEST_ARCH=aarch64 sh tests/router.sh
sh tests/router.sh --startup
BLOOM_TEST_ARCH=aarch64 sh tests/router.sh --startup
```

Installer and updater tests run in bubblewrap with local GitHub and service manager fixtures. The default updater test starts the update through the dashboard API. The `rollback` test checks that the previous executable, service scripts, password and settings return after a failed startup. The `auto` test checks overnight installation without an active session. Entware tests cover copying files into `/opt`, low storage and rollback after a write failure. They do not emulate Keenetic hardware.

The router test boots OpenWrt 24.10.2 in QEMU with separate LAN and WAN networks, procd and nftables. It checks the upgrade from 0.2.3, rejection of a damaged archive, recovery from a password-protected backup and reboot. To reproduce a race, the test delays the first nftables operation in the guest and connects while DNS settings are being saved. System `nft` and `ip` stay unchanged. A LAN client checks HTTP routing through three DNS changes, manual routing rules, disconnect, service stop and uninstall. A local VLESS server answers requests inside the isolated network.

For an active VPN upgrade with Kill Switch and DNS interception enabled, the installer creates a temporary `bloom_upgrade_<PID>` table if the old version lacks `dns_guard`. The installer deletes the table on exit. The port 53 entry expires after ten minutes even if the installer is killed.

Use `--startup` to run the [clean install checks](tests/startup.py) in a separate isolated network. They cover two connections, WAN loss and a new address, cold boot using a server hostname, a failed startup DNS lookup and a manual disconnect.

[Network probes](tests/probes.py) first verify all direct paths over IPv4 and IPv6 with the VPN off. The test uses unique DNS names and records arrivals at both the simulated ISP and VLESS server even if the client receives no reply. During three DNS changes, a VPN server outage, a protected reboot and service stop, any direct delivery of a monitored request fails the test. The UDP/443 echo checks filtering on that port. It does not negotiate QUIC.

To change the upgrade baseline, update `PREVIOUS` and `PREVIOUS_FILES` in [tests/fixtures.py](tests/fixtures.py). Use verified hashes for the x86-64 and ARM64 archives, installer and manifest of an existing release.

<a id="udp"></a>

### UDP after manually disconnecting the VPN

An app could stop receiving replies if it opened a UDP socket while the VPN was on and kept using it after disconnecting. OpenWrt could retain a connection tracking entry without WAN address translation for that flow.

In 0.2.4 the [Bloom script](openwrt/nft) separates the IPv4 UDP flows intercepted from the LAN. The `udp_zone` chain runs at priority `raw + 5` and sets conntrack zone `0xb101` (45313) for the original direction. It mirrors the traffic exclusions from the interception rules. After the VPN disconnects, the router can create a new entry with address translation for the same port. Bloom leaves the system connection table intact.

If you use custom conntrack zones, check that 45313 is free. Bloom skips this change if `ct original zone set` is unavailable or the rule format is unfamiliar. It leaves existing entries unchanged and does not apply to Entware.

<a id="wan-udp"></a>
### When an app stops receiving replies after a WAN address change

After an outage, the router may get a different WAN address. In tests on 0.2.3 and 0.2.4, new connections worked through the VPN while three existing UDP ports received no replies for the rest of the observation period, about 7.5 minutes under continuous traffic. The test recorded no direct delivery of those requests outside the VPN.

1. Wait for your internet connection to return. Keep the VPN on.
2. Open **Servers** on a computer and click the highlighted row for the active server. On a phone, tap the server name at the top of the dashboard, then tap the highlighted row. If **Auto-select** is on, select **Auto-select** again.
3. Wait for the VPN to reconnect and try the app again. A new session may briefly interrupt other connections.

To avoid interrupting other connections, try restarting just the app. In tests on x86-64 and ARM64, requests from new local ports received replies immediately. Reopening the same ports immediately did not help.

<a id="stress"></a>
### Server switching and WAN recovery

The [stress test](tests/stress.py) switches between two local VLESS servers, changes DNS and alternates between blocking the test address and routing it through the VPN. The test verifies which server received the request. The client continues sending HTTP, UDP and DNS traffic during transitions. About halfway through the test, the router loses WAN connectivity and gets a new IP address when the link returns. The VPN must recover without a connect command.

The test verifies direct delivery for all 11 IPv4 and IPv6 probes before connecting and after manually disconnecting the VPN. This distinguishes IPv6 blocking from a broken test network. While the VPN is on, any direct delivery of a tagged request fails the test, even if the response is lost.

The client also keeps three IPv4 sockets open for UDP, UDP/443 and external DNS over UDP/53. Traffic must use the VPN before the manual disconnect. Afterwards replies must reach the same ports directly.

GitHub Actions runs a short check on both architectures. For a longer run, prepare the images first, then run each command from the `ui` directory in a separate terminal.

```sh
sh tests/router.sh --stress 12600 --outage 1200
BLOOM_TEST_ARCH=aarch64 sh tests/router.sh --stress 12600 --outage 1200
```

Both arguments are in seconds. These commands specify 3.5 hours of observation, including 20 minutes without WAN access. Setup time and the remainder of the last cycle add to the runtime. CI uses 180 and 30 seconds respectively.

<a id="ports"></a>
### Diagnosing a port conflict

When Bloom reports `Address in use`, the test VM captures two snapshots about two seconds apart. The job log shows TCP and UDP listeners, their owners and whether the Bloom table and routing rule are present. A conflict fails the test even if the VPN recovers.

On a physical OpenWrt router, diagnostics are opt-in. Copy [port-watch.sh](tests/port-watch.sh) to `/tmp` and run the following over SSH as root before reproducing the issue.

```sh
sh /tmp/port-watch.sh watch
```

The command waits for the first conflict. To inspect the current state once, run `sh /tmp/port-watch.sh snapshot`. Press Ctrl+C to stop waiting. The script leaves settings unchanged and sends no reports over the network. Review program names and port numbers before sharing the output.

## Versioning and publication

1. Set [VERSION](../VERSION) without a prefix, for example `0.2.4`. The embedded five-byte literal requires three single-digit components separated by dots. The build rejects other lengths. A version bump changes all six archives, so rebuild, test and refresh the reference hashes before packaging.
2. Inspect `outputs/release/`. The `work/release.py` script copies six verified archives under versioned fork names without changing their bytes, then adds `install.sh` and `SHA256SUMS`. The manifest contains seven entries. No digital signature is provided.
3. After checking `main`, create a separate tag matching `VERSION`, for example `v0.2.4`. Pushing this tag **publishes the files in a public GitHub Release**. Branch pushes and manual builds do not create releases.

The built-in updater compares versions using `vX.Y.Z` tags. The installer also recognizes the legacy `bloom-v0.1.0` tag. Run the new `install.sh` once to migrate from that release to fork updates.

To include release notes in Russian and English on GitHub, add `ui/releases/<version>.md` as in [0.2.4](releases/0.2.4.md). If the file is absent, the workflow uses the standard installation text.

The tag must point to the current tip of `main`. The workflow rejects downgrades and does not overwrite existing releases. Only the publish job receives `contents: write`.

The [upstream maintainer distributes the service and dashboard as binaries](https://github.com/Loretiks/bloom-router/issues/4#issuecomment-7996636512). Confirm redistribution terms with the maintainer before the first public release.
