package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Keys are opaque and local. The VLESS UUID, REALITY parameters and feed URL
// are never used as API identifiers.
type connection struct {
	transport                                                                 string
	options                                                                   transportOptions
	address, id, sni, security, flow, pbk, shortID, fingerprint, spider, alpn string
	port                                                                      int
}

func (p *profile) identity() connection {
	return connection{
		transport: p.Transport, options: p.options, address: strings.ToLower(p.Address),
		id: p.id, sni: strings.ToLower(p.SNI), security: p.Security, flow: p.Flow,
		pbk: p.pbk, shortID: p.shortID, fingerprint: p.fingerprint,
		spider: p.spider, alpn: p.alpn, port: p.Port,
	}
}

// Keep a hidden provider entry hidden across refreshes without retaining its URL.
// The display name and URI query order may change between requests.
func (p *profile) marker() string {
	key := p.identity()
	s := strings.Join([]string{key.address, strconv.Itoa(key.port), key.id, key.sni, key.security, key.flow, key.pbk, key.shortID, key.fingerprint, key.spider, key.alpn}, "\x00")
	// Older catalogs already contain markers for TCP. Keep their exact bytes.
	if key.transport != "tcp" {
		s += "\x00" + strings.Join([]string{key.transport, key.options.host, key.options.path, key.options.service, key.options.mode}, "\x00")
	}
	value := sha256.Sum256([]byte(s))
	return hex.EncodeToString(value[:])
}

type sourceInfo struct {
	FailedReasons skipReasons `json:"failedReasons,omitzero"`
	Reasons       skipReasons `json:"reasons,omitzero"`
	RefreshHours  int         `json:"refreshHours"`
	ProviderHours int         `json:"providerHours,omitempty"`
	NextRefresh   int64       `json:"nextRefresh,omitempty"`
	LastError     string      `json:"lastError,omitempty"`
	Refreshing    bool        `json:"refreshing,omitempty"`
	Hidden        int         `json:"hidden,omitempty"`
	Key           string      `json:"key"`
	Host          string      `json:"host"`
	Count         int         `json:"count"`
	Updated       int64       `json:"updated"`
	Skipped       int         `json:"skipped"`
}
type subscription struct {
	sourceInfo
	retryAfter int64
	attempts   int
	url        string
	hidden     []string
}
type catalog struct {
	schedule       feedSchedule
	servers        []*profile
	sources        []subscription
	active         string
	rules          []route
	options        preferences
	resume         bool
	locale         string
	resolver       string
	needsSelection bool
	dns            dnsPolicy
	blockQUIC      bool
	region         string
	vpnList        []string
}
type change struct {
	Reasons skipReasons `json:"reasons,omitzero"`
	Added   int         `json:"added"`
	Skipped int         `json:"skipped"`
}
type command struct {
	Schedule      *feedSchedule  `json:"schedule,omitempty"`
	Intervals     map[string]int `json:"intervals,omitempty"`
	Confirm       bool           `json:"confirm,omitempty"`
	providerHours int
	Region        *string      `json:"region,omitempty"`
	VPNList       *[]string    `json:"vpnList,omitempty"`
	ConfirmDirect bool         `json:"confirmDirect,omitempty"`
	Favorite      *bool        `json:"favorite,omitempty"`
	Name          *string      `json:"name,omitempty"`
	DNS           *dnsPolicy   `json:"dns,omitempty"`
	BlockQUIC     *bool        `json:"blockQUIC,omitempty"`
	Rules         *[]route     `json:"rules,omitempty"`
	Options       *preferences `json:"options,omitempty"`
	Key           string       `json:"key,omitempty"`
	Link          string       `json:"link,omitempty"`
	ID            string       `json:"id,omitempty"`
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
	c.vpnList = slices.Clone(c.vpnList)
	c.servers = slices.Clone(c.servers)
	c.sources = slices.Clone(c.sources)
	c.rules = slices.Clone(c.rules)
	return c
}
func (c catalog) public(s *status) {
	s.Schedule = c.schedule.defaults()
	s.Region = c.regionName()
	s.VPNList = append([]string{}, c.vpnList...)
	s.RegionDate = regions.Date
	s.NeedsSelection = c.needsSelection
	s.BlockQUIC = c.blockQUIC
	s.Rules = append([]route{}, c.rules...)
	s.Options = c.options
	s.Locale = c.locale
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
		src.NextRefresh = src.nextTime(c.schedule)
		s.Sources = append(s.Sources, src.sourceInfo)
	}
}

func (c *catalog) chooseFirst() {
	if c.needsSelection && len(c.servers) > 0 {
		return
	}
	c.needsSelection = false
	if c.server(c.active) != nil {
		return
	}
	c.active = ""
	if len(c.servers) > 0 {
		c.active = c.servers[0].Key
	} else {
		c.resume = false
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
			result.Reasons.Duplicate++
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
		c.needsSelection = false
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
	old := map[connection]*profile{}
	for _, p := range c.servers {
		if p.Source == id {
			old[p.identity()] = p
		}
	}
	if len(src.hidden) > 0 {
		filtered := make([]*profile, 0, len(items))
		for _, p := range items {
			if slices.Contains(src.hidden, p.marker()) {
				result.Skipped++
				result.Reasons.Hidden++
				continue
			}
			filtered = append(filtered, p)
		}
		if len(filtered) == 0 {
			return "all_hidden"
		}
		items = filtered
	}
	c.servers = slices.DeleteFunc(c.servers, func(p *profile) bool { return p.Source == id })
	for _, p := range items {
		if prior := old[p.identity()]; prior != nil {
			if prior.alias != "" {
				p.rename(prior.alias)
			}
			p.Key = prior.Key
			p.Favorite = prior.Favorite
		} else {
			p.Key = token()
			result.Added++
		}
		p.Source = id
		c.servers = append(c.servers, p)
	}
	src.Count = len(items)
	src.clearRetry()
	src.Skipped = result.Skipped
	src.Reasons = result.Reasons
	src.Updated = time.Now().Unix()
	c.chooseFirst()
	return ""
}

func (c *catalog) update(action string, cmd command, items []*profile, running bool, result *change) string {
	switch action {
	case "favorite", "rename":
		p := c.server(cmd.ID)
		if p == nil {
			return "not_found"
		}
		copy := *p
		if action == "favorite" {
			if cmd.Favorite == nil {
				return "bad_request"
			}
			copy.Favorite = *cmd.Favorite
		} else {
			if cmd.Name == nil {
				return "bad_request"
			}
			name := strings.TrimSpace(*cmd.Name)
			if !copy.rename(name) {
				return "bad_name"
			}
		}
		c.servers[slices.Index(c.servers, p)] = &copy
	case "show-hidden":
		src := c.source(cmd.ID)
		if src == nil {
			return "not_found"
		}
		src.hidden = nil
		src.Hidden = 0
	case "hide":
		p := c.server(cmd.ID)
		if p == nil || p.Source == "" {
			return "not_found"
		}
		src := c.source(p.Source)
		if src == nil || src.Count <= 1 || p.Key == c.active {
			return "cannot_hide"
		}
		if len(src.hidden) >= maxServers {
			return "limit"
		}
		src.hidden = append(slices.Clone(src.hidden), p.marker())
		src.Hidden = len(src.hidden)
		src.Count--
		c.servers = slices.DeleteFunc(c.servers, func(q *profile) bool { return q == p })
	case "dns":
		if cmd.DNS == nil || !cmd.DNS.valid() {
			return "bad_dns"
		}
		c.dns = *cmd.DNS
		c.dns.Fallbacks = slices.Clone(cmd.DNS.Fallbacks)
	case "quic":
		if cmd.BlockQUIC == nil {
			return "bad_request"
		}
		c.blockQUIC = *cmd.BlockQUIC
	case "rules":
		return c.setPolicy(cmd)
	case "schedule":
		return c.setSchedule(cmd)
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
				items[0].Favorite = p.Favorite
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
		if id == "" {
			id = c.sources[len(c.sources)-1].Key
		}
		c.source(id).ProviderHours = cmd.providerHours
		if old != "" && c.active != old && running {
			return "active_changed"
		}
	case "select":
		if c.server(cmd.ID) == nil {
			return "not_found"
		}
		c.active = cmd.ID
		c.needsSelection = false
	case "remove", "clear", "unsubscribe":
		if action == "clear" {
			cmd.ID = c.active
		}
		if action == "unsubscribe" {
			if c.source(cmd.ID) == nil {
				return "not_found"
			}
			c.sources = slices.DeleteFunc(c.sources, func(s subscription) bool { return s.Key == cmd.ID })
			if len(c.sources) == 0 {
				c.schedule.Enabled = false
			}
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
	doc, code := m.fetchDocument(ctx, cmd.Link)
	cmd.providerHours = doc.hours
	return doc.text, code
}
