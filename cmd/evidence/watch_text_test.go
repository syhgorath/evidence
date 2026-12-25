package main

import (
	"testing"
	"time"

	"evidence/internal/watch"
)

func TestWatchStateText(t *testing.T) {
	cases := []struct {
		rec          bool
		el           time.Duration
		key          string
		st           watch.PRState
		panel, menuS string
	}{
		{false, 0, "", "", "● Hazır — Başla ya da içine tıklayın · Chrome › düğme", "Hazır  Chrome › düğme"},
		{true, 42 * time.Second, "", "", "● Kaydediliyor 0:42 · Chrome › düğme", "● 0:42  Chrome › düğme"},
		{true, time.Hour + 2*time.Minute + 3*time.Second, "PR #387", watch.StCIRunning, "● Takip 1:02:03 · PR #387 · CI sürüyor", "PR #387 · CI sürüyor · 1:02:03"},
		{true, 5 * time.Second, "PR #387", "", "● Takip 0:05 · PR #387", "PR #387 · 0:05"},
	}
	for _, c := range cases {
		p, m := watchStateText(c.rec, c.el, "Chrome › düğme", c.key, c.st)
		if p != c.panel || m != c.menuS {
			t.Errorf("%+v:\n panel %q\n menü  %q", c, p, m)
		}
	}
	if watchClock(12*time.Minute+5*time.Second) != "12:05" {
		t.Error(watchClock(12*time.Minute + 5*time.Second))
	}
}
