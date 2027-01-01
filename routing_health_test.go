package main

import (
	"context"
	"strings"
	"testing"
)

func TestRoutingOwnership(t *testing.T) {
	g := &router{owner: "0123456789abcdef"}
	const ours = "table inet bloom_next {\n chain owner_0123456789abcdef {\n }\n chain dns {\n  a\n  b\n }\n}\n"
	const foreign = "table inet bloom_next {\n chain dns {\n }\n}\n"
	if !g.ownsTable(ours) || g.ownsTable(foreign) || !subset(strings.Replace(ours, "  a\n", "", 1), ours) ||
		subset(ours+"  b\n", ours) || subset(ours+"foreign\n", ours) {
		t.Fatal("incorrect ownership or changed content")
	}
	g.run = func(_ context.Context, c firewallCommand) (string, error) {
		if c.line != "nft -s list table inet bloom_next" {
			t.Fatal("tried to remove a foreign table", c.line)
		}
		return foreign, nil
	}
	if g.remove(t.Context(), routeChange{group: mainTable, remove: firewallCommand{line: "nft delete table inet bloom_next"}}) == nil {
		t.Fatal("unowned table treated as our own")
	}
}

func TestRoutingReadError(t *testing.T) {
	for _, backend := range []string{"nft", "iptables"} {
		g := &router{ready: true, info: gatewayStatus{LAN: "lan0", Firewall: backend}, owner: "0123456789abcdef"}
		g.run = func(_ context.Context, c firewallCommand) (string, error) {
			if c.line != rules4 {
				t.Fatal("attempted change on failed read", c.line)
			}
			return "", errRoute
		}
		m := manager{gate: g}
		if m.checkLAN(t.Context()) != "route_unverified" || g.status().Guarded || !g.status().RouteError || g.info.Repairs != 0 {
			t.Fatal("stale healthy status after failed read")
		}
	}
}

func TestRoutingPolicyRecovery(t *testing.T) {
	// Include a different user's route and the BusyBox spelling of a blackhole.
	const marked = "10561: from all fwmark 0x424c lookup 213"
	const fence = "10562: from all iif lan0 lookup main blackhole"
	const other = "20123: from all fwmark 0x1234 lookup 22222"
	const route = "local default dev lo scope host"
	const table = "table inet bloom_next {\n chain owner_0123456789abcdef {\n }\n}\n"
	markCmd := "ip -4 rule add pref 10561 fwmark 0x424c lookup 213"
	g := &router{ready: true, owner: "0123456789abcdef", info: gatewayStatus{Firewall: "nft", LAN: "lan0"},
		undo: []routeChange{
			{rules4, firewallCommand{line: "ip -4 rule add pref 10562 iif lan0 type blackhole"}, firewallCommand{}},
			{rules4, firewallCommand{line: markCmd}, firewallCommand{}},
		},
		baseline: map[string]string{rules4: marked + "\n" + fence, routes4: route, mainTable: table}}
	current := fence
	writes := 0
	g.run = func(_ context.Context, c firewallCommand) (string, error) {
		switch c.line {
		case rules4:
			return current + "\n" + other, nil
		case routes4:
			return route, nil
		case "nft -s list table inet bloom_next":
			return table, nil
		case markCmd:
			writes++
			current = marked + "\n" + current
			return "", nil
		}
		t.Fatalf("unrelated change %q", c.line)
		return "", errRoute
	}
	m := manager{gate: g}
	for range 2 {
		if m.checkLAN(t.Context()) != "" || !g.status().Guarded {
			t.Fatal("repair failed")
		}
	}
	if writes != 1 || g.info.Repairs != 1 {
		t.Fatal("replayed healthy rules")
	}
	current = marked + "\n10562: from all lookup 99"
	if m.checkLAN(t.Context()) != "route_unverified" || writes != 1 || g.status().Guarded {
		t.Fatal("claimed a conflicting priority")
	}
	current = marked + "\n" + fence
	if m.checkLAN(t.Context()) != "" || !g.status().Guarded || writes != 1 || g.info.Repairs != 1 {
		t.Fatal("stale conflict")
	}
}

func TestRoutingFailedRestore(t *testing.T) {
	const saved = "10561: from all fwmark 0x424c lookup 213"
	g := &router{ready: true, info: gatewayStatus{Firewall: "iptables"}, baseline: map[string]string{rules4: saved},
		undo: []routeChange{{group: rules4, add: firewallCommand{line: "ip -4 rule add pref 10561 fwmark 0x424c lookup 213"}}}}
	calls := 0
	g.run = func(_ context.Context, c firewallCommand) (string, error) {
		calls++
		// A concurrent reload removes the rule immediately after a successful add.
		return "", nil
	}
	if (&manager{gate: g}).checkLAN(t.Context()) != "route_unverified" || calls != 3 || g.status().Guarded || g.info.Repairs != 0 {
		t.Fatal("reported recovery without verifying it")
	}
}
