package scheduler

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestRotationCountsVerifiedAccountOnce(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{}
	accounts := map[string]model.AccountInfo{}
	for _, item := range []struct{ name, id string }{{"a", "account-a"}, {"alias-a", "account-a"}, {"b", "account-b"}} {
		scope := model.AccountScope{ProviderID: "agy", ProfileID: item.name, AccountID: item.id, IdentityVersion: "1"}
		profile := model.Profile{Provider: "agy", Name: item.name, AccountScope: scope}
		account := agyLiveAccount(item.name, model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)})
		account.AccountScope = scope
		account.Usage.AccountScope = scope
		profiles = append(profiles, profile)
		accounts[item.name] = account
	}
	t.Run("rotation", func(t *testing.T) {
		var identities []string
		for i := range 4 {
			result, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			if err != nil || result == nil || result.SelectedProfile == nil {
				t.Fatalf("selection %d: result=%+v err=%v", i, result, err)
			}
			identities = append(identities, result.SelectedProfile.AccountScope.AccountID)
		}
		if identities[0] == identities[1] || identities[0] != identities[2] || identities[1] != identities[3] {
			t.Fatalf("aliases must consume one rotation slot: %v", identities)
		}
	})
	for _, tc := range []struct {
		name     string
		selectFn func() (*SelectionResult, error)
	}{
		{"automatic", func() (*SelectionResult, error) {
			return selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, []string{"a"})
		}},
		{"balanced", func() (*SelectionResult, error) {
			return selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, []string{"a"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := tc.selectFn()
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.AccountScope.AccountID != "account-b" {
				t.Fatalf("exclusion must propagate to aliases: result=%+v err=%v", result, err)
			}
		})
	}
}

func TestAliasRepresentativePrefersEligibleAndFresh(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	a := model.AccountScope{ProviderID: "agy", ProfileID: "a", AccountID: "same", IdentityVersion: "1"}
	b := model.AccountScope{ProviderID: "agy", ProfileID: "alias", AccountID: "same", IdentityVersion: "1"}
	profiles := []model.Profile{{Provider: "agy", Name: "a", AccountScope: a}, {Provider: "agy", Name: "alias", AccountScope: b}}
	old := agyLiveAccount("a", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(90)})
	fresh := agyLiveAccount("alias", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(40)})
	old.AccountScope, old.Usage.AccountScope, old.Usage.FetchedAt = a, a, time.Now().Add(-time.Minute)
	fresh.AccountScope, fresh.Usage.AccountScope, fresh.Usage.FetchedAt = b, b, time.Now()
	accounts := map[string]model.AccountInfo{"a": old, "alias": fresh}
	for _, balanced := range []bool{false, true} {
		var result *SelectionResult
		var err error
		if balanced {
			result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
		} else {
			result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
		}
		if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "alias" {
			t.Fatalf("fresh representative required, balanced=%t result=%+v err=%v", balanced, result, err)
		}
	}
	fresh.Authenticated = false
	accounts["alias"] = fresh
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
	if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "a" {
		t.Fatalf("authenticated representative required: result=%+v err=%v", result, err)
	}
}

func TestUnverifiedSameEmailDoesNotMergeProfiles(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	profiles := []model.Profile{{Provider: "agy", Name: "a"}, {Provider: "agy", Name: "b"}}
	a := agyLiveAccount("a", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)})
	b := agyLiveAccount("b", model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(80)})
	a.Email, b.Email = "same@example.test", "same@example.test"
	accounts := map[string]model.AccountInfo{"a": a, "b": b}
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, []string{"a"})
	if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "b" {
		t.Fatalf("email must not merge unverified profiles: result=%+v err=%v", result, err)
	}
}
