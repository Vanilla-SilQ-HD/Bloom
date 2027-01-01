package main

import (
	"encoding/json"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"
)

// Only the transport and mode are public. HTTP request paths, authorities and gRPC
// service names can carry credentials and belong to the private connection.
type transportOptions struct {
	host, path, service, mode string
}

func validAuthority(s string) bool {
	if s == "" || !strings.Contains(s, ":") && hostOK(s) {
		return true
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		return strings.Contains(s, ":") && net.ParseIP(s[1:len(s)-1]) != nil
	}
	host, port, err := net.SplitHostPort(s)
	if err != nil || !hostOK(host) || strings.HasPrefix(port, "+") ||
		strings.HasPrefix(s, "[") && !strings.Contains(host, ":") {
		return false
	}
	n, err := strconv.ParseUint(port, 10, 16)
	return err == nil && n > 0
}

func validHTTPPath(path string, earlyData bool) bool {
	if len(path) > 1024 || !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") ||
		strings.ContainsAny(path, "#\\") || strings.IndexFunc(path, unicode.IsSpace) >= 0 {
		return false
	}
	u, err := url.ParseRequestURI(path)
	if err != nil || strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, "\\") || strings.IndexFunc(u.Path, unicode.IsControl) >= 0 {
		return false
	}
	query, err := url.QueryUnescape(u.RawQuery)
	if err != nil || strings.IndexFunc(query, unicode.IsControl) >= 0 {
		return false
	}
	params, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return false
	}
	if earlyData && params.Has("ed") {
		n, err := strconv.ParseUint(params.Get("ed"), 10, 16)
		if len(params["ed"]) != 1 || err != nil || n > 8192 {
			return false
		}
	}
	return true
}

func (p *profile) parseTransport(q url.Values) string {
	name := q.Get("type")
	switch name {
	case "tcp", "raw", "":
		if name == "" && q.Has("type") {
			return "invalid_transport"
		}
		name = "tcp"
	case "ws", "httpupgrade", "grpc", "xhttp":
	case "splithttp":
		name = "xhttp"
	default:
		return "unsupported_transport"
	}
	p.Transport = name
	if name != "tcp" && p.Flow != "" {
		return "transport_flow"
	}
	if name != "tcp" && p.alpn != "" && (strings.HasPrefix(p.alpn, ",") || strings.HasSuffix(p.alpn, ",") || strings.Contains(p.alpn, ",,")) {
		return "transport_alpn"
	}
	// Reject misplaced fields rather than silently using a different route.
	for key := range q {
		switch key {
		case "host", "path":
			if name == "tcp" || name == "grpc" {
				return "invalid_transport"
			}
		case "authority", "serviceName":
			if name != "grpc" {
				return "invalid_transport"
			}
		case "mode":
			if name != "grpc" && name != "xhttp" {
				return "invalid_transport"
			}
		case "extra":
			// A few exporters append {} even when no extension is enabled.
			var empty map[string]json.RawMessage
			if name != "xhttp" || json.Unmarshal([]byte(q.Get(key)), &empty) != nil || empty == nil || len(empty) != 0 {
				return "unsupported"
			}
		}
	}
	if name == "tcp" {
		return ""
	}
	t := &p.options
	if name == "grpc" {
		t.host = strings.ToLower(q.Get("authority"))
		t.service = q.Get("serviceName")
		if !validAuthority(t.host) || len(t.service) > 512 || q.Has("serviceName") && t.service == "" ||
			strings.ContainsAny(t.service, "?#\\|") || strings.IndexFunc(t.service, unicode.IsSpace) >= 0 {
			return "invalid_transport"
		}
		if strings.HasPrefix(t.service, "/") && (strings.Count(t.service, "/") < 2 || strings.HasSuffix(t.service, "/")) {
			return "invalid_transport"
		}
		t.mode = q.Get("mode")
		if !q.Has("mode") {
			t.mode = "gun"
		}
		if t.mode != "gun" && t.mode != "multi" {
			return "unsupported"
		}
		if p.Security == "tls" {
			if p.alpn == "" {
				p.alpn = "h2"
			} else if first, _, _ := strings.Cut(p.alpn, ","); first != "h2" {
				return "transport_alpn"
			}
		}
		return ""
	}
	t.host = strings.ToLower(q.Get("host"))
	t.path = q.Get("path")
	if !q.Has("path") {
		t.path = "/"
	}
	if !validAuthority(t.host) || !validHTTPPath(t.path, name != "xhttp") {
		return "invalid_transport"
	}
	if name == "xhttp" {
		t.mode = q.Get("mode")
		if !q.Has("mode") {
			t.mode = "auto"
		}
		switch t.mode {
		case "auto", "packet-up":
		case "stream-up", "stream-one":
			if p.Security == "tls" && p.alpn != "" && !strings.HasPrefix(p.alpn, "h2") {
				return "transport_alpn"
			}
		default:
			return "unsupported"
		}
		return ""
	}
	if p.Security != "tls" {
		return "transport_tls"
	}
	if p.alpn != "" && p.alpn != "http/1.1" {
		return "transport_alpn"
	}
	p.alpn = "http/1.1"
	return ""
}

func (p *profile) streamSettings() object {
	t := p.options
	stream := object{"network": p.Transport, "security": p.Security}
	switch p.Transport {
	case "ws", "httpupgrade":
		stream[p.Transport+"Settings"] = object{"host": t.host, "path": t.path}
	case "grpc":
		stream["grpcSettings"] = object{"serviceName": t.service, "authority": t.host, "multiMode": t.mode == "multi"}
	case "xhttp":
		stream["xhttpSettings"] = object{"host": t.host, "path": t.path, "mode": t.mode}
	default:
		stream["network"] = "raw"
	}
	return stream
}
