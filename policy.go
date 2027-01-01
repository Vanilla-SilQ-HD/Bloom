package main

import (
	"net/netip"
	"strings"
)

const maxRules = 256

type route struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Action string `json:"action"`
}

func (r route) canonical() (route, bool) {
	r.Target = strings.TrimSpace(r.Target)
	switch r.Action {
	case "block", "vpn", "direct":
	default:
		return r, false
	}
	switch r.Kind {
	case "domain":
		r.Target = strings.ToLower(strings.TrimSuffix(r.Target, "."))
		_, ipErr := netip.ParseAddr(r.Target)
		if ipErr == nil || !strings.Contains(r.Target, ".") || !hostOK(r.Target) {
			return r, false
		}
	case "ip", "device":
		prefix, err := netip.ParsePrefix(r.Target)
		if err != nil {
			ip, e := netip.ParseAddr(r.Target)
			if e != nil || ip.Zone() != "" || !ip.Is4() {
				return r, false
			}
			prefix = netip.PrefixFrom(ip, 32)
		}
		ip := prefix.Addr()
		if !ip.Is4() || !ip.IsGlobalUnicast() || ip.As4()[0] == 0 || ip.As4()[0] >= 224 || prefix.Bits() < 1 || prefix.Masked() != prefix ||
			r.Kind == "device" && prefix.Bits() != 32 {
			return r, false
		}
		r.Target = prefix.String()
		if prefix.Bits() == 32 {
			r.Target = ip.String()
		}
	default:
		return r, false
	}
	return r, true
}

func validateRoutes(input []route) ([]route, string) {
	if len(input) > maxRules {
		return nil, "rule_limit"
	}
	entries := make([]route, 0, len(input))
	seen := make(map[[2]string]bool)
	for _, raw := range input {
		r, ok := raw.canonical()
		if !ok {
			return nil, "bad_rule"
		}
		key := [2]string{r.Kind, r.Target}
		if seen[key] {
			return nil, "duplicate_rule"
		}
		seen[key] = true
		entries = append(entries, r)
	}
	return entries, ""
}

// Scope exceptions to intercepted LAN traffic. The DNS listener, the local
// proxy and health probes must always use the selected VLESS server.
func applyRoutes(config object, c catalog) error {
	regional, err := c.regionalRules()
	if err != nil {
		return err
	}
	if len(c.rules) == 0 && !c.blockQUIC && len(regional) == 0 {
		return nil
	}
	rules := make([]object, 0, len(c.rules)+len(regional)+1)
	direct, block, domains := false, false, false
	if c.blockQUIC {
		block = true
		rules = append(rules, object{"type": "field", "inboundTag": []string{"lan"}, "network": "udp", "port": "443", "outboundTag": "block"})
	}
	for _, r := range c.rules {
		item := object{"type": "field", "inboundTag": []string{"lan"}, "outboundTag": r.Action}
		switch r.Kind {
		case "domain":
			item["domain"] = []string{"domain:" + r.Target}
		case "ip":
			item["ip"] = []string{r.Target}
		case "device":
			item["sourceIP"] = []string{r.Target}
		}
		rules = append(rules, item)
	}
	rules = append(rules, regional...)
	for _, r := range rules {
		domains = domains || r["domain"] != nil
		direct = direct || r["outboundTag"] == "direct"
		block = block || r["outboundTag"] == "block"
	}
	if domains {
		for _, in := range config["inbounds"].([]object) {
			if in["tag"] == "lan" {
				in["sniffing"] = object{"enabled": true, "destOverride": []string{"http", "tls", "quic"}, "routeOnly": true}
			}
		}
	}
	out := config["outbounds"].([]object)
	if block {
		out = append(out, object{"tag": "block", "protocol": "blackhole", "settings": object{}})
	}
	if direct {
		// Do not turn a domain match into access to router-local services.
		excluded := []string{"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "169.254.0.0/16", "172.16.0.0/12", "192.168.0.0/16", "224.0.0.0/3", "::/0"}
		out = append(out, object{"tag": "direct", "protocol": "freedom", "settings": object{"firewall": []object{{"action": "block", "ip": excluded}, {"action": "allow", "ip": []string{"0.0.0.0/0"}}}}})
	}
	config["outbounds"] = out
	config["routing"] = object{"domainStrategy": "AsIs", "rules": rules}
	return nil
}
