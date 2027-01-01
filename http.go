package main

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"
)

//go:embed web/app.js web/app.css web/index.html web/bloom.svg
var assets embed.FS

type dashboard struct {
	host       string
	access     string
	manager    *manager
	mu         sync.Mutex
	session    string
	expires    time.Time
	backupLock sync.Mutex
	review     legacyReview
}

func token() string {
	var b [24]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func reply(w http.ResponseWriter, code int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(value)
}

func reject(w http.ResponseWriter, code int, reason string) {
	reply(w, code, map[string]string{"error": reason})
}

func (d *dashboard) allowed(r *http.Request, logout bool) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.session == "" || time.Now().After(d.expires) ||
		subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+d.session)) != 1 {
		return false
	}
	if logout {
		d.session = ""
	}
	return true
}

func (d *dashboard) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	origin := r.Header.Get("Origin")
	site := r.Header.Get("Sec-Fetch-Site")
	if r.Host != d.host || (origin != "" && origin != "http://"+d.host) || (site != "" && site != "same-origin" && site != "none") {
		reject(w, 403, "origin")
		return
	}
	if r.URL.RawQuery != "" {
		reject(w, 400, "bad_request")
		return
	}
	path := r.URL.Path
	if !strings.HasPrefix(path, "/api/") {
		if r.Method != "GET" && r.Method != "HEAD" {
			reject(w, 405, "method")
			return
		}
		if path == "/" {
			path = "/index.html"
		}
		switch path {
		case "/regional-notices.txt":
			data, err := regionalData.ReadFile("docs/REGIONAL-DATA.md")
			if err != nil {
				reject(w, 404, "unknown")
				return
			}
			h.Set("Content-Type", "text/plain; charset=utf-8")
			w.Write(data)
			return
		case "/index.html":
			h.Set("Content-Type", "text/html; charset=utf-8")
		case "/app.js":
			h.Set("Content-Type", "text/javascript; charset=utf-8")
		case "/app.css":
			h.Set("Content-Type", "text/css; charset=utf-8")
		case "/bloom.svg":
			h.Set("Content-Type", "image/svg+xml")
		default:
			reject(w, 404, "unknown")
			return
		}
		data, err := assets.ReadFile("web" + path)
		if err != nil {
			reject(w, 404, "unknown")
			return
		}
		if r.Method == "GET" {
			_, _ = w.Write(data)
		}
		return
	}
	action := strings.TrimPrefix(path, "/api/")
	switch action {
	case "login", "logout", "profile", "clear", "connect", "disconnect", "diagnose", "state",
		"import", "replace", "subscribe", "refresh", "select", "remove", "unsubscribe", "rules", "options", "schedule",
		"backup", "restore-preview", "restore", "check-update", "auto-update", "update",
		"migrate-preview", "migrate", "favorite", "rename", "hide", "show-hidden", "dns", "quic", "reconnect":
	default:
		reject(w, 404, "unknown")
		return
	}
	if action == "state" && r.Method != "GET" || action != "state" && r.Method != "POST" {
		reject(w, 405, "method")
		return
	}
	body := &command{}
	if action != "login" && !d.allowed(r, false) {
		reject(w, 401, "login_required")
		return
	}
	if r.Method == "POST" {
		typ, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || typ != "application/json" || origin == "" {
			reject(w, 400, "bad_request")
			return
		}
		limit := int64(8192)
		switch action {
		case "backup", "restore-preview", "restore", "migrate-preview", "migrate":
			d.backupAction(w, r, action)
			return
		case "check-update", "auto-update", "update":
			d.updateAction(w, r, action)
			return
		}
		if action == "rules" {
			limit = (128 << 10) + maxVPNBytes
		} else if action == "import" {
			limit = maxFeed + 8192
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
		dec.DisallowUnknownFields()
		if dec.Decode(&body) != nil || body == nil || dec.Decode(new(any)) != io.EOF {
			reject(w, 400, "bad_request")
			return
		}
	}
	if action == "login" {
		if subtle.ConstantTimeCompare([]byte(body.Key), []byte(d.access)) != 1 || d.access == "" {
			reject(w, 401, "bad_key")
			return
		}
		id := token()
		d.mu.Lock()
		d.session = id
		d.expires = time.Now().Add(12 * time.Hour)
		d.mu.Unlock()
		reply(w, 200, map[string]string{"session": id})
		return
	}
	if !d.allowed(r, action == "logout") {
		reject(w, 401, "login_required")
		return
	}
	if action == "logout" {
		reply(w, 200, struct{}{})
		return
	}
	s, code := d.manager.execute(r.Context(), action, *body)
	if code != "" {
		if s.Changed != nil && s.Changed.Skipped > 0 {
			reply(w, 409, object{"error": code, "reasons": s.Changed.Reasons})
			return
		}
		reject(w, 409, code)
		return
	}
	reply(w, 200, s)
}
