package nexus

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func lineageScope(profileName, accountID string) model.AccountScope {
	return model.AccountScope{ProviderID: "codex", ProfileID: profileName, AccountID: accountID, IdentityVersion: "1"}
}

// TestContinuitySuccessorCarriesTrackedCooldownWithoutInventory: a cooldown
// recorded while the origin runtime is running — for an identity the inventory
// never reports — has no label on the origin row, because labels are written
// when a successor is born. The tracker is the durable authority: the successor
// must inherit the deadline, and the following hop must exclude the alias even
// when its discovered account carries no CooldownUntil of its own.
func TestContinuitySuccessorCarriesTrackedCooldownWithoutInventory(t *testing.T) {
	ghostScope := lineageScope("ghost", "acc-ghost")
	persisted, _ := runContinuityWithLateRestriction(t, func(model.AccountScope) {
		cooldown.NewTracker().RecordRateLimitForScope(ghostScope, 2*time.Hour, nil, "synthetic")
	})

	label := persisted.Labels["nexus.continuity_cooldowns"]
	if !strings.Contains(label, continuityScopeKey(ghostScope)) {
		t.Fatalf("the successor must carry a cooldown the inventory never reported: %q", label)
	}
	if strings.Contains(label, "acc-ghost") {
		t.Fatalf("the cooldown label must stay pseudonymized: %q", label)
	}

	// Next hop: an alias of the restricted upstream with a fresher positive
	// reading and no discovered CooldownUntil. Only the lineage can block it.
	alias := eligibleTestAccount("codex", "ghost-alias", .99)
	alias.Scope = ghostScope
	alias.Scope.ProfileID = "ghost-alias"
	alias.QuotaView.FetchedAt = time.Now()
	other := eligibleTestAccount("codex", "other", .40)
	other.Scope = lineageScope("other", "acc-other")

	selected, ok := selectContinuityTargetAt(persisted, []ProviderAccount{alias, other}, false, time.Now())
	if !ok || selected.Profile != "other" {
		t.Fatalf("the inherited cooldown must exclude the alias: selected=%+v ok=%t", selected, ok)
	}
	if err := continuityValidateTarget(persisted, alias, []ProviderAccount{alias, other}, false); err == nil {
		t.Fatal("the guard must reject a destination whose identity the lineage still cools")
	}
}

// TestContinuityFreshHopReadsTrackerCooldown: the origin of a hop reads
// exclusions from its labels but a cooldown that started after that runtime was
// born is only in the tracker. Enriching the hop row must make selection and the
// pre-handoff guard agree on that timer.
func TestContinuityFreshHopReadsTrackerCooldown(t *testing.T) {
	root := monitoringSelectionEnv(t)
	t.Setenv("NEXUS_STATE_DIR", root)
	t.Setenv("AI_CLI_STATE_DIR", root)

	now := time.Now()
	scope := lineageScope("cooling", "acc-tracked-cooling")
	cooldown.NewTracker().RecordRateLimitForScope(scope, time.Hour, nil, "started-after-handoff")

	alias := eligibleTestAccount("codex", "cooling-alias", .95)
	alias.Scope = scope
	alias.Scope.ProfileID = "cooling-alias"
	alias.QuotaView.FetchedAt = now
	free := eligibleTestAccount("codex", "free", .40)
	free.Scope = lineageScope("free", "acc-tracked-free")

	origin := registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin", ProviderSessionID: "session"}
	lineage := continuityWithTrackedCooldowns(origin, now)
	if label := lineage.Labels["nexus.continuity_cooldowns"]; !strings.Contains(label, continuityScopeKey(scope)) {
		t.Fatalf("a tracked cooldown must enter the hop lineage: %q", label)
	}
	selected, ok := selectContinuityTargetAt(lineage, []ProviderAccount{alias, free}, false, now)
	if !ok || selected.Profile != "free" {
		t.Fatalf("the tracked cooldown must exclude the alias: selected=%+v ok=%t", selected, ok)
	}
	if err := continuityValidateTarget(lineage, alias, []ProviderAccount{alias, free}, false); err == nil {
		t.Fatal("the guard must reject a destination whose identity is still cooling down")
	}
}
