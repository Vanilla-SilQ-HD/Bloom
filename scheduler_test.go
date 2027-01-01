package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestProviderInterval(t *testing.T) {
	for header, want := range map[string]int{"": 0, "0": 0, "6": 6, " 12 ": 12, "72": 72, "168": 168, "169": 0, "3h": 0, "-1": 0} {
		doc, code := readFeed(t.Context(), sampleURL, roundTrip(func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: 200, Header: http.Header{"Profile-Update-Interval": []string{header}}, Body: io.NopCloser(strings.NewReader(sample))}, nil
		}))
		if code != "" || doc.hours != want || doc.text != sample {
			t.Fatal(header, want, code)
		}
	}
}

func TestSchedule(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	var calls int
	text := sample + "\n" + realLink
	failure := ""
	m := &manager{fetch: func(ctx context.Context, url string) (feedDocument, string) {
		if url != sampleURL {
			t.Fatal("wrong feed")
		}
		calls++
		return feedDocument{text: text, hours: 6}, failure
	}}
	run := exerciseCatalog(t, m)
	state := run("subscribe", "", sampleURL, "")
	id := state.Sources[0].Key
	now = time.Unix(state.Sources[0].Updated, 0)
	if state.Schedule.Enabled || state.Schedule.Hours != 12 || state.Sources[0].ProviderHours != 6 {
		t.Fatal("default schedule")
	}
	m.refreshDue(t.Context(), now.Add(24*time.Hour))
	if calls != 1 {
		t.Fatal("unapproved request")
	}
	plan := command{Schedule: &feedSchedule{Enabled: true, Hours: 12}, Intervals: map[string]int{id: 0}}
	set := func(want string) status {
		t.Helper()
		s, code := m.execute(t.Context(), "schedule", plan)
		if code != want {
			t.Fatalf("schedule got %q want %q", code, want)
		}
		return s
	}
	set("confirm_schedule")
	plan.Confirm = true
	plan.Intervals[id] = 2
	set("bad_schedule")
	plan.Intervals[id] = 0
	plan.Schedule.Hours = 0
	set("bad_schedule")
	plan.Schedule.Hours = 12
	plan.Intervals["missing"] = 0
	set("bad_schedule")
	delete(plan.Intervals, "missing")
	state = set("")
	if state.Sources[0].NextRefresh != now.Add(6*time.Hour).Unix() {
		t.Fatal("provider hint ignored")
	}
	plan.Intervals[id] = -1
	if set("").Sources[0].NextRefresh != 0 {
		t.Fatal("manual feed scheduled")
	}
	plan.Intervals[id] = 1
	state = set("")
	if state.Sources[0].NextRefresh != now.Add(time.Hour).Unix() {
		t.Fatal("override ignored")
	}
	active := state.Profile.Key
	stamp := state.Sources[0].Updated
	tick := func(offset time.Duration) status {
		t.Helper()
		ticks := make(chan time.Time, 1)
		ticks <- now.Add(offset)
		close(ticks)
		m.runFeedTicks(t.Context(), ticks)
		return m.state()
	}
	tick(time.Hour - time.Second)
	if calls != 1 {
		t.Fatal("early fetch")
	}
	failure = "feed_unavailable"
	failed := tick(time.Hour)
	if failed.Sources[0].LastError != failure || failed.Sources[0].NextRefresh != now.Add(75*time.Minute).Unix() || calls != 2 {
		t.Fatal("first retry")
	}
	tick(74 * time.Minute)
	if calls != 2 {
		t.Fatal("retried too soon")
	}
	failure = ""
	text = realLink
	failed = tick(75 * time.Minute)
	if failed.Sources[0].LastError != "active_changed" || failed.Sources[0].Updated != stamp || failed.Profile.Key != active || len(failed.Servers) != 2 {
		t.Fatal("selected profile changed in background")
	}
	text = "bad"
	failed = tick(105 * time.Minute)
	if failed.Sources[0].LastError != "invalid_feed" || failed.Sources[0].NextRefresh != now.Add(165*time.Minute).Unix() {
		t.Fatal("invalid feed replaced valid one")
	}
	text = strings.Replace(sample, "Paris", "New", 1)
	m.store = func(catalog) error { return errState }
	failed = tick(165 * time.Minute)
	if failed.Sources[0].LastError != "storage_failed" || len(failed.Servers) != 2 || failed.Profile.Name != "Paris" {
		t.Fatal("failed save changed the live catalog")
	}
	m.store = nil
	updated := tick(225 * time.Minute)
	if updated.Profile.Name != "New" || updated.Profile.Key != active || len(updated.Servers) != 1 || updated.Sources[0].LastError != "" || updated.Sources[0].NextRefresh != now.Add(285*time.Minute).Unix() {
		t.Fatal("no recovery after retry")
	}
	restored, err := m.book.snapshot().restore()
	if err != nil || !restored.schedule.Enabled || restored.sources[0].RefreshHours != 1 || restored.sources[0].ProviderHours != 6 {
		t.Fatal("schedule lost at restart", err)
	}
	archive, err := sealBackup(m.book, "test schedule backup")
	if err != nil {
		t.Fatal(err)
	}
	restored, err = openBackup(archive, "test schedule backup")
	if err != nil || restored.schedule.Enabled || restored.sources[0].RefreshHours != 1 || restored.due(now.Add(48*time.Hour)) != "" {
		t.Fatal("backup restore granted network access")
	}
}

func TestScheduleCancellation(t *testing.T) {
	for _, action := range []string{"schedule", "unsubscribe", "shutdown"} {
		t.Run(action, func(t *testing.T) {
			m := &manager{fetch: func(context.Context, string) (feedDocument, string) { return feedDocument{text: sample}, "" }}
			initial := exerciseCatalog(t, m)("subscribe", "", sampleURL, "")
			id := initial.Sources[0].Key
			plan := command{Schedule: &feedSchedule{Enabled: true, Hours: 1}, Intervals: map[string]int{id: 0}, Confirm: true}
			if _, code := m.execute(t.Context(), "schedule", plan); code != "" {
				t.Fatal(code)
			}
			started, done := make(chan struct{}), make(chan struct{})
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			m.fetch = func(req context.Context, _ string) (feedDocument, string) {
				close(started)
				<-req.Done()
				return feedDocument{text: strings.Replace(sample, "Paris", "Late", 1)}, ""
			}
			go func() { defer close(done); m.refreshDue(ctx, time.Now().Add(2*time.Hour)) }()
			select {
			case <-started:
			case <-ctx.Done():
				t.Fatal("never started")
			}
			status, code := m.execute(ctx, "state", command{})
			if code != "" || !status.Sources[0].Refreshing {
				t.Fatal("dashboard lock held during download")
			}
			if _, code = m.execute(ctx, "refresh", command{ID: id}); code != "feed_busy" {
				t.Fatal("overlapping refresh")
			}
			if action == "shutdown" {
				cancel()
			} else {
				plan.ID = id
				plan.Schedule.Enabled = false
				if _, code = m.execute(ctx, action, plan); code != "" {
					t.Fatal(code)
				}
			}
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("download still running")
			}
			state := m.state()
			if action == "unsubscribe" {
				if len(state.Sources) != 0 || state.Schedule.Enabled {
					t.Fatal("deleted source returned")
				}
			} else if state.Profile.Name != "Paris" || state.Sources[0].Refreshing || state.Sources[0].LastError != "" {
				t.Fatal("stale response changed the subscription")
			}
		})
	}
}

func TestScheduleOrdering(t *testing.T) {
	now := time.Unix(100000, 0)
	c := catalog{schedule: feedSchedule{Enabled: true, Hours: 3}, sources: []subscription{
		{sourceInfo: sourceInfo{Key: "manual", RefreshHours: -1}},
		{sourceInfo: sourceInfo{Key: "recent", Updated: 30000}},
		{sourceInfo: sourceInfo{Key: "overdue", Updated: 10000}},
	}}
	if c.due(now) != "overdue" {
		t.Fatal("order")
	}
	c.sources[2].retry(now, "retry")
	if c.due(now) != "recent" {
		t.Fatal("retry starved other provider")
	}
}
