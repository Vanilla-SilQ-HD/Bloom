package main

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const sample = "vless://" + testID + "@gateway.test:443?security=tls&encryption=none&type=tcp#Paris"

func TestLinkPolicy(t *testing.T) {
	for _, test := range []struct{ from, to string }{
		{"security=tls", "security=none"}, {"security=tls", "security=tls&security=none"},
		{"type=tcp", "type=quic"}, {"type=tcp", "type=tcp&allowInsecure=1"},
		{"encryption=none", "encryption=other"}, {"type=tcp", "type=tcp&sni=bad%2Fname"},
		{"type=tcp", "type=tcp&flow=unsupported"}, {testID, "not-a-uuid"}, {testID, testID + ":password"},
		{"Paris", "%00bad"}, {"443?", "65536?"}, {"443?", "0?"}, {"vless:", "https:"},
		{"type=tcp", "type=tcp&sni=%ZZ"}, {"gateway.test", "."}, {"443?", "443/path?"},
	} {
		if _, code := parseLink(strings.Replace(sample, test.from, test.to, 1)); code == "" {
			t.Errorf("accepted %q", test.to)
		}
	}
	for _, host := range []string{"gateway.test", "[2001:db8::2]", "192.0.2.1"} {
		p, code := parseLink(strings.Replace(sample, "gateway.test", host, 1))
		if code != "" || p.Port != 443 || p.Name != "Paris" {
			t.Fatal(host, code)
		}
		config, err := p.config(10808, false)
		if err != nil {
			t.Fatal(err)
		}
		raw := string(config)
		for _, required := range []string{`"listen":"127.0.0.1"`, `"udp":false`, `"security":"tls"`, `"protocol":"vless"`} {
			if !strings.Contains(raw, required) {
				t.Errorf("missing %s", required)
			}
		}
		if strings.Contains(raw, "allowInsecure") || strings.Contains(raw, "freedom") {
			t.Fatal("unexpected fallback")
		}
	}
	for _, url := range []string{"http://example.test", "https://u:p@example.test", "https://x.test?q=1", "https://x.test/#q", "https://x.test:", "https://x.test:65536", "https://x.test:0", "file:///tmp/"} {
		if validProbe(url) {
			t.Error("unexpected probe URL", url)
		}
	}
	if !validProbe("https://check.example.net/status") {
		t.Error("valid HTTPS probe URL rejected")
	}
}

func TestDashboard(t *testing.T) {
	d := &dashboard{host: local(8765), access: token(), manager: &manager{port: 10808}}
	origin := "http://" + d.host
	session := ""
	request := func(method, path, payload string, want int, override ...string) []byte {
		t.Helper()
		r := httptest.NewRequest(method, origin+path, strings.NewReader(payload))
		if method == "POST" {
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Origin", origin)
		}
		if session != "" {
			r.Header.Set("Authorization", "Bearer "+session)
		}
		if len(override) > 0 {
			if override[0] == "Host" {
				r.Host = override[1]
			} else {
				r.Header.Set(override[0], override[1])
			}
		}
		res := httptest.NewRecorder()
		d.ServeHTTP(res, r)
		body, _ := io.ReadAll(res.Result().Body)
		if res.Code != want {
			t.Fatalf("%s %s got %d, want %d", method, path, res.Code, want)
		}
		if res.Header().Get("Cache-Control") != "no-store" || !strings.Contains(res.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatal("missing response policy")
		}
		if strings.Contains(string(body), d.access) || strings.Contains(string(body), testID) {
			t.Fatal("secret in response")
		}
		return body
	}
	for _, p := range []string{"/", "/app.css", "/app.js", "/bloom.svg"} {
		if len(request("GET", p, "", 200)) == 0 {
			t.Fatal(p)
		}
	}
	request("GET", "/main.go", "", 404)
	request("GET", "/api/state", "", 401)
	request("GET", "/api/state", "", 403, "Host", "another.test")
	request("POST", "/api/connect", "{}", 401)
	request("POST", "/api/login", `{"key":"wrong"}`, 401)
	request("POST", "/api/login", "{}", 403, "Origin", "https://elsewhere.test")
	request("POST", "/api/login", "{}", 400, "Origin", "")
	request("POST", "/api/login", "{}", 400, "Content-Type", "text/plain")
	request("POST", "/api/login", "{}{}", 400)
	request("POST", "/api/login", "null", 400)
	for _, action := range []string{"subscribe", "import", "select", "replace", "remove", "unsubscribe", "refresh", "schedule",
		"backup", "restore-preview", "restore", "check-update", "auto-update", "update",
		"migrate-preview", "migrate", "favorite", "rename", "hide", "show-hidden", "dns", "quic", "reconnect"} {
		request("POST", "/api/"+action, "{}", 401)
	}
	request("POST", "/api/login", `{"key":"`+strings.Repeat("X", 8300)+`"}`, 400)
	login := func() string {
		raw := request("POST", "/api/login", `{"key":"`+d.access+`"}`, 200)
		var s struct{ Session string }
		if json.Unmarshal(raw, &s) != nil || len(s.Session) != 32 {
			t.Fatal("invalid session")
		}
		return s.Session
	}
	session = login()
	d.manager.updates = &updater{}
	request("POST", "/api/backup", `{"password":"short"}`, 400)
	request("POST", "/api/restore", `{"password":"a long password"}`, 400)
	request("POST", "/api/restore-preview", `{"password":"a long password","file":"QQ=="}`, 409)
	request("POST", "/api/auto-update", `{"enabled":true}`, 400)
	request("POST", "/api/update", `{"version":"v99.0.0"}`, 400)
	request("POST", "/api/check-update", "null", 400)
	request("POST", "/api/check-update", `{"url":"https://example.test/"}`, 400)
	request("POST", "/api/update", `{"version":"v99.0.0","confirm":true}`, 409)
	request("GET", "/api/state?x=1", "", 400)
	request("GET", "/api/state", "", 403, "Sec-Fetch-Site", "cross-site")
	request("GET", "/api/connect", "", 405)
	request("POST", "/api/connect", "{}", 409)
	request("POST", "/api/profile", `{"link":"`+sample+`"}`, 200)
	request("POST", "/api/profile", `{"link":"bad"}`, 409)
	request("POST", "/api/profile", `{"link":"`+sample+`","binary":"other"}`, 400)
	if !strings.Contains(string(request("GET", "/api/state", "", 200)), "Paris") {
		t.Fatal("invalid update replaced profile")
	}
	request("POST", "/api/connect", "{}", 409)
	request("POST", "/api/diagnose", "{}", 409)
	request("POST", "/api/clear", "{}", 200)
	fresh := login()
	request("GET", "/api/state", "", 401)
	session = fresh
	request("POST", "/api/logout", "{}", 200)
	request("GET", "/api/state", "", 401)
	session = login()
	d.expires = time.Now().Add(-time.Minute)
	request("GET", "/api/state", "", 401)
}
