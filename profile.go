package main

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Only the public part of a profile is returned to the dashboard.
type endpoint struct {
	Favorite      bool   `json:"favorite,omitempty"`
	Key           string `json:"key"`
	Source        string `json:"source,omitempty"`
	Name          string `json:"name"`
	Address       string `json:"address"`
	Port          int    `json:"port"`
	SNI           string `json:"sni"`
	Security      string `json:"security"`
	Transport     string `json:"transport"`
	TransportMode string `json:"transportMode,omitempty"`
	Flow          string `json:"flow,omitempty"`
}

type profile struct {
	endpoint
	options                                 transportOptions
	alias                                   string
	id                                      string
	link                                    string
	pbk, shortID, fingerprint, spider, alpn string
}

var (
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	hostLabel   = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)
)

func hostOK(s string) bool {
	if net.ParseIP(s) != nil {
		return true
	}
	if len(s) > 253 || strings.Trim(s, "0123456789.") == "" {
		return false
	}
	for _, label := range strings.Split(s, ".") {
		if !hostLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func parseLink(link string) (*profile, string) {
	link = strings.TrimSpace(link)
	if len(link) > 4096 {
		return nil, "invalid_link"
	}
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "vless" || u.User == nil || !uuidPattern.MatchString(u.User.Username()) ||
		!hostOK(u.Hostname()) || (u.Path != "" && u.Path != "/") {
		return nil, "invalid_link"
	}
	if _, ok := u.User.Password(); ok {
		return nil, "invalid_link"
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port < 1 || port > 65535 {
		return nil, "invalid_link"
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return nil, "invalid_link"
	}
	for k, values := range q {
		if len(values) != 1 || !utf8.ValidString(values[0]) || strings.IndexFunc(values[0], unicode.IsControl) >= 0 {
			return nil, "invalid_link"
		}
		switch k {
		case "security", "type", "encryption", "sni", "headerType", "fp", "flow", "sid", "pbk", "spx", "alpn",
			"host", "path", "mode", "serviceName", "authority", "extra":
		default:
			return nil, "unsupported"
		}
	}
	security := q.Get("security")
	if security != "tls" && security != "reality" {
		return nil, "tls_required"
	}
	if q.Has("encryption") && q.Get("encryption") != "none" ||
		q.Has("headerType") && q.Get("headerType") != "none" {
		return nil, "unsupported"
	}
	sni := u.Hostname()
	if q.Has("sni") {
		sni = q.Get("sni")
	}
	if !hostOK(sni) {
		return nil, "invalid_link"
	}
	flow := q.Get("flow")
	switch flow {
	case "", "xtls-rprx-vision", "xtls-rprx-vision-udp443":
	default:
		return nil, "unsupported"
	}
	fp := q.Get("fp")
	switch fp {
	case "", "chrome", "firefox", "safari", "edge", "ios", "android":
	default:
		return nil, "unsupported"
	}
	p := &profile{endpoint: endpoint{Address: u.Hostname(), Port: port, SNI: sni, Security: security, Flow: flow},
		id: strings.ToLower(u.User.Username()), link: link, fingerprint: fp, alpn: q.Get("alpn")}
	if security == "reality" {
		p.pbk = q.Get("pbk")
		p.shortID = strings.ToLower(q.Get("sid"))
		p.spider = q.Get("spx")
		raw, err := base64.RawURLEncoding.Strict().DecodeString(p.pbk)
		if err != nil || len(raw) != 32 || string(raw) == strings.Repeat("\x00", 32) ||
			!q.Has("sni") || net.ParseIP(sni) != nil || len(p.shortID) > 16 || q.Has("alpn") {
			return nil, "invalid_reality"
		}
		if _, err := hex.DecodeString(p.shortID); err != nil {
			return nil, "invalid_reality"
		}
		if p.fingerprint == "" {
			p.fingerprint = "chrome"
		}
		if p.spider == "" {
			p.spider = "/"
		}
		if !strings.HasPrefix(p.spider, "/") || len(p.spider) > 512 || strings.IndexFunc(p.spider, unicode.IsControl) >= 0 {
			return nil, "invalid_reality"
		}
	} else {
		if q.Has("pbk") || q.Has("sid") || q.Has("spx") {
			return nil, "unsupported"
		}
		for _, protocol := range strings.Split(p.alpn, ",") {
			if protocol != "h2" && protocol != "http/1.1" && protocol != "" {
				return nil, "unsupported"
			}
		}
	}
	if reason := p.parseTransport(q); reason != "" {
		return nil, reason
	}
	p.TransportMode = p.options.mode
	name := strings.TrimSpace(u.Fragment)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > 56 ||
		strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) != -1 {
		return nil, "invalid_link"
	}
	if name == "" || strings.Contains(strings.ToLower(name), p.id) || strings.Contains(name, "://") ||
		p.pbk != "" && strings.Contains(name, p.pbk) {
		name = u.Hostname()
	}
	p.Name = name
	return p, ""
}

type object = map[string]any

func (p *profile) outbound(systemCA bool) object {
	settings := object{"address": p.Address, "port": p.Port, "id": p.id, "encryption": "none"}
	if p.Flow != "" {
		settings["flow"] = p.Flow
	}
	stream := p.streamSettings()
	if p.Security == "reality" {
		stream["realitySettings"] = object{"serverName": p.SNI, "fingerprint": p.fingerprint, "password": p.pbk, "shortId": p.shortID, "spiderX": p.spider}
	} else {
		tls := object{"serverName": p.SNI, "useSystemCA": systemCA}
		if p.fingerprint != "" {
			tls["fingerprint"] = p.fingerprint
		}
		if p.alpn != "" {
			tls["alpn"] = strings.Split(p.alpn, ",")
		}
		stream["tlsSettings"] = tls
	}
	return object{"tag": "vpn", "protocol": "vless", "settings": settings, "streamSettings": stream}
}

// The operator supplies the Xray executable. No raw JSON, outbound fallback,
// insecure certificate switch, or arbitrary CLI arguments can enter via a link.
func (p *profile) config(port int, systemCA bool, extra ...object) ([]byte, error) {
	return p.configWithRules(port, systemCA, catalog{}, extra...)
}

func (p *profile) configWithRules(port int, systemCA bool, book catalog, extra ...object) ([]byte, error) {
	inbounds := []object{{
		"listen": "127.0.0.1", "port": port, "protocol": "socks",
		"settings": object{"auth": "noauth", "udp": false},
	}}
	config := object{
		"log":       object{"loglevel": "none"},
		"inbounds":  append(inbounds, extra...),
		"outbounds": []object{p.outbound(systemCA)},
	}
	if len(extra) > 0 {
		if err := applyRoutes(config, book); err != nil {
			return nil, err
		}
	}
	return json.Marshal(config)
}
