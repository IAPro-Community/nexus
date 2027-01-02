package scheduler

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestFreshExhaustionBlocksOlderPositiveAlias(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			a, exhausted := aliasProfileAccount("a", "same", 0, now)
			alias, oldPositive := aliasProfileAccount("alias", "same", 80, now.Add(-time.Minute))
			b, positive := aliasProfileAccount("b", "other", 60, now)
			profiles := []model.Profile{a, alias, b}
			accounts := map[string]model.AccountInfo{"a": exhausted, "alias": oldPositive, "b": positive}
			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "b" {
				t.Fatalf("newer exhaustion must block older alias: result=%+v err=%v", result, err)
			}
			oldPositive.Usage.FetchedAt = now.Add(time.Second)
			accounts["alias"] = oldPositive
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "alias" {
				t.Fatalf("newer positive observation must supersede older exhaustion: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestEqualTimestampExhaustionDoesNotOverrideBoundPositiveAlias(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	workspace := t.TempDir()
	if err := config.BindWorkspace(workspace, "agy", "bound"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	bound, positive := aliasProfileAccount("bound", "same", 80, now)
	exhausted, blocked := aliasProfileAccount("exhausted", "same", 0, now)
	rival, other := aliasProfileAccount("rival", "other", 60, now)

	result, err := selector.SelectBestProfile(ctx, "agy", workspace,
		[]model.Profile{bound, exhausted, rival},
		map[string]model.AccountInfo{"bound": positive, "exhausted": blocked, "rival": other}, nil)
	if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "bound" {
		t.Fatalf("equal-timestamp exhaustion must not demote the effective bound positive alias: result=%+v err=%v", result, err)
	}
	foundBound := false
	for _, evaluation := range result.Evaluations {
		if evaluation.Profile.Name == "bound" && evaluation.Eligible && evaluation.Bound {
			foundBound = true
		}
	}
	if !foundBound {
		t.Fatalf("selected positive alias disappeared from evaluations: %+v", result.Evaluations)
	}
}

func TestNewerAliasExhaustionOverridesWorkspaceBinding(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	workspace := t.TempDir()
	if err := config.BindWorkspace(workspace, "agy", "bound"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	bound, boundPositive := aliasProfileAccount("bound", "same", 80, now.Add(-time.Second))
	drained, measuredExhaustion := aliasProfileAccount("drained", "same", 0, now)
	rival, other := aliasProfileAccount("rival", "other", 60, now)

	result, err := selector.SelectBestProfile(ctx, "agy", workspace,
		[]model.Profile{bound, drained, rival},
		map[string]model.AccountInfo{"bound": boundPositive, "drained": measuredExhaustion, "rival": other}, nil)
	if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "rival" {
		t.Fatalf("newer measured exhaustion must override the older binding: result=%+v err=%v", result, err)
	}
	for _, evaluation := range result.Evaluations {
		if evaluation.Profile.Name == "bound" && evaluation.Eligible {
			t.Fatalf("the older bound alias must not remain eligible: %+v", result.Evaluations)
		}
	}
}

func TestAliasUnknownCannotEraseNewerExhaustion(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			a, exhausted := aliasProfileAccount("a", "same", 0, now)
			b, unknown := aliasProfileAccount("b", "same", 80, now.Add(time.Second))
			unknown.Usage.Status = model.UsageUnknown
			c, stalePositive := aliasProfileAccount("c", "same", 80, now.Add(-time.Minute))
			d, other := aliasProfileAccount("d", "other", 60, now)
			profiles := []model.Profile{a, b, c, d}
			accounts := map[string]model.AccountInfo{"a": exhausted, "b": unknown, "c": stalePositive, "d": other}
			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "d" {
				t.Fatalf("unknown alias must not erase measured exhaustion: result=%+v err=%v", result, err)
			}
			foundRefresh := false
			for _, scope := range result.NeedsRefresh {
				if scope.ProfileID == "b" {
					foundRefresh = true
				}
			}
			if !foundRefresh {
				t.Fatalf("unknown alias must remain refreshable: %+v", result.NeedsRefresh)
			}
		})
	}
}

func TestAliasFreshPrimaryExhaustionStillAllowsAuxiliary(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			a, current := aliasProfileAccount("a", "same", 0, now)
			alias, old := aliasProfileAccount("alias", "same", 80, now.Add(-time.Minute))
			current.Usage.Windows = append(current.Usage.Windows, model.UsageWindow{Kind: "5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)})
			old.Usage.Windows = append(old.Usage.Windows, model.UsageWindow{Kind: "5h", Group: "claude_gpt", RemainingPercent: floatPtr(80)})
			profiles := []model.Profile{a, alias}
			accounts := map[string]model.AccountInfo{"a": current, "alias": old}
			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "a" {
				t.Fatalf("recent auxiliary capacity must remain selectable: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestAliasNewerRecoveryBeatsOldBoundObservation(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			workspace := t.TempDir()
			if err := config.BindWorkspace(workspace, "agy", "bound"); err != nil {
				t.Fatal(err)
			}
			now := time.Now()
			a, exhausted := aliasProfileAccount("a", "same", 0, now)
			bound, oldPositive := aliasProfileAccount("bound", "same", 80, now.Add(-time.Minute))
			recovered, newPositive := aliasProfileAccount("recovered", "same", 80, now.Add(time.Second))
			profiles := []model.Profile{a, bound, recovered}
			accounts := map[string]model.AccountInfo{"a": exhausted, "bound": oldPositive, "recovered": newPositive}
			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", workspace, profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", workspace, profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "recovered" {
				t.Fatalf("recovery newer than exhaustion must beat obsolete bound alias: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestFreshRateLimitBlocksOlderPositiveAlias(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			a, limited := aliasProfileAccount("a", "same", 80, now)
			limited.Usage.Status = model.UsageRateLimited
			alias, old := aliasProfileAccount("alias", "same", 95, now.Add(-time.Minute))
			b, other := aliasProfileAccount("b", "other", 60, now)
			profiles := []model.Profile{a, alias, b}
			accounts := map[string]model.AccountInfo{"a": limited, "alias": old, "b": other}
			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "b" {
				t.Fatalf("fresh rate limit must block older positive alias: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestAliasCooldownBlocksSharedIdentity(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			a, first := aliasProfileAccount("a", "same", 80, now)
			alias, otherAlias := aliasProfileAccount("alias", "same", 95, now)
			b, other := aliasProfileAccount("b", "other", 60, now)
			selector.cooldown.RecordRateLimitForScope(a.AccountScope, time.Hour, nil, "synthetic")
			profiles := []model.Profile{a, alias, b}
			accounts := map[string]model.AccountInfo{"a": first, "alias": otherAlias, "b": other}
			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "b" {
				t.Fatalf("cooldown must block both aliases: result=%+v err=%v", result, err)
			}
		})
	}
}
