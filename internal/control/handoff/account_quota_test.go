package handoff

import (
	"github.com/IAPro-Community/nexus/internal/core/model"
	"testing"
	"time"
)

func TestHandoffModelQuota(t *testing.T) {
	now := time.Now()
	zero, full := 0.0, 100.0
	snap := model.UsageSnapshot{ProviderID: "agy", ProfileID: "target", Status: model.UsageLive, Source: model.SourceOfficialAPI, FetchedAt: now,
		Windows: []model.UsageWindow{{Kind: "5h", Group: "gemini", RemainingPercent: &zero, UsedPercent: &full}, {Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: &full, UsedPercent: &zero}}}
	for _, tc := range []struct {
		name string
		ok   bool
	}{{"", true}, {"gemini-3-pro", false}, {"claude-sonnet-4-5", true}, {"unknown-model", false}} {
		if err := checkHandoffQuota("agy", "target", tc.name, snap, now); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if err := checkHandoffQuota("agy", "target", "claude-sonnet-4-5", snap, now.Add(24*time.Hour)); err == nil {
		t.Fatal("stale quota allowed")
	}
}
