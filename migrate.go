package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Read only the documented local data files that have equivalents in next.
// Never run a legacy script, request a provider URL or read panel credentials.
type legacySource struct {
	ID, Kind, URL, SelectedServerKey string
	CustomServerNames                map[string]string
	HiddenServerKeys                 []string
	LastUpdated                      float64
	Servers                          []struct{ RawLink string }
}
type legacyFiles struct {
	Sources   []legacySource
	Selection struct{ SubscriptionID, ServerKey string }
	Settings  struct {
		Language    string
		AutoConnect bool
		DNS         struct{ Remote string }
	}
	Routing struct {
		Enabled                          *bool
		UserBlock, UserProxy, UserDirect []string
	}
	Devices struct {
		Devices map[string]struct{ Mode string }
	}
}
type migrationStats struct {
	ServersSkipped, SourcesSkipped, DirectSkipped, RulesSkipped, DevicesUnmapped, Renamed int
}

func readJSONFile(path string, target any, optional bool) error {
	info, err := os.Lstat(path)
	if optional && os.IsNotExist(err) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxState {
		return errState
	}
	f, err := os.Open(path)
	if err != nil {
		return errState
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxState+1))
	if err != nil || len(data) > maxState || json.Unmarshal(data, target) != nil {
		return errState
	}
	return nil
}

func legacyMatch(key string, p *profile) bool {
	parts := strings.Split(key, "|")
	if len(parts) < 5 || parts[0] != "vless" || !strings.EqualFold(parts[1], p.Address) || parts[2] != strconv.Itoa(p.Port) || !strings.EqualFold(parts[3], p.id) {
		return false
	}
	if len(parts) > 5 && parts[5] != "" && !strings.EqualFold(parts[5], p.SNI) {
		return false
	}
	return len(parts) < 10 || strings.HasSuffix(key, "|"+p.Name) || parts[len(parts)-1] == ""
}
func renameLegacy(p *profile, name string) *profile {
	u, err := url.Parse(p.link)
	if err != nil {
		return p
	}
	u.Fragment, u.RawFragment = name, ""
	if n, code := parseLink(u.String()); code == "" && n.Name == name {
		n.alias = name
		return n
	}
	return p
}
func (data *legacyFiles) convert(deviceMap map[string]string, allowDirect bool) (catalog, migrationStats, error) {
	var c catalog
	var report migrationStats
	if lang := data.Settings.Language; lang == "ru" || lang == "en" {
		c.locale = lang
	}
	if validResolver(data.Settings.DNS.Remote) {
		c.resolver = data.Settings.DNS.Remote
	}
	// Carry forward the preference, never a live connection or a boot request.
	c.options = preferences{Recover: true, Restore: data.Settings.AutoConnect}
	chosen := ""
	manual := map[connection]string{}
	for _, src := range data.Sources {
		var source *subscription
		if src.Kind == "remote" {
			u, ok := feedURL(src.URL)
			if !ok {
				report.SourcesSkipped++
				report.ServersSkipped += len(src.Servers)
				continue
			}
			for _, s := range c.sources {
				if s.url == src.URL {
					return catalog{}, report, errState
				}
			}
			source = &subscription{sourceInfo: sourceInfo{Key: token(), Host: u.Hostname()}, url: src.URL}
			if src.LastUpdated > 0 && src.LastUpdated <= float64(time.Now().Unix()+86400) {
				source.Updated = int64(src.LastUpdated)
			}
		} else if src.Kind != "single" {
			report.SourcesSkipped++
			report.ServersSkipped += len(src.Servers)
			continue
		}
		keys := manual
		if source != nil {
			keys = map[connection]string{}
		}
		active := src.ID != "" && src.ID == data.Selection.SubscriptionID
		selected := src.SelectedServerKey
		if active && data.Selection.ServerKey != "" {
			selected = data.Selection.ServerKey
		}
		first := ""
		for _, s := range src.Servers {
			p, why := parseLink(s.RawLink)
			if why != "" || slices.ContainsFunc(src.HiddenServerKeys, func(key string) bool { return legacyMatch(key, p) }) {
				report.ServersSkipped++
				if source != nil {
					source.Skipped++
				}
				continue
			}
			match := active && legacyMatch(selected, p)
			if id := keys[p.identity()]; id != "" {
				if match {
					chosen = id
				}
				report.ServersSkipped++
				continue
			}
			for key, name := range src.CustomServerNames {
				if legacyMatch(key, p) {
					p = renameLegacy(p, name)
					if p.alias != "" {
						report.Renamed++
					}
					break
				}
			}
			p.Key = token()
			keys[p.identity()] = p.Key
			if source != nil {
				p.Source = source.Key
				source.Count++
			}
			if first == "" {
				first = p.Key
			}
			if match {
				chosen = p.Key
			}
			c.servers = append(c.servers, p)
			if len(c.servers) > maxServers {
				return catalog{}, report, errState
			}
		}
		if active && chosen == "" {
			chosen = first
		}
		if source != nil {
			if source.Count == 0 {
				report.SourcesSkipped++
				continue
			}
			c.sources = append(c.sources, *source)
			if len(c.sources) > maxSources {
				return catalog{}, report, errState
			}
		}
	}
	c.active = chosen
	c.chooseFirst()
	if len(c.servers) == 0 {
		return catalog{}, report, errState
	}

	seen := map[[2]string]bool{}
	add := func(kind, target, action string) {
		if action == "direct" && !allowDirect {
			report.DirectSkipped++
			return
		}
		v, ok := (route{Kind: kind, Target: target, Action: action}).canonical()
		key := [2]string{kind, v.Target}
		if !ok || seen[key] {
			report.RulesSkipped++
			return
		}
		seen[key] = true
		c.rules = append(c.rules, v)
	}
	var devices []string
	for k := range data.Devices.Devices {
		devices = append(devices, k)
	}
	slices.Sort(devices)
	for _, key := range devices {
		mac, err := net.ParseMAC(key)
		if err != nil || deviceMap[mac.String()] == "" {
			report.DevicesUnmapped++
			continue
		}
		add("device", deviceMap[mac.String()], data.Devices.Devices[key].Mode)
	}
	if data.Routing.Enabled == nil || *data.Routing.Enabled {
		for _, set := range []struct {
			mode   string
			values []string
		}{{"block", data.Routing.UserBlock}, {"vpn", data.Routing.UserProxy}, {"direct", data.Routing.UserDirect}} {
			for _, target := range set.values {
				kind := "domain"
				if strings.Contains(target, "/") || net.ParseIP(target) != nil {
					kind = "ip"
				}
				add(kind, target, set.mode)
			}
		}
	}
	if len(c.rules) > maxRules {
		return catalog{}, report, errState
	}
	return c, report, nil
}

func migrate(dir, destination, mapping string, direct, preview bool) error {
	if !filepath.IsAbs(dir) || (!preview && !filepath.IsAbs(destination)) {
		return errState
	}
	info, err := os.Lstat(filepath.Clean(dir))
	if err != nil || !info.IsDir() {
		return errState
	}
	if destination != "" {
		if !filepath.IsAbs(destination) || filepath.Clean(destination) == filepath.Clean(dir) {
			return errState
		}
		if !missing(filepath.Join(destination, "catalog.json")) || !missing(filepath.Join(destination, "service.json")) {
			return errState
		}
	}
	var legacy legacyFiles
	for name, target := range map[string]any{"subscriptions": &legacy.Sources, "selection": &legacy.Selection, "settings": &legacy.Settings, "routing": &legacy.Routing, "devices": &legacy.Devices} {
		if readJSONFile(filepath.Join(dir, name+".json"), target, name != "subscriptions") != nil {
			return errState
		}
	}
	macs := map[string]string{}
	if mapping != "" {
		var pairs map[string]string
		if !filepath.IsAbs(mapping) || readJSONFile(mapping, &pairs, false) != nil || pairs == nil {
			return errState
		}
		used := map[string]bool{}
		for raw, ip := range pairs {
			mac, err := net.ParseMAC(raw)
			device, ok := (route{"device", ip, "vpn"}).canonical()
			if err != nil || len(mac) != 6 || macs[mac.String()] != "" || used[device.Target] || !ok {
				return errState
			}
			macs[mac.String()] = device.Target
			used[device.Target] = true
		}
	}
	c, stats, err := legacy.convert(macs, direct)
	if err != nil {
		return err
	}
	if !preview {
		if os.MkdirAll(destination, 0700) != nil || saveCatalog(destination, c, true) != nil {
			return errState
		}
	}
	fmt.Printf("Preview=%t servers=%d subscriptions=%d rules=%d custom_names=%d skipped_servers=%d skipped_sources=%d skipped_direct=%d skipped_rules=%d unmapped_devices=%d DNS_IPv4=%t. No automatic connection.\n", preview, len(c.servers), len(c.sources), len(c.rules), stats.Renamed, stats.ServersSkipped, stats.SourcesSkipped, stats.DirectSkipped, stats.RulesSkipped, stats.DevicesUnmapped, c.resolver != "")
	return nil
}
