package main

import (
	"context"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxFeed    = 512 << 10
	maxServers = 256
	maxSources = 16
)

// Only report counts. Never return the input line or a parameter value.
type skipReasons struct {
	Protocol  int `json:"protocol,omitempty"`
	Security  int `json:"security,omitempty"`
	Transport int `json:"transport,omitempty"`
	Options   int `json:"options,omitempty"`
	Invalid   int `json:"invalid,omitempty"`
	Duplicate int `json:"duplicate,omitempty"`
	Hidden    int `json:"hidden,omitempty"`
	Source    int `json:"source,omitempty"`
}

func (s *skipReasons) record(line, code string) {
	scheme, _, hasScheme := strings.Cut(line, "://")
	if hasScheme && !strings.EqualFold(scheme, "vless") {
		s.Protocol++
		return
	}
	switch code {
	case "tls_required", "invalid_reality":
		s.Security++
	case "unsupported_transport", "invalid_transport", "transport_flow", "transport_alpn", "transport_tls":
		s.Transport++
	case "unsupported":
		s.Options++
	default:
		s.Invalid++
	}
}

func (s skipReasons) valid(total int) bool {
	// Older catalogs store only the aggregate count.
	if total < 0 || total > 4096 {
		return false
	}
	if s == (skipReasons{}) {
		return true
	}
	for _, n := range []int{s.Protocol, s.Security, s.Transport, s.Options, s.Invalid, s.Duplicate, s.Hidden, s.Source} {
		if n < 0 || n > total {
			return false
		}
		total -= n
	}
	return total == 0
}

// A feed can list several protocols. Only validated VLESS links enter the
// catalog. A failed or empty refresh must never erase the last usable list.
func parseFeed(input string) ([]*profile, change, string) {
	if len(input) > maxFeed {
		return nil, change{}, "limit"
	}
	text := strings.TrimSpace(strings.TrimPrefix(input, "\ufeff"))
	if !strings.Contains(text, "://") {
		text = strings.Join(strings.Fields(text), "")
		var blob []byte
		for _, codec := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
			if data, err := codec.Strict().DecodeString(text); err == nil {
				blob = data
				break
			}
		}
		if len(blob) == 0 || !utf8.Valid(blob) {
			return nil, change{}, "invalid_feed"
		}
		text = strings.TrimSpace(strings.TrimPrefix(string(blob), "\ufeff"))
	}
	if !utf8.ValidString(text) || strings.Count(text, "\n") > 2048 {
		return nil, change{}, "limit"
	}
	seen := map[connection]bool{}
	var list []*profile
	var result change
	why := "invalid_feed"
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		p, code := parseLink(line)
		if code != "" {
			result.Skipped++
			result.Reasons.record(line, code)
			if strings.HasPrefix(strings.ToLower(line), "vless://") {
				why = code
			}
			continue
		}
		if seen[p.identity()] {
			result.Skipped++
			result.Reasons.Duplicate++
			continue
		}
		if len(list) >= maxServers {
			return nil, change{}, "limit"
		}
		seen[p.identity()] = true
		list = append(list, p)
	}
	if len(list) == 0 {
		return nil, result, why
	}
	return list, result, ""
}

// Protect the router's own services. Resolve once per connection and dial
// the accepted numeric address, leaving TLS verification on the original name.
var specialNets = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"), netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"), netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"), netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

func publicIP(a netip.Addr) bool {
	a = a.Unmap()
	if a.Zone() != "" || !a.IsGlobalUnicast() || a.IsPrivate() {
		return false
	}
	if a.Is6() && a.As16()[0]&0xe0 != 0x20 {
		return false
	}
	for _, prefix := range specialNets {
		if prefix.Contains(a) {
			return false
		}
	}
	return true
}

func feedURL(raw string) (*url.URL, bool) {
	if len(raw) > 4096 || strings.Contains(raw, "#") {
		return nil, false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || !hostOK(u.Hostname()) || strings.HasSuffix(u.Host, ":") {
		return nil, false
	}
	if u.Port() != "" {
		p, err := strconv.Atoi(u.Port())
		if err != nil || p < 1 || p > 65535 {
			return nil, false
		}
	}
	host := strings.ToLower(u.Hostname())
	if a, err := netip.ParseAddr(host); err == nil {
		if !publicIP(a) {
			return nil, false
		}
	} else if !strings.Contains(host, ".") || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".internal") || strings.HasSuffix(host, ".home.arpa") {
		return nil, false
	}
	return u, true
}

func publicDial(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if !publicIP(ip) {
			return nil, errors.New("non-public endpoint")
		}
	}
	dialer := net.Dialer{Timeout: 2500 * time.Millisecond}
	for _, ip := range ips {
		if c, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.Unmap().String(), port)); err == nil {
			return c, nil
		}
	}
	return nil, errors.New("unavailable")
}

type feedDocument struct {
	text  string
	hours int
}

func (m *manager) fetchDocument(ctx context.Context, raw string) (feedDocument, string) {
	if m.fetch != nil {
		return m.fetch(ctx, raw)
	}
	tr := &http.Transport{DialContext: publicDial, MaxResponseHeaderBytes: 32768, DisableKeepAlives: true, TLSHandshakeTimeout: 5 * time.Second}
	defer tr.CloseIdleConnections()
	return readFeed(ctx, raw, tr)
}

func readFeed(ctx context.Context, raw string, transport http.RoundTripper) (feedDocument, string) {
	if _, ok := feedURL(raw); !ok {
		return feedDocument{}, "invalid_url"
	}
	client := &http.Client{Timeout: 10 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return feedDocument{}, "invalid_url"
	}
	req.Header.Set("Accept", "text/plain, application/octet-stream")
	req.Header.Set("User-Agent", "Bloom/next")
	resp, err := client.Do(req)
	if err != nil {
		return feedDocument{}, "feed_unavailable"
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return feedDocument{}, "feed_unavailable"
	}
	if resp.ContentLength > maxFeed {
		return feedDocument{}, "limit"
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxFeed+1))
	if err != nil {
		return feedDocument{}, "feed_unavailable"
	}
	if len(data) > maxFeed {
		return feedDocument{}, "limit"
	}
	hours, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Profile-Update-Interval")))
	if err != nil || hours < 1 || hours > 168 {
		hours = 0
	}
	return feedDocument{text: string(data), hours: hours}, ""
}
