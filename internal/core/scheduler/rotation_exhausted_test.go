package scheduler

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestBalancedAllExhaustedReportsNextReset(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	next := time.Now().Add(30 * time.Minute).UTC().Truncate(time.Second)
	later := next.Add(time.Hour)
	profiles := []model.Profile{{Provider: "codex", Name: "a"}, {Provider: "codex", Name: "b"}}
	accounts := map[string]model.AccountInfo{
		"a": codexLiveAccount("a", model.UsageWindow{Kind: "5h", RemainingPercent: floatPtr(0), ResetTime: &next}),
		"b": codexLiveAccount("b", model.UsageWindow{Kind: "5h", RemainingPercent: floatPtr(0), ResetTime: &later}),
	}
	result, err := selector.SelectNextBalancedProfile(ctx, "codex", t.TempDir(), profiles, accounts, nil)
	if err == nil || result == nil || result.SelectedProfile != nil {
		t.Fatalf("exhausted accounts must fail closed: result=%+v err=%v", result, err)
	}
	if !strings.Contains(err.Error(), next.Format(time.RFC3339)) && !strings.Contains(result.Reason, next.Format(time.RFC3339)) {
		t.Fatalf("failure must include next known reset %s: result=%+v err=%v", next.Format(time.RFC3339), result, err)
	}
}

func TestBalancedStaleLeaderIsRefreshedNotSelected(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{{Provider: "codex", Name: "stale"}, {Provider: "codex", Name: "fresh"}}
	stale := codexLiveAccount("stale", model.UsageWindow{Kind: "5h", RemainingPercent: floatPtr(85)})
	stale.Usage.FetchedAt = time.Now().Add(-time.Hour)
	fresh := codexLiveAccount("fresh", model.UsageWindow{Kind: "5h", RemainingPercent: floatPtr(10)})
	result, err := selector.SelectNextBalancedProfile(ctx, "codex", t.TempDir(), profiles, map[string]model.AccountInfo{"stale": stale, "fresh": fresh}, nil)
	if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "fresh" {
		t.Fatalf("stale high quota must not outrank fresh quota: result=%+v err=%v", result, err)
	}
	found := false
	for _, scope := range result.NeedsRefresh {
		if scope.ProfileID == "stale" {
			found = true
		}
	}
	if !found {
		t.Fatalf("stale high quota must request refresh: %+v", result.NeedsRefresh)
	}
}
