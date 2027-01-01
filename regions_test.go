package main

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestRegionalSnapshot(t *testing.T) {
	for name, item := range map[string]string{
		"ru-domains": "domain:ru", "ru-ip": "", "ads": "domain:doubleclick.net",
		"vpn-domains": "domain:youtube.com", "vpn-ip": "",
	} {
		raw, err := routingSet(name)
		var values []string
		if err != nil || json.Unmarshal(raw, &values) != nil || len(values) != regions.Sets[name].Count || len(values) == 0 {
			t.Fatal("invalid group", name)
		}
		if item != "" && (!slices.Contains(values, item) || slices.Contains(values, "domain:com")) {
			t.Fatal(name)
		}
	}
	if _, err := routingSet("../unrelated"); err == nil {
		t.Fatal("unknown group")
	}
}

func TestRegionReview(t *testing.T) {
	boundary := []string{"example.org", "#" + strings.Repeat("x", maxVPNBytes-len("example.org\n#"))}
	if values, code := normalizeVPNList(boundary); code != "" || !slices.Equal(values, []string{"example.org"}) {
		t.Fatal("valid list at size limit rejected")
	}
	boundary[1] += "x"
	if _, code := normalizeVPNList(boundary); code != "list_limit" {
		t.Fatal("oversized list accepted")
	}
	m := manager{}
	list := []string{"# Note", "*.Example.ORG.", "example.org", "198.51.100.0/24", "8.8.8.8/32"}
	mode := "lists-only"
	cmd := command{Region: &mode, VPNList: &list, Rules: &[]route{}}
	submit := func(want string) status {
		t.Helper()
		s, code := m.execute(t.Context(), "rules", cmd)
		if code != want {
			t.Fatalf("got %q, want %q", code, want)
		}
		return s
	}
	submit("confirm_region")
	if m.state().Region != "vpn" || len(m.book.vpnList) > 0 {
		t.Fatal("implicit direct routing")
	}
	cmd.ConfirmDirect = true
	s := submit("")
	if s.Region != mode || !slices.Equal(s.VPNList, []string{"example.org", "198.51.100.0/24", "8.8.8.8"}) {
		t.Fatal("normalization")
	}
	s.VPNList[0] = "changed.test"
	if m.state().VPNList[0] != "example.org" {
		t.Fatal("state mutation")
	}
	before := m.book.snapshot()
	restore, err := before.restore()
	if err != nil || restore.region != mode || !slices.Equal(restore.vpnList, m.book.vpnList) {
		t.Fatal("regional profile lost after restart")
	}
	before.VPNList = nil
	if _, err = before.restore(); err == nil {
		t.Fatal("empty list activated direct routing")
	}
	list = nil
	submit("empty_vpn_list")
	mode = "bad"
	submit("bad_region")
	mode = "russia"
	for _, value := range []string{"https://example.test/", "geoip:ru", "regexp:.*", "0.0.0.0/0", "*.", "*.192.0.2.0/24", "*.192.0.2.1", "domain:site.test", "192.0.2.1/24", "/etc/passwd", "example.com:443", "127.0.0.1"} {
		list = []string{value}
		submit("bad_list")
	}
	list = make([]string, maxVPNList+1)
	submit("list_limit")
	list = []string{strings.Repeat("x", maxVPNBytes+1)}
	submit("list_limit")
	if m.state().Region != "lists-only" || len(m.book.vpnList) != 3 {
		t.Fatal("invalid update committed")
	}
	mode = "vpn"
	list = nil
	cmd.ConfirmDirect = false
	submit("")
	if !m.book.importable() {
		t.Fatal("empty VPN-only policy")
	}
}

func TestRegionalPriority(t *testing.T) {
	g := router{info: gatewayStatus{DNS: "9.9.9.9"}, address: "192.168.9.1"}
	p, _ := parseLink(sample)
	c := catalog{region: "russia-noads", blockQUIC: true, rules: []route{{"device", "192.168.9.3", "vpn"}, {"domain", "private.test", "block"}}, vpnList: []string{"keep.ru", "198.51.100.42"}}
	data, err := p.configWithRules(10808, false, c, g.inbounds(dnsPolicy{Primary: g.info.DNS})...)
	var config struct {
		Routing struct {
			Rules []struct {
				InboundTag  []string
				OutboundTag string
			}
		}
	}
	if err != nil || json.Unmarshal(data, &config) != nil {
		t.Fatal("bad config")
	}
	var order []string
	for _, r := range config.Routing.Rules {
		if !slices.Equal(r.InboundTag, []string{"lan"}) {
			t.Fatal("regional rule outside LAN")
		}
		order = append(order, r.OutboundTag)
	}
	if !slices.Equal(order, []string{"block", "vpn", "block", "vpn", "vpn", "block", "direct", "direct"}) {
		t.Fatal(order)
	}
	raw, err := p.configWithRules(10808, false, c)
	if err != nil || strings.Contains(string(raw), "freedom") {
		t.Fatal("region applied to local proxy")
	}
	file, err := sealBackup(c, "test region profile")
	if err != nil {
		t.Fatal(err)
	}
	restored, err := openBackup(file, "test region profile")
	if err != nil || restored.region != c.region || !slices.Equal(restored.vpnList, c.vpnList) {
		t.Fatal("profile lost in encrypted backup")
	}
}

func TestLegacyPreferencesStayOffline(t *testing.T) {
	var l legacyFiles
	if err := l.decodeExport(legacyExample(t, sample)); err != nil {
		t.Fatal(err)
	}
	l.Routing.ProfileID = "blocked-only"
	l.Settings.SubscriptionUpdateHours = 3
	l.Sources[0].UpdateIntervalHours = 24
	c, r, err := l.convert(nil, true)
	if err != nil || r.SuggestedRegion != "blocked-only" || !r.partial() || c.regionName() != "vpn" || c.schedule.Enabled || c.schedule.Hours != 3 || c.sources[0].RefreshHours != 24 {
		t.Fatal("unsafe legacy preference conversion")
	}
}
