package fallback

import (
	"context"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

func TestFallbackRespectsRequestedModelQuota(t *testing.T) {
	data := t.TempDir()
	for _, key := range []string{"NEXUS_DATA_DIR", "AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, data)
	}
	zero, available := 0.0, 80.0
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "target", AccountID: "synthetic", IdentityVersion: "1"}
	snap := model.UsageSnapshot{ProviderID: "agy", ProfileID: "target", AccountScope: scope, Status: model.UsageLive, Source: model.SourceCLIOutput, FetchedAt: time.Now(), Windows: []model.UsageWindow{
		{Kind: "5h", Group: "gemini", RemainingPercent: &zero},
		{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: &available},
	}}
	profiles := []model.Profile{{Provider: "agy", Name: "target", AccountScope: scope}}
	accounts := map[string]model.AccountInfo{"target": {Authenticated: true, Health: model.HealthHealthy, AccountScope: scope, Usage: snap}}
	for _, tc := range []struct {
		modelName      string
		balanced, want bool
	}{{"gemini-2.5-pro", false, false}, {"gemini-2.5-pro", true, false}, {"claude-sonnet", false, true}, {"claude-sonnet", true, true}} {
		t.Run(tc.modelName+map[bool]string{true: "/balanced", false: "/automatic"}[tc.balanced], func(t *testing.T) {
			tracker := cooldown.NewTracker()
			exec := NewExecutor(scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), tracker), tracker)
			calls := 0
			err := exec.RunWithFallbackStrategy(context.Background(), "agy", t.TempDir(), "", profiles, accounts, false, tc.balanced, func(model.Profile) (model.Failure, error) { calls++; return model.Failure{}, nil }, scheduler.SelectionRequirements{Model: tc.modelName})
			if tc.want && (err != nil || calls != 1) {
				t.Fatalf("expected one launch: err=%v calls=%d", err, calls)
			}
			if !tc.want && (err == nil || calls != 0) {
				t.Fatalf("exhausted model launched: err=%v calls=%d", err, calls)
			}
		})
	}
}
