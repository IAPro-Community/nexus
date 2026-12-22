package nexus

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

func viewWithRemaining(remaining float64, at time.Time) quota.QuotaView {
	return quota.BuildQuotaView(model.UsageSnapshot{
		ProviderID: "claude", ProfileID: "a", Status: model.UsageLive, FetchedAt: at,
		Windows: []model.UsageWindow{{Kind: "5h", RemainingPercent: &remaining}},
	}, "", "")
}

func TestPreventiveSwitchingHasSeparateOptIn(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.AutomaticFallback = true
	cfg.PreventiveSwitching = false
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if preventiveSwitchingEnabled() {
		t.Fatal("automatic_fallback must not authorize preventive switching")
	}
	if _, _, err := NewContinuityController(&Nexus{}).ContinueRuntime(context.Background(), "missing", ContinuityApproachingLimit); err == nil || !strings.Contains(err.Error(), "preventive account switching is disabled") {
		t.Fatalf("preventive handoff without its own consent returned %v", err)
	}

	cfg.AutomaticFallback = false
	cfg.PreventiveSwitching = true
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if !preventiveSwitchingEnabled() || automaticContinuityEnabled() {
		t.Fatal("preventive consent must remain independent of automatic fallback")
	}
	if _, _, err := NewContinuityController(&Nexus{}).ContinueRuntime(context.Background(), "missing", ContinuityApproachingLimit); err == nil || strings.Contains(err.Error(), "preventive account switching is disabled") {
		t.Fatalf("explicit preventive consent was not accepted independently: %v", err)
	}
}

func TestQuotaApproachingLimit(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		remaining float64
		age       time.Duration
		want      bool
	}{
		{remaining: 11, want: false},
		{remaining: 10, want: true},
		{remaining: 4, want: true},
		{remaining: 4, age: time.Hour, want: false},
	} {
		view := viewWithRemaining(tc.remaining, now.Add(-tc.age))
		if got := quotaApproachingLimit(view, 90, now); got != tc.want {
			t.Errorf("remaining=%v age=%v: got %v, want %v", tc.remaining, tc.age, got, tc.want)
		}
	}
}

func TestContinuityHistoryExpiresWithTheQuotaWindow(t *testing.T) {
	now := time.Now()
	session := registry.RuntimeSession{Labels: map[string]string{
		"nexus.continuity_hops":         "3",
		"nexus.continuity_excluded":     "claude:a",
		"nexus.continuity_window_start": now.Add(-time.Hour).UTC().Format(time.RFC3339),
	}}
	if got := continuityHopCount(continuityWithinWindow(session, now)); got != 3 {
		t.Fatalf("hops inside the window=%d, want 3", got)
	}
	later := continuityWithinWindow(session, now.Add(5*time.Hour))
	if got := continuityHopCount(later); got != 0 || later.Labels["nexus.continuity_excluded"] != "" {
		t.Fatalf("history after the window=%d %q, want cleared", got, later.Labels["nexus.continuity_excluded"])
	}
	if session.Labels["nexus.continuity_hops"] != "3" {
		t.Fatal("the source labels must not be modified in place")
	}
}

func TestPreventiveSwitchWaitsForASafeMoment(t *testing.T) {
	now := time.Now()
	idle := func() bool { return true }
	base := registry.RuntimeSession{State: registry.StateRunning, Labels: map[string]string{}}
	if err := preventiveSwitchAllowed(base, idle, now); err != nil {
		t.Fatalf("an idle session must be switchable: %v", err)
	}
	for name, session := range map[string]registry.RuntimeSession{
		"approval pending": {State: registry.StateApproval},
		"text being typed": {State: registry.StateRunning, Labels: map[string]string{registry.LabelInputDraft: "true"}},
		"switched just now": {State: registry.StateRunning, Labels: map[string]string{
			"nexus.continuity_switched_at": now.Add(-time.Minute).UTC().Format(time.RFC3339),
		}},
	} {
		if preventiveSwitchAllowed(session, idle, now) == nil {
			t.Errorf("%s: switch must wait", name)
		}
	}
	if preventiveSwitchAllowed(base, func() bool { return false }, now) == nil {
		t.Error("a working agent must not be switched")
	}
}

func TestQuotaApproachingLimitUsesTheTightestWindow(t *testing.T) {
	now := time.Now()
	short, weekly := 80.0, 8.0
	view := quota.BuildQuotaView(model.UsageSnapshot{
		ProviderID: "claude", ProfileID: "a", Status: model.UsageLive, FetchedAt: now,
		Windows: []model.UsageWindow{{Kind: "5h", RemainingPercent: &short}, {Kind: "weekly", RemainingPercent: &weekly}},
	}, "", "")
	if !quotaApproachingLimit(view, 90, now) {
		t.Fatal("a nearly spent weekly window must trigger the switch")
	}
}

func TestAccountsWithMarginRequiresHeadroomAboveTheThreshold(t *testing.T) {
	now := time.Now()
	account := func(profile string, remaining float64) ProviderAccount {
		v := viewWithRemaining(remaining, now)
		return ProviderAccount{Provider: "claude", Profile: profile, QuotaView: &v}
	}
	got := accountsWithMargin([]ProviderAccount{
		account("below", 19),
		account("edge", 20),
		account("clear", 80),
		{Provider: "claude", Profile: "unknown", QuotaView: nil},
	}, 90)
	if len(got) != 2 || got[0].Profile != "edge" || got[1].Profile != "clear" {
		t.Fatalf("margin filter = %+v, want edge and clear only", got)
	}
}
