package main

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func linkFor(network string) string { return strings.Replace(sample, "type=tcp", "type="+network, 1) }

func TestTransportSettings(t *testing.T) {
	for _, test := range []struct {
		query, name, alpn string
		settings          object
	}{
		{"ws&host=CDN.test%3A443&path=%2Fstream-key%3Fed%3D2048", "ws", "http/1.1", object{"host": "cdn.test:443", "path": "/stream-key?ed=2048"}},
		{"httpupgrade", "httpupgrade", "http/1.1", object{"host": "", "path": "/"}},
		{"grpc&serviceName=%2Fstream-key%2FTun&mode=multi&authority=origin.test", "grpc", "h2", object{"serviceName": "/stream-key/Tun", "multiMode": true, "authority": "origin.test"}},
		{"grpc&mode=gun&serviceName=stream-key", "grpc", "h2", object{"serviceName": "stream-key", "multiMode": false, "authority": ""}},
		{"xhttp&mode=packet-up&path=%2Fstream-key&host=origin.test&extra=%7B%7D", "xhttp", "", object{"mode": "packet-up", "path": "/stream-key", "host": "origin.test"}},
		{"splithttp", "xhttp", "", object{"mode": "auto", "path": "/", "host": ""}},
	} {
		p, code := parseLink(linkFor(test.query))
		if code != "" || p.Transport != test.name || p.alpn != test.alpn {
			t.Fatal(test.name, code)
		}
		cfg := p.outbound(true)["streamSettings"].(object)
		if cfg["network"] != test.name || !reflect.DeepEqual(cfg[test.name+"Settings"], test.settings) || cfg["tlsSettings"].(object)["useSystemCA"] != true {
			t.Fatal("wrong transport settings", test.name)
		}
		raw, err := json.Marshal(p.endpoint)
		if err != nil || strings.Contains(string(raw), "stream-key") || strings.Contains(string(raw), "origin.test") || strings.Contains(string(raw), "cdn.test") || strings.Contains(string(raw), testID) {
			t.Fatal("private transport settings in endpoint")
		}
	}
	for _, query := range []string{"grpc&serviceName=Lab", "xhttp&mode=stream-one"} {
		p, code := parseLink(strings.Replace(realLink, "flow=xtls-rprx-vision", "type="+query, 1))
		if code != "" || p.alpn != "" || p.outbound(false)["streamSettings"].(object)["realitySettings"] == nil {
			t.Fatal("REALITY", code)
		}
	}
}

func TestTransportValidation(t *testing.T) {
	for _, query := range []string{
		"", "quic", "tcp&path=%2Fwrong", "tcp&serviceName=x", "tcp&extra=%7B%7D",
		"ws&host=%5B192.0.2.1%5D", "ws&host=%5Bname.test%5D%3A443", "ws&host=2001%3Adb8%3A%3A1",
		"grpc&alpn=h2%2C", "xhttp&path=%2F%252Ftest", "xhttp&path=%2F%3Fid%3D%250D",
		"ws&host=bad%40gateway.test", "ws&host=0.1.2.3%3A65536", "ws&host=example.com%0D%0AOther%3A1",
		"ws&host=cdn.test&host=b.test", "ws&path=bad", "ws&path=%2F%2Fremote.test", "ws&path=%2F%250A",
		"ws&path=%2F%3Fed%3D65535", "ws&path=%2F%3Fed%3D10%26ed%3D11",
		"ws&serviceName=x", "httpupgrade&alpn=h2", "httpupgrade&flow=xtls-rprx-vision", "ws&allowInsecure=true",
		"grpc&path=%2Frpc", "grpc&authority=x%2Fy", "grpc&serviceName=%2Fbad", "grpc&mode=other", "grpc&alpn=http%2F1.1",
		"grpc&flow=xtls-rprx-vision-udp443", "xhttp&mode=unknown", "xhttp&mode=stream-up&alpn=http%2F1.1",
		"xhttp&extra=null", "xhttp&extra=%7B%22headers%22%3A%7B%7D%7D", "xhttp&extra=%7B%22downloadSettings%22%3A%7B%7D%7D",
		"xhttp&path=%2F" + strings.Repeat("x", 1024), "xhttp&security=none",
	} {
		if _, code := parseLink(linkFor(query)); code == "" {
			t.Error("accepted invalid transport", query)
		}
	}
	for _, kind := range []string{"ws", "httpupgrade"} {
		if _, code := parseLink(strings.Replace(realLink, "flow=xtls-rprx-vision", "type="+kind, 1)); code != "transport_tls" {
			t.Error(kind, code)
		}
	}
}

func TestTransportIdentity(t *testing.T) {
	parse := func(q string) *profile {
		t.Helper()
		p, code := parseLink(linkFor(q))
		if code != "" {
			t.Fatal(code)
		}
		return p
	}
	if parse("tcp").marker() != "14a1e965900ac1881298478e90bc0964d7e9888b8f1b93ae801ea6b936f0b668" {
		t.Fatal("legacy hidden TCP marker changed")
	}
	for _, pair := range [][2]string{
		{"tcp", "raw"}, {"ws", "ws&path=%2F&alpn=http%2F1.1"}, {"grpc", "grpc&mode=gun&alpn=h2"},
		{"xhttp&host=origin.test", "splithttp&path=%2F&host=ORIGIN.test&mode=auto"},
	} {
		a, b := parse(pair[0]), parse(pair[1])
		if a.identity() != b.identity() || a.marker() != b.marker() {
			t.Fatal("equivalent settings diverged", pair)
		}
	}
	seen := map[string]bool{}
	for _, q := range []string{"tcp", "ws", "ws&path=%2Fa", "ws&path=%2Fb", "ws&host=cdn.test", "httpupgrade", "grpc", "grpc&serviceName=s", "grpc&authority=r.test", "grpc&mode=multi", "xhttp", "xhttp&mode=packet-up"} {
		k := parse(q).marker()
		if seen[k] {
			t.Fatal("distinct transport settings collapsed", q)
		}
		seen[k] = true
	}
}

func TestTransportRefresh(t *testing.T) {
	ws := linkFor("ws&path=%2Fprivate-path")
	other := linkFor("ws&path=%2Fprivate-token")
	grpc := linkFor("grpc&serviceName=private-token")
	content := strings.Join([]string{ws, other, grpc}, "\n")
	m := manager{fetch: func(context.Context, string) (feedDocument, string) { return feedDocument{text: content}, "" }}
	run := exerciseCatalog(t, &m)
	s := run("subscribe", "", sampleURL, "")
	id, active, hidden := s.Sources[0].Key, s.Profile.Key, s.Servers[1].Key
	run("hide", hidden, "", "")
	star := true
	if _, code := m.execute(t.Context(), "favorite", command{ID: active, Favorite: &star}); code != "" {
		t.Fatal(code)
	}
	if _, code := m.execute(t.Context(), "schedule", command{Schedule: &feedSchedule{Enabled: true, Hours: 1}, Intervals: map[string]int{id: 0}, Confirm: true}); code != "" {
		t.Fatal(code)
	}
	content = strings.Join([]string{other, grpc}, "\n")
	m.refreshDue(t.Context(), time.Now().Add(2*time.Hour))
	if got := m.state(); got.Sources[0].LastError != "active_changed" || got.Profile.Key != active || len(got.Servers) != 2 {
		t.Fatal("background update changed route")
	}
	content = "ss://ignored\n" + linkFor("invalid")
	m.refreshDue(t.Context(), time.Now().Add(3*time.Hour))
	if got := m.state(); got.Sources[0].FailedReasons != (skipReasons{Protocol: 1, Transport: 1}) || got.Sources[0].Reasons != (skipReasons{}) || got.Profile.Key != active {
		t.Fatal("failed attempt must not replace the previous report")
	}
	content = strings.Join([]string{grpc, ws, other, grpc, "ss://ignored", "broken", linkFor("bad"), linkFor("tcp&allowInsecure=1"), strings.Replace(sample, "security=tls", "security=none", 1)}, "\n")
	got := run("refresh", id, "", "")
	if got.Sources[0].FailedReasons != (skipReasons{}) {
		t.Fatal("obsolete failure after manual refresh")
	}
	want := skipReasons{Protocol: 1, Invalid: 1, Transport: 1, Options: 1, Security: 1, Duplicate: 1, Hidden: 1}
	if got.Profile.Key != active || !got.Profile.Favorite || got.Changed.Skipped != 7 || got.Changed.Reasons != want || got.Sources[0].Reasons != want || len(got.Servers) != 2 {
		t.Fatal("partial feed summary or preferences", got.Changed)
	}
	snapshot := m.book.snapshot()
	c, err := snapshot.restore()
	if err != nil || c.sources[0].Reasons != want || c.active != active || c.server(active).options.path != "/private-path" {
		t.Fatal("transport restart", err)
	}
	snapshot.Sources[0].Reasons.Protocol++
	if _, err := snapshot.restore(); err == nil {
		t.Fatal("inconsistent skip count")
	}
	snapshot.Sources[0].Reasons = skipReasons{}
	if _, err := snapshot.restore(); err != nil {
		t.Fatal("legacy aggregate count", err)
	}
}

func TestTransportMigration(t *testing.T) {
	var data legacyFiles
	if err := data.decodeExport(legacyExample(t, sample, linkFor("ws&host=edge.test&path=%2Fa"), linkFor("ws&host=edge.test&path=%2Fb"), linkFor("grpc&serviceName=BloomLab&authority=cdn.test"), linkFor("httpupgrade"), linkFor("xhttp"), linkFor("bad"))); err != nil {
		t.Fatal(err)
	}
	src := &data.Sources[0]
	prefix := "vless|gateway.test|443|" + testID + "|"
	src.SelectedServerKey = prefix + "ws|gateway.test|/b||edge.test|Paris"
	src.CustomServerNames = map[string]string{src.SelectedServerKey: "Alternate"}
	src.HiddenServerKeys = []string{prefix + "ws|gateway.test|/a||edge.test|Paris"}
	src.FavoriteServerKeys = []string{prefix + "grpc|gateway.test||BloomLab||Paris"}
	c, report, err := data.convert(nil, false)
	if err != nil || len(c.servers) != 5 || report.Hidden != 1 || report.Renamed != 1 || report.Favorites != 1 || report.Reasons.Transport != 1 || report.ServersSkipped != 1 || report.RequiresSelection {
		t.Fatal("migration", report, err)
	}
	if p := c.server(c.active); p == nil || p.Transport != "ws" || p.options.path != "/b" || p.Name != "Alternate" {
		t.Fatal("wrong selection")
	}
	for _, p := range c.servers {
		if p.options.path == "/a" || p.Favorite != (p.Transport == "grpc") {
			t.Fatal("preferences leaked across transports")
		}
	}
}
