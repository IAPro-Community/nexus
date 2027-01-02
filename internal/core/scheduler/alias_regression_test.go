package scheduler

import (
	"context"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func aliasProfileAccount(name, identity string, remaining float64, at time.Time) (model.Profile, model.AccountInfo) {
	scope := model.AccountScope{ProviderID: "agy", ProfileID: name, AccountID: identity, IdentityVersion: "1"}
	profile := model.Profile{Provider: "agy", Name: name, AccountScope: scope}
	account := agyLiveAccount(name, model.UsageWindow{Kind: "5h", Group: "gemini", RemainingPercent: floatPtr(remaining)})
	account.AccountScope, account.Usage.AccountScope, account.Usage.FetchedAt = scope, scope, at
	return profile, account
}

func TestAliasRefreshPreferredOverDisabledRepresentative(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	now := time.Now()
	a, old := aliasProfileAccount("a", "same", 40, now.Add(-time.Minute))
	b, disabled := aliasProfileAccount("alias", "same", 80, now)
	old.Usage.Status = model.UsageUnknown
	b.Disabled = true
	result, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), []model.Profile{a, b}, map[string]model.AccountInfo{"a": old, "alias": disabled}, nil)
	if err == nil || result == nil || result.SelectedProfile != nil || len(result.NeedsRefresh) != 1 || result.NeedsRefresh[0].ProfileID != "a" {
		t.Fatalf("eligible refresh candidate must survive disabled alias: result=%+v err=%v", result, err)
	}
}

func TestAliasRotationKeepsIdentityWhenRepresentativeChanges(t *testing.T) {
	selector, ctx, _, _ := balancedTestInputs(t)
	now := time.Now()
	a, first := aliasProfileAccount("a", "same", 80, now)
	alias, old := aliasProfileAccount("alias", "same", 80, now.Add(-time.Minute))
	b, other := aliasProfileAccount("b", "other", 80, now)
	profiles := []model.Profile{a, alias, b}
	accounts := map[string]model.AccountInfo{"a": first, "alias": old, "b": other}
	one, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
	if err != nil || one.SelectedProfile == nil || one.SelectedProfile.AccountScope.AccountID != "same" {
		t.Fatalf("first identity: result=%+v err=%v", one, err)
	}
	old.Usage.FetchedAt = now.Add(time.Second)
	accounts["alias"] = old
	two, err := selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
	if err != nil || two.SelectedProfile == nil || two.SelectedProfile.AccountScope.AccountID != "other" {
		t.Fatalf("rotation repeated alias identity: result=%+v err=%v", two, err)
	}
}

func TestAliasIgnoredBindingDoesNotOverrideFreshRepresentative(t *testing.T) {
	selector, _, _, _ := balancedTestInputs(t)
	workspace := t.TempDir()
	if err := config.BindWorkspace(workspace, "agy", "a"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	a, low := aliasProfileAccount("a", "same", 1, now.Add(-time.Minute))
	alias, fresh := aliasProfileAccount("alias", "same", 80, now)
	b, other := aliasProfileAccount("b", "other", 20, now)
	result, err := selector.SelectBestProfile(context.Background(), "agy", workspace, []model.Profile{a, alias, b}, map[string]model.AccountInfo{"a": low, "alias": fresh, "b": other}, nil)
	if err != nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "alias" {
		t.Fatalf("ignored binding must not discard fresh alias: result=%+v err=%v", result, err)
	}
}
