package scheduler

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestAutomaticSelectorsRejectExhaustedLastResort(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{{Provider: "agy", Name: "account-a"}}
	accounts := map[string]model.AccountInfo{"account-a": agyLiveAccount("account-a",
		model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0)},
	)}
	for _, tc := range []struct {
		name string
		run  func() (*SelectionResult, error)
	}{
		{"automatic", func() (*SelectionResult, error) {
			return selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
		}},
		{"balanced", func() (*SelectionResult, error) {
			return selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.run()
			if err == nil || (result != nil && result.SelectedProfile != nil) {
				t.Fatalf("exhausted account selected: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestAutomaticSelectionRejectsUnmeasuredPreferredProfile(t *testing.T) {
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			selector.cfg.Defaults[provider] = "work"
			profiles := []model.Profile{{Provider: provider, Name: "work"}}
			accounts := map[string]model.AccountInfo{
				"work": {Authenticated: true, Health: model.HealthHealthy,
					Usage: model.UsageSnapshot{ProviderID: provider, ProfileID: "work", Status: model.UsageUnknown}},
			}
			result, err := selector.SelectBestProfile(ctx, provider, t.TempDir(), profiles, accounts, nil)
			if err == nil || (result != nil && result.SelectedProfile != nil) {
				t.Fatalf("unmeasured automatic selection must not launch: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestAutomaticSelectionDoesNotLaunchLoginSuggestion(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{{Provider: "codex", Name: "work"}}
	accounts := map[string]model.AccountInfo{
		"work": {Authenticated: false, Health: model.HealthAuthRequired},
	}
	result, err := selector.SelectBestProfile(ctx, "codex", t.TempDir(), profiles, accounts, nil)
	if err == nil || (result != nil && result.SelectedProfile != nil) {
		t.Fatalf("login suggestion must not be an automatic launch: result=%+v err=%v", result, err)
	}
}

func TestModelEligibilityPreservesNeedsRefreshForMissingGroup(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "account-a", AccountID: "synthetic", IdentityVersion: "1"}
	profiles := []model.Profile{{Provider: "agy", Name: "account-a", AccountScope: scope}}
	account := agyLiveAccount("account-a", model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)})
	account.AccountScope = scope
	account.Usage.AccountScope = scope
	accounts := map[string]model.AccountInfo{"account-a": account}
	requirements := SelectionRequirements{Model: "gemini-2.5-pro"}
	for _, tc := range []struct {
		name string
		run  func() (*SelectionResult, error)
	}{
		{"automatic", func() (*SelectionResult, error) {
			return selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil, requirements)
		}},
		{"balanced", func() (*SelectionResult, error) {
			return selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil, requirements)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.run()
			if err == nil || result == nil || result.SelectedProfile != nil || len(result.NeedsRefresh) != 1 || result.NeedsRefresh[0].Key() != scope.Key() {
				t.Fatalf("missing model group must request refresh without selecting: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestModelRankingUsesRequestedGroup(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{{Provider: "agy", Name: "primary"}, {Provider: "agy", Name: "target"}}
	accounts := map[string]model.AccountInfo{
		"primary": agyLiveAccount("primary", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(90)}, model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(1)}),
		"target":  agyLiveAccount("target", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0)}, model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)}),
	}
	req := SelectionRequirements{Model: "claude-sonnet"}
	for _, tc := range []struct {
		name string
		run  func() (*SelectionResult, error)
	}{
		{"automatic", func() (*SelectionResult, error) {
			return selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil, req)
		}},
		{"balanced", func() (*SelectionResult, error) {
			return selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil, req)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.run()
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "target" {
				t.Fatalf("expected model capacity 80%% over 1%%: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestBalancedModelSelectionRefreshesStaleExhaustion(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "target", AccountID: "synthetic", IdentityVersion: "1"}
	profiles := []model.Profile{{Provider: "agy", Name: "target", AccountScope: scope}}
	account := agyLiveAccount("target", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0)}, model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)})
	account.AccountScope = scope
	account.Usage.AccountScope = scope
	account.Usage.FetchedAt = time.Now().Add(-time.Hour)
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, map[string]model.AccountInfo{"target": account}, nil, SelectionRequirements{Model: "gemini-2.5-pro"})
	if err == nil || result == nil || result.SelectedProfile != nil || len(result.NeedsRefresh) != 1 || result.NeedsRefresh[0].Key() != scope.Key() {
		t.Fatalf("stale zero must request refresh without selecting: result=%+v err=%v", result, err)
	}
}

func TestModelSelectionRefreshesRolledOverWindow(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "target", AccountID: "synthetic", IdentityVersion: "1"}
	profiles := []model.Profile{{Provider: "agy", Name: "target", AccountScope: scope}}
	past, future := time.Now().Add(-time.Minute), time.Now().Add(time.Hour)
	account := agyLiveAccount("target",
		model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(0), ResetTime: &future},
		model.UsageWindow{Kind: "weekly", Group: "gemini", RemainingPercent: floatPtr(0), ResetTime: &past},
		model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80), ResetTime: &future},
	)
	account.AccountScope = scope
	account.Usage.AccountScope = scope
	accounts := map[string]model.AccountInfo{"target": account}
	req := SelectionRequirements{Model: "gemini-2.5-pro"}
	for _, tc := range []struct {
		name string
		run  func() (*SelectionResult, error)
	}{
		{"automatic", func() (*SelectionResult, error) {
			return selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil, req)
		}},
		{"balanced", func() (*SelectionResult, error) {
			return selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil, req)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.run()
			if err == nil || result == nil || result.SelectedProfile != nil || len(result.NeedsRefresh) != 1 || result.NeedsRefresh[0].Key() != scope.Key() {
				t.Fatalf("rolled-over quota must request refresh without selecting: result=%+v err=%v", result, err)
			}
		})
	}
}
