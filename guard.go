package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Independent of TPROXY, DNS resolution, WAN state and even the presence
// of the LAN interface. These rules survive a normal service restart.
type startupGuard struct {
	id, lan, backend string
	active, failed   bool
	run              func(context.Context, firewallCommand) (string, error)
}

var guardID = regexp.MustCompile("^[0-9a-f]{16}$")
var errGuard = errors.New("could not reconcile the LAN startup guard")

func guardToken() string {
	var buf [8]byte
	rand.Read(buf[:])
	return hex.EncodeToString(buf[:])
}

func guardFor(cfg serviceConfig) *startupGuard {
	if cfg.GuardID == "" {
		return nil
	}
	return &startupGuard{id: cfg.GuardID, lan: cfg.LAN, backend: cfg.Firewall, run: runFirewall}
}

func (g *startupGuard) set(on bool) error {
	if g == nil {
		return nil
	}
	g.failed = true
	if !guardID.MatchString(g.id) || !ifName.MatchString(g.lan) || g.lan == "lo" {
		return errGuard
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	name := "bloom_boot_" + g.id
	switch g.backend {
	case "nft":
		out, e := g.run(ctx, firewallCommand{line: "nft list tables"})
		if e != nil {
			return errGuard
		}
		var script string
		for _, line := range strings.Split(out, "\n") {
			if strings.TrimSpace(line) == "table inet "+name {
				script = "delete table inet " + name + "\n"
				break
			}
		}
		if on {
			script += fmt.Sprintf(`create table inet %[1]s
table inet %[1]s {
 chain forward {
  type filter hook forward priority -160; policy accept;
  iifname "%[2]s" counter drop
 }
 chain dns {
  type filter hook input priority -160; policy accept;
  iifname "%[2]s" meta l4proto { tcp, udp } th dport 53 counter drop
 }
}
`, name, g.lan)
		}
		if script != "" {
			if _, err := g.run(ctx, firewallCommand{"nft -f -", script}); err != nil {
				return errGuard
			}
		}
	case "iptables":
		programs := []string{"iptables"}
		if !missing("/proc/net/if_inet6") {
			programs = append(programs, "ip6tables")
		}
		for _, exe := range programs {
			prefix := exe + " -w 2 "
			for _, hook := range []string{"FORWARD", "INPUT"} {
				for _, match := range []string{"", " -p tcp --dport 53", " -p udp --dport 53"} {
					if (hook == "FORWARD") != (match == "") {
						continue
					}
					args := " " + hook + " -i " + g.lan + match + " -m comment --comment " + name + " -j DROP"
					_, err := g.run(ctx, firewallCommand{line: prefix + "-C" + args})
					var exit *exec.ExitError
					if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
						return errGuard
					}
					if (err == nil) == on {
						continue
					}
					op := "-D"
					if on {
						op = "-I"
					}
					if _, err := g.run(ctx, firewallCommand{line: prefix + op + args}); err != nil {
						return errGuard
					}
				}
			}
		}
	default:
		return errGuard
	}
	g.active = on
	g.failed = false
	return nil
}

// The early init step also runs if the managed Xray file is unavailable.
// Fail closed for a damaged catalog that cannot be read safely.
func earlyGuard(dir string) error {
	cfg, err := loadService(dir)
	if err != nil {
		return err
	}
	g := guardFor(cfg)
	if g == nil {
		return nil
	}
	var m manager
	if m.openState(dir) != nil {
		if err := g.set(true); err != nil {
			return err
		}
		return errState
	}
	if m.book.resume {
		return g.set(true)
	}
	return nil
}

func releaseGuard() error {
	layout, err := detectService()
	if err != nil || os.Geteuid() != 0 {
		return errGuard
	}
	unlock, err := lockState(layout.dir)
	if err != nil {
		return errors.New("stop the service before releasing the guard")
	}
	defer unlock()
	cfg, err := loadService(layout.dir)
	if err != nil {
		return err
	}
	g := guardFor(cfg)
	if g == nil {
		return errGuard
	}
	var m manager
	if err = m.openState(layout.dir); err != nil {
		return err
	}
	if code := m.saveIntent(false); code != "" {
		return errState
	}
	return g.set(false)
}
