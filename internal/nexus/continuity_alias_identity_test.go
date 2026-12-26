package nexus

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestContinuityExcludesPreviouslyAttemptedAliases(t *testing.T) {
	scopeA := model.AccountScope{ProviderID: "agy", ProfileID: "a", AccountID: "synthetic-a", IdentityVersion: "1"}
	scopeAlias := model.AccountScope{ProviderID: "agy", ProfileID: "alias-a", AccountID: "synthetic-a", IdentityVersion: "1"}
	scopeB := model.AccountScope{ProviderID: "agy", ProfileID: "b", AccountID: "synthetic-b", IdentityVersion: "1"}
	scopeC := model.AccountScope{ProviderID: "agy", ProfileID: "c", AccountID: "synthetic-c", IdentityVersion: "1"}
	a := continuityTestAccount("agy", "a", .9)
	a.Scope = scopeA
	alias := continuityTestAccount("agy", "alias-a", .95)
	alias.Scope = scopeAlias
	c := continuityTestAccount("agy", "c", .4)
	c.Scope = scopeC
	source := registry.RuntimeSession{ProviderID: "agy", ProfileID: "b", AccountScope: scopeB, Labels: map[string]string{"nexus.continuity_excluded": "agy:a"}}
	selected, ok := selectContinuityTarget(source, []ProviderAccount{a, alias, c}, true)
	if !ok || selected.Profile != "c" {
		t.Fatalf("previously attempted identity must exclude aliases: selected=%+v ok=%t", selected, ok)
	}
	// A legacy name must be upgraded while its verified account is present,
	// otherwise a later hop can revisit the same identity after A disappears.
	migrated := continuityExcludedScopeLabel(source, []ProviderAccount{a, alias, c})
	next := registry.RuntimeSession{ProviderID: "agy", ProfileID: "c", AccountScope: scopeC, Labels: map[string]string{"nexus.continuity_excluded_scopes": migrated}}
	other := continuityTestAccount("agy", "d", .4)
	other.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "d", AccountID: "synthetic-d", IdentityVersion: "1"}
	selected, ok = selectContinuityTarget(next, []ProviderAccount{alias, other}, true)
	if !ok || selected.Profile != "d" {
		t.Fatalf("legacy identity must survive migration and original profile removal: selected=%+v ok=%t", selected, ok)
	}
	previous := registry.RuntimeSession{ProviderID: "agy", ProfileID: "a", AccountScope: scopeA}
	encoded := continuityExcludedScopeLabel(previous, nil)
	if strings.Contains(encoded, scopeA.AccountID) {
		t.Fatalf("continuity label must not expose the account id: %q", encoded)
	}
	source.Labels = map[string]string{"nexus.continuity_excluded_scopes": encoded}
	selected, ok = selectContinuityTarget(source, []ProviderAccount{alias, c}, true)
	if !ok || selected.Profile != "c" {
		t.Fatalf("identity history must survive the original alias disappearing: selected=%+v ok=%t", selected, ok)
	}
}

func TestContinuityFreshExhaustionBlocksOlderPositiveAlias(t *testing.T) {
	now := time.Now()
	exhausted := continuityTestAccount("agy", "a", 0)
	exhausted.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "a", AccountID: "same", IdentityVersion: "1"}
	exhausted.QuotaView.FetchedAt = now
	exhausted.Available = exhausted.QuotaView.Available
	exhausted.AvailReasons = &exhausted.QuotaView.AvailReasons
	alias := continuityTestAccount("agy", "alias", .8)
	alias.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "alias", AccountID: "same", IdentityVersion: "1"}
	alias.QuotaView.FetchedAt = now.Add(-time.Minute)
	other := continuityTestAccount("agy", "b", .6)
	other.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "b", AccountID: "other", IdentityVersion: "1"}
	source := registry.RuntimeSession{ProviderID: "agy", ProfileID: "origin"}
	selected, ok := selectContinuityTarget(source, []ProviderAccount{exhausted, alias, other}, true)
	if !ok || selected.Profile != "b" {
		t.Fatalf("newer exhaustion must block older target alias: selected=%+v ok=%t", selected, ok)
	}
	alias.QuotaView.FetchedAt = now.Add(time.Second)
	selected, ok = selectContinuityTarget(source, []ProviderAccount{exhausted, alias, other}, true)
	if !ok || selected.Profile != "alias" {
		t.Fatalf("newer positive observation must supersede older exhaustion: selected=%+v ok=%t", selected, ok)
	}
}

func TestContinuityCooldownExcludesAllVerifiedAliases(t *testing.T) {
	until := time.Now().Add(time.Hour)
	cooling := continuityTestAccount("agy", "a", .8)
	cooling.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "a", AccountID: "same", IdentityVersion: "1"}
	cooling.CooldownUntil = &until
	alias := continuityTestAccount("agy", "alias", .95)
	alias.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "alias", AccountID: "same", IdentityVersion: "1"}
	other := continuityTestAccount("agy", "b", .6)
	other.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "b", AccountID: "other", IdentityVersion: "1"}
	source := registry.RuntimeSession{ProviderID: "agy", ProfileID: "origin"}
	selected, ok := selectContinuityTarget(source, []ProviderAccount{cooling, alias, other}, true)
	if !ok || selected.Profile != "b" {
		t.Fatalf("cooldown must apply to identity, not only its profile: selected=%+v ok=%t", selected, ok)
	}
	label := continuityCooldownLabel(source, []ProviderAccount{cooling, alias, other}, time.Now())
	next := registry.RuntimeSession{ProviderID: "agy", ProfileID: "b", AccountScope: other.Scope, Labels: map[string]string{"nexus.continuity_cooldowns": label}}
	last := continuityTestAccount("agy", "c", .4)
	last.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "c", AccountID: "third", IdentityVersion: "1"}
	selected, ok = selectContinuityTarget(next, []ProviderAccount{alias, last}, true)
	if !ok || selected.Profile != "c" {
		t.Fatalf("cooldown must survive a hop after reporting profile disappears: selected=%+v ok=%t", selected, ok)
	}
	if len(continuityCooldowns(next, nil, until.Add(time.Second))) != 0 {
		t.Fatal("expired cooldown must not stay blocked forever")
	}
}

func TestContinuityFreshRateLimitBlocksOlderAlias(t *testing.T) {
	now := time.Now()
	limited := continuityTestAccount("agy", "a", .8)
	limited.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "a", AccountID: "same", IdentityVersion: "1"}
	limited.RateLimited = true
	limited.QuotaView.Status = string(model.UsageRateLimited)
	limited.QuotaView.FetchedAt = now
	alias := continuityTestAccount("agy", "alias", .95)
	alias.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "alias", AccountID: "same", IdentityVersion: "1"}
	alias.QuotaView.FetchedAt = now.Add(-time.Minute)
	other := continuityTestAccount("agy", "b", .6)
	other.Scope = model.AccountScope{ProviderID: "agy", ProfileID: "b", AccountID: "other", IdentityVersion: "1"}
	source := registry.RuntimeSession{ProviderID: "agy", ProfileID: "origin"}
	selected, ok := selectContinuityTarget(source, []ProviderAccount{limited, alias, other}, true)
	if !ok || selected.Profile != "b" {
		t.Fatalf("fresh rate limit must block older positive alias: selected=%+v ok=%t", selected, ok)
	}
	alias.QuotaView.FetchedAt = now.Add(time.Second)
	selected, ok = selectContinuityTarget(source, []ProviderAccount{limited, alias, other}, true)
	if !ok || selected.Profile != "alias" {
		t.Fatalf("newer positive observation must supersede rate limit: selected=%+v ok=%t", selected, ok)
	}
}
