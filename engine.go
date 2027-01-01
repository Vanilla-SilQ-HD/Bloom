package main

import (
	"bytes"
	"context"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// All transitions are serialized. A failed connection never starts a direct outbound.
type manager struct {
	mu       sync.Mutex
	binary   string
	port     int
	checkURL string
	systemCA bool
	selected *profile
	child    *process
	failure  string
	closed   bool
}

type process struct {
	cmd   *exec.Cmd
	done  chan struct{}
	since time.Time
}

type status struct {
	Profile    *endpoint `json:"profile"`
	Engine     bool      `json:"engine"`
	Proxy      string    `json:"proxy"`
	Running    bool      `json:"running"`
	Uptime     int64     `json:"uptime"`
	Failure    string    `json:"failure,omitempty"`
	ProbeHost  string    `json:"probeHost,omitempty"`
	Diagnostic string    `json:"diagnostic,omitempty"`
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
	if m.selected != nil {
		v := m.selected.endpoint
		s.Profile = &v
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
	m.selected = nil
}

func (m *manager) start(ctx context.Context) string {
	if m.child != nil {
		return ""
	}
	if m.selected == nil {
		return "no_profile"
	}
	if m.binary == "" {
		return "no_engine"
	}
	probe, err := net.Listen("tcp4", local(m.port))
	if err != nil {
		return "busy_port"
	}
	data, err := m.selected.config(m.port, m.systemCA)
	probe.Close()
	if err != nil {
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
		return "engine_failed"
	}
	c := &process{cmd: cmd, done: make(chan struct{}), since: time.Now()}
	m.child = c
	go func() { _ = cmd.Wait(); close(c.done) }()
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

func (m *manager) action(ctx context.Context, action, link string) (status, string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || ctx.Err() != nil {
		return status{}, "cancelled"
	}
	m.refresh()
	var outcome, code string
	switch action {
	case "profile", "clear":
		if m.child != nil {
			return m.state(), "running"
		}
		var p *profile
		if action == "profile" {
			p, code = parseLink(link)
			if code != "" {
				return m.state(), code
			}
		}
		m.selected = p
		m.failure = ""
	case "connect":
		code = m.start(ctx)
		m.failure = code
	case "disconnect":
		m.stop()
	case "diagnose":
		outcome, code = m.diagnose(ctx)
	case "state":
	default:
		return status{}, "unknown"
	}
	s := m.state()
	s.Diagnostic = outcome
	return s, code
}
