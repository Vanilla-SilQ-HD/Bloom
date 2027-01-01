package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/netip"
	"slices"
	"strings"
)

// Only the selected profile's lists are decompressed, when a LAN child starts.
//
//go:embed regional/*.json.gz regional/manifest.json docs/REGIONAL-DATA.md
var regionalData embed.FS

type regionManifest struct {
	Date string `json:"date"`
	Sets map[string]struct {
		Count  int    `json:"count"`
		SHA256 string `json:"sha256"`
	} `json:"sets"`
}

var regions = func() regionManifest {
	var m regionManifest
	raw, err := regionalData.ReadFile("regional/manifest.json")
	if err != nil || json.Unmarshal(raw, &m) != nil || m.Date == "" {
		panic("invalid routing manifest")
	}
	return m
}()

func routingSet(name string) (json.RawMessage, error) {
	meta, ok := regions.Sets[name]
	if !ok || meta.Count < 1 {
		return nil, errState
	}
	raw, err := regionalData.ReadFile("regional/" + name + ".json.gz")
	if err != nil {
		return nil, err
	}
	r, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	data, err := io.ReadAll(io.LimitReader(r, 4<<20))
	digest := sha256.Sum256(data)
	if err != nil || hex.EncodeToString(digest[:]) != meta.SHA256 {
		return nil, errState
	}
	return data, nil
}

const (
	maxVPNList  = 4096
	maxVPNBytes = 256 << 10
)

func validRegion(s string) bool {
	switch s {
	case "", "russia", "russia-noads", "blocked-only", "lists-only":
		return true
	}
	return false
}

func (c catalog) regionName() string {
	if c.region == "" {
		return "vpn"
	}
	return c.region
}

func (c catalog) hasVPNTarget() bool {
	return len(c.vpnList) > 0 || slices.ContainsFunc(c.rules, func(r route) bool { return r.Action == "vpn" })
}

// The optional list contains destinations only. Never accept Xray expressions,
// outbound settings, remote URLs or whole config files from a list.
func normalizeVPNList(values []string) ([]string, string) {
	if len(values) > maxVPNList {
		return nil, "list_limit"
	}
	var list []string
	size := 0
	seen := map[string]bool{}
	for i, line := range values {
		if i > 0 {
			size++
		}
		size += len(line)
		if size > maxVPNBytes {
			return nil, "list_limit"
		}
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		kind := "domain"
		if _, err := netip.ParseAddr(line); err == nil || strings.Contains(line, "/") {
			kind = "ip"
		} else {
			line = strings.TrimPrefix(line, "*.")
		}
		r, ok := (route{kind, line, "vpn"}).canonical()
		if !ok {
			return nil, "bad_list"
		}
		if !seen[r.Target] {
			list = append(list, r.Target)
			seen[r.Target] = true
		}
	}
	return list, ""
}

func (c *catalog) setPolicy(cmd command) string {
	if cmd.Rules == nil {
		return "bad_rule"
	}
	rules, code := validateRoutes(*cmd.Rules)
	if code != "" {
		return code
	}
	next := *c
	next.rules = rules
	if cmd.Region != nil {
		next.region = *cmd.Region
		if next.region == "vpn" {
			next.region = ""
		} else if next.region == "" || !validRegion(next.region) {
			return "bad_region"
		}
	}
	if cmd.VPNList != nil {
		next.vpnList, code = normalizeVPNList(*cmd.VPNList)
		if code != "" {
			return code
		}
	}
	if next.region == "lists-only" && !next.hasVPNTarget() {
		return "empty_vpn_list"
	}
	if next.region != "" && !cmd.ConfirmDirect {
		return "confirm_region"
	}
	*c = next
	return ""
}

// Each field gets its own rule. Xray combines different fields in one rule
// with AND, while a domain OR an address should be enough for a list match.
func (c catalog) regionalRules() ([]object, error) {
	if !validRegion(c.region) || c.region == "lists-only" && !c.hasVPNTarget() {
		return nil, errState
	}
	var rules []object
	add := func(key, action string, values any) {
		rules = append(rules, object{"type": "field", "inboundTag": []string{"lan"}, "outboundTag": action, key: values})
	}
	var hosts, ips []string
	for _, dest := range c.vpnList {
		if strings.Contains(dest, "/") || isAddress(dest) {
			ips = append(ips, dest)
		} else {
			hosts = append(hosts, "domain:"+dest)
		}
	}
	if len(hosts) > 0 {
		add("domain", "vpn", hosts)
	}
	if len(ips) > 0 {
		add("ip", "vpn", ips)
	}
	set := func(name, key, action string) error {
		raw, err := routingSet(name)
		if err != nil {
			return err
		}
		add(key, action, raw)
		return nil
	}
	switch c.region {
	case "russia", "russia-noads":
		if c.region == "russia-noads" {
			if err := set("ads", "domain", "block"); err != nil {
				return nil, err
			}
		}
		if err := set("ru-domains", "domain", "direct"); err != nil {
			return nil, err
		}
		if err := set("ru-ip", "ip", "direct"); err != nil {
			return nil, err
		}
	case "blocked-only", "lists-only":
		if c.region == "blocked-only" {
			if err := set("vpn-domains", "domain", "vpn"); err != nil {
				return nil, err
			}
			if err := set("vpn-ip", "ip", "vpn"); err != nil {
				return nil, err
			}
		}
		add("network", "direct", "tcp,udp")
	}
	return rules, nil
}

func isAddress(s string) bool {
	_, err := netip.ParseAddr(s)
	return err == nil
}
