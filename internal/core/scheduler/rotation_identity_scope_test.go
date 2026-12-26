package scheduler

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// TestCooldownOnOneAliasKeepsHealthyIdentity: aliases of distinct verified
// scopes are distinct identities. A cooldown recorded for one scope must be the
// reported reason for that candidate and must never remove the healthy identity
// from either selection path.
func TestCooldownOnOneAliasKeepsHealthyIdentity(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			cooling, coolingAcc := aliasProfileAccount("cooling", "first", 95, now)
			healthy, healthyAcc := aliasProfileAccount("healthy", "second", 40, now)
			selector.cooldown.RecordRateLimitForScope(cooling.AccountScope, time.Hour, nil, "synthetic")
			profiles := []model.Profile{cooling, healthy}
			accounts := map[string]model.AccountInfo{"cooling": coolingAcc, "healthy": healthyAcc}
			for i := range 2 {
				var result *SelectionResult
				var err error
				if balanced {
					result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
				} else {
					result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
				}
				if err != nil {
					t.Fatalf("selection %d: %v", i, err)
				}
				if result.SelectedProfile == nil || result.SelectedProfile.Name != "healthy" {
					t.Fatalf("selection %d: cooled identity must not remove the healthy one, got %+v", i, result.SelectedProfile)
				}
				for _, evaluation := range result.Evaluations {
					if evaluation.Profile.Name != "cooling" {
						continue
					}
					if evaluation.Eligible {
						t.Fatalf("selection %d: cooling candidate stayed eligible: %+v", i, evaluation)
					}
					if evaluation.RejectReasonCode != quota.ReasonCooldown {
						t.Fatalf("selection %d: cooldown must be the typed reject reason, got %q (%s)", i, evaluation.RejectReasonCode, evaluation.RejectReason)
					}
				}
			}
		})
	}
}

// TestBalancedEvaluationsExposeRankedSnapshot: when a candidate is forwarded to
// the SDK with a rewritten UNKNOWN snapshot, the evaluation must report that
// same observation, not the pre-rewrite reading. Otherwise Usage and
// Projection disagree and callers cannot tell why the account was refreshed.
func TestBalancedEvaluationsExposeRankedSnapshot(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	stale := codexLiveAccount("stale", model.UsageWindow{Kind: "weekly", RemainingPercent: floatPtr(85)})
	stale.Usage.FetchedAt = time.Now().Add(-time.Hour)
	fresh := codexLiveAccount("fresh", model.UsageWindow{Kind: "weekly", RemainingPercent: floatPtr(10)})
	profiles := []model.Profile{{Provider: "codex", Name: "stale"}, {Provider: "codex", Name: "fresh"}}
	accounts := map[string]model.AccountInfo{"stale": stale, "fresh": fresh}

	result, err := selector.SelectNextBalancedProfile(ctx, "codex", t.TempDir(), profiles, accounts, nil)
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if result.SelectedProfile == nil || result.SelectedProfile.Name != "fresh" {
		t.Fatalf("stale high quota must not be selected: %+v", result.SelectedProfile)
	}
	found := false
	for _, evaluation := range result.Evaluations {
		if evaluation.Profile.Name != "stale" {
			continue
		}
		found = true
		if evaluation.Eligible {
			t.Fatalf("stale candidate stayed eligible: %+v", evaluation)
		}
		if evaluation.Usage.Status != model.UsageUnknown || len(evaluation.Usage.Windows) != 0 {
			t.Fatalf("evaluation must expose the ranked snapshot: %+v", evaluation.Usage)
		}
		if !evaluation.NeedsRefresh {
			t.Fatalf("rewritten snapshot must request a refresh: %+v", evaluation)
		}
	}
	if !found {
		t.Fatal("stale candidate is missing from the evaluations")
	}
}

// TestCooledPrimaryDoesNotSuppressAuxiliaryIdentity: a cooldown is an access
// block, not capacity evidence. An account that still reads primary capacity
// but cannot be dispatched must not force the primary-only hierarchy and drop a
// healthy identity that has auxiliary capacity.
func TestCooledPrimaryDoesNotSuppressAuxiliaryIdentity(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			cooling, coolingAcc := aliasProfileAccount("cooling", "first", 90, now)
			healthy, healthyAcc := aliasProfileAccount("healthy", "second", 0, now)
			healthyAcc.Usage.Windows = append(healthyAcc.Usage.Windows,
				model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)})
			selector.cooldown.RecordRateLimitForScope(cooling.AccountScope, time.Hour, nil, "synthetic")
			profiles := []model.Profile{cooling, healthy}
			accounts := map[string]model.AccountInfo{"cooling": coolingAcc, "healthy": healthyAcc}

			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "healthy" {
				t.Fatalf("a cooled primary account must not hide the auxiliary identity: result=%+v err=%v", result, err)
			}
			if result.SelectedProfile.Name == "cooling" {
				t.Fatalf("a cooling account must never be selected: %+v", result.SelectedProfile)
			}
		})
	}
}

// TestBalancedHierarchyFollowsNewestIdentityReading: balanced rotation must
// decide the model-group hierarchy from the newest reading of the identity, not
// from a stale alias of the same account. A stale positive primary reading must
// not block the identity's current auxiliary-only reading from falling back.
func TestBalancedHierarchyFollowsNewestIdentityReading(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	now := time.Now()
	stalePrimary, staleAcc := aliasProfileAccount("stale-primary", "same", 80, now.Add(-2*time.Minute))
	freshAux, freshAcc := aliasProfileAccount("fresh-aux", "same", 0, now)
	freshAcc.Usage.Windows = append(freshAcc.Usage.Windows,
		model.UsageWindow{Kind: "claude_5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)})
	profiles := []model.Profile{stalePrimary, freshAux}
	accounts := map[string]model.AccountInfo{"stale-primary": staleAcc, "fresh-aux": freshAcc}

	result, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
	if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "fresh-aux" {
		t.Fatalf("newest identity reading must own the balanced hierarchy: result=%+v err=%v", result, err)
	}
	if !result.UsedAuxiliaryFallback {
		t.Fatal("expected the auxiliary fallback to be reported")
	}
}
