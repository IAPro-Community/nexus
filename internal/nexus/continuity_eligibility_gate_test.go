package nexus

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// TestContinuityTargetUsesTheGuardEligibilityGate: selection and the pre-handoff
// guard must read the same projection. A destination whose discovered
// Eligibility is false cannot win by score even when its raw fields still look
// healthy, otherwise the handoff aborts after the target was already chosen.
func TestContinuityTargetUsesTheGuardEligibilityGate(t *testing.T) {
	barred := ineligibleTestAccount(continuityTestAccount("codex", "preferred", .95), quota.ReasonCooldown)
	free := eligibleTestAccount("codex", "fallback", .40)
	source := registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin", ProviderSessionID: "session"}
	accounts := []ProviderAccount{barred, free}

	selected, ok := selectContinuityTarget(source, accounts, true)
	if !ok || selected.Profile != "fallback" {
		t.Fatalf("a barred destination must not win by score: selected=%+v ok=%t", selected, ok)
	}
	if err := continuityValidateTarget(source, selected, accounts, true); err != nil {
		t.Fatalf("selection must return a destination the guard accepts: %v", err)
	}
	if selected, ok := selectContinuityTarget(source, []ProviderAccount{barred}, true); ok {
		t.Fatalf("a barred destination must fail closed: %+v", selected)
	}
}

// TestContinuityCooldownOnDistinctScopeKeepsHealthyIdentity: aliases of
// distinct verified scopes are distinct identities, so a cooldown recorded for
// one scope must only exclude that identity and leave the healthy one
// selectable.
func TestContinuityCooldownOnDistinctScopeKeepsHealthyIdentity(t *testing.T) {
	now := time.Now()
	until := now.Add(time.Hour)
	coolingScope := model.AccountScope{ProviderID: "codex", ProfileID: "cooling", AccountID: "acc-cooling", IdentityVersion: "1"}
	healthyScope := model.AccountScope{ProviderID: "codex", ProfileID: "healthy", AccountID: "acc-healthy", IdentityVersion: "1"}
	cooling := eligibleTestAccount("codex", "cooling", .95)
	cooling.Scope = coolingScope
	cooling.CooldownUntil = &until
	healthy := eligibleTestAccount("codex", "healthy", .40)
	healthy.Scope = healthyScope

	source := registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin", ProviderSessionID: "session"}
	selected, ok := selectContinuityTarget(source, []ProviderAccount{cooling, healthy}, true)
	if !ok || selected.Profile != "healthy" {
		t.Fatalf("a cooldown on one scope must not exclude the healthy identity: selected=%+v ok=%t", selected, ok)
	}
}

// TestContinuitySelectionRejectsUnauthenticatedTarget: the guard refuses an
// unauthenticated destination before it reads the projected eligibility, so a
// projection that still reads eligible must not let selection hand off to it.
func TestContinuitySelectionRejectsUnauthenticatedTarget(t *testing.T) {
	barred := eligibleTestAccount("codex", "logged-out", .95)
	barred.Authenticated = false
	free := eligibleTestAccount("codex", "ready", .40)
	source := registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin", ProviderSessionID: "session"}
	accounts := []ProviderAccount{barred, free}

	selected, ok := selectContinuityTarget(source, accounts, true)
	if !ok || selected.Profile != "ready" {
		t.Fatalf("an unauthenticated destination must not win: selected=%+v ok=%t", selected, ok)
	}
	if err := continuityValidateTarget(source, selected, accounts, true); err != nil {
		t.Fatalf("selection must return a destination the guard accepts: %v", err)
	}
	if selected, ok := selectContinuityTarget(source, []ProviderAccount{barred}, true); ok {
		t.Fatalf("an unauthenticated destination must fail closed: %+v", selected)
	}
}
