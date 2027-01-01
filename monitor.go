package main

import (
	"context"
	"net"
	"slices"
	"time"
)

type preferences struct {
	Recover bool `json:"recover"`
	Restore bool `json:"restore"`
	Auto    bool `json:"auto"`
}

type monitorStatus struct {
	Wanted     bool   `json:"wanted"`
	State      string `json:"state,omitempty"`
	Interval   int64  `json:"interval"`
	Restarts   int    `json:"restarts"`
	WANChanges int    `json:"wanChanges"`
	Switches   int    `json:"switches"`
	LastCheck  int64  `json:"lastCheck,omitempty"`
}

type monitor struct {
	monitorStatus
	failures, backoff, cursor int
	next                      time.Time
}

func (h *monitor) reset() {
	*h = monitor{monitorStatus: monitorStatus{Restarts: h.Restarts, Switches: h.Switches, WANChanges: h.WANChanges}}
}

func (m *manager) setOptions(ctx context.Context, o *preferences) string {
	if o == nil {
		return "bad_request"
	}
	if o.Auto && m.checkURL == "" {
		return "need_probe"
	}
	if o.Restore && m.store == nil {
		return "need_state"
	}
	if (o.Auto || o.Restore || o.Recover) && m.binary == "" {
		return "no_engine"
	}
	next := m.book.clone()
	next.options = *o
	next.resume = m.desired && o.Restore && next.active != ""
	return m.commit(ctx, next)
}

func (m *manager) saveIntent(on bool) string {
	resume := on && m.book.options.Restore
	if !m.intentDirty && m.book.resume == resume {
		return ""
	}
	m.book.resume = resume
	if m.store != nil && m.store(m.book) != nil {
		m.intentDirty = true
		return "intent_failed"
	}
	m.intentDirty = false
	if resume && m.guard.set(true) != nil {
		return "guard_failed"
	}
	return ""
}

// Keep automatic selection inside one provider. Manual entries form their own
// group. Profile order is stable, including when every candidate is offline.
func (c catalog) candidate(cursor int) (*profile, int) {
	active := c.server(c.active)
	if active == nil {
		return nil, 0
	}
	start := slices.Index(c.servers, active)
	var candidates []*profile
	for _, favorite := range []bool{true, false} {
		for i := 1; i < len(c.servers); i++ {
			other := c.servers[(start+i)%len(c.servers)]
			if other.Source == active.Source && other.Favorite == favorite {
				candidates = append(candidates, other)
			}
		}
	}
	if len(candidates) == 0 {
		return nil, 0
	}
	i := cursor % len(candidates)
	return candidates[i], i + 1
}

// Verify a standby in a separate loopback process. The current LAN routing
// and child stay in place until the trial completes a verified HTTPS request.
func trialServer(ctx context.Context, p *profile, binary, url string, systemCA bool) bool {
	l, err := net.Listen("tcp4", local(0))
	if err != nil {
		return false
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	trial := manager{book: catalog{active: p.Key, servers: []*profile{p}}, binary: binary, port: port, checkURL: url, systemCA: systemCA}
	defer trial.stop()
	if trial.start(ctx) != "" {
		return false
	}
	result, code := trial.diagnose(ctx)
	return code == "" && result == "https"
}

func (m *manager) watch(ctx context.Context) {
	m.mu.Lock()
	if m.book.resume && m.binary != "" && m.book.active != "" {
		m.desired = true
	}
	m.mu.Unlock()
	m.tick(ctx, true)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.tick(ctx, false)
		}
	}
}

func (m *manager) tick(ctx context.Context, boot bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || ctx.Err() != nil || !m.desired {
		return
	}
	m.refresh()
	h := &m.health
	auto := m.book.options.Auto && m.checkURL != ""
	now := time.Now()
	if m.child != nil && m.gate != nil && (m.book.options.Recover || auto) {
		if key, ok := wanKey(m.gate.status().LAN); ok && m.wan.changed(key) {
			// Old UDP streams can remain attached to a dead VLESS connection
			// even when fresh HTTPS checks succeed. Keep the LAN guard in place.
			m.stop()
			m.revision++
			h.reset()
			h.WANChanges++
		}
	}
	if m.child == nil {
		if !(boot || auto || m.book.options.Recover || m.book.resume && h.State == "retry") {
			return
		}
		if h.State != "retry" {
			h.next = time.Time{}
			h.failures = 0
		}
		if now.Before(h.next) {
			return
		}
		h.State = "retry"
		if code := m.start(ctx); code != "" {
			m.failure = code
			h.next = time.Now().Add(time.Second << min(h.backoff, 6))
			h.backoff = min(h.backoff+1, 6)
			return
		}
		m.failure = ""
		if !boot {
			h.Restarts++
		}
		h.next = time.Time{}
		h.State = "restored"
		m.revision++
	}
	if !auto || now.Before(h.next) {
		return
	}
	child, revision := m.child, m.revision
	probe := manager{port: m.port, child: child, checkURL: m.checkURL}
	h.State = "checking"
	// Network probes can take several seconds. Allow a manual disconnect
	// or selection to invalidate an outstanding result immediately.
	m.mu.Unlock()
	result, _ := probe.diagnose(ctx)
	m.mu.Lock()
	if m.closed || m.revision != revision || m.child != child || ctx.Err() != nil {
		return
	}
	h.LastCheck = time.Now().Unix()
	h.next = time.Now().Add(m.interval)
	if result == "https" {
		h.State = "healthy"
		h.failures, h.cursor, h.backoff = 0, 0, 0
		return
	}
	h.failures++
	h.State = "unreachable"
	h.next = time.Now().Add(min(m.interval, 10*time.Second))
	if h.failures < 2 {
		return
	}
	candidate, cursor := m.book.candidate(h.cursor)
	if candidate == nil {
		h.State = "no_alternate"
		return
	}
	h.cursor = cursor
	h.State = "trying"
	m.mu.Unlock()
	ok := trialServer(ctx, candidate, m.binary, m.checkURL, m.systemCA)
	m.mu.Lock()
	if m.closed || m.revision != revision || m.child != child || ctx.Err() != nil {
		return
	}
	h.State = "unreachable"
	h.next = time.Now().Add(min(m.interval, 10*time.Second))
	if !ok {
		return
	}
	m.refresh()
	if m.child != child {
		return
	}
	next := m.book.clone()
	next.active = candidate.Key
	if code := m.commit(ctx, next); code != "" {
		m.failure = code
		return
	}
	h.State = "switched"
	h.Switches++
	h.LastCheck = time.Now().Unix()
	h.next = time.Now().Add(m.interval)
}
