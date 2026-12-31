#!/bin/sh
# Run in the foreground on OpenWrt. Never write configuration or forward logs.
set -eu

snapshot() {
    printf 'Bloom socket snapshot %s UTC\n' "$(date -u '+%F %T')"
    printf 'bloom_pid=%s\n' "$(pidof bloom 2>/dev/null || echo none)"
    # Keep ports, listener PIDs and program names. Omit IPs and command lines.
    netstat -lntup 2>/dev/null | awk '
        $1 ~ /^(tcp|udp)/ {
            port = $4
            sub(/^.*:/, "", port)
            if (port !~ /^[0-9]+$/) next
            owner = $NF
            if (owner !~ /^[0-9]+\/[a-zA-Z0-9_.-]+$/) owner = "unknown"
            family = $4 ~ /:.*:/ ? "v6" : "v4"
            scope = $4 ~ /^(127\.|::1:)/ ? "loopback" : "interface"
            if ($4 ~ /^(0\.0\.0\.0:|:::)/) scope = "all"
            print $1, family, scope, "port=" port, "owner=" owner
        }' | sort -u
    if nft list tables 2>/dev/null | grep -q '^table inet bloom$'; then
        echo 'bloom_table=present'
    else
        echo 'bloom_table=absent'
    fi
    if ip rule show 2>/dev/null | grep -q 'fwmark 0xb1 .*lookup 177'; then
        echo 'policy_route=present'
    else
        echo 'policy_route=absent'
    fi
}

case "${1:-watch}" in
    snapshot) snapshot ;;
    watch)
        # Capture the first error before a later reconnect or restart clears it.
        logread -f | while IFS= read -r line; do
            case "$line" in
                *' bloom['*|*' bloom: '*) ;;
                *) continue ;;
            esac
            case "$line" in
                *'Address in use'*|*'Address already in use'*|*'os error 98'*|*EADDRINUSE*) ;;
                *) continue ;;
            esac
            echo 'Bloom: socket address in use'
            snapshot
            sleep 2
            snapshot
            break
        done
        ;;
    *) echo 'Usage: sh port-watch.sh [watch|snapshot]' >&2; exit 2 ;;
esac
