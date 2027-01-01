#!/bin/sh
# Keenetic NDM wan.d (start/stop) and ifipchanged.d (hook).
# Never source event data or use an event-supplied interface in a command.
PATH=/opt/sbin:/opt/bin:/usr/sbin:/usr/bin:/sbin:/bin
export PATH
umask 077
state=/opt/share/bloom/wan4
run=/opt/var/run
data=/opt/etc/bloom
service=/opt/etc/init.d/S99bloom
bin=/opt/sbin/bloom

devices() {
	ip "-$1" route show default 2>/dev/null |
		awk '{for (i=1;i<NF;i++) if ($i=="dev") print $(i+1)}' | sort -u
}

addresses() {
	devs=$(devices 4)
	[ -n "$devs" ] || return 1
	ip -o -4 addr show scope global | awk -v devs="$devs" '
		BEGIN {n=split(devs,d); for (i=1;i<=n;i++) wan[d[i]]=1}
		{sub(/@.*/,"",$2)}
		$2 in wan && $3=="inet" {split($4,a,"/"); print a[1]}' | sort -u
}

save() {
	[ -n "$1" ] && [ -x "$service" ] && [ -d /opt/share/bloom ] || return 0
	[ "$1" = "$(cat "$state" 2>/dev/null)" ] ||
		{ printf '%s\n' "$1" > "$state.$$" && mv -f "$state.$$" "$state"; }
}

daemon() {
	p=$(cat "$run/bloom-daemon.pid" 2>/dev/null) || return 1
	case "$p" in ''|*[!0-9]*) return 1 ;; esac
	case "$(tr '\000' ' ' < "/proc/$p/cmdline" 2>/dev/null)" in
		"$bin daemon "*|"bloom daemon "*) echo "$p" ;;
		*) return 1 ;;
	esac
}

# BusyBox netstat may not support -p. Match /proc socket inodes to
# this one daemon, accounting for both MIPS byte orders in /proc/net/tcp.
sockets() {
	# All names are numeric descriptors provided by the kernel.
	# shellcheck disable=SC2012
	ls -l "/proc/$1/fd" 2>/dev/null | awk '$NF ~ /^socket:\[[0-9]+\]$/ {
		sub(/^socket:\[/,"",$NF);sub(/\]$/,"",$NF);print $NF
	}'
}

stale() {
	assigned=$(ip -o -4 addr show | awk '$3=="inet" {split($4,a,"/");print a[1]}')
	[ -n "$assigned" ] || return 1
	order=$(dd if="$bin" bs=1 skip=5 count=1 2>/dev/null)
	case "$order" in
		"$(printf '\001')") little=1 ;;
		"$(printf '\002')") little=0 ;;
		*) return 1 ;;
	esac
	awk -v ids="$(sockets "$pid")" -v was="$old" -v now="$assigned" -v le="$little" '
		BEGIN {
			n=split(ids,a);for(i=1;i<=n;i++) owned[a[i]]=1
			n=split(now,a);for(i=1;i<=n;i++) live[a[i]]=1
			n=split(was,a);for(i=1;i<=n;i++) {
				if(a[i] in live || split(a[i],v,".")!=4) continue
				k=sprintf("%02X%02X%02X%02X",v[le?4:1],v[le?3:2],v[le?2:3],v[le?1:4])
				gone[k]=1
			}
		}
		$4=="01" && $10 in owned && substr($2,1,8) in gone {found=1;exit}
		END {exit !found}' /proc/net/tcp
}

wanted() {
	[ ! -e "$run/bloom.stopping" ] && [ -x "$service" ] &&
		grep -qs '"wantOn"[[:space:]]*:[[:space:]]*true' "$data/selection.json" &&
		! grep -qs '^[[:space:]]*ENABLED=[^y]' "$data/service.conf"
}

request() {
	sha256sum "$data/selection.json" "$data/settings.json" 2>/dev/null
}

unchanged() {
	wanted && [ "$(daemon)" = "$pid" ] && [ "$(request)" = "$snapshot" ] &&
		[ "$(addresses)" = "$current" ]
}

active() {
	"$ipt" -w 2 -t mangle -S PREROUTING | grep -q ' -j BLOOM_PRE$' &&
	"$ipt" -w 2 -t mangle -S BLOOM_PRE | grep -q 'TPROXY --on-port 12345 ' &&
		ip -4 rule show | grep -Eq 'fwmark 0xb1(/0xffffffff)? lookup 177' &&
		ip -4 route show table 177 | grep -Eq '^local (default|0\.0\.0\.0/0) dev lo'
}

ready() {
	new=$(daemon) && [ "$new" != "$pid" ] && active &&
		awk -v ids="$(sockets "$new")" '
			BEGIN {n=split(ids,a);for(i=1;i<=n;i++) owned[a[i]]=1}
			$2=="0100007F:3039" || $2=="7F000001:3039" {
				if ($10 in owned && $4=="0A") tcp=1
				if ($10 in owned && $4=="07") udp=1
			}
			END {exit !(tcp && udp)}' /proc/net/tcp /proc/net/udp
}

# Filter independently of the daemon's rules. Each set belongs only to
# this worker and expires in-kernel even if the worker is killed.
rules() {
	for dev in $4; do
		"$1" -w 2 "$2" FORWARD -o "$dev" -m set --match-set "$3" dst -j DROP ||
			[ "$2" = -D ] || return 1
	done
	for proto in udp tcp; do
		"$1" -w 2 "$2" INPUT ! -i lo -p "$proto" --dport 53 -m set --match-set "$3" src -j DROP ||
			[ "$2" = -D ] || return 1
	done
}

guard_intact() {
	[ "$wan4" = "$(devices 4)" ] && [ "$wan6" = "$(devices 6)" ] &&
		rules "$ipt" -C "$set4" "$wan4" &&
		{ [ -z "$set6" ] || rules "$ipt6" -C "$set6" "$wan6"; }
}

clear_guard() {
	if [ -n "$set6" ]; then
		rules "$ipt6" -D "$set6" "$wan6"
		ipset destroy "$set6"
		set6=
	fi
	if [ -n "$set4" ]; then
		rules "$ipt" -D "$set4" "$wan4"
		ipset destroy "$set4"
		set4=
	fi
}

guard() {
	wan4=$(devices 4)
	wan6=$(devices 6)
	[ -n "$wan4" ] && ipset create "bwan4_$$" hash:net family inet timeout 90 || return 1
	set4=bwan4_$$
	ipset add "$set4" 0.0.0.0/1 && ipset add "$set4" 128.0.0.0/1 &&
		rules "$ipt" -I "$set4" "$wan4" || return 1
	if [ -n "$wan6" ]; then
		ipset create "bwan6_$$" hash:net family inet6 timeout 90 || return 1
		set6=bwan6_$$
		ipset add "$set6" ::/1 && ipset add "$set6" 8000::/1 &&
			rules "$ipt6" -I "$set6" "$wan6" || return 1
	fi
}

recover() {
	old=$(cat "$state" 2>/dev/null)
	current=$(addresses)
	[ -n "$current" ] && [ "$old" != "$current" ] || return 0
	if [ -z "$old" ] || ! wanted || ! pid=$(daemon) || ! stale; then
		save "$current"
		return
	fi
	snapshot=$(request) || return 1
	unchanged && active || return 1
	# A soft reload can temporarily replace the interception rules too.
	if ! guard; then
		logger -t bloom 'WAN recovery skipped: temporary firewall unavailable'
		return 1
	fi
	unchanged && active && stale && guard_intact && "$service" reload || return 1
	sleep 2
	unchanged && active && guard_intact || return 1
	if ! stale; then save "$current"; return; fi
	unchanged || return 1
	"$bin" on || logger -t bloom 'WAN recovery command failed'
	n=0
	while [ "$n" -lt 80 ]; do
		sleep 1
		n=$((n+1))
		if ready || grep -qs '"wantOn"[[:space:]]*:[[:space:]]*false' "$data/selection.json"; then
			save "$current"
			return 0
		fi
	done
	logger -t bloom 'WAN recovery timed out'
	return 1
}

# Invoked by the worker's EXIT trap.
# shellcheck disable=SC2329
finish() {
	clear_guard
	rm -f "$state.lock" "$state.$$"
	# Don't lose an event that arrived between the loop test and unlock.
	if [ -f "$state.pending" ] && [ -x "$0" ]; then
		sh "$0" worker </dev/null >/dev/null 2>&1 &
	fi
}

case "$1" in
	init) [ -L "$state.lock" ] || save "$(addresses)" ;;
	start|hook)
		# NDM must not wait for service or firewall operations.
		sh "$0" worker </dev/null >/dev/null 2>&1 &
		;;
	worker)
		[ -x "$service" ] && [ -d /opt/share/bloom ] || exit 0
		if [ ! -L "$state.lock" ] && [ ! -f "$state.pending" ] &&
			[ "$(addresses)" = "$(cat "$state" 2>/dev/null)" ]; then exit 0; fi
		: > "$state.pending" || exit 0
		if ! ln -s "$$" "$state.lock" 2>/dev/null; then
			owner=$(readlink "$state.lock") || exit 0
			case "$owner" in ''|*[!0-9]*) exit 0 ;; esac
			[ ! -d "/proc/$owner" ] || exit 0
			rm -f "$state.lock"
			ln -s "$$" "$state.lock" || exit 0
		fi
		ipt=$(command -v iptables-legacy || command -v iptables)
		ipt6=$(command -v ip6tables-legacy || command -v ip6tables)
		set4='' set6=''
		trap 'finish' EXIT
		trap 'exit 1' HUP INT TERM
		while [ -f "$state.pending" ]; do
			rm -f "$state.pending"
			sleep 1
			recover
			clear_guard
		done
		;;
esac
exit 0
