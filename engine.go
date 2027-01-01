package main

import (
	"bytes"
	"context"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// All transitions are serialized. Failed connections never enable a direct fallback.
type manager struct {
	mu          sync.Mutex
	binary      string
	port        int
	checkURL    string
	systemCA    bool
	book        catalog
	gate        *router
	guard       *startupGuard
	updates     *updater
	store       func(catalog) error
	feedLock    sync.Mutex
	fetch       func(context.Context, string) (feedDocument, string)
	refreshing  string
	stopFeed    context.CancelFunc
	child       *process
	failure     string
	closed      bool
	desired     bool
	intentDirty bool
	interval    time.Duration
	health      monitor
	wan         wanWatch
	revision    uint64
}

type process struct {
	relay *dnsRelay
	cmd   *exec.Cmd
	done  chan struct{}
	since time.Time
}

type status struct {
	Schedule       feedSchedule   `json:"schedule"`
	Region         string         `json:"region"`
	VPNList        []string       `json:"vpnList"`
	RegionDate     string         `json:"regionDate"`
	Importable     bool           `json:"importable"`
	NeedsSelection bool           `json:"needsSelection,omitempty"`
	BlockQUIC      bool           `json:"blockQUIC"`
	Version        string         `json:"version"`
	Updates        updateStatus   `json:"updates"`
	Rules          []route        `json:"rules"`
	Options        preferences    `json:"options"`
	Monitor        monitorStatus  `json:"monitor"`
	Locale         string         `json:"locale,omitempty"`
	Profile        *endpoint      `json:"profile"`
	Servers        []endpoint     `json:"servers"`
	Sources        []sourceInfo   `json:"sources"`
	Changed        *change        `json:"changed,omitempty"`
	Gateway        *gatewayStatus `json:"gateway,omitempty"`
	Persistent     bool           `json:"persistent"`
	Engine         bool           `json:"engine"`
	Proxy          string         `json:"proxy"`
	Running        bool           `json:"running"`
	Uptime         int64          `json:"uptime"`
	Failure        string         `json:"failure,omitempty"`
	ProbeHost      string         `json:"probeHost,omitempty"`
	Diagnostic     string         `json:"diagnostic,omitempty"`
}

func local(port int) string { return net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) }

func socksReady(address string) bool {
	conn, err := net.DialTimeout("tcp4", address, 220*time.Millisecond)
	if err != nil {
		return false
	}
	defer conn.Close()
	if conn.SetDeadline(time.Now().Add(300*time.Millisecond)) != nil {
		return false
	}
	if _, err = conn.Write([]byte{5, 1, 0}); err != nil {
		return false
	}
	var reply [2]byte
	_, err = io.ReadFull(conn, reply[:])
	return err == nil && reply == [2]byte{5, 0}
}

func (m *manager) refresh() {
	if m.child == nil {
		return
	}
	select {
	case <-m.child.done:
		m.child = nil
		m.failure = "exited"
	default:
	}
}

func (m *manager) state() status {
	m.refresh()
	s := status{Engine: m.binary != "", Proxy: local(m.port), Running: m.child != nil, Failure: m.failure}
	s.Version = version()
	s.Importable = m.book.importable()
	s.Updates = m.updates.state()
	m.book.public(&s)
	for i := range s.Sources {
		s.Sources[i].Refreshing = m.refreshing == s.Sources[i].Key
	}
	s.Monitor = m.health.monitorStatus
	s.Monitor.Wanted = m.desired
	s.Monitor.Interval = int64(m.interval / time.Second)
	s.Persistent = m.store != nil
	if m.gate != nil {
		s.Gateway = m.gate.status()
		if s.Gateway.RouteError {
			s.Failure = "route_unverified"
		}
		settings := m.dnsSettings()
		s.Gateway.DNS = settings.Primary
		s.Gateway.Fallbacks = slices.Clone(settings.Fallbacks)
		s.Gateway.Parallel = settings.Parallel
		if m.child != nil && m.child.relay != nil {
			s.Gateway.LastDNS = m.child.relay.lastReply()
		}
		if m.guard != nil {
			s.Gateway.BootGuard = true
			s.Gateway.Armed = m.guard.active && !m.guard.failed
			s.Gateway.GuardError = m.guard.failed
		}
	}
	if m.child != nil {
		s.Uptime = int64(time.Since(m.child.since) / time.Second)
	}
	if m.checkURL != "" {
		u, _ := url.Parse(m.checkURL)
		s.ProbeHost = u.Hostname()
	}
	return s
}

func (m *manager) stop() {
	if c := m.child; c != nil {
		// This is the exact child handle we created. Never find a process by port or name.
		_ = c.cmd.Process.Kill()
		<-c.done
		m.child = nil
	}
	m.failure = ""
}

func (m *manager) shutdown() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	m.stop()
	if m.book.resume && m.guard.set(true) != nil {
		log.Print("Startup guard failed. Keeping existing LAN rules.")
	} else if m.gate != nil && m.gate.disable() != nil {
		log.Print("LAN firewall cleanup failed. Check Bloom rules before restarting.")
	}
	m.book = catalog{}
}

func (m *manager) start(ctx context.Context) string {
	if m.child != nil {
		return m.checkLAN(ctx)
	}
	selected := m.book.server(m.book.active)
	if selected == nil {
		return "no_profile"
	}
	if m.binary == "" {
		return "no_engine"
	}
	if m.book.resume && m.guard != nil && (!m.guard.active || m.guard.failed) && m.guard.set(true) != nil {
		return "guard_failed"
	}
	probe, err := net.Listen("tcp4", local(m.port))
	if err != nil {
		return "busy_port"
	}
	var extra []object
	var relay *dnsRelay
	if m.gate != nil {
		if err := m.gate.enable(ctx); err != nil {
			probe.Close()
			if m.gate.status().Pending {
				return "cleanup_failed"
			}
			if err == errDNSFence {
				return "dns_fence_failed"
			}
			return "route_failed"
		}
		if code := m.checkLAN(ctx); code != "" {
			probe.Close()
			return code
		}
		// Once the rules are live, even an unsuccessful Xray launch must
		// keep them until an explicit disconnect or a normal shutdown.
		settings := m.dnsSettings()
		extra = m.gate.inbounds(settings)
		if len(settings.Fallbacks) > 0 {
			relay, err = openRelay(m.gate.dnsAddress(), m.port, settings)
			if err != nil {
				probe.Close()
				return "dns_failed"
			}
		}
	}
	data, err := selected.configWithRules(m.port, m.systemCA, m.book, extra...)
	probe.Close()
	if err != nil {
		relay.close()
		return "engine_failed"
	}
	cmd := exec.Command(m.binary, "run", "-format", "json", "-c", "stdin:")
	cmd.Stdin = bytes.NewReader(data)
	// Keep service credentials and unrelated Xray config variables out of the child.
	cmd.Env = []string{}
	for _, key := range []string{"SystemRoot", "WINDIR", "SSL_CERT_DIR", "SSL_CERT_FILE"} {
		if v := os.Getenv(key); v != "" {
			cmd.Env = append(cmd.Env, key+"="+v)
		}
	}
	prepareChild(cmd)
	if cmd.Start() != nil {
		relay.close()
		return "engine_failed"
	}
	c := &process{cmd: cmd, done: make(chan struct{}), since: time.Now(), relay: relay}
	m.child = c
	go func() { _ = cmd.Wait(); relay.close(); close(c.done) }()
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	tick := time.NewTicker(60 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-c.done:
			m.child = nil
			return "engine_failed"
		case <-ctx.Done():
			m.stop()
			return "cancelled"
		case <-timeout.C:
			m.stop()
			return "engine_timeout"
		case <-tick.C:
			if socksReady(local(m.port)) {
				m.refresh()
				if m.child == nil {
					return "engine_failed"
				}
				if m.gate != nil {
					key, _ := wanKey(m.gate.status().LAN)
					m.wan = wanWatch{current: key}
					if relay != nil {
						relay.serve()
					}
				}
				return ""
			}
		}
	}
}

// A local handshake alone says nothing about reachability of the remote server.
func (m *manager) diagnose(ctx context.Context) (string, string) {
	if m.child == nil {
		return "", "not_running"
	}
	if !socksReady(local(m.port)) {
		return "", "local_failed"
	}
	if m.checkURL == "" {
		return "local", ""
	}
	transport := &http.Transport{
		Proxy:             http.ProxyURL(&url.URL{Scheme: "socks5", Host: local(m.port)}),
		DisableKeepAlives: true,
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Timeout: 6 * time.Second, Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.checkURL, nil)
	if err != nil {
		return "", "probe_failed"
	}
	res, err := client.Do(req)
	if err != nil {
		return "", "probe_failed"
	}
	res.Body.Close()
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", "probe_failed"
	}
	return "https", ""
}

func validProbe(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || !hostOK(u.Hostname()) ||
		strings.ContainsAny(raw, "?#") || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if u.Port() == "" {
		return true
	}
	port, err := strconv.Atoi(u.Port())
	return err == nil && port > 0 && port <= 65535
}

func (m *manager) commit(ctx context.Context, next catalog) string {
	prev := m.book
	dnsChange := !prev.dns.equal(next.dns)
	policyChange := !slices.Equal(prev.rules, next.rules) || prev.region != next.region || !slices.Equal(prev.vpnList, next.vpnList) || prev.blockQUIC != next.blockQUIC || dnsChange
	switching := m.child != nil && (prev.active != next.active || policyChange && m.gate != nil)
	m.book = next
	var code string
	if switching {
		// Keep the same LAN firewall in place for the entire handover.
		m.stop()
		code = m.start(ctx)
		if code == "" && m.checkURL != "" {
			_, code = m.diagnose(ctx)
		}
	}
	if code == "" && m.store != nil && m.store(next) != nil {
		code = "storage_failed"
	}
	if code != "" {
		m.book = prev
		if switching {
			m.stop()
			if cause := m.start(context.Background()); cause != "" {
				m.failure = cause
				return "restore_failed"
			}
			if dnsChange {
				return "dns_failed"
			}
			if policyChange {
				return "rules_failed"
			}
			return "switch_failed"
		}
		return code
	}
	m.revision++
	m.intentDirty = false
	if prev.active != next.active || policyChange || prev.options != next.options {
		m.health.reset()
	}
	if next.active == "" {
		m.desired = false
	}
	if m.child != nil || !m.desired {
		m.failure = ""
	}
	if prev.resume != next.resume && m.guard.set(next.resume) != nil {
		m.failure = "guard_failed"
		return m.failure
	}
	return ""
}

func (m *manager) action(ctx context.Context, action, link string) (status, string) {
	return m.execute(ctx, action, command{Link: link})
}

func (m *manager) execute(ctx context.Context, action string, cmd command) (status, string) {
	var items []*profile
	var code, outcome string
	var delta change
	switch action {
	case "profile", "replace":
		p, err := parseLink(cmd.Link)
		if err != "" {
			return status{}, err
		}
		items = []*profile{p}
	case "import", "subscribe", "refresh":
		content := cmd.Link
		if action != "import" {
			if !m.feedLock.TryLock() {
				return status{}, "feed_busy"
			}
			defer m.feedLock.Unlock()
			content, code = m.download(ctx, action, &cmd)
			if code != "" {
				return status{}, code
			}
		}
		items, delta, code = parseFeed(content)
		if code != "" {
			return status{Changed: &delta}, code
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || ctx.Err() != nil {
		return status{}, "cancelled"
	}
	m.refresh()
	switch action {
	case "reconnect":
		if !m.desired {
			return status{}, "not_running"
		}
		m.stop()
		m.revision++
		m.health.reset()
		code = m.start(ctx)
		if code == "" {
			m.health.Restarts++
			m.health.State = "restored"
		}
		m.failure = code
	case "connect":
		code = m.start(ctx)
		if code == "" {
			m.desired = true
			m.health.reset()
			m.revision++
			code = m.saveIntent(true)
		}
		m.failure = code
	case "disconnect":
		m.desired = false
		m.revision++
		m.health.reset()
		code = m.saveIntent(false)
		m.stop()
		m.failure = code
		if m.gate != nil && m.gate.disable() != nil {
			code = "cleanup_failed"
			m.failure = code
		} else if m.guard.set(false) != nil {
			code = "guard_failed"
			m.failure = code
		}
	case "diagnose":
		if code = m.checkLAN(ctx); code == "" {
			outcome, code = m.diagnose(ctx)
		}
	case "options":
		code = m.setOptions(ctx, cmd.Options)
	case "state":
	default:
		if (action == "dns" || action == "quic") && m.gate == nil {
			return status{}, "bad_dns"
		}
		next := m.book.clone()
		locked := m.child != nil || m.desired && (m.book.options.Recover || m.book.options.Auto)
		code = next.update(action, cmd, items, locked, &delta)
		if code == "" {
			code = m.commit(ctx, next)
			if code == "" && m.stopFeed != nil && (action == "schedule" || action == "unsubscribe" && m.refreshing == cmd.ID) {
				m.stopFeed()
			}
		}
	}
	s := m.state()
	s.Diagnostic = outcome
	if items != nil {
		s.Changed = &delta
	}
	return s, code
}
