package tui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/IAPro-Community/nexus/internal/core/quota"
)

func windowResettingIn(remaining float64, d time.Duration, now time.Time) quota.Window {
	reset := now.Add(d)
	return quota.Window{Kind: "5h", Remaining: remaining, ResetTime: &reset}
}

func TestGroupResetsSoon(t *testing.T) {
	now := time.Now()
	cases := map[string]struct {
		windows []quota.Window
		want    bool
	}{
		"capacity and reset within the hour": {[]quota.Window{windowResettingIn(40, 20*time.Minute, now)}, true},
		"one soon window among others":       {[]quota.Window{windowResettingIn(90, 5*24*time.Hour, now), windowResettingIn(30, 10*time.Minute, now)}, true},
		"reset far away":                     {[]quota.Window{windowResettingIn(40, 3*time.Hour, now)}, false},
		"reset already passed":               {[]quota.Window{windowResettingIn(40, -time.Minute, now)}, false},
		"nothing left to spend":              {[]quota.Window{windowResettingIn(0, 10*time.Minute, now)}, false},
		"no reset time":                      {[]quota.Window{{Kind: "5h", Remaining: 40}}, false},
		"no windows":                         {nil, false},
	}
	for name, tc := range cases {
		if got := groupResetsSoon(tc.windows, now); got != tc.want {
			t.Errorf("%s: groupResetsSoon = %v, want %v", name, got, tc.want)
		}
	}
}

func TestUsageTablePreviewFlagsQuotaThatResetsSoon(t *testing.T) {
	m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{
		{Provider: "agy", Profile: "main", Windows: []UsageWindowCell{{Kind: "5h", Value: "40%", Percent: windowPct(40)}, {Kind: "weekly", Value: "73%", Percent: windowPct(73)}}, ResetsSoon: true},
	}})
	res, _ := m.Update(tea.WindowSizeMsg{Width: 140, Height: 30})
	m = res.(usageTableModel)
	if view := m.View(); !strings.Contains(view, "renova em menos de 1 h") {
		t.Fatalf("preview must flag quota that resets within the hour:\n%s", view)
	}

	m = newUnifiedUsageModel(UnifiedUsageOptions{Rows: []UsageTableRow{
		{Provider: "agy", Profile: "main", Windows: []UsageWindowCell{{Kind: "5h", Value: "40%", Percent: windowPct(40)}, {Kind: "weekly", Value: "73%", Percent: windowPct(73)}}},
	}})
	res, _ = m.Update(tea.WindowSizeMsg{Width: 140, Height: 30})
	if view := res.(usageTableModel).View(); strings.Contains(view, "renova em menos de 1 h") {
		t.Fatalf("no cue expected without a soon reset:\n%s", view)
	}
}
