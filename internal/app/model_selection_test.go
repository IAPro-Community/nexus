package app

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

func TestLaunchRespectsRequestedModelQuota(t *testing.T) {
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
		name           string
		opts           launcher.LaunchOptions
		balanced, want bool
	}{
		{"explicit model rejects exhausted group", launcher.LaunchOptions{Model: "gemini-2.5-pro"}, false, false},
		{"argument model rejects exhausted group", launcher.LaunchOptions{Args: []string{"--model", "gemini-2.5-pro"}}, true, false},
		{"auxiliary model remains usable", launcher.LaunchOptions{Model: "claude-sonnet"}, false, true},
		{"auxiliary model balanced remains usable", launcher.LaunchOptions{Args: []string{"--model=claude-sonnet"}}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selector := scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), cooldown.NewTracker())
			l := &stubLauncher{busy: map[string]bool{}}
			_, _, err := launchWithBusyFailover(context.Background(), l, selector, "agy", "", t.TempDir(), "", profiles, accounts, tc.opts, &bytes.Buffer{}, false, tc.balanced)
			if tc.want && (err != nil || len(l.launched) != 1) {
				t.Fatalf("expected one launch: err=%v launched=%v", err, l.launched)
			}
			if !tc.want && (err == nil || len(l.launched) != 0) {
				t.Fatalf("exhausted model launched: err=%v launched=%v", err, l.launched)
			}
		})
	}
}
