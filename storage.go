package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

const maxState = 8 << 20

type diskServer struct {
	Favorite bool   `json:"favorite,omitempty"`
	Alias    string `json:"alias,omitempty"`
	Key      string `json:"key"`
	Source   string `json:"source,omitempty"`
	Link     string `json:"link"`
}
type diskSource struct {
	Reasons       skipReasons `json:"reasons,omitzero"`
	RefreshHours  int         `json:"refreshHours,omitempty"`
	ProviderHours int         `json:"providerHours,omitempty"`
	Hidden        []string    `json:"hidden,omitempty"`
	Key           string      `json:"key"`
	URL           string      `json:"url"`
	Updated       int64       `json:"updated"`
	Skipped       int         `json:"skipped"`
}
type diskCatalog struct {
	Schedule       feedSchedule `json:"schedule,omitzero"`
	Region         string       `json:"region,omitempty"`
	VPNList        []string     `json:"vpnList,omitempty"`
	NeedsSelection bool         `json:"needsSelection,omitempty"`
	DNS            dnsPolicy    `json:"dns,omitzero"`
	BlockQUIC      bool         `json:"blockQUIC,omitempty"`
	Rules          []route      `json:"rules,omitempty"`
	Options        preferences  `json:"options"`
	Resume         bool         `json:"resume,omitempty"`
	Locale         string       `json:"locale,omitempty"`
	Resolver       string       `json:"resolver,omitempty"`
	Format         int          `json:"format"`
	Active         string       `json:"active"`
	Servers        []diskServer `json:"servers"`
	Sources        []diskSource `json:"sources"`
}

var (
	errState  = errors.New("invalid or inaccessible private Bloom catalog")
	keyFormat = regexp.MustCompile(`^[a-zA-Z0-9_-]{32}$`)
)

func (data diskCatalog) restore() (catalog, error) {
	var c catalog
	if data.Schedule.Hours != 0 && !validHours(data.Schedule.Hours) || data.Schedule.Enabled && (len(data.Sources) == 0 || data.Schedule.Hours == 0) {
		return catalog{}, errState
	}
	c.schedule = data.Schedule
	if data.Format != 1 || len(data.Servers) > maxServers || len(data.Sources) > maxSources {
		return c, errState
	}
	used := map[string]bool{}
	valid := func(id string) bool {
		if !keyFormat.MatchString(id) || used[id] {
			return false
		}
		used[id] = true
		return true
	}
	for _, raw := range data.Sources {
		u, ok := feedURL(raw.URL)
		if !valid(raw.Key) || !ok || !raw.Reasons.valid(raw.Skipped) || raw.Updated < 0 || raw.Updated > 253402300799 || !validOverride(raw.RefreshHours) || raw.ProviderHours < 0 || raw.ProviderHours > 168 {
			return catalog{}, errState
		}
		if len(raw.Hidden) > maxServers {
			return catalog{}, errState
		}
		for _, h := range raw.Hidden {
			if !releaseDigest.MatchString("sha256:" + h) {
				return catalog{}, errState
			}
		}
		c.sources = append(c.sources, subscription{sourceInfo: sourceInfo{Key: raw.Key, Host: u.Hostname(), Skipped: raw.Skipped, Reasons: raw.Reasons, Updated: raw.Updated, Hidden: len(raw.Hidden), RefreshHours: raw.RefreshHours, ProviderHours: raw.ProviderHours}, url: raw.URL, hidden: raw.Hidden})
	}
	for _, raw := range data.Servers {
		p, code := parseLink(raw.Link)
		if !valid(raw.Key) || code != "" {
			return catalog{}, errState
		}
		if raw.Alias != "" {
			if !p.rename(raw.Alias) {
				return catalog{}, errState
			}
		}
		if raw.Source != "" {
			src := c.source(raw.Source)
			if src == nil {
				return catalog{}, errState
			}
			src.Count++
		}
		p.Key, p.Source, p.Favorite = raw.Key, raw.Source, raw.Favorite
		c.servers = append(c.servers, p)
	}
	for _, s := range c.sources {
		if s.Count == 0 {
			return catalog{}, errState
		}
	}
	if data.NeedsSelection {
		if len(c.servers) == 0 || data.Active != "" || data.Resume {
			return catalog{}, errState
		}
		c.needsSelection = true
	} else if (data.Active != "" || len(c.servers) > 0) && c.server(data.Active) == nil {
		return catalog{}, errState
	}
	c.active = data.Active
	if !data.DNS.empty() && !data.DNS.valid() {
		return catalog{}, errState
	}
	c.dns, c.blockQUIC = data.DNS, data.BlockQUIC
	rules, code := validateRoutes(data.Rules)
	if code != "" || data.Locale != "" && data.Locale != "ru" && data.Locale != "en" || data.Resolver != "" && !validResolver(data.Resolver) || data.Resume && (!data.Options.Restore || data.Active == "") {
		return catalog{}, errState
	}
	c.rules, c.options, c.resume, c.locale, c.resolver = rules, data.Options, data.Resume, data.Locale, data.Resolver
	c.region = data.Region
	c.vpnList, code = normalizeVPNList(data.VPNList)
	if code != "" || !validRegion(c.region) || c.region == "lists-only" && !c.hasVPNTarget() {
		return catalog{}, errState
	}
	return c, nil
}

// The state directory is private to one instance. This file contains complete
// credentials. Never write into a shared directory or silently repair its mode.
func privatePath(path string, dir bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if dir != info.IsDir() || (!dir && !info.Mode().IsRegular()) || !ownedByService(info) || runtime.GOOS != "windows" && info.Mode().Perm()&0077 != 0 {
		return errState
	}
	return nil
}
func (m *manager) openState(dir string) error {
	if !filepath.IsAbs(dir) {
		return errState
	}
	dir = filepath.Clean(dir)
	if os.MkdirAll(dir, 0700) != nil || privatePath(dir, true) != nil {
		return errState
	}
	path := filepath.Join(dir, "catalog.json")
	if err := privatePath(path, false); err == nil {
		f, e := os.Open(path)
		if e != nil {
			return errState
		}
		content, e := io.ReadAll(io.LimitReader(f, maxState+1))
		f.Close()
		if e != nil || len(content) > maxState {
			return errState
		}
		c, e := decodeCatalog(content)
		if e != nil {
			return errState
		}
		m.book = c
	} else if !os.IsNotExist(err) {
		return errState
	}
	m.store = func(c catalog) error { return saveCatalog(dir, c, false) }
	return nil
}
func decodeCatalog(content []byte) (catalog, error) {
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	var d diskCatalog
	if len(content) > maxState || decoder.Decode(&d) != nil || decoder.Decode(new(any)) != io.EOF {
		return catalog{}, errState
	}
	return d.restore()
}

func (c catalog) snapshot() diskCatalog {
	data := diskCatalog{Format: 1, Active: c.active, Rules: c.rules, Options: c.options, Resume: c.resume, Locale: c.locale, Resolver: c.resolver}
	for _, p := range c.servers {
		data.Servers = append(data.Servers, diskServer{Alias: p.alias, Key: p.Key, Source: p.Source, Link: p.link, Favorite: p.Favorite})
	}
	for _, s := range c.sources {
		data.Sources = append(data.Sources, diskSource{Key: s.Key, URL: s.url, Updated: s.Updated, Skipped: s.Skipped, Reasons: s.Reasons, Hidden: s.hidden, RefreshHours: s.RefreshHours, ProviderHours: s.ProviderHours})
	}
	data.NeedsSelection, data.DNS, data.BlockQUIC = c.needsSelection, c.dns, c.blockQUIC
	data.Region, data.VPNList = c.region, c.vpnList
	data.Schedule = c.schedule
	return data
}

func saveCatalog(dir string, c catalog, createOnly bool) error {
	path := filepath.Join(dir, "catalog.json")
	if privatePath(dir, true) != nil {
		return errState
	}
	if err := privatePath(path, false); err != nil && !os.IsNotExist(err) {
		return errState
	}
	data := c.snapshot()
	f, err := os.CreateTemp(dir, ".catalog-*")
	if err != nil {
		return errState
	}
	defer os.Remove(f.Name())
	enc := json.NewEncoder(f)
	enc.SetEscapeHTML(false)
	err = enc.Encode(data)
	if err == nil {
		err = f.Sync()
	}
	if f.Close() != nil || err != nil {
		return errState
	}
	// An importer must never replace a file published by another writer.
	publish := os.Rename
	if createOnly {
		publish = os.Link
	}
	if publish(f.Name(), path) != nil {
		return errState
	}
	return nil
}
