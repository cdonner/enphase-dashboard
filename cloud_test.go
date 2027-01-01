package main

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestCloudRetryBackoff(t *testing.T) {
	c := NewCloud(NewServer(Config{DataDir: t.TempDir()}))
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.Local)
	for i, want := range []time.Duration{10, 20, 40, 80, 160, 240, 240} {
		c.syncDone(errors.New("down"), now)
		want *= time.Minute
		if c.syncDue(now.Add(want-2*time.Minute)) || !c.syncDue(now.Add(want-time.Second)) {
			t.Errorf("failure %d: retry at %v, want after %v", i+1, c.retryAt.Sub(now), want)
		}
	}
	c.syncDone(nil, now)
	if !c.syncDue(now) || c.err != nil {
		t.Error("a successful sync should clear the wait and the error")
	}
	c.syncDone(errors.New("down"), now)
	if got := c.retryAt.Sub(now); got != 10*time.Minute {
		t.Errorf("wait after a success = %v, want 10m", got)
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCloudMonthlyCap(t *testing.T) {
	s := NewServer(Config{DataDir: t.TempDir()})
	now := time.Now()
	s.writeJSON(cloudUsageFile, cloudUsage{Month: now.Format("2006-01"), Calls: cloudMonthlyCap - 1}, 0o644)
	sent := 0
	c := s.cloud
	c.load()
	c.cfg = cloudConfig{APIKey: "k", ClientID: "i", ClientSecret: "s", AccessToken: "a", RefreshToken: "r",
		AccessExpiresAt: nowMs() + time.Hour.Milliseconds()}
	c.client.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
		sent++
		return &http.Response{StatusCode: 500, Body: io.NopCloser(strings.NewReader("{}"))}, nil
	})
	var v any
	c.get("/systems", &v) // the last allowed call; failed ones count too
	c.lastCall = time.Time{}
	if err := c.get("/systems", &v); err == nil || !strings.Contains(err.Error(), "paused") {
		t.Errorf("call over the cap: err = %v", err)
	}
	if sent != 1 {
		t.Errorf("%d requests sent, want 1", sent)
	}

	// The count survives a restart and starts over in a new month.
	c2 := NewCloud(s)
	c2.load()
	if got := c2.callsIn(now); got != cloudMonthlyCap {
		t.Errorf("count after restart = %d, want %d", got, cloudMonthlyCap)
	}
	if err := c2.countCall(now.AddDate(0, 2, 0)); err != nil || c2.usage.Calls != 1 {
		t.Errorf("new month: err = %v, calls = %d; want 1", err, c2.usage.Calls)
	}
}
