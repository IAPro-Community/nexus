package quota

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func claudeView(fiveHour, weekly, sonnet float64) QuotaView {
	reset := time.Now().Add(2 * time.Hour)
	window := func(kind, group string, remaining float64) model.UsageWindow {
		used := 100 - remaining
		return model.UsageWindow{Kind: kind, Group: group, UsedPercent: &used, RemainingPercent: &remaining, ResetTime: &reset}
	}
	return BuildQuotaView(model.UsageSnapshot{
		ProviderID: "claude", ProfileID: "work", Status: model.UsageLive,
		Source: model.SourceOfficialAPI, FetchedAt: time.Now(),
		Windows: []model.UsageWindow{window("5h", "", fiveHour), window("weekly", "", weekly), window("weekly", "sonnet", sonnet)},
	}, "", "Max")
}

func TestClaudeAccountWindowLimitsEveryModel(t *testing.T) {
	view := claudeView(0, 40, 95)
	if view.IsAvailable() {
		t.Fatal("an account with the 5h window used up accepts no model")
	}
	if got := view.AvailReasons.ExhaustedWindows; len(got) != 1 || got[0] != "5h" {
		t.Fatalf("exhausted windows = %v", got)
	}
	if remaining, ok := view.BestGroupRemaining(); !ok || remaining != 0 {
		t.Fatalf("remaining = %v, %v", remaining, ok)
	}
	eligibility := EvaluateEligibility(EligibilityInput{View: view, Authenticated: true, Health: "healthy"})
	if eligibility.Eligible {
		t.Fatalf("automatic choice took an exhausted account: %+v", eligibility)
	}
	if ModelGroupAvailable("claude", "claude-sonnet-4-5", view) {
		t.Fatal("Sonnet must not look available while the account window is used up")
	}
	insight := BuildInsight(view, InsightInput{Authenticated: true, Health: "healthy", Now: time.Now()})
	if insight.State == StateReady {
		t.Fatalf("insight = %s", insight.State)
	}
}

func TestClaudeExhaustedSonnetKeepsOtherModels(t *testing.T) {
	view := claudeView(70, 60, 0)
	if !view.IsAvailable() {
		t.Fatal("only the Sonnet limit is used up")
	}
	if remaining, _ := view.BestGroupRemaining(); remaining != 60 {
		t.Fatalf("remaining = %v, want the tightest account window", remaining)
	}
	if ModelGroupAvailable("claude", "claude-sonnet-4-5", view) {
		t.Fatal("Sonnet is used up")
	}
	if !ModelGroupAvailable("claude", "claude-haiku-4-5", view) {
		t.Fatal("the other models are not limited by Sonnet")
	}
	// What people read still lists each window once.
	if len(view.ModelGroups) != 2 || len(view.AllWindows()) != 3 {
		t.Fatalf("groups = %+v", view.ModelGroups)
	}
}
