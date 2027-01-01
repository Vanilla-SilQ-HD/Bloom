# Bloom · UI 2

[Русский](README.md) · [Back to Bloom](../README.en.md)

This unofficial fork updates the Russian and English dashboard in the [Bloom Router v0.1.1 release](https://github.com/Loretiks/bloom-router/releases/tag/v0.1.1). The builder produces tar.gz archives for aarch64, armv7, mips, mipsel, riscv64 and x86_64.

## GitHub Actions

Ordinary pushes also run the [two Entware tests](#entware) for Keenetic in isolated Linux networks and QEMU.

The [workflow](../.github/workflows/build.yml) checks changes to `ui/`, `install.sh`, `VERSION`, the root `.gitattributes` and the workflow itself. Pull requests to `main` build and verify packages. To test a branch manually, use **Actions → Build Bloom UI 2 → Run workflow**.

Every build checks six archives on Windows x64 with Python 3.15.3, the [pinned Zopfli wheel](requirements-ci.txt), Node.js 24 and the locked version of Terser. The `Bloom-<version>` artifact is retained for 14 days.

Ordinary branch pushes run [installer](tests/installer.sh) and [updater](tests/updater.sh) checks plus the x86-64 [dashboard](tests/dashboard.sh) and WAN recovery tests. Pull requests, `main`, tags and manual runs check the dashboard on all six architectures. Full runs also boot fresh OpenWrt guests for three scenarios on both x86-64 and ARM64. Each runner downloads the firmware once. Only a successful full run on a matching release tag can trigger publication.

After changing VERSION or the package contents, test the new packages locally in QEMU before updating the [reference hashes](reference-sha256.txt) from `outputs/SHA256SUMS-ui2.txt`. Any mismatch fails the workflow.

## Build

Use Windows x64, Python 3.15.3 and Node.js with npm. From the repository root, run the following in PowerShell.

```powershell
Set-Location ui
python -m venv .venv
.\.venv\Scripts\python.exe -m pip install --only-binary=:all: --require-hashes -r requirements-ci.txt
npm ci --ignore-scripts --no-audit --no-fund
.\.venv\Scripts\python.exe work/build.py
.\.venv\Scripts\python.exe work/release.py
```

The script downloads the six upstream archives listed in `work/sources.json` and verifies their SHA-256 hashes. To build offline, install the Python and npm dependencies first and save each original archive as `work/bloom-<architecture>.tar.gz`. The builder rejects unexpected hashes and overwrites previous build results.

The patch applies 554 edits from the [translation plan](work/plan.json) and replaces three embedded gzip resources at their original lengths. The [fork builder](work/fork.py) sets the update repository and the fork version, including literals inlined by the compiler. It verifies that reversing these changes restores the upstream archive byte for byte before adding the OpenWrt files. To fit the fixed slots, Terser shortens local names. The [dashboard checks](work/check-multi.cjs) read the resulting script and verify the translations, DNS interlock and handling of delayed responses.

On OpenWrt the Bloom daemon has [private commands](openwrt) on its `PATH`. The `nft` command serializes nftables operations and `ip` checks for a duplicate route in table 177. The builder verifies the contents of these commands separately and checks that other files are unchanged. Entware uses its own startup script without these changes.

In 0.2.5 the [DNS refresh helper](openwrt/killall) asks `procd` to send `SIGHUP` only to running `dnsmasq` instances. Previously, `killall -HUP dnsmasq` could interrupt the OpenWrt script of the same name between stopping and starting the service. When switching servers or DNS settings, devices could lose access to the router's DNS even while the VPN was working. The system commands and `/etc/init.d/dnsmasq` remain unchanged.

OpenWrt runs [boot-guard](openwrt/boot-guard) through `S18bloom` before starting the network. The guard checks `killSwitch` and the saved `wantOn` flag. The regular service at `S99bloom` replaces its temporary forwarding rules. With `dns.interceptLan` enabled, [nft](openwrt/nft) adds an output chain to the same `inet bloom` transaction. It rejects TCP and UDP to port 53 from the standard non-root `dnsmasq` UID on interfaces other than loopback. Deleting the table also removes the guard. Custom resolvers and DNS on other ports are outside its scope.

Find the packages in `outputs` and compare their hashes with `reference-sha256.txt`. Compression library versions can affect archive hashes.

## Test

Stay in the `ui` directory. The test setup uses Windows, Node.js 26.15.1, Chrome in the default Program Files directory and Ubuntu on WSL 2 with Python 3, bubblewrap and namespace isolation. Place the static QEMU user-mode 10.2.1 executables in `work/usr/bin` using the names qemu-aarch64, qemu-arm, qemu-mips, qemu-mipsel, qemu-riscv64 and qemu-x86_64. Keep LF line endings in `multi.sh`.

```powershell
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

After packaging, open `ui` on x86-64 Ubuntu with Python 3.12 or later. You need `bubblewrap`, `qemu-system-x86`, `qemu-system-arm`, `seabios`, `openssl`, `iproute2`, access to `/dev/net/tun` and support for user and network namespaces. The first two commands download the previous release, OpenWrt images and kernel modules and verify their SHA-256 hashes.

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
sh tests/router.sh --port-conflict
sh tests/router.sh --auto keep
sh tests/router.sh --auto failover
BLOOM_TEST_ARCH=aarch64 BLOOM_TEST_KILL_SWITCH=1 sh tests/router.sh --auto failover
```

Installer and updater tests run in bubblewrap with local GitHub and service manager fixtures. The default updater test starts the update through the dashboard API. The `rollback` test checks that the previous executable, service scripts, password and settings return after a failed startup. The `auto` test checks overnight installation without an active session. Entware tests cover copying files into `/opt`, low storage and rollback after a write failure. They do not emulate Keenetic hardware.

The router test boots OpenWrt 24.10.2 in QEMU with separate LAN and WAN networks, procd and nftables. It checks the upgrade from 0.2.5, rejection of a damaged archive, recovery from a password-protected backup and reboot. To reproduce a race, the test delays the first nftables operation in the guest and connects while DNS settings are being saved. System `nft` and `ip` stay unchanged. A LAN client checks HTTP routing through three DNS changes, manual routing rules, disconnect, service stop and uninstall. A local VLESS server answers requests inside the isolated network.

For an active VPN upgrade with Kill Switch and DNS interception enabled, the installer creates a temporary `bloom_upgrade_<PID>` table if the old version lacks `dns_guard`. The installer deletes the table on exit. The port 53 entry expires after ten minutes even if the installer is killed. The test first confirms a healthy VPN on 0.2.5, then makes the VPN endpoint unavailable while installing 0.2.6. It checks hashes for the binary, init script, hotplug hook and helpers after automatic rollback. The original password, subscription and DNS settings must still work. It then verifies a successful upgrade.

Use `--startup` to run the [clean install checks](tests/startup.py) in a separate isolated network. They cover two connections, WAN loss and a new address, cold boot using a server hostname, a failed startup DNS lookup and a manual disconnect. The [local VLESS/TLS endpoint](tests/tls_peer.py) generates two certificates for the same name. The client must reject the replacement certificate and complete a real TLS handshake with the certificate pinned in the test profile (`pinSHA256`), including after reboot. This verifies explicit trust in the test certificate. Public CA chains and external providers are outside this test.

[Network probes](tests/probes.py) first verify all direct paths over IPv4 and IPv6 with the VPN off. The test uses unique DNS names and records arrivals at both the simulated ISP and VLESS server even if the client receives no reply. During three DNS changes, a VPN server outage, a protected reboot and service stop, any direct delivery of a monitored request fails the test. The UDP/443 echo checks filtering on that port. It does not negotiate QUIC.

After saving DNS settings, the panel blocks another DNS change, a connect request or a live server switch for 1.5 seconds. A disconnect is always available. Separate tabs share the deadline if local storage is available. API clients should also wait before connecting. The router test exercises the immediate API race separately. On startup, two fresh DNS replies must arrive within 10 seconds after connecting. In parallel DNS mode the test stops each resolver in turn and requires fresh replies over UDP and TCP within 10 seconds. Sequential mode still uses the upstream retry interval.

To change the upgrade baseline, update `PREVIOUS` and `PREVIOUS_FILES` in [tests/fixtures.py](tests/fixtures.py). Use verified hashes for the x86-64 and ARM64 archives, installer and manifest of an existing release.

<a id="udp"></a>

### UDP after manually disconnecting the VPN

An app could stop receiving replies if it opened a UDP socket while the VPN was on and kept using it after disconnecting. OpenWrt could retain a connection tracking entry without WAN address translation for that flow.

In 0.2.4 the [Bloom script](openwrt/nft) separates the IPv4 UDP flows intercepted from the LAN. The `udp_zone` chain runs at priority `raw + 5` and sets conntrack zone `0xb101` (45313) for the original direction. It mirrors the traffic exclusions from the interception rules. After the VPN disconnects, the router can create a new entry with address translation for the same port. Bloom leaves the system connection table intact.

If you use custom conntrack zones, check that 45313 is free. Bloom skips this change if `ct original zone set` is unavailable or the rule format is unfamiliar. It leaves existing entries unchanged and does not apply to Entware.

<a id="wan-udp"></a>
### UDP recovery after a WAN address change

When WAN addresses change in quick succession, OpenWrt can report the new network before the previous check finishes. The hook compares the current WAN IPv4 addresses with the last addresses Bloom recorded. If they differ, the hook checks again even when the routes match its cache. Each batch of events gets up to three passes. Bloom keeps the last usable address while there is no default route.

If the selected server also goes offline during a WAN change, Auto mode looks for another available server in the subscription. In some tests on a heavily loaded ARM64 emulator, replies on the original UDP ports did not resume within 120 seconds. We have no timing measurements from physical routers.

In 0.2.3 and 0.2.4 new requests worked after WAN recovery, but an app reusing the same local UDP port could stop receiving replies. On OpenWrt, [uplink](openwrt/uplink) records the IPv4 addresses of the default uplink in `/var/run/bloom-wan4`. The 90-bloom hook first requests a normal service reload. It checks for a Bloom TCP connection on an address no longer assigned to the router. A second matching check with active interception is required before `bloom on` restarts the daemon. A lease renewal with the same address does not trigger a restart. Manual VPN off is respected.

For the restart, a temporary nftables table blocks forwarded TCP and UDP to non-local addresses. With LAN DNS interception enabled, it also blocks outbound port 53 for dnsmasq outside loopback. This may pause traffic on other devices, including devices configured for direct access. The table is removed when interception and both listeners are ready or when the user turns off the VPN. The guard entries expire after 180 seconds if the helper stops unexpectedly. Keep Kill Switch enabled for protection beyond that window.

A restart can end the dashboard session. Sign in again if needed. If an app still stalls, click **Reconnect** on the overview screen. This calls the existing connect API once and keeps the selected server or Auto mode. A long outage may still exceed the app’s timeout. The automatic recovery helper targets OpenWrt with IPv4 and an established Bloom TCP transport. It does not cover Entware, pure UDP transports or changes where the old address remains assigned.

If you select **Disconnect** during startup, the service can finish connecting and return `on`. The dashboard checks the server, subscription and session start time. If they match, it retries the disconnect once. If the service still cannot confirm the disconnect, the dashboard shows a warning. API clients should check `connection.status` after `POST /api/disconnect`. An HTTP success code alone does not confirm `off`.

<a id="port-conflict"></a>
### If a port is busy while applying rules

Bloom reopens local VPN ports when it applies new rules. If a port is busy while interception is active, the [private helper](openwrt/nft) adds a temporary traffic guard before removing interception. Bloom then checks ports 12345–12347 up to 15 times, waiting a second between checks. A retry requires two matching `Address in use` entries from the same process in the OpenWrt system log, free ports and unchanged settings. Disconnecting or changing the server selection cancels the retry.

Bloom leaves the process that owns the port running. If the port stays busy, temporary protection ends. Traffic may then go directly to the internet if Kill Switch is off. Keep Kill Switch on, run `netstat -lntup` on the router to identify the service and select **Reconnect** after resolving the conflict.

In the [dedicated test](tests/conflict.py), a temporary `uhttpd` process inside the virtual router claims `127.0.0.1:12345` during a rule change. The test checks that the VPN recovers after the port is released, the new blocking rule works and no tagged requests reach WAN directly during the switch. The full GitHub Actions workflow runs this test on x86-64.

<a id="auto-wan"></a>
### Automatic server selection after a WAN change

The [Auto mode test](tests/auto_wan.py) uses one subscription with two local VLESS servers. In `keep` mode, both stay available. In `failover` mode, the test stops the first server during the WAN outage before starting the second one. A successful test therefore requires a change of server. Full GitHub Actions runs include this case on x86‑64.

The simulated tunnel answers `GET /generate_204` for `www.gstatic.com` locally. The test verifies Auto mode, the subscription, DNS and Kill Switch settings, identifies the server from the response through the VPN and checks all eight original UDP ports. It then verifies manual disconnect. Both modes disable automatic connection at boot. Kill Switch defaults to off. Set `BLOOM_TEST_KILL_SWITCH=1` to test with it enabled.

<a id="stress"></a>
### Server switching and WAN recovery

The [stress test](tests/stress.py) switches between two local VLESS servers, changes DNS and alternates between blocking the test address and routing it through the VPN. The test verifies which server received the request. The client continues sending HTTP, UDP and DNS traffic during transitions. About halfway through the test, the router loses WAN connectivity and gets a new IP address when the link returns. The VPN must recover without a connect command.

The test verifies direct delivery for all 11 IPv4 and IPv6 probes before connecting and after manually disconnecting the VPN. This distinguishes IPv6 blocking from a broken test network. While the VPN is on, any direct delivery of a tagged request fails the test, even if the response is lost.

[During the outage](tests/recovery.py), four IPv4 sockets keep sending UDP, UDP/443, external DNS and router DNS requests. Four others stay idle. The same eight ports must work again after the WAN address changes. The test repeats with boot auto-connect and Kill Switch off and a short-lived intermediate address. A manual disconnect during another outage must survive WAN recovery.

The full workflow runs a short check on both architectures. For eight hours of observation per router, prepare the images as shown above and run each command in its own terminal.

```sh
sh tests/router.sh --stress 28800 --outage 1200
BLOOM_TEST_ARCH=aarch64 sh tests/router.sh --stress 28800 --outage 1200
```

The duration includes a 20-minute WAN outage. Setup, the last switching cycle and the final recovery checks add to the total time. Both parameters are in seconds, with `0 < outage < stress ≤ 28800`. CI uses 180 and 30 seconds for the main cycle and outage.

<a id="ports"></a>
### Diagnosing a port conflict

When Bloom reports `Address in use`, the test VM captures two snapshots about two seconds apart. The job log shows TCP and UDP listeners, their owners and whether the Bloom table and routing rule are present. A conflict fails the test even if the VPN recovers.

On a physical OpenWrt router, diagnostics are opt-in. Copy [port-watch.sh](tests/port-watch.sh) to `/tmp` and run the following over SSH as root before reproducing the issue.

```sh
sh /tmp/port-watch.sh watch
```

The command waits for the first conflict. To inspect the current state once, run `sh /tmp/port-watch.sh snapshot`. Press Ctrl+C to stop waiting. The script leaves settings unchanged and sends no reports over the network. Review program names and port numbers before sharing the output.

## Entware

In 0.2.6 the [Keenetic handler](entware/wan.sh) receives [wan.d and ifipchanged.d](https://support.keenetic.com/hero/kn-1012/en/42407-opkg-component-description.html) events from NDM. It compares IPv4 addresses of default-route interfaces and checks `/proc/net/tcp` for connections owned by Bloom. It keeps the last address while the default route is missing. Both MIPS byte orders are supported without requiring `netstat -p`. Asuswrt-Merlin installations skip these hooks.

Before `reload`, temporary rules block forwarding through the current uplinks and incoming DNS queries. If connections remain on a vanished address, the handler rechecks the PID, selection, settings and firewall before calling `bloom on`. Once the new process, TPROXY interception, route and both local listeners are present, it removes its own rules. Temporary `ipset` entries expire after 90 seconds even if the worker dies. This guard covers the recovery window only. Enable Kill Switch for ongoing protection against server outages.

Use x86-64 Linux, Python 3.12+, `bubblewrap`, `qemu-user-static`, `busybox`, `iproute2`, `iptables-legacy` and `ipset`. The kernel must support user and network namespaces, veth, TPROXY and IP sets. After building, run these commands from `ui`.

```sh
python3 tests/fixtures.py
python3 -Bu tests/entware_qemu.py /usr/bin
timeout 150 unshare -Urn python3 -Bu tests/entware.py
timeout 150 unshare -Urn python3 -Bu tests/entware.py --kill-switch
```

The [service test](tests/entware_qemu.py) simulates `opkg`, runs the installer in dry-run mode, stages files in a private `/opt` and starts MIPSEL, MIPS and ARM64 programs with QEMU user mode. It checks passwords, both languages, shutdown and restart with port 8090 occupied. The [network test](tests/entware.py) uses the x86-64 installer and service, real Netfilter, separate LAN, router and ISP networks and a local VLESS peer. The Kill Switch case upgrades a password-protected 0.2.5 install. Four address changes, including a WAN outage, cover four active and four idle UDP sockets, HTTP, UDP/443, DNS over TCP and UDP, a third-party firewall rule and manual disconnection. Delaying reinsertion of the `BLOOM_PRE` rule makes transient forwarding gaps observable. This IPv4 test simulates NDM without hardware offload or KeeneticOS firmware.

## Versioning and publication

1. Set [VERSION](../VERSION) without a prefix, for example `0.2.6`. The embedded five-byte literal requires three single-digit components separated by dots. The build rejects other lengths. A version bump changes all six archives, so rebuild, test and refresh the reference hashes before packaging.
2. Inspect `outputs/release/`. The `work/release.py` script copies six verified archives under versioned fork names without changing their bytes, then adds `install.sh` and `SHA256SUMS`. The manifest contains seven entries. No digital signature is provided.
3. After checking `main`, create a separate tag matching `VERSION`, for example `v0.2.6`. Pushing this tag **publishes the files in a public GitHub Release**. Branch pushes and manual builds do not create releases.

The built-in updater compares versions using `vX.Y.Z` tags. The installer also recognizes the legacy `bloom-v0.1.0` tag. Run the new `install.sh` once to migrate from that release to fork updates.

To include release notes in Russian and English on GitHub, add `ui/releases/<version>.md` as in [0.2.6](releases/0.2.6.md). If the file is absent, the workflow uses the standard installation text.

The tag must point to the current tip of `main`. The workflow rejects downgrades and does not overwrite existing releases. Only the publish job receives `contents: write`.

The [upstream maintainer distributes the service and dashboard as binaries](https://github.com/Loretiks/bloom-router/issues/4#issuecomment-7996636512). Confirm redistribution terms with the maintainer before the first public release.
