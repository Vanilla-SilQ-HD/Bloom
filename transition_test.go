package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func legacyExample(t *testing.T, links ...string) []byte {
	t.Helper()
	var servers []object
	for _, link := range links {
		servers = append(servers, object{"rawLink": link})
	}
	key := "vless|gateway.test|443|" + testID + "|tcp|gateway.test||||Paris"
	data, err := json.Marshal(object{"app": "0.2.6", "version": 1, "format": "bloom-router-backup", "files": object{
		"subscriptions.json": []object{{"id": "provider", "kind": "remote", "url": sampleURL, "servers": servers, "selectedServerKey": key, "favoriteServerKeys": []string{key}, "lastUpdated": int64(1700000000000)}},
		"selection.json":     object{"subscriptionId": "provider", "wantOn": true},
		"routing.json":       object{"userDirect": []string{"Direct.TEST."}, "userBlock": []string{"deny.test"}},
		"settings.json":      object{"language": "en", "autoConnect": true, "password": "private-panel-value", "blockQUIC": true, "dns": object{"remote": "9.9.9.9", "fallbacks": []string{"1.1.1.1"}, "parallel": true}},
		"../unrelated":       object{"oldKey": "do-not-copy"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte(legacyHeader), data...)
}

func TestMigrationReview(t *testing.T) {
	raw := legacyExample(t, sample)
	d := &dashboard{host: local(8765), session: token(), expires: time.Now().Add(time.Hour), manager: &manager{}}
	dir := filepath.Join(t.TempDir(), "state")
	if d.manager.openState(dir) != nil {
		t.Fatal("state")
	}
	post := func(action string, body object, want int) []byte {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		origin := "http://" + d.host
		r := httptest.NewRequest("POST", origin+"/api/"+action, bytes.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", origin)
		r.Header.Set("Authorization", "Bearer "+d.session)
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s returned %d, want %d", action, w.Code, want)
		}
		for _, secret := range []string{"private-panel-value", testID, "private-path", "private-token", "do-not-copy", "vless://"} {
			if strings.Contains(w.Body.String(), secret) {
				t.Fatalf("%s revealed a private field", action)
			}
		}
		return w.Body.Bytes()
	}
	preview := func(direct bool) object {
		t.Helper()
		var s struct {
			Ticket        string
			Partial       bool
			Summary       migrationStats
			DirectTargets []string
		}
		body := post("migrate-preview", object{"file": raw, "direct": direct}, 200)
		if json.Unmarshal(body, &s) != nil || s.Ticket == "" || s.Partial == direct || s.Summary.Servers != 1 || !s.Summary.DNS || s.Summary.Favorites != 1 || s.Summary.RequiresSelection {
			t.Fatal("incorrect review")
		}
		if direct && (len(s.DirectTargets) != 1 || s.DirectTargets[0] != "direct.test") || !direct && len(s.DirectTargets) > 0 {
			t.Fatal("incorrect direct exceptions")
		}
		return object{"file": raw, "ticket": s.Ticket, "direct": direct, "confirm": true, "acceptPartial": true}
	}
	for _, invalid := range [][]byte{raw[1:], raw[:20], bytes.Replace(raw, []byte("0.2.6"), []byte("0.3.0"), 1), append([]byte("BLOOMRB1\x01"), raw[len(legacyHeader):]...)} {
		post("migrate-preview", object{"file": invalid}, 400)
	}
	post("migrate", object{"file": raw}, 409)
	for _, change := range []func(object){
		func(b object) { b["file"] = append(bytes.Clone(raw), ' ') },
		func(b object) { b["direct"] = true },
		func(b object) { b["confirm"] = false },
		func(b object) { b["acceptPartial"] = false },
		func(b object) { d.session = token() },
		func(b object) { d.review.Until = time.Now().Add(-time.Minute) },
	} {
		body := preview(false)
		change(body)
		post("migrate", body, 409)
		if !d.manager.book.importable() {
			t.Fatal("changed catalog without a valid confirmation")
		}
	}
	stale := preview(false)
	body := preview(false)
	post("migrate", stale, 409)
	post("migrate", body, 409)
	post("migrate", preview(false), 200)
	post("migrate-preview", object{"file": raw}, 409)
	var m manager
	if err := m.openState(dir); err != nil {
		t.Fatal(err)
	}
	c := m.book
	if len(c.servers) != 1 || c.active != c.servers[0].Key || !c.servers[0].Favorite || len(c.rules) != 1 || c.rules[0].Action != "block" || c.resume || !c.dns.Parallel || !c.blockQUIC || c.sources[0].Updated != 1700000000 || d.manager.desired {
		t.Fatal("invalid migration")
	}
	d.manager = &manager{}
	post("migrate", preview(true), 200)
	if len(d.manager.book.rules) != 2 || d.manager.book.rules[1].Action != "direct" {
		t.Fatal("explicit direct rule missing")
	}
}

func TestAmbiguousSelection(t *testing.T) {
	var legacy legacyFiles
	if err := legacy.decodeExport(legacyExample(t, sample, strings.Replace(sample, "type=tcp", "type=tcp&alpn=h2", 1))); err != nil {
		t.Fatal(err)
	}
	c, report, err := legacy.convert(nil, false)
	if err != nil || c.active != "" || !report.RequiresSelection || len(c.servers) != 2 {
		t.Fatal("ambiguous selection was guessed", err)
	}
	c, err = c.snapshot().restore()
	if err != nil || !c.needsSelection || c.active != "" {
		t.Fatal("ambiguous choice lost on restart")
	}
	m := manager{book: c}
	if m.start(t.Context()) != "no_profile" {
		t.Fatal("automatic connection before review")
	}
	if code := c.update("select", command{ID: c.servers[1].Key}, nil, false, &change{}); code != "" || c.needsSelection || c.active != c.servers[1].Key {
		t.Fatal("manual selection", code)
	}
}

func TestServerPreferences(t *testing.T) {
	var c catalog
	feed := strings.Join([]string{sample, realLink, strings.Replace(sample, "gateway.test", "third.test", 1), strings.Replace(sample, "gateway.test", "fourth.test", 1)}, "\n")
	refresh := func(text string) {
		t.Helper()
		var id string
		if len(c.sources) > 0 {
			id = c.sources[0].Key
		}
		items, _, err := parseFeed(text)
		if err != "" || c.replaceSource(id, sampleURL, items, &change{}) != "" {
			t.Fatal("feed", err)
		}
	}
	refresh(feed)
	original := c.clone()
	first, second, third, fourth := c.active, c.servers[1].Key, c.servers[2].Key, c.servers[3].Key
	favorite, name := true, "London"
	for _, tc := range []struct {
		action string
		cmd    command
		want   string
	}{
		{"hide", command{ID: first}, "cannot_hide"},
		{"favorite", command{ID: third, Favorite: &favorite}, ""},
		{"rename", command{ID: third, Name: &name}, ""},
		{"hide", command{ID: fourth}, ""},
	} {
		if code := c.update(tc.action, tc.cmd, nil, false, &change{}); code != tc.want {
			t.Fatal(tc.action, code)
		}
	}
	if original.servers[2].Favorite || original.servers[2].Name == name || original.sources[0].Hidden != 0 || len(original.servers) != 4 {
		t.Fatal("changed original before commit")
	}
	p, i := c.candidate(0)
	q, _ := c.candidate(i)
	if p.Key != third || q.Key != second {
		t.Fatal("failed favorite must not prevent use of other candidates")
	}
	file, err := sealBackup(c, "verified test passphrase")
	if err != nil {
		t.Fatal(err)
	}
	c, err = openBackup(file, "verified test passphrase")
	if err != nil {
		t.Fatal(err)
	}
	refresh(strings.NewReplacer("fourth.test", "FOURTH.TEST", "third.test", "Third.TEST", "Paris", "New").Replace(feed))
	if len(c.servers) != 3 || c.sources[0].Hidden != 1 || c.server(third) == nil || !c.server(third).Favorite || c.server(third).Name != name || c.active != first {
		t.Fatal("preference lost after refresh")
	}
	if code := c.update("show-hidden", command{ID: c.sources[0].Key}, nil, false, &change{}); code != "" || len(c.servers) != 3 {
		t.Fatal("unexpected subscription request")
	}
	refresh(feed)
	if len(c.servers) != 4 || c.sources[0].Hidden != 0 {
		t.Fatal("previously hidden server was not restored")
	}
}

func TestDNSRelay(t *testing.T) {
	for _, p := range []dnsPolicy{{}, {Primary: "hostname"}, {Primary: "127.0.0.1"}, {Primary: "9.9.9.9", Parallel: true}, {Primary: "9.9.9.9", Fallbacks: []string{"9.9.9.9"}}, {Primary: "9.9.9.9", Fallbacks: []string{"1.1.1.1", "1.1.1.1"}}, {Primary: "9.9.9.9", Fallbacks: []string{"1.1.1.1", "1.0.0.1", "8.8.8.8", "8.8.4.4"}}} {
		if p.valid() {
			t.Fatal("invalid DNS policy", p)
		}
	}
	q, _ := hex.DecodeString("b1000100000100000000000005626c6f6f6d04746573740000010001")
	end, limit := dnsQuestion(q)
	if end != len(q) || limit != 512 {
		t.Fatal("DNS question")
	}
	large := append(bytes.Clone(q), 0, 0, 41, 16, 0, 0, 0, 0, 0, 0, 0)
	large[11] = 1
	if i, n := dnsQuestion(large); i != end || n != 1232 {
		t.Fatal("EDNS limit", i, n)
	}
	short := dnsError(large, end, true)
	if len(short) != len(q) || short[2] != 0x83 || short[11] != 0 || acceptedAnswer(q, short, end) {
		t.Fatal("truncation")
	}
	for n := range len(q) {
		if i, _ := dnsQuestion(q[:n]); i != 0 {
			t.Fatal("short question")
		}
	}
	reply := dnsError(q, end, false)
	if acceptedAnswer(q, reply, end) {
		t.Fatal("SERVFAIL did not trigger fallback")
	}
	reply[3] = 0x83
	if !acceptedAnswer(q, reply, end) {
		t.Fatal("NXDOMAIN should finish a request")
	}
	for _, i := range []int{0, 2, 5, 13, end - 1} {
		wrong := bytes.Clone(reply)
		wrong[i] ^= 0x80
		if acceptedAnswer(q, wrong, end) {
			t.Fatal("different response", i)
		}
	}
	var buf bytes.Buffer
	if !writeDNS(&buf, q) || !bytes.Equal(readDNS(&buf, 4096), q) || readDNS(&buf, 4096) != nil {
		t.Fatal("TCP length framing")
	}
	r := &dnsRelay{ctx: t.Context(), port: unusedPort(t), targets: []string{"9.9.9.9", "1.1.1.1"}, parallel: true}
	if got := r.answer(q, true); !bytes.Equal(got, dnsError(q, end, false)) || r.lastReply() != "" {
		t.Fatal("no SOCKS, expected SERVFAIL")
	}
}
