package main

import (
	"context"
	"slices"
	"time"
)

// Keys are opaque and local. The VLESS UUID, REALITY parameters and feed URL
// are never used as API identifiers.
type connection struct {
	address, id, sni, security, flow, pbk, shortID, fingerprint, spider, alpn string
	port                                                                      int
}

func (p *profile) identity() connection {
	return connection{p.Address, p.id, p.SNI, p.Security, p.Flow, p.pbk, p.shortID, p.fingerprint, p.spider, p.alpn, p.Port}
}

type sourceInfo struct {
	Key     string `json:"key"`
	Host    string `json:"host"`
	Count   int    `json:"count"`
	Updated int64  `json:"updated"`
	Skipped int    `json:"skipped"`
}
type subscription struct {
	sourceInfo
	url string
}
type catalog struct {
	servers []*profile
	sources []subscription
	active  string
}
type change struct {
	Added   int `json:"added"`
	Skipped int `json:"skipped"`
}
type command struct {
	Key  string `json:"key,omitempty"`
	Link string `json:"link,omitempty"`
	ID   string `json:"id,omitempty"`
}

func (c catalog) server(key string) *profile {
	for _, s := range c.servers {
		if s.Key == key {
			return s
		}
	}
	return nil
}
func (c catalog) source(key string) *subscription {
	for i := range c.sources {
		if c.sources[i].Key == key {
			return &c.sources[i]
		}
	}
	return nil
}
func (c catalog) clone() catalog {
	return catalog{servers: slices.Clone(c.servers), sources: slices.Clone(c.sources), active: c.active}
}
func (c catalog) public(s *status) {
	s.Servers = make([]endpoint, 0, len(c.servers))
	s.Sources = make([]sourceInfo, 0, len(c.sources))
	for _, p := range c.servers {
		s.Servers = append(s.Servers, p.endpoint)
		if p.Key == c.active {
			v := p.endpoint
			s.Profile = &v
		}
	}
	for _, src := range c.sources {
		s.Sources = append(s.Sources, src.sourceInfo)
	}
}

func (c *catalog) chooseFirst() {
	if c.server(c.active) != nil {
		return
	}
	c.active = ""
	if len(c.servers) > 0 {
		c.active = c.servers[0].Key
	}
}

func (c *catalog) addManual(items []*profile, activate bool, result *change) string {
	keys := map[connection]string{}
	for _, p := range c.servers {
		if p.Source == "" {
			keys[p.identity()] = p.Key
		}
	}
	first := ""
	for _, p := range items {
		if keys[p.identity()] != "" {
			result.Skipped++
			continue
		}
		p.Key = token()
		if first == "" {
			first = p.Key
		}
		c.servers = append(c.servers, p)
		keys[p.identity()] = p.Key
		result.Added++
	}
	if result.Added == 0 {
		return "duplicate"
	}
	if activate || c.active == "" {
		c.active = first
	}
	return ""
}

func (c *catalog) replaceSource(id, raw string, items []*profile, result *change) string {
	u, ok := feedURL(raw)
	if !ok {
		return "invalid_url"
	}
	if id == "" {
		if len(c.sources) >= maxSources {
			return "limit"
		}
		for _, s := range c.sources {
			if s.url == raw {
				return "duplicate"
			}
		}
		id = token()
		c.sources = append(c.sources, subscription{sourceInfo: sourceInfo{Key: id, Host: u.Hostname()}, url: raw})
	}
	src := c.source(id)
	if src == nil || src.url != raw {
		return "not_found"
	}
	old := map[connection]string{}
	for _, p := range c.servers {
		if p.Source == id {
			old[p.identity()] = p.Key
		}
	}
	c.servers = slices.DeleteFunc(c.servers, func(p *profile) bool { return p.Source == id })
	for _, p := range items {
		p.Source = id
		p.Key = old[p.identity()]
		if p.Key == "" {
			p.Key = token()
			result.Added++
		}
		c.servers = append(c.servers, p)
	}
	src.Count = len(items)
	src.Skipped = result.Skipped
	src.Updated = time.Now().Unix()
	c.chooseFirst()
	return ""
}

func (c *catalog) update(action string, cmd command, items []*profile, running bool, result *change) string {
	switch action {
	case "profile", "import":
		if code := c.addManual(items, !running, result); code != "" {
			return code
		}
	case "replace":
		p := c.server(cmd.ID)
		if p == nil || p.Source != "" {
			return "not_found"
		}
		if p.Key == c.active && running {
			return "running"
		}
		for i, q := range c.servers {
			if q == p {
				items[0].Key = p.Key
				c.servers[i] = items[0]
			} else if q.Source == "" && q.identity() == items[0].identity() {
				return "duplicate"
			}
		}
	case "subscribe", "refresh":
		id := ""
		if action == "refresh" {
			id = cmd.ID
		}
		old := c.active
		if code := c.replaceSource(id, cmd.Link, items, result); code != "" {
			return code
		}
		if old != "" && c.active != old && running {
			return "active_changed"
		}
	case "select":
		if c.server(cmd.ID) == nil {
			return "not_found"
		}
		c.active = cmd.ID
	case "remove", "clear", "unsubscribe":
		if action == "clear" {
			cmd.ID = c.active
		}
		if action == "unsubscribe" {
			if c.source(cmd.ID) == nil {
				return "not_found"
			}
			c.sources = slices.DeleteFunc(c.sources, func(s subscription) bool { return s.Key == cmd.ID })
			c.servers = slices.DeleteFunc(c.servers, func(p *profile) bool { return p.Source == cmd.ID })
		} else {
			p := c.server(cmd.ID)
			if p == nil || p.Source != "" {
				return "not_found"
			}
			c.servers = slices.DeleteFunc(c.servers, func(p *profile) bool { return p.Key == cmd.ID })
		}
		if running && c.server(c.active) == nil {
			return "running"
		}
		c.chooseFirst()
	default:
		return "unknown"
	}
	if len(c.servers) > maxServers {
		return "limit"
	}
	return ""
}

// Do not hold the engine lock during a network fetch. A failed download or
// obsolete response cannot overwrite a profile the operator is using.
func (m *manager) download(ctx context.Context, action string, cmd *command) (string, string) {
	if action == "refresh" {
		m.mu.Lock()
		src := m.book.source(cmd.ID)
		if src != nil {
			cmd.Link = src.url
		}
		m.mu.Unlock()
		if src == nil {
			return "", "not_found"
		}
	}
	download := m.fetch
	if download == nil {
		download = fetchFeed
	}
	return download(ctx, cmd.Link)
}
