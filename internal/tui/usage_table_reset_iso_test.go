package tui

import (
	"testing"
	"time"
)

func TestCompactResetDescAtConvertsISOTimestampsToTimeLeft(t *testing.T) {
	now := time.Date(2026, 12, 2, 15, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"2026-12-02T21:39:59Z":     "6h 40m",
		"2026-12-07T15:59:59Z":     "121h",
		"2026-12-02T15:30:00Z":     "30m",
		"2026-12-02T14:00:00Z":     "agora",
		"Quota available":          "disponível",
		"Refreshes in 4h 42m":      "4h 42m",
		"":                         "?",
		"resets Dec 9 on 10:00 AM": "Dec 9 10:00 AM",
	}
	for in, want := range cases {
		if got := compactResetDescAt(in, now); got != want {
			t.Errorf("compactResetDescAt(%q) = %q, want %q", in, got, want)
		}
	}
}
