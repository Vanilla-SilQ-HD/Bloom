package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestRouteValidation(t *testing.T) {
	rules, code := validateRoutes([]route{{"domain", " EXAMPLE.org. ", "block"}, {"ip", "198.51.100.0/24", "vpn"}, {"device", "192.168.9.4/32", "direct"}})
	if code != "" || rules[0].Target != "example.org" || rules[2].Target != "192.168.9.4" {
		t.Fatal("normalization", code)
	}
	for _, item := range []route{
		{"domain", "127.0.0.1", "vpn"}, {"domain", "*.example.org", "vpn"}, {"domain", "localhost", "block"},
		{"domain", "domain:example.org", "block"}, {"domain", "https://example.org", "vpn"},
		{"ip", "10.0.0.1/24", "direct"}, {"ip", "10.0.0.1", "bypass"}, {"device", "192.168.2.0/24", "vpn"},
		{"device", "fe80::1", "vpn"}, {"device", "127.0.0.1", "direct"}, {"ip", "0.0.0.0/0", "block"},
		{"ip", "224.0.0.1", "vpn"}, {"mac", "192.168.1.1", "vpn"},
	} {
		if _, ok := item.canonical(); ok {
			t.Errorf("accepted %+v", item)
		}
	}
	if _, code := validateRoutes(append(rules, route{"domain", "Example.org.", "direct"})); code != "duplicate_rule" {
		t.Fatal(code)
	}
	if _, code := validateRoutes(make([]route, maxRules+1)); code != "rule_limit" {
		t.Fatal(code)
	}
	var m manager
	if _, code := m.execute(t.Context(), "rules", command{}); code != "bad_rule" {
		t.Fatal(code)
	}
	if _, code := m.execute(t.Context(), "rules", command{Rules: &rules}); code != "" {
		t.Fatal(code)
	}
	rules[0].Action = "direct"
	if m.state().Rules[0].Action != "block" {
		t.Fatal("state aliases a request")
	}
	m.store = func(catalog) error { return errState }
	if _, code := m.execute(t.Context(), "rules", command{Rules: &rules}); code != "storage_failed" || m.state().Rules[0].Action != "block" {
		t.Fatal("replaced rules after failed save")
	}
}

func TestRouteScope(t *testing.T) {
	p, _ := parseLink(sample)
	rules := []route{{"domain", "example.org", "block"}, {"device", "192.168.1.7", "direct"}, {"ip", "198.51.100.0/24", "vpn"}}
	b, err := p.configWithRules(10808, false, catalog{rules: rules, blockQUIC: true})
	if err != nil || strings.Contains(string(b), "freedom") || strings.Contains(string(b), "sniffing") {
		t.Fatal("local proxy changed by LAN rules")
	}
	g := router{info: gatewayStatus{DNS: "9.9.9.9"}, address: "192.168.1.1"}
	b, err = p.configWithRules(10808, false, catalog{rules: rules}, g.inbounds(dnsPolicy{Primary: g.info.DNS})...)
	var data struct {
		Inbounds []struct {
			Tag      string
			Sniffing *struct{ Enabled, RouteOnly bool }
		}
		Outbounds []struct{ Tag, Protocol string }
		Routing   struct {
			Rules []struct {
				InboundTag, SourceIP, IP, Domain []string
				OutboundTag                      string
			}
		}
	}
	if err != nil || json.Unmarshal(b, &data) != nil || len(data.Inbounds) != 3 || len(data.Outbounds) != 3 || len(data.Routing.Rules) != len(rules) {
		t.Fatal("unexpected configuration")
	}
	if data.Outbounds[0].Tag != "vpn" || data.Outbounds[0].Protocol != "vless" {
		t.Fatal("default outbound")
	}
	for _, in := range data.Inbounds {
		if in.Tag == "lan" {
			if in.Sniffing == nil || !in.Sniffing.Enabled || !in.Sniffing.RouteOnly {
				t.Fatal("missing route-only detection")
			}
		} else if in.Sniffing != nil {
			t.Fatal("inspecting other listener")
		}
	}
	for i, item := range data.Routing.Rules {
		if !slices.Equal(item.InboundTag, []string{"lan"}) || item.OutboundTag != rules[i].Action {
			t.Fatal("wrong listener or order")
		}
	}
	actual := data.Routing.Rules
	if !slices.Equal(actual[0].Domain, []string{"domain:example.org"}) || !slices.Equal(actual[1].SourceIP, []string{"192.168.1.7"}) || !slices.Equal(actual[2].IP, []string{"198.51.100.0/24"}) {
		t.Fatal("wrong target")
	}
}

func TestRouterTableFitsBusyBox(t *testing.T) {
	id, err := strconv.ParseUint(routeTable, 10, 8)
	if err != nil || id == 0 || id >= 253 {
		t.Fatal("need an unreserved 8-bit table")
	}
}

func TestWANRecovery(t *testing.T) {
	table := `Iface Destination Gateway Flags RefCnt Use Metric Mask
br0 00000000 0101A8C0 0003 0 0 0 00000000
wan0 00000000 01004D0A 0003 0 0 10 00000000
wan1 00000000 01004E0A 0003 0 0 80 00000000
wan1 00000000 01004E0A 0203 0 0 5 00000000
wan1 00000000 01004E0A 0003 0 0 5 000000FF
lo 00000000 00000000 0001 0 0 0 00000000`
	ips := map[string]string{"br0": "192.168.9.1", "wan0": "10.77.0.2", "wan1": "10.78.0.2"}
	detect := func() string { return defaultWAN(table, "br0", func(name string) string { return ips[name] }) }
	var w wanWatch
	old := detect()
	if old != "wan0/01004D0A/10.77.0.2" || w.changed(old) {
		t.Fatal("unexpected initial route")
	}
	ips["wan0"] = ""
	alt := detect()
	if alt != "wan1/01004E0A/10.78.0.2" || w.changed(alt) || w.changed(old) {
		t.Fatal("transient route change")
	}
	ips["wan0"] = "10.77.0.4"
	next := detect()
	if w.changed(next) || !w.changed(next) || w.changed(next) {
		t.Fatal("expected exactly one restart")
	}
	if w.changed("") || w.changed("") || w.changed(next) || !w.changed(next) || w.changed(next) {
		t.Fatal("return after outage")
	}
}

func TestAutomaticGroups(t *testing.T) {
	var c catalog
	for i, source := range []string{"a", "b", "", "a", "a", "", "b"} {
		c.servers = append(c.servers, &profile{endpoint: endpoint{Key: strconv.Itoa(i), Source: source}})
	}
	c.active = "0"
	cursor := 0
	for _, want := range []string{"3", "4", "3", "4"} {
		p, next := c.candidate(cursor)
		if p == nil || p.Key != want {
			t.Fatal("wrong subscription or order")
		}
		cursor = next
	}
	c.active = "2"
	if p, _ := c.candidate(0); p == nil || p.Key != "5" {
		t.Fatal("manual group")
	}
	c.servers = c.servers[:3]
	if p, _ := c.candidate(0); p != nil {
		t.Fatal("cross-provider switch")
	}
}

func TestRecoveryRequests(t *testing.T) {
	m := manager{binary: "test"}
	if m.setOptions(t.Context(), &preferences{Restore: true}) != "need_state" || m.setOptions(t.Context(), &preferences{Auto: true}) != "need_probe" {
		t.Fatal("prerequisites")
	}
	m.binary = ""
	if m.setOptions(t.Context(), &preferences{Recover: true}) != "no_engine" {
		t.Fatal("no engine")
	}
	m.binary = "test"
	dir := filepath.Join(t.TempDir(), "state")
	if err := m.openState(dir); err != nil {
		t.Fatal(err)
	}
	if _, code := m.action(t.Context(), "profile", sample); code != "" {
		t.Fatal(code)
	}
	if code := m.setOptions(t.Context(), &preferences{Recover: true, Restore: true}); code != "" || m.book.resume {
		t.Fatal("implicit connection", code)
	}
	if m.saveIntent(true) != "" {
		t.Fatal("start intent")
	}
	restored := new(manager)
	if restored.openState(dir) != nil || !restored.book.resume {
		t.Fatal("did not preserve intent")
	}
	restored.desired = true
	restored.health.State = "trying"
	realStore := restored.store
	restored.store = func(catalog) error { return errors.New("test disk failure") }
	if _, code := restored.action(t.Context(), "disconnect", ""); code != "intent_failed" || restored.desired || restored.health.State != "" {
		t.Fatal("disconnect", code)
	}
	restored.store = realStore
	if _, code := restored.action(t.Context(), "disconnect", ""); code != "" {
		t.Fatal(code)
	}
	if m.openState(dir) != nil || m.book.resume {
		t.Fatal("manual disconnect not saved on retry")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	m.watch(ctx)
	if m.desired {
		t.Fatal("unexpected resume")
	}
}

func TestFailedStartupBackoff(t *testing.T) {
	m := manager{desired: true, binary: filepath.Join(t.TempDir(), "missing"), port: unusedPort(t)}
	if _, code := m.action(t.Context(), "profile", sample); code != "" {
		t.Fatal(code)
	}
	m.book.options.Recover = true
	m.tick(t.Context(), false)
	next := m.health.next
	if m.health.State != "retry" || m.failure != "engine_failed" || next.Before(time.Now()) {
		t.Fatal("no retry delay", m.failure)
	}
	m.tick(t.Context(), false)
	if m.health.next != next {
		t.Fatal("retry loop")
	}
	m.action(t.Context(), "disconnect", "")
	m.tick(t.Context(), false)
	if m.health.State != "" || m.desired {
		t.Fatal("pending retry after disconnect")
	}
}

func TestLegacyImport(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "new")
	old := filepath.Join(dir, "old")
	if os.Mkdir(old, 0700) != nil {
		t.Fatal("mkdir")
	}
	write := func(name, raw string) {
		t.Helper()
		if os.WriteFile(filepath.Join(old, name+".json"), []byte(raw), 0600) != nil {
			t.Fatal(name)
		}
	}
	key := "vless|gateway.test|443|" + testID + "|tls|gateway.test||||Paris"
	b, err := json.Marshal([]object{
		{"kind": "single", "id": "manual", "servers": []object{{"rawLink": realLink}}},
		{"kind": "remote", "url": sampleURL, "id": "provider", "customServerNames": map[string]string{key: "Север"}, "servers": []object{{"rawLink": sample}, {"rawLink": "bad"}}},
		{"kind": "remote", "url": "http://example.test/secret", "servers": []object{{"rawLink": sample}}},
		{"kind": "single", "id": "hidden", "hiddenServerKeys": []string{key}, "servers": []object{{"rawLink": sample}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	write("subscriptions", string(b))
	write("selection", `{"subscriptionID":"provider","serverKey":"`+key+`"}`)
	write("settings", `{"language":"ru","autoConnect":true,"dns":{"remote":"9.9.9.9"},"password":"do-not-copy"}`)
	write("routing", `{"userProxy":["demo.example.org","8.8.4.4"],"userDirect":["other.test"],"userBlock":["bad.test"]}`)
	write("devices", `{"devices":{"02:22:33:44:55:66":{"mode":"direct"}}}`)
	if err := migrate(old, dest, "", false, true, false); err != nil || !missing(dest) {
		t.Fatal("preview modified destination", err)
	}
	if err := migrate(old, dest, "", false, false, false); err != errPartial || !missing(dest) {
		t.Fatal("unreviewed partial migration")
	}
	if err := migrate(old, dest, "", false, false, true); err != nil {
		t.Fatal(err)
	}
	var m manager
	if err := m.openState(dest); err != nil {
		t.Fatal(err)
	}
	c := m.book
	if c.locale != "ru" || c.resolver != "9.9.9.9" || c.resume || !c.options.Restore || len(c.servers) != 2 || len(c.sources) != 1 || c.server(c.active).Name != "Север" || len(c.rules) != 3 || c.rules[0].Action != "block" {
		t.Fatal("wrong migration")
	}
	if slices.ContainsFunc(c.rules, func(r route) bool { return r.Action == "direct" }) {
		t.Fatal("automatic bypass")
	}
	if migrate(old, dest, "", true, false, true) == nil || saveCatalog(dest, catalog{}, true) == nil {
		t.Fatal("overwritten catalog")
	}
	if m.openState(dest) != nil || m.book.active != c.active {
		t.Fatal("destination changed")
	}
	oldData, _ := os.ReadFile(filepath.Join(old, "subscriptions.json"))
	disk, _ := os.ReadFile(filepath.Join(dest, "catalog.json"))
	if string(oldData) != string(b) || strings.Contains(string(disk), "do-not-copy") || strings.Contains(string(disk), "http://example.test/secret") {
		t.Fatal("unsafe migration")
	}
	p, _ := parseLink(sample)
	if c.replaceSource(c.sources[0].Key, sampleURL, []*profile{p}, &change{}) != "" || c.server(c.active).Name != "Север" {
		t.Fatal("alias lost on refresh")
	}
	mapping := filepath.Join(old, "map.json")
	write("map", `{"02:22:33:44:55:66":"192.168.9.2","02:22:33:44:55:77":"192.168.9.2/32"}`)
	if migrate(old, "", mapping, true, true, false) == nil {
		t.Fatal("duplicate device mapping")
	}
	write("map", `{"02:22:33:44:55:66":"192.168.9.2"}`)
	if migrate(old, dest+"2", mapping, true, false, true) != nil || m.openState(dest+"2") != nil || len(m.book.rules) != 5 || m.book.rules[0] != (route{"device", "192.168.9.2", "direct"}) {
		t.Fatal("explicit import")
	}
	write("settings", "{")
	if migrate(old, dest+"3", "", false, false, true) == nil || !missing(dest+"3") {
		t.Fatal("invalid source")
	}
}
