package nexus

import (
	"context"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

func TestContinuityRejectsAvailableAccountWithoutQuotaEvidence(t *testing.T) {
	source := registry.RuntimeSession{ProviderID: "codex", ProfileID: "source"}
	accounts := []ProviderAccount{{ID: "codex:target", Provider: "codex", Profile: "target", Authenticated: true, Available: true, Health: "healthy"}}
	if target, ok := selectContinuityTarget(source, accounts, true); ok {
		t.Fatalf("unmeasured capacity must not authorize automatic continuity: %+v", target)
	}
}

func TestContinuityAndLaunchEligibilityParity(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	for _, tc := range []struct {
		name, provider, kind, group string
		remaining                   float64
		want                        bool
	}{
		{"codex weekly", "codex", "weekly", "claude_gpt", 80, true},
		{"codex exhausted", "codex", "weekly", "claude_gpt", 0, false},
		{"agy five hour", "agy", "5h", "gemini", 80, true},
		{"agy weekly only", "agy", "weekly", "gemini", 80, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			scope := model.AccountScope{ProviderID: tc.provider, ProfileID: "target", AccountID: "synthetic", IdentityVersion: "1"}
			snapshot := model.UsageSnapshot{ProviderID: tc.provider, ProfileID: "target", AccountScope: scope, Status: model.UsageLive, Source: model.SourceOfficialAPI, FetchedAt: time.Now(), Windows: []model.UsageWindow{{Kind: tc.kind, Group: tc.group, RemainingPercent: &tc.remaining}}}
			view := quota.BuildQuotaView(snapshot, "", "")
			account := model.AccountInfo{Authenticated: true, Health: model.HealthHealthy, AccountScope: scope, Usage: snapshot}
			profiles := []model.Profile{{Provider: tc.provider, Name: "target", AccountScope: scope}}
			selector := scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), cooldown.NewTracker())
			automatic, _ := selector.SelectBestProfile(context.Background(), tc.provider, t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil)
			balanced, _ := selector.SelectNextBalancedProfile(context.Background(), tc.provider, t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil)
			target := ProviderAccount{ID: tc.provider + ":target", Provider: tc.provider, Profile: "target", Authenticated: true, Available: view.Available, Health: "healthy", Scope: scope, QuotaView: &view}
			_, continuation := selectContinuityTarget(registry.RuntimeSession{ProviderID: tc.provider, ProfileID: "source"}, []ProviderAccount{target}, true)
			autoOK := automatic != nil && automatic.SelectedProfile != nil
			balancedOK := balanced != nil && balanced.SelectedProfile != nil
			if autoOK != tc.want || balancedOK != tc.want || continuation != tc.want {
				t.Fatalf("eligibility mismatch: automatic=%t balanced=%t continuity=%t want=%t", autoOK, balancedOK, continuation, tc.want)
			}
		})
	}
}

func TestContinuityRespectsOriginalModelGroup(t *testing.T) {
	zero, available := 0.0, 80.0
	snapshot := model.UsageSnapshot{ProviderID: "agy", ProfileID: "target", Status: model.UsageLive, Source: model.SourceCLIOutput, FetchedAt: time.Now(), Windows: []model.UsageWindow{
		{Kind: "5h", Group: "gemini", RemainingPercent: &zero},
		{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: &available},
	}}
	view := quota.BuildQuotaView(snapshot, "", "")
	account := ProviderAccount{ID: "agy:target", Provider: "agy", Profile: "target", Authenticated: true, Available: view.Available, Health: "healthy", QuotaView: &view}
	source := registry.RuntimeSession{ProviderID: "agy", ProfileID: "source", Model: "gemini-2.5-pro"}
	if target, ok := selectContinuityTarget(source, []ProviderAccount{account}, true); ok {
		t.Fatalf("available Claude quota must not resume an exhausted Gemini model: %+v", target)
	}
	source.Model = "claude-sonnet"
	if _, ok := selectContinuityTarget(source, []ProviderAccount{account}, true); !ok {
		t.Fatal("the measured Claude group should remain eligible for its own model")
	}
}

func TestContinuityAndLaunchRejectUnknownQuotaSource(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	remaining := 80.0
	scope := model.AccountScope{ProviderID: "codex", ProfileID: "target", AccountID: "synthetic", IdentityVersion: "1"}
	snapshot := model.UsageSnapshot{ProviderID: "codex", ProfileID: "target", AccountScope: scope, Status: model.UsageLive, Source: model.SourceNone, FetchedAt: time.Now(), Windows: []model.UsageWindow{{Kind: "weekly", Group: "claude_gpt", RemainingPercent: &remaining}}}
	view := quota.BuildQuotaView(snapshot, "", "")
	account := model.AccountInfo{Authenticated: true, Health: model.HealthHealthy, AccountScope: scope, Usage: snapshot}
	profiles := []model.Profile{{Provider: "codex", Name: "target", AccountScope: scope}}
	selector := scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), cooldown.NewTracker())
	automatic, _ := selector.SelectBestProfile(context.Background(), "codex", t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil)
	balanced, _ := selector.SelectNextBalancedProfile(context.Background(), "codex", t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil)
	target := ProviderAccount{ID: "codex:target", Provider: "codex", Profile: "target", Authenticated: true, Available: view.Available, Health: "healthy", Scope: scope, QuotaView: &view}
	_, continuity := selectContinuityTarget(registry.RuntimeSession{ProviderID: "codex", ProfileID: "source"}, []ProviderAccount{target}, true)
	if (automatic != nil && automatic.SelectedProfile != nil) || (balanced != nil && balanced.SelectedProfile != nil) || continuity {
		t.Fatalf("missing source authorized selection: automatic=%+v balanced=%+v continuity=%t", automatic, balanced, continuity)
	}
}

func TestContinuityAndLaunchEligibilityParityForModel(t *testing.T) {
	root := t.TempDir()
	for _, key := range []string{"NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	zero, available := 0.0, 80.0
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "target", AccountID: "synthetic", IdentityVersion: "1"}
	snapshot := model.UsageSnapshot{ProviderID: "agy", ProfileID: "target", AccountScope: scope, Status: model.UsageLive, Source: model.SourceCLIOutput, FetchedAt: time.Now(), Windows: []model.UsageWindow{
		{Kind: "5h", Group: "gemini", RemainingPercent: &zero},
		{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: &available},
	}}
	view := quota.BuildQuotaView(snapshot, "", "")
	account := model.AccountInfo{Authenticated: true, Health: model.HealthHealthy, AccountScope: scope, Usage: snapshot}
	profiles := []model.Profile{{Provider: "agy", Name: "target", AccountScope: scope}}
	selector := scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), cooldown.NewTracker())
	requirements := scheduler.SelectionRequirements{Model: "gemini-2.5-pro"}
	automatic, _ := selector.SelectBestProfile(context.Background(), "agy", t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil, requirements)
	balanced, _ := selector.SelectNextBalancedProfile(context.Background(), "agy", t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil, requirements)
	target := ProviderAccount{ID: "agy:target", Provider: "agy", Profile: "target", Authenticated: true, Available: view.Available, Health: "healthy", Scope: scope, QuotaView: &view}
	_, continuity := selectContinuityTarget(registry.RuntimeSession{ProviderID: "agy", ProfileID: "source", Model: "gemini-2.5-pro"}, []ProviderAccount{target}, true)
	autoOK := automatic != nil && automatic.SelectedProfile != nil
	balancedOK := balanced != nil && balanced.SelectedProfile != nil
	if autoOK || balancedOK || continuity {
		t.Fatalf("Gemini model has no capacity: automatic=%t balanced=%t continuity=%t", autoOK, balancedOK, continuity)
	}
	requirements.Model = "claude-sonnet"
	automatic, _ = selector.SelectBestProfile(context.Background(), "agy", t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil, requirements)
	balanced, _ = selector.SelectNextBalancedProfile(context.Background(), "agy", t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil, requirements)
	_, continuity = selectContinuityTarget(registry.RuntimeSession{ProviderID: "agy", ProfileID: "source", Model: "claude-sonnet"}, []ProviderAccount{target}, true)
	if automatic == nil || automatic.SelectedProfile == nil || balanced == nil || balanced.SelectedProfile == nil || !continuity {
		t.Fatalf("measured Claude group must remain usable: automatic=%+v balanced=%+v continuity=%t", automatic, balanced, continuity)
	}
}
