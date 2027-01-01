package main

import (
	"bytes"
	"encoding/json"
	"errors"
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
	ID, Kind, URL, SelectedServerKey           string
	CustomServerNames                          map[string]string
	HiddenServerKeys                           []string
	FavoriteServerKeys                         []string
	LastUpdated                                float64
	UpdateIntervalHours, ProviderIntervalHours int
	Servers                                    []struct{ RawLink string }
}
type legacyFiles struct {
	Sources   []legacySource
	Selection struct{ SubscriptionID, ServerKey string }
	Settings  struct {
		Language                                                       string
		AutoConnect                                                    bool
		BlockQUIC                                                      bool
		SmartBypass, TorrentsDirect                                    bool
		KillSwitch                                                     *bool
		PacketSteering, OutageVPN, Terminal, AutoUpdate, AutoFavorites bool
		SubscriptionUpdateHours                                        float64
		SniffExclude, RPSCpus                                          []json.RawMessage
		LocalProxy, DeviceID, Reboot                                   struct{ Enabled bool }
		AntiDPI                                                        struct{ FragmentEnabled, MuxEnabled, NoiseEnabled bool }
		IPv6                                                           string
		Hosts                                                          []json.RawMessage
		DNS                                                            struct {
			Remote       string
			Fallbacks    []string
			Parallel     bool
			InterceptLan *bool
		}
	}
	Routing struct {
		Enabled                          *bool
		ProfileID                        string
		Lists, Sections                  []json.RawMessage
		DiscordVoice                     bool
		UserBlock, UserProxy, UserDirect []string
	}
	Devices struct {
		DefaultMode string
		Devices     map[string]struct {
			Mode                string
			ProviderDNS, Follow bool
			Own                 json.RawMessage
			QuotaGB             *float64
			SubscriptionID      string
		}
	}
}
type migrationStats struct {
	Reasons           skipReasons `json:"reasons,omitzero"`
	Servers           int         `json:"servers"`
	Sources           int         `json:"sources"`
	Rules             int         `json:"rules"`
	Direct            int         `json:"direct"`
	Favorites         int         `json:"favorites"`
	Hidden            int         `json:"hidden"`
	Renamed           int         `json:"renamed"`
	ServersSkipped    int         `json:"skippedServers"`
	SourcesSkipped    int         `json:"skippedSources"`
	DirectSkipped     int         `json:"skippedDirect"`
	RulesSkipped      int         `json:"skippedRules"`
	DevicesUnmapped   int         `json:"unmappedDevices"`
	Warnings          []string    `json:"warnings"`
	RequiresSelection bool        `json:"requiresSelection"`
	DNS               bool        `json:"dns"`
	SuggestedRegion   string      `json:"suggestedRegion,omitempty"`
}

func (s *migrationStats) warn(key string) {
	if !slices.Contains(s.Warnings, key) {
		s.Warnings = append(s.Warnings, key)
	}
}

func (s migrationStats) partial() bool {
	return s.ServersSkipped+s.SourcesSkipped+s.DirectSkipped+s.RulesSkipped+s.DevicesUnmapped > 0 || s.RequiresSelection || len(s.Warnings) > 0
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

// Older exports may omit SNI or the display name. Index each preference
// once, including the original display name before any local rename.
type legacyKey struct{ host, port, id, sni, name, transport, path, service, httpHost string }
type legacyLabels struct {
	hidden, favorite, selected, conflict, matched bool
	alias                                         string
}

func (l *legacyLabels) addName(name string) {
	if name == "" {
		return
	}
	if l.alias != "" && l.alias != name {
		l.conflict = true
	}
	l.alias = name
}

type legacyIndex map[legacyKey]*legacyLabels

func (src legacySource) labels(selected string, report *migrationStats) legacyIndex {
	index := legacyIndex{}
	get := func(raw string) *legacyLabels {
		parts := strings.SplitN(raw, "|", 10)
		if len(parts) < 5 || parts[0] != "vless" {
			report.warn("legacyNames")
			return &legacyLabels{}
		}
		k := legacyKey{host: strings.ToLower(parts[1]), port: parts[2], id: strings.ToLower(parts[3])}
		k.transport = strings.ToLower(parts[4])
		switch k.transport {
		case "", "raw", "tls", "reality":
			k.transport = "tcp"
		case "splithttp":
			k.transport = "xhttp"
		}
		if len(parts) > 5 {
			k.sni = strings.ToLower(parts[5])
		}
		if len(parts) >= 9 {
			k.path, k.service, k.httpHost = parts[6], parts[7], strings.ToLower(parts[8])
		}
		if k.path == "" && (k.transport == "ws" || k.transport == "httpupgrade" || k.transport == "xhttp") {
			k.path = "/"
		}
		if len(parts) == 10 {
			k.name = parts[9]
		}
		if index[k] == nil {
			index[k] = &legacyLabels{}
		}
		return index[k]
	}
	for _, k := range src.HiddenServerKeys {
		get(k).hidden = true
	}
	for _, k := range src.FavoriteServerKeys {
		get(k).favorite = true
	}
	for k, v := range src.CustomServerNames {
		get(k).addName(v)
	}
	if selected != "" {
		get(selected).selected = true
	}
	return index
}

func (index legacyIndex) match(p *profile) (labels legacyLabels) {
	key := legacyKey{host: strings.ToLower(p.Address), port: strconv.Itoa(p.Port), id: p.id,
		transport: p.Transport, path: p.options.path, service: p.options.service}
	// In 0.2.x the last transport field is the HTTP host, never gRPC authority.
	if p.Transport != "grpc" {
		key.httpHost = p.options.host
	}
	for _, sni := range []string{"", strings.ToLower(p.SNI)} {
		for _, name := range []string{"", p.Name} {
			key.sni, key.name = sni, name
			if l := index[key]; l != nil {
				l.matched = true
				labels.hidden = labels.hidden || l.hidden
				labels.selected = labels.selected || l.selected
				labels.favorite = labels.favorite || l.favorite
				labels.conflict = labels.conflict || l.conflict
				labels.addName(l.alias)
			}
		}
	}
	return labels
}

func (p *profile) rename(name string) bool {
	if name == "" {
		original, err := parseLink(p.link)
		if err != "" {
			return false
		}
		p.Name, p.alias = original.Name, ""
		return true
	}
	u, err := url.Parse(p.link)
	if err != nil {
		return false
	}
	u.Fragment, u.RawFragment = name, ""
	if n, code := parseLink(u.String()); code == "" && n.Name == name {
		p.Name, p.alias = name, name
		return true
	}
	return false
}
func (data *legacyFiles) convert(deviceMap map[string]string, allowDirect bool) (catalog, migrationStats, error) {
	var c catalog
	report := migrationStats{Warnings: []string{}}
	if lang := data.Settings.Language; lang == "ru" || lang == "en" {
		c.locale = lang
	}
	dns := data.Settings.DNS
	if validResolver(dns.Remote) {
		c.resolver = dns.Remote
		c.dns = dnsPolicy{Primary: dns.Remote, Fallbacks: dns.Fallbacks, Parallel: dns.Parallel}
		if !c.dns.valid() {
			report.warn("legacyDNS")
			c.dns = dnsPolicy{Primary: dns.Remote}
		}
	} else if dns.Remote != "" || len(dns.Fallbacks) > 0 || dns.Parallel {
		report.warn("legacyDNS")
	}
	c.blockQUIC = data.Settings.BlockQUIC
	if dns.InterceptLan != nil && !*dns.InterceptLan || len(data.Settings.Hosts) > 0 {
		report.warn("legacyDNS")
	}
	if data.Settings.IPv6 != "" && data.Settings.IPv6 != "block" || data.Settings.SmartBypass || data.Settings.TorrentsDirect {
		report.warn("legacyNetwork")
	}
	settings := data.Settings
	if settings.KillSwitch != nil && !*settings.KillSwitch || settings.OutageVPN {
		report.warn("legacyGuard")
	}
	if settings.LocalProxy.Enabled || settings.DeviceID.Enabled || settings.Terminal {
		report.warn("legacyAccess")
	}
	if settings.AntiDPI.FragmentEnabled || settings.AntiDPI.MuxEnabled || settings.AntiDPI.NoiseEnabled || settings.PacketSteering || len(settings.SniffExclude)+len(settings.RPSCpus) > 0 {
		report.warn("legacyEngine")
	}
	if settings.Reboot.Enabled || settings.AutoUpdate || settings.AutoFavorites {
		report.warn("legacyJobs")
	}
	if validHours(int(settings.SubscriptionUpdateHours)) && float64(int(settings.SubscriptionUpdateHours)) == settings.SubscriptionUpdateHours {
		c.schedule.Hours = int(settings.SubscriptionUpdateHours)
	}
	if data.Devices.DefaultMode != "" && data.Devices.DefaultMode != "vpn" {
		report.warn("legacyDevices")
	}
	if data.Routing.Enabled != nil && !*data.Routing.Enabled {
		report.warn("legacyDisabled")
	}
	if data.Routing.ProfileID != "" && validRegion(data.Routing.ProfileID) && (data.Routing.Enabled == nil || *data.Routing.Enabled) {
		report.SuggestedRegion = data.Routing.ProfileID
		report.warn("legacyRegion")
	}
	if !validRegion(data.Routing.ProfileID) || len(data.Routing.Lists)+len(data.Routing.Sections) > 0 || data.Routing.DiscordVoice {
		report.warn("legacyLists")
	}
	// Carry forward the preference, never a live connection or a boot request.
	c.options = preferences{Recover: true, Restore: data.Settings.AutoConnect}
	chosen := ""
	ambiguous := false
	choose := func(id string) {
		if chosen != "" && chosen != id {
			ambiguous = true
		}
		chosen = id
	}
	ids := map[string]bool{}
	manual := map[connection]string{}
	for _, src := range data.Sources {
		if src.ID != "" {
			if ids[src.ID] {
				return catalog{}, report, errState
			}
			ids[src.ID] = true
		}
		if len(src.Servers) > 4096 || len(src.HiddenServerKeys)+len(src.FavoriteServerKeys)+len(src.CustomServerNames) > 4096 {
			return catalog{}, report, errState
		}
		var source *subscription
		if src.Kind == "remote" {
			u, ok := feedURL(src.URL)
			if !ok {
				report.SourcesSkipped++
				report.ServersSkipped += len(src.Servers)
				report.Reasons.Source += len(src.Servers)
				continue
			}
			for _, s := range c.sources {
				if s.url == src.URL {
					return catalog{}, report, errState
				}
			}
			source = &subscription{sourceInfo: sourceInfo{Key: token(), Host: u.Hostname()}, url: src.URL}
			if validHours(src.UpdateIntervalHours) {
				source.RefreshHours = src.UpdateIntervalHours
			}
			if src.ProviderIntervalHours >= 1 && src.ProviderIntervalHours <= 168 {
				source.ProviderHours = src.ProviderIntervalHours
			}
			if settings.SubscriptionUpdateHours > 0 || src.UpdateIntervalHours > 0 || src.ProviderIntervalHours > 0 {
				report.warn("legacySchedule")
			}
			if src.LastUpdated >= 1e12 {
				src.LastUpdated /= 1000
			}
			if src.LastUpdated > 0 && src.LastUpdated <= float64(time.Now().Unix()+86400) {
				source.Updated = int64(src.LastUpdated)
			}
		} else if src.Kind != "single" {
			report.SourcesSkipped++
			report.ServersSkipped += len(src.Servers)
			report.Reasons.Source += len(src.Servers)
			continue
		}
		keys := manual
		if source != nil {
			keys = map[connection]string{}
		}
		active := src.ID != "" && src.ID == data.Selection.SubscriptionID
		selected := ""
		if active {
			selected = src.SelectedServerKey
			if data.Selection.ServerKey != "" {
				selected = data.Selection.ServerKey
			}
		}
		index := src.labels(selected, &report)
		first := ""
		count := 0
		for _, s := range src.Servers {
			p, why := parseLink(s.RawLink)
			if why != "" {
				report.ServersSkipped++
				report.Reasons.record(s.RawLink, why)
				if source != nil {
					source.Skipped++
					source.Reasons.record(s.RawLink, why)
				}
				continue
			}
			labels := index.match(p)
			if labels.hidden {
				if source != nil && !slices.Contains(source.hidden, p.marker()) {
					if len(source.hidden) >= maxServers {
						return catalog{}, report, errState
					}
					source.hidden = append(source.hidden, p.marker())
					source.Hidden = len(source.hidden)
				}
				report.Hidden++
				continue
			}
			if id := keys[p.identity()]; id != "" {
				if labels.selected || active && selected == "" && len(src.Servers) == 1 {
					choose(id)
				}
				if labels.favorite {
					c.server(id).Favorite = true
				}
				report.ServersSkipped++
				report.Reasons.Duplicate++
				if source != nil {
					source.Skipped++
					source.Reasons.Duplicate++
				}
				continue
			}
			if labels.conflict {
				report.warn("legacyNames")
			} else if labels.alias != "" {
				if p.rename(labels.alias) {
					report.Renamed++
				} else {
					report.warn("legacyNames")
				}
			}
			p.Favorite = labels.favorite
			count++
			p.Key = token()
			keys[p.identity()] = p.Key
			if source != nil {
				p.Source = source.Key
				source.Count++
			}
			if first == "" {
				first = p.Key
			}
			if labels.selected {
				choose(p.Key)
			}
			c.servers = append(c.servers, p)
			if len(c.servers) > maxServers {
				return catalog{}, report, errState
			}
		}
		if active && chosen == "" && selected == "" && count == 1 && len(src.Servers) == 1 {
			choose(first)
		}
		for _, l := range index {
			if !l.matched && (l.hidden || l.favorite || l.alias != "") {
				report.warn("legacyNames")
			}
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
	if ambiguous {
		chosen = ""
	}
	c.active = chosen
	c.needsSelection = chosen == "" && (data.Selection.SubscriptionID != "" || data.Selection.ServerKey != "")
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
		device := data.Devices.Devices[key]
		custom := device.Follow || device.SubscriptionID != "" || device.QuotaGB != nil || len(device.Own) > 0 && string(device.Own) != "null"
		if device.ProviderDNS || custom {
			report.warn("legacyDevices")
		}
		if device.Mode == "default" {
			continue
		}
		mac, err := net.ParseMAC(key)
		if err != nil || deviceMap[mac.String()] == "" {
			report.DevicesUnmapped++
			continue
		}
		if device.Mode == "direct" && custom {
			report.DirectSkipped++
			continue
		}
		add("device", deviceMap[mac.String()], device.Mode)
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
	report.Servers, report.Sources, report.Rules = len(c.servers), len(c.sources), len(c.rules)
	report.DNS, report.RequiresSelection = c.resolver != "", c.needsSelection
	for _, p := range c.servers {
		if p.Favorite {
			report.Favorites++
		}
	}
	for _, r := range c.rules {
		if r.Action == "direct" {
			report.Direct++
		}
	}
	return c, report, nil
}

const legacyHeader = "BLOOMRB1\x00"

var errPartial = errors.New("review the migration summary and repeat with -allow-partial to accept the listed differences")

func (d *legacyFiles) fields() map[string]any {
	return map[string]any{"subscriptions.json": &d.Sources, "selection.json": &d.Selection, "settings.json": &d.Settings, "routing.json": &d.Routing, "devices.json": &d.Devices}
}

// 0.2.x exports without a password contain an envelope followed by JSON.
// Only named data fields are decoded. Embedded names are never filesystem paths.
func (d *legacyFiles) decodeExport(raw []byte) error {
	if len(raw) > maxState || !bytes.HasPrefix(raw, []byte(legacyHeader)) {
		return errState
	}
	var envelope struct {
		App, Format string
		Version     int
		Files       map[string]json.RawMessage
	}
	if json.Unmarshal(raw[len(legacyHeader):], &envelope) != nil || envelope.Format != "bloom-router-backup" || envelope.Version != 1 {
		return errState
	}
	v, ok := numericTag("v" + envelope.App)
	if !ok || v[0] != 0 || v[1] != 2 {
		return errState
	}
	for name, target := range d.fields() {
		if blob, ok := envelope.Files[name]; ok && json.Unmarshal(blob, target) != nil {
			return errState
		}
	}
	if len(d.Sources) == 0 {
		return errState
	}
	return nil
}

func (d *legacyFiles) read(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return errState
	}
	if info.IsDir() {
		for name, target := range d.fields() {
			if readJSONFile(filepath.Join(path, name), target, name != "subscriptions.json") != nil {
				return errState
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() || info.Size() > maxState {
		return errState
	}
	f, err := os.Open(path)
	if err != nil {
		return errState
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxState+1))
	if err != nil {
		return errState
	}
	defer clear(raw)
	return d.decodeExport(raw)
}

func migrate(dir, destination, mapping string, direct, preview, allowPartial bool) error {
	if !filepath.IsAbs(dir) || (!preview && !filepath.IsAbs(destination)) {
		return errState
	}
	dir = filepath.Clean(dir)
	if destination != "" {
		if !filepath.IsAbs(destination) || filepath.Clean(destination) == dir || strings.HasPrefix(filepath.Clean(destination), dir+string(filepath.Separator)) {
			return errState
		}
		if !missing(filepath.Join(destination, "catalog.json")) || !missing(filepath.Join(destination, "service.json")) {
			return errState
		}
	}
	var legacy legacyFiles
	if legacy.read(dir) != nil {
		return errState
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
	if r := stats.Reasons; r != (skipReasons{}) {
		fmt.Printf("Skipped by reason · protocol=%d security=%d transport=%d options=%d invalid=%d duplicate=%d source=%d\n", r.Protocol, r.Security, r.Transport, r.Options, r.Invalid, r.Duplicate, r.Source)
	}
	if err != nil {
		return err
	}
	fmt.Printf("Preview=%t servers=%d subscriptions=%d rules=%d custom_names=%d skipped_servers=%d skipped_sources=%d skipped_direct=%d skipped_rules=%d unmapped_devices=%d DNS_IPv4=%t. No automatic connection.\n", preview, len(c.servers), len(c.sources), len(c.rules), stats.Renamed, stats.ServersSkipped, stats.SourcesSkipped, stats.DirectSkipped, stats.RulesSkipped, stats.DevicesUnmapped, c.resolver != "")
	fmt.Printf("favorites=%d hidden=%d direct=%d select_manually=%t partial=%t\n", stats.Favorites, stats.Hidden, stats.Direct, stats.RequiresSelection, stats.partial())
	if stats.SuggestedRegion != "" {
		fmt.Println("Previous profile:", stats.SuggestedRegion)
	}
	for _, key := range stats.Warnings {
		fmt.Println("-", map[string]string{
			"legacyNames":    "Check custom names, hidden servers and favorites. Some preferences could not be matched.",
			"legacyDNS":      "Check IPv4 DNS. Unsupported resolvers, DNS bypass and hosts are excluded.",
			"legacyLists":    "Unsupported profiles, lists and sections are excluded.",
			"legacyRegion":   "Select the regional profile again after import. Unmatched traffic uses the VPN until then.",
			"legacySchedule": "Compatible subscription intervals were retained. Review and enable background refresh separately.",
			"legacyNetwork":  "IPv6 forwarding is blocked. Automatic bypasses are excluded.",
			"legacyDevices":  "Review device modes, quotas, per-device servers and DNS. Unmatched clients use VPN.",
			"legacyDisabled": "Disabled legacy routing rules are excluded.",
			"legacyGuard":    "While LAN protection is active, loss of the VPN blocks forwarding.",
			"legacyAccess":   "Old proxy credentials, device IDs and shell access are excluded.",
			"legacyEngine":   "Review AntiDPI, multiplexing and packet processing. Their settings are excluded.",
			"legacyJobs":     "Scheduled reboots, automatic Bloom updates and automatic server selection are disabled.",
		}[key])
	}
	if preview {
		return nil
	}
	if stats.partial() && !allowPartial {
		return errPartial
	}
	if os.MkdirAll(destination, 0700) != nil || saveCatalog(destination, c, true) != nil {
		return errState
	}
	return nil
}
