package main

import (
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
	Name    string `json:"name"`
	Address string `json:"address"`
	Port    int    `json:"port"`
	SNI     string `json:"sni"`
}

type profile struct {
	endpoint
	id string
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
		if len(values) != 1 {
			return nil, "invalid_link"
		}
		switch k {
		case "security", "type", "encryption", "sni", "headerType":
		default:
			return nil, "unsupported"
		}
	}
	if q.Get("security") != "tls" {
		return nil, "tls_required"
	}
	if q.Has("type") && q.Get("type") != "tcp" && q.Get("type") != "raw" ||
		q.Has("encryption") && q.Get("encryption") != "none" ||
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
	name := strings.TrimSpace(u.Fragment)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) > 56 ||
		strings.IndexFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) != -1 {
		return nil, "invalid_link"
	}
	if name == "" || strings.Contains(strings.ToLower(name), strings.ToLower(u.User.Username())) {
		name = u.Hostname()
	}
	return &profile{endpoint: endpoint{Name: name, Address: u.Hostname(), Port: port, SNI: sni}, id: u.User.Username()}, ""
}

// The operator supplies the Xray executable. No raw JSON, outbound fallback,
// insecure certificate switch, or arbitrary CLI arguments can enter via a link.
func (p *profile) config(port int, systemCA bool) ([]byte, error) {
	type object = map[string]any
	return json.Marshal(object{
		"log": object{"loglevel": "none"},
		"inbounds": []object{{
			"listen": "127.0.0.1", "port": port, "protocol": "socks",
			"settings": object{"auth": "noauth", "udp": false},
		}},
		"outbounds": []object{{
			"protocol":       "vless",
			"settings":       object{"address": p.Address, "port": p.Port, "id": p.id, "encryption": "none"},
			"streamSettings": object{"network": "raw", "security": "tls", "tlsSettings": object{"serverName": p.SNI, "useSystemCA": systemCA}},
		}},
	})
}
