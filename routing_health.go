package main

import (
	"context"
	"errors"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Compare only Bloom's own entries. Kernel formatting varies between BusyBox,
// iproute2 and xtables builds, so remember the successful installation's
// normalized output. Never execute commands assembled from a listing.
func (g *router) families() []string {
	if g.ipv6 {
		return []string{"4", "6"}
	}
	return []string{"4"}
}

func hasPriority(out, priority string) bool {
	for line := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), priority+":") {
			return true
		}
	}
	return false
}

func (g *router) chain() string { return "BLOOM_NEXT_" + g.owner }
func (g *router) tag() string   { return "bloom_next_" + g.owner }

func (g *router) nftTable(ctx context.Context, table string) (string, error) {
	out, err := g.check(ctx, "nft -s list table inet "+table)
	if err == nil && out != "" {
		return out, nil
	}
	// Permission errors and a missing table must not be confused.
	tables, err := g.check(ctx, "nft list tables")
	if err != nil || strings.Contains("\n"+tables+"\n", "\ntable inet "+table+"\n") {
		return "", errRoute
	}
	return "", nil
}

func (g *router) ownsTable(table string) bool {
	return strings.Contains(table, "chain owner_"+g.owner+" {")
}

// A normal reload can remove part of a ruleset. An unexpected addition or
// replacement is a conflict, not permission to flush somebody else's rules.
func subset(got, want string) bool {
	lines := map[string]int{}
	for s := range strings.SplitSeq(want, "\n") {
		if s != "" {
			lines[s]++
		}
	}
	for s := range strings.SplitSeq(got, "\n") {
		if s == "" {
			continue
		}
		lines[s]--
		if lines[s] < 0 {
			return false
		}
	}
	return true
}

func (g *router) policy(ctx context.Context, check string) (string, error) {
	out, err := g.check(ctx, check)
	if check == routes4 {
		if err == nil {
			return strings.TrimSpace(out), nil
		}
		// iproute2 reports an absent table as an error. Verify that absence
		// before restoring anything, without dumping all routes every tick.
		out, err = g.check(ctx, "ip -4 route show table all")
		if err != nil || reservedRoute.MatchString(out) {
			return "", errRoute
		}
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var rows []string
	for line := range strings.SplitSeq(out, "\n") {
		line = strings.Join(strings.Fields(line), " ")
		if strings.HasPrefix(check, "ip -6") {
			if strings.HasPrefix(line, fencePref+":") {
				rows = append(rows, line)
			}
		} else if reservedRoute.MatchString(line) {
			rows = append(rows, line)
		}
	}
	return strings.Join(rows, "\n"), nil
}

const (
	rules4    = "ip -4 rule show"
	rules6    = "ip -6 rule show"
	routes4   = "ip -4 route show table " + routeTable
	mainTable = "bloom_next"
)

func (g *router) checks() []string {
	checks := []string{rules4}
	if g.ipv6 {
		checks = append(checks, rules6)
	}
	checks = append(checks, routes4)
	if g.info.Firewall == "nft" {
		return append(checks, mainTable)
	}
	checks = append(checks, "iptables -w 2 -S")
	if g.ipv6 {
		checks = append(checks, "ip6tables -w 2 -S")
	}
	return append(checks, "iptables -w 2 -t nat -S", "iptables -w 2 -t mangle -S")
}

func (g *router) readGroup(ctx context.Context, group string) (string, error) {
	switch group {
	case rules4, rules6, routes4:
		return g.policy(ctx, group)
	case mainTable:
		table, err := g.nftTable(ctx, mainTable)
		if table != "" && !g.ownsTable(table) {
			return "", errRoute
		}
		return table, err
	}
	out, err := g.check(ctx, group)
	if err != nil {
		return "", err
	}
	return g.xtRows(out), nil
}

func (g *router) xtRows(out string) string {
	// The order of rules in our private mangle chain matters. The order of
	// independent drops and redirects in shared chains does not.
	var shared, private []string
	for line := range strings.SplitSeq(out, "\n") {
		if strings.HasPrefix(line, "-A "+g.chain()+" ") {
			private = append(private, line)
		} else if strings.Contains(line, g.tag()) || line == "-N "+g.chain() {
			shared = append(shared, line)
		}
	}
	sort.Strings(shared)
	return strings.Join(append(shared, private...), "\n")
}

func (g *router) steps(group string) []routeChange {
	var steps []routeChange
	for _, change := range g.undo {
		if change.group == group {
			steps = append(steps, change)
		}
	}
	return steps
}

// Record only a complete installation. A reload racing the initial commands
// must not teach the monitor that an empty or half-installed group is valid.
func (g *router) complete(group, rows string) bool {
	if group == mainTable {
		return g.ownsTable(rows) && strings.Count(rows, "counter drop") == 3 && strings.Contains(rows, "dnat") && strings.Contains(rows, "tproxy")
	}
	if rows == "" || strings.Count(rows, "\n")+1 != len(g.steps(group)) {
		return false
	}
	switch group {
	case rules4, rules6:
		if !hasPriority(rows, fencePref) || !strings.Contains(rows, "iif "+g.info.LAN+" ") || !strings.Contains(rows, "blackhole") {
			return false
		}
		return group == rules6 || hasPriority(rows, preference) && strings.Contains(rows, "fwmark ")
	case routes4:
		return strings.HasPrefix(rows, "local ") && strings.Contains(rows, "dev lo")
	}
	return true
}

func (g *router) restoreGroup(ctx context.Context, group, current string) error {
	if group == mainTable {
		script := g.ruleset()
		if current != "" {
			script = "delete table inet " + mainTable + "\n" + script
		}
		_, err := g.run(ctx, firewallCommand{"nft -f -", script})
		return err
	}
	position := 0
	for _, step := range g.steps(group) {
		line := step.add.line
		switch group {
		case rules4, rules6:
			priority := fencePref
			if strings.Contains(line, " pref "+preference+" ") {
				priority = preference
			}
			if hasPriority(current, priority) {
				continue
			}
		case routes4:
			if current != "" {
				return errRoute
			}
		default:
			if strings.Contains(line, " -N ") {
				if strings.Contains(current, "-N "+g.chain()) {
					continue
				}
			} else {
				if strings.Contains(line, " -A ") {
					position++
				}
				if current != "" {
					found, err := g.xtPresent(ctx, line)
					if err != nil {
						return err
					}
					if found {
						continue
					}
				}
				if strings.Contains(line, " -A ") {
					// Insert a missing exception before the catch-all TPROXY targets.
					line = strings.Replace(line, " -A "+g.chain()+" ", " -I "+g.chain()+" "+strconv.Itoa(position)+" ", 1)
				}
			}
		}
		if _, err := g.check(ctx, line); err != nil {
			return err
		}
	}
	return nil
}

func (g *router) xtPresent(ctx context.Context, line string) (bool, error) {
	for _, op := range []string{" -A ", " -I ", " -D "} {
		if strings.Contains(line, op) {
			_, err := g.check(ctx, strings.Replace(line, op, " -C ", 1))
			var exit *exec.ExitError
			if errors.As(err, &exit) && exit.ExitCode() == 1 {
				return false, nil
			}
			return err == nil, err
		}
	}
	return false, errRoute
}

func (g *router) remove(ctx context.Context, step routeChange) error {
	group := step.group
	if group == mainTable && g.owner != "" {
		rows, err := g.readGroup(ctx, group)
		if err != nil {
			return err
		}
		if rows == "" {
			return nil
		}
		if original := g.baseline[group]; original != "" && !subset(rows, original) {
			return errRoute
		}
	}
	if _, err := g.run(ctx, step.remove); err == nil {
		return nil
	}
	if g.baseline == nil {
		return errRoute
	}
	// If the external reload won the race with Disconnect, an absent rule
	// needs no cleanup. A real error stays pending for the next attempt.
	rows, err := g.readGroup(ctx, group)
	if err != nil {
		return err
	}
	if rows == "" {
		return nil
	}
	if group == rules4 || group == rules6 {
		pref := fencePref
		if strings.Contains(step.add.line, " pref "+preference+" ") {
			pref = preference
		}
		if !hasPriority(rows, pref) {
			return nil
		}
	} else if group != routes4 && group != mainTable && !strings.Contains(step.add.line, " -N ") {
		if found, err := g.xtPresent(ctx, step.add.line); err == nil && !found {
			return nil
		}
	}
	return errRoute
}

func (g *router) inspect(ctx context.Context, guard *startupGuard) error {
	ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	repaired := false
	// A conflict in the DNS fallback must not stop repairs to the firewall.
	var fenceErr error
	if g.ready && g.legacyDNS != nil {
		repaired, fenceErr = g.legacyDNS.check()
		g.info.ResetGuard = fenceErr == nil
	}
	// Both guards use the same filter tables. Reuse this pass's reads on
	// lower-powered Entware routers. Never reuse them after a write.
	filters := make(map[string]string, 2)
	if guard != nil {
		ok, err := guard.intact(ctx, g, filters)
		if err != nil {
			guard.failed = true
			return errGuard
		}
		if !ok {
			if guard.set(true) != nil {
				return errGuard
			}
			if ok, err = guard.intact(ctx, g, filters); err != nil || !ok {
				guard.failed = true
				return errGuard
			}
			repaired = true
		}
		guard.active, guard.failed = true, false
	}
	if !g.ready {
		return nil
	}
	for _, group := range g.checks() {
		current, sampled := filters[group]
		if !sampled {
			var err error
			current, err = g.readGroup(ctx, group)
			if err != nil {
				return errRoute
			}
		}
		want, known := g.baseline[group]
		if known && current == want {
			continue
		}
		if !known && g.complete(group, current) {
			g.baseline[group] = current
			continue
		}
		if known && !subset(current, want) {
			return errRoute
		}
		if !known && (group == rules4 || group == rules6 || group == routes4) && current != "" {
			return errRoute
		}
		if err := g.restoreGroup(ctx, group, current); err != nil {
			return errRoute
		}
		actual, err := g.readGroup(ctx, group)
		if err != nil || known && actual != want || !known && !g.complete(group, actual) {
			return errRoute
		}
		g.baseline[group] = actual
		repaired = true
	}
	if fenceErr != nil {
		return errRoute
	}
	if repaired {
		// A firmware reload can replace several tables in succession.
		// Confirm that the earliest checks still hold after the last write.
		if guard != nil {
			if ok, err := guard.intact(ctx, g, filters); err != nil || !ok {
				guard.failed = true
				return errGuard
			}
		}
		for _, group := range g.checks() {
			rows, err := g.readGroup(ctx, group)
			if err != nil || rows != g.baseline[group] {
				return errRoute
			}
		}
		if g.legacyDNS != nil {
			if changed, err := g.legacyDNS.check(); err != nil || changed {
				g.info.ResetGuard = err == nil
				return errRoute
			}
		}
		g.info.Repairs++
	}
	return nil
}

func (s *startupGuard) intact(ctx context.Context, g *router, filters map[string]string) (bool, error) {
	if !guardID.MatchString(s.id) {
		return false, errGuard
	}
	name := "bloom_boot_" + s.id
	if s.backend == "nft" {
		table, err := g.nftTable(ctx, name)
		return strings.Count(table, "counter drop") == 2 && strings.Count(table, "iifname \""+s.lan+"\"") == 2 &&
			strings.Contains(table, "hook forward") && strings.Contains(table, "hook input") && strings.Contains(table, "dport 53"), err
	}
	for _, family := range g.families() {
		exe := "iptables"
		if family == "6" {
			exe = "ip6tables"
		}
		group := exe + " -w 2 -S"
		rows, err := g.check(ctx, group)
		if err != nil {
			return false, err
		}
		filters[group] = g.xtRows(rows)
		var dnsTCP, dnsUDP, forward bool
		for row := range strings.SplitSeq(rows, "\n") {
			if !strings.Contains(row, name) || !strings.Contains(row, " -i "+s.lan+" ") || !strings.HasSuffix(row, " -j DROP") {
				continue
			}
			switch {
			case strings.HasPrefix(row, "-A FORWARD "):
				forward = true
			case strings.HasPrefix(row, "-A INPUT ") && strings.Contains(row, " --dport 53 "):
				dnsTCP = dnsTCP || strings.Contains(row, " -p tcp ")
				dnsUDP = dnsUDP || strings.Contains(row, " -p udp ")
			}
		}
		if !forward || !dnsTCP || !dnsUDP {
			return false, nil
		}
	}
	return true, nil
}

// Called with the manager lock held. A disconnect cannot race a repair and
// reinstall interception after the user deliberately returned to normal LAN.
func (m *manager) checkLAN(ctx context.Context) string {
	if m.gate == nil {
		return ""
	}
	var guard *startupGuard
	if m.book.resume {
		guard = m.guard
	}
	err := m.gate.inspect(ctx, guard)
	m.gate.info.RouteError = err != nil
	if err != nil {
		return "route_unverified"
	}
	if m.failure == "route_unverified" {
		m.failure = ""
	}
	return ""
}

// Automatic HTTPS probes may spend seconds waiting for a peer. Keep checking
// LAN protection even then, including while Xray has stopped unexpectedly.
func (m *manager) watchLAN(ctx context.Context) {
	if m.gate == nil {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	events := netfilterEvents(ctx)
	var last time.Time
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		case <-events:
			// Coalesce a multi-rule transaction and our own repair notifications.
			if wait := 150*time.Millisecond - time.Since(last); wait > 0 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(wait):
				}
			}
		}
		m.mu.Lock()
		if !m.closed && ctx.Err() == nil && (m.gate.ready || m.book.resume) {
			m.checkLAN(ctx)
		}
		m.mu.Unlock()
		last = time.Now()
	}
}
