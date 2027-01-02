package agy

import (
	sdkagy "github.com/IAPro-Community/IAPro-SDK/providers/parsers/agy"
	"testing"
	"time"
)

func TestParseAgyResetTime(t *testing.T) {
	now := time.Date(2026, 12, 22, 12, 0, 30, 0, time.UTC)
	cases := map[string]time.Duration{
		"Refreshes in 137h 10m": 137*time.Hour + 10*time.Minute,
		"Refreshes in 45m":      45 * time.Minute,
		"Refreshes in 2d 3h":    51 * time.Hour,
	}
	for raw, left := range cases {
		got := sdkagy.ParseResetTime(raw, now)
		if got == nil || got.Sub(now.Add(left)).Abs() > time.Minute {
			t.Errorf("%q = %v", raw, got)
		}
	}
	exact := "2026-12-22T15:00:00Z"
	if got := sdkagy.ParseResetTime(exact, now); got == nil || got.Format(time.RFC3339) != exact {
		t.Errorf("timestamp = %v", got)
	}
	for _, raw := range []string{"", "Quota available", "2026-12-22T11:00:00Z", "Refreshes in 0m"} {
		if got := sdkagy.ParseResetTime(raw, now); got != nil {
			t.Errorf("%q must have no reset, got %v", raw, got)
		}
	}
}
