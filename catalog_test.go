package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const sampleURL = "https://provider.test/users/private-path?token=private-token"
const pbk = "KQpbt6A1Zguxnq6a-7FaSE7VnBX-1H4_ubEKtsneH1w"
const realLink = "vless://" + testID + "@edge.test:443?security=reality&sni=site.test&pbk=" + pbk + "&sid=04aabbccee991122&fp=chrome&flow=xtls-rprx-vision&spx=%2Fedge#Berlin"

func TestReality(t *testing.T) {
	p, code := parseLink(realLink)
	if code != "" || p.Security != "reality" || p.Flow != "xtls-rprx-vision" {
		t.Fatal(code)
	}
	config, err := p.config(10808, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []string{`"password":"` + pbk + `"`, `"shortId":"04aabbccee991122"`, `"spiderX":"/edge"`, `"serverName":"site.test"`, `"fingerprint":"chrome"`} {
		if !strings.Contains(string(config), item) {
			t.Fatal("missing REALITY property")
		}
	}
	for _, bad := range [][2]string{{"04aabbccee991122", "abc"}, {"04aabbccee991122", "000000000000000000"}, {"04aabbccee991122", "00ffgg"}, {pbk, "short"}, {pbk, "AA%0A" + pbk[2:]}, {"chrome", "unknown"}, {"&sni=site.test", ""}, {"site.test", "127.0.0.1"}, {"%2Fedge", "http%3A%2F%2Fhost"}, {"&fp=", "&allowInsecure=true&fp="}} {
		if _, code := parseLink(strings.Replace(realLink, bad[0], bad[1], 1)); code == "" {
			t.Error("accepted invalid REALITY options")
		}
	}
}

func TestList(t *testing.T) {
	text := "\ufeff# header\r\n" + sample + "\r\nss://not-supported\n" + realLink + "\n" + sample
	for _, content := range []string{text, base64.StdEncoding.EncodeToString([]byte(text)), base64.RawURLEncoding.EncodeToString([]byte(text))} {
		list, result, code := parseFeed(content)
		if code != "" || len(list) != 2 || result.Skipped != 2 || result.Reasons != (skipReasons{Protocol: 1, Duplicate: 1}) {
			t.Fatal(code, len(list), result)
		}
	}
	for _, input := range []string{"", "garbage", "vmess://a", "https://example.test", "AA==", strings.Repeat("X", maxFeed+1)} {
		if _, _, code := parseFeed(input); code == "" {
			t.Error("accepted invalid list")
		}
	}
	var oneTooMany strings.Builder
	for i := 1; i <= maxServers+1; i++ {
		oneTooMany.WriteString(strings.Replace(sample, ":443?", fmt.Sprintf(":%d?", i), 1) + "\n")
	}
	if _, _, code := parseFeed(oneTooMany.String()); code != "limit" {
		t.Fatal("unexpected limit", code)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFeedBoundaries(t *testing.T) {
	for _, raw := range []string{"http://example.test", "https://x:y@a.test", "file:///etc/hosts", "https://router", "https://127.0.0.1", "https://[::1]:443", "https://a.internal", "https://x.local", "https://192.168.10.1", "https://example.org:0", "https://example.org/#foo", "https://[::ffff:10.1.1.1]", "https://[fe80::1%25eth0]", "https://169.254.169.254", "https://a.test:65536"} {
		if _, ok := feedURL(raw); ok {
			t.Errorf("accepted %q", raw)
		}
	}
	for _, raw := range []string{"0.0.0.0", "127.2.3.4", "::", "100.64.1.2", "172.16.0.2", "fd00::1", "64:ff9b::a00:1", "224.0.0.1", "2002:7f00:1::", "198.18.0.2", "2001:db8::1", "fe80::1%eth0"} {
		if publicIP(netip.MustParseAddr(raw)) {
			t.Fatal(raw)
		}
	}
	for _, raw := range []string{"9.9.9.9", "2606:4700:4700::1111"} {
		if !publicIP(netip.MustParseAddr(raw)) {
			t.Fatal("public address rejected")
		}
	}
	if _, err := publicDial(t.Context(), "tcp", "127.0.0.1:443"); err == nil || err.Error() != "non-public endpoint" {
		t.Fatal("loopback dial")
	}
	for _, tc := range []struct {
		status        int
		content, code string
	}{{200, sample, ""}, {302, "", "feed_unavailable"}, {200, strings.Repeat("a", maxFeed+1), "limit"}, {403, "", "feed_unavailable"}} {
		calls := 0
		raw, code := readFeed(t.Context(), sampleURL, roundTrip(func(req *http.Request) (*http.Response, error) {
			calls++
			if req.URL.String() != sampleURL || req.Header.Get("Authorization") != "" || req.Method != "GET" {
				t.Fatal("unexpected request")
			}
			return &http.Response{StatusCode: tc.status, Header: http.Header{"Location": []string{"https://other.test/"}}, Body: io.NopCloser(strings.NewReader(tc.content)), ContentLength: -1}, nil
		}))
		if calls != 1 || code != tc.code || code == "" && raw.text != sample {
			t.Fatal("feed boundaries", calls, code)
		}
	}
}

func exerciseCatalog(t *testing.T, m *manager) func(string, string, string, string) status {
	t.Helper()
	return func(action, id, link, want string) status {
		t.Helper()
		s, got := m.execute(t.Context(), action, command{ID: id, Link: link})
		if want != got {
			t.Fatalf("%s: got %q want %q", action, got, want)
		}
		raw, err := json.Marshal(s)
		if err != nil {
			t.Fatal(err)
		}
		for _, secret := range []string{testID, pbk, "private-path", "private-token", "vless://", "04aabbccee991122"} {
			if strings.Contains(string(raw), secret) {
				t.Fatal("secret in response")
			}
		}
		return s
	}
}

func TestSubscription(t *testing.T) {
	content := sample + "\n" + realLink
	m := &manager{fetch: func(_ context.Context, raw string) (feedDocument, string) {
		if raw != sampleURL {
			t.Fatal("wrong feed")
		}
		return feedDocument{text: content}, ""
	}}
	run := exerciseCatalog(t, m)
	a := run("subscribe", "", sampleURL, "")
	id := a.Sources[0].Key
	if a.Sources[0].Host != "provider.test" || a.Sources[0].Count != 2 || a.Changed.Added != 2 || a.Profile.Name != "Paris" {
		t.Fatal("initial subscription")
	}
	switched := run("select", a.Servers[1].Key, "", "")
	run("replace", switched.Profile.Key, sample, "not_found")
	run("remove", switched.Profile.Key, "", "not_found")
	run("subscribe", "", sampleURL, "duplicate")
	run("refresh", "bad", "", "not_found")
	content = "invalid"
	run("refresh", id, "", "invalid_feed")
	content = strings.Replace(realLink, "Berlin", "Updated", 1) + "\n" + sample + "\nunsupported://test"
	b := run("refresh", id, "", "")
	if b.Profile.Key != switched.Profile.Key || b.Profile.Name != "Updated" || b.Sources[0].Skipped != 1 || b.Changed.Added != 0 {
		t.Fatal("identity lost")
	}
	m.child = &process{done: make(chan struct{})}
	content = sample
	run("refresh", id, "", "active_changed")
	run("unsubscribe", id, "", "running")
	if s := run("state", "", "", ""); len(s.Servers) != 2 || s.Profile.Key != b.Profile.Key {
		t.Fatal("changed live list")
	}
	m.child = nil
	run("refresh", id, "", "")
	if s := run("unsubscribe", id, "", ""); s.Profile != nil || len(s.Servers)+len(s.Sources) != 0 {
		t.Fatal("source still present")
	}
}

func TestManualList(t *testing.T) {
	m := &manager{}
	run := exerciseCatalog(t, m)
	a := run("import", "", sample+"\n"+realLink+"\n"+sample, "")
	if a.Changed.Added != 2 || a.Changed.Skipped != 1 {
		t.Fatal("list totals")
	}
	run("profile", "", sample, "duplicate")
	run("replace", a.Profile.Key, realLink, "duplicate")
	if s := run("replace", a.Profile.Key, strings.Replace(sample, "Paris", "Nice", 1), ""); s.Profile.Name != "Nice" {
		t.Fatal("manual edit")
	}
	m.store = func(catalog) error { return errState }
	run("select", a.Servers[1].Key, "", "storage_failed")
	if s := run("state", "", "", ""); s.Profile.Name != "Nice" {
		t.Fatal("failed write changed selection")
	}
	m.store = nil
	if s := run("remove", a.Profile.Key, "", ""); s.Profile.Name != "Berlin" {
		t.Fatal("selection after delete")
	}
	run("clear", "", "", "")
}

func TestPrivateCatalog(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "state")
	m := &manager{fetch: func(context.Context, string) (feedDocument, string) { return feedDocument{text: realLink}, "" }}
	if m.openState(dir) != nil {
		t.Fatal("open")
	}
	run := exerciseCatalog(t, m)
	run("profile", "", sample, "")
	a := run("subscribe", "", sampleURL, "")
	chosen := a.Servers[1].Key
	run("select", chosen, "", "")
	m.shutdown()
	n := new(manager)
	if n.openState(dir) != nil || n.book.active != chosen || n.book.sources[0].url != sampleURL || n.book.servers[1].pbk != pbk {
		t.Fatal("restore")
	}
	file := filepath.Join(dir, "catalog.json")
	if runtime.GOOS != "windows" {
		if os.Chmod(file, 0644) != nil || new(manager).openState(dir) == nil {
			t.Fatal("public file")
		}
		if os.Chmod(file, 0600) != nil || os.Chmod(dir, 0755) != nil || new(manager).openState(dir) == nil {
			t.Fatal("public directory")
		}
		if os.Chmod(dir, 0700) != nil || os.Remove(file) != nil || os.Symlink(filepath.Join(root, "missing"), file) != nil || new(manager).openState(dir) == nil {
			t.Fatal("unsafe link")
		}
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	for _, data := range []string{"{", `{"format":1,"active":"unknown"}`, `{"format":2}`, `{"format":1}{}`} {
		if os.WriteFile(file, []byte(data), 0600) != nil || new(manager).openState(dir) == nil {
			t.Fatal("corrupt state accepted")
		}
	}
}
