package main

import (
	"context"
	"time"
)

// Schedule changes are explicit. Import and restore retain interval preferences
// but never grant a new installation permission to contact a provider.
type feedSchedule struct {
	Enabled bool `json:"enabled"`
	Hours   int  `json:"hours"`
}

func validHours(n int) bool {
	switch n {
	case 1, 3, 6, 12, 24:
		return true
	}
	return false
}

func validOverride(n int) bool { return n == -1 || n == 0 || validHours(n) }

func (s feedSchedule) defaults() feedSchedule {
	if s.Hours == 0 {
		s.Hours = 12
	}
	return s
}

func (s subscription) nextTime(plan feedSchedule) int64 {
	if !plan.Enabled || s.RefreshHours == -1 {
		return 0
	}
	hours := s.RefreshHours
	if hours == 0 {
		hours = s.ProviderHours
	}
	if hours == 0 {
		hours = plan.defaults().Hours
	}
	return max(s.retryAfter, s.Updated+int64(hours)*3600)
}

func (c *catalog) setSchedule(cmd command) string {
	if cmd.Schedule == nil || !validHours(cmd.Schedule.Hours) || len(c.sources) == 0 || len(cmd.Intervals) != len(c.sources) {
		return "bad_schedule"
	}
	if cmd.Schedule.Enabled && !cmd.Confirm {
		return "confirm_schedule"
	}
	for _, src := range c.sources {
		value, ok := cmd.Intervals[src.Key]
		if !ok || !validOverride(value) {
			return "bad_schedule"
		}
	}
	for i := range c.sources {
		src := &c.sources[i]
		src.RefreshHours = cmd.Intervals[src.Key]
		src.clearRetry()
	}
	c.schedule = *cmd.Schedule
	return ""
}

func (s *subscription) clearRetry() {
	s.LastError = ""
	s.FailedReasons = skipReasons{}
	s.retryAfter = 0
	s.attempts = 0
}

func (s *subscription) retry(now time.Time, code string) {
	// Back off without replacing or repeatedly rewriting the last valid catalog.
	s.attempts = min(s.attempts+1, 3)
	s.LastError = code
	s.retryAfter = now.Add(15 * time.Minute << (s.attempts - 1)).Unix()
}

func (c catalog) due(now time.Time) string {
	var first int64
	id := ""
	for _, src := range c.sources {
		at := src.nextTime(c.schedule)
		if at > 0 && at <= now.Unix() && (first == 0 || at < first) {
			id, first = src.Key, at
		}
	}
	return id
}

// One request at a time for manual and scheduled refreshes together. Network
// I/O never holds the engine mutex and cannot delay a user disconnect.
func (m *manager) refreshDue(ctx context.Context, now time.Time) {
	if !m.feedLock.TryLock() {
		return
	}
	defer m.feedLock.Unlock()
	m.mu.Lock()
	id := m.book.due(now)
	if m.closed || ctx.Err() != nil || id == "" {
		m.mu.Unlock()
		return
	}
	cmd := command{ID: id, Link: m.book.source(id).url}
	request, cancel := context.WithCancel(ctx)
	defer cancel()
	m.refreshing, m.stopFeed = id, cancel
	m.mu.Unlock()

	doc, code := m.fetchDocument(request, cmd.Link)
	var items []*profile
	delta := change{}
	if code == "" {
		items, delta, code = parseFeed(doc.text)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshing, m.stopFeed = "", nil
	src := m.book.source(id)
	if request.Err() != nil || m.closed || src == nil || src.url != cmd.Link || src.nextTime(m.book.schedule) == 0 {
		return
	}
	if code == "" {
		next := m.book.clone()
		cmd.providerHours = doc.hours
		// Background work cannot replace the selection, even while disconnected.
		code = next.update("refresh", cmd, items, true, &delta)
		if code == "" {
			next.source(id).Updated = now.Unix()
			code = m.commit(request, next)
		}
	}
	if code != "" {
		src := m.book.source(id)
		src.retry(now, code)
		src.FailedReasons = delta.Reasons
	}
}

func (m *manager) watchFeeds(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	m.runFeedTicks(ctx, ticker.C)
}

func (m *manager) runFeedTicks(ctx context.Context, ticks <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case now, open := <-ticks:
			if !open {
				return
			}
			m.refreshDue(ctx, now)
		}
	}
}
