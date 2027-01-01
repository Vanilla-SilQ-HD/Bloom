package main

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
)

func TestGatewayArguments(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux only")
	}
	for _, args := range [][3]string{{"lo", "9.9.9.9", "nft"}, {"br-lan;id", "9.9.9.9", "nft"}, {"-i", "9.9.9.9", "nft"}, {"lan", "127.0.0.1", "nft"}, {"lan", "::1", "nft"}, {"lan", "1.1.1.1", "invalid"}} {
		if _, err := newGateway(args[0], args[1], args[2], 8765, 10808); err == nil {
			t.Error("allowed invalid arguments")
		}
	}
	if _, err := newGateway("br-lan", "9.9.9.9", "nft", proxyPort, 10808); err == nil {
		t.Fatal("port clash")
	}
}

func TestGatewayCollision(t *testing.T) {
	for _, line := range []string{"10561:\tfrom all lookup main", "100: from all fwmark 0x424c/0xffff lookup 77", "local default dev lo table 20971", "90: from all lookup 20971"} {
		g := router{run: func(ctx context.Context, c firewallCommand) (string, error) {
			if c.line != "ip -4 rule show" {
				t.Fatal("changed a foreign rule")
			}
			return line, nil
		}}
		if g.install(t.Context()) == nil || g.status().Guarded {
			t.Fatal("ignored collision")
		}
	}
}

func TestGatewayRollback(t *testing.T) {
	for _, backend := range []string{"nft", "iptables"} {
		for fail := 0; fail < 50; fail++ {
			count := 0
			removing := false
			failed := false
			g := router{address: "192.168.9.1", info: gatewayStatus{LAN: "br-lan", DNS: "9.9.9.9", Firewall: backend}}
			g.run = func(ctx context.Context, c firewallCommand) (string, error) {
				if strings.Contains(c.line, " show") {
					return "", nil
				}
				if removing {
					if !strings.Contains(c.line, " del") && !strings.Contains(c.line, " -D ") && !strings.Contains(c.line, " -X ") {
						t.Fatal("unexpected inverse", c.line)
					}
					count--
					return "", nil
				}
				if count == fail {
					removing, failed = true, true
					return "", errors.New("fixture failure")
				}
				count++
				return "", nil
			}
			err := g.install(t.Context())
			if failed {
				if err == nil || count != 0 || g.status().Guarded || g.status().Pending {
					t.Fatalf("%s rollback at %d", backend, fail)
				}
				continue
			}
			if err != nil || !g.status().Guarded {
				t.Fatal("failed to install")
			}
			removing = true
			run := g.run
			g.run = func(context.Context, firewallCommand) (string, error) { return "", errRoute }
			if g.disable() == nil || !g.status().Pending || g.status().Guarded || g.enable(t.Context()) == nil {
				t.Fatal("did not preserve unfinished cleanup")
			}
			g.run = run
			if g.disable() != nil || g.status().Pending || count != 0 || g.disable() != nil {
				t.Fatal("retry cleanup failed")
			}
			break
		}
	}
}
