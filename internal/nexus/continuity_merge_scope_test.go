package nexus

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// runContinuityWithRestrictedThird drives an automatic account handoff whose
// destination stays eligible while a third identity is already restricted at
// the selection discovery. prepare runs after the fixtures exist and before
// the controller, so its cooldown belongs to the initial inventory; hook runs
// in preflight, after the controller's discovery and before the guard
// revalidates. Both receive the third identity's scope.
func runContinuityWithRestrictedThird(t *testing.T, prepare func(priorScope model.AccountScope), hook func(priorScope model.AccountScope)) (registry.RuntimeSession, model.AccountScope) {
	t.Helper()
	root := monitoringSelectionEnv(t)
	for _, key := range []string{"NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	seedMonitoringSelectionProfile(t, "codex", "source", 0)
	seedMonitoringSelectionProfile(t, "codex", "dest", 95)
	seedMonitoringSelectionProfile(t, "codex", "third", 0)
	sourceScope, err := profile.AccountScope("codex", "source", "acc-source")
	if err != nil {
		t.Fatal(err)
	}
	priorScope, err := profile.AccountScope("codex", "third", "acc-third")
	if err != nil {
		t.Fatal(err)
	}
	if prepare != nil {
		prepare(priorScope)
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.AutomaticFallback = true
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	n := openTestNexus(t)
	gate := &finalRevalidationDriver{monitoringSelectionDriver: monitoringSelectionDriver{driver.NewFakeDriver()}}
	gate.hook = func() { hook(priorScope) }
	drivers := driver.NewRegistry()
	drivers.Register(gate)
	n.drivers = drivers

	// A runtime id beyond the IPC socket limit makes the stop request fail
	// immediately instead of dialing an endpoint that does not exist.
	sourceRuntimeID := "runtime-merge-scope-" + strings.Repeat("x", 120)
	reg := n.runtimeRegistry()
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceRuntimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-source",
		AccountScope:      sourceScope,
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               deadContinuityPID,
	}); err != nil {
		t.Fatal(err)
	}

	next, decision, err := NewContinuityController(n).ContinueRuntime(context.Background(), sourceRuntimeID, ContinuityQuotaExhausted)
	if err != nil {
		t.Fatalf("handoff must proceed while only the unrelated third identity is restricted: %v", err)
	}
	if decision.Mode != "ACCOUNT_HANDOFF" {
		t.Fatalf("unexpected continuity mode %q", decision.Mode)
	}
	persisted, ok := reg.Get(next.RuntimeID)
	if !ok {
		t.Fatalf("successor runtime %s was not persisted", next.RuntimeID)
	}
	return persisted, priorScope
}

// writeThirdUsage persists a measured reading for the third identity without
// touching any provider: it only replaces the cached observation. CLIOutput is
// used so the Codex legacy-ambiguity quarantine does not discard it: the point
// is a readable but untrustworthy recovery, not an unreadable file.
func writeThirdUsage(t *testing.T, scope model.AccountScope, status model.UsageStatus, account string, remaining float64) {
	t.Helper()
	value := remaining
	if err := quota.NewEngine(quota.DefaultTTL).SaveUsageForScope(scope, model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  scope.ProfileID,
		Status:     status,
		Source:     model.SourceCLIOutput,
		Confidence: model.UsageConfidenceHigh,
		FetchedAt:  time.Now().UTC(),
		Account:    account,
		Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &value}},
	}); err != nil {
		t.Errorf("persist third-identity reading: %v", err)
	}
}

// TestContinuityMergeKeepsBlockAgainstUnverifiedRecovery: a blocked identity
// must keep its blocking evidence when the same profile later reports an
// untrustworthy reading. ESTIMATED is not proof of recovery, so the successor
// must not drop the block and must keep excluding an alias of that identity.
func TestContinuityMergeKeepsBlockAgainstUnverifiedRecovery(t *testing.T) {
	persisted, thirdScope := runContinuityWithRestrictedThird(t, nil, func(thirdScope model.AccountScope) {
		writeThirdUsage(t, thirdScope, model.UsageEstimated, "acc-third", 0.80)
	})

	blocked := persisted.Labels["nexus.continuity_blocked"]
	if !strings.Contains(blocked, continuityScopeKey(thirdScope)) {
		t.Fatalf("a newer untrustworthy (ESTIMATED) reading must not erase a measured block: %q", blocked)
	}

	// Next hop: the reporter profile is gone. An alias of the blocked upstream
	// must stay excluded even with a better positive reading.
	alias := eligibleTestAccount("codex", "third-alias", 0.99)
	alias.Scope = thirdScope
	alias.Scope.ProfileID = "third-alias"
	alias.QuotaView.FetchedAt = time.Now().Add(-time.Hour)
	other := eligibleTestAccount("codex", "other", 0.5)
	other.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "other", AccountID: "acc-other", IdentityVersion: "1"}
	selected, ok := selectContinuityTargetAt(persisted, []ProviderAccount{alias, other}, false, time.Now())
	if !ok || selected.Profile != "other" {
		t.Fatalf("the block must survive the untrustworthy reading on the next hop: selected=%+v ok=%t", selected, ok)
	}
}

// TestContinuityMergeKeepsPriorIdentityEvidenceAcrossRelogin: a re-login
// changes the identity scope of the same provider:profile. Evidence recorded
// for the previous account must stay bound to that scope, and must never be
// transferred to the new identity as if it owned the restriction.
func TestContinuityMergeKeepsPriorIdentityEvidenceAcrossRelogin(t *testing.T) {
	const reloggedIdentity = "acc-third-B"
	persisted, priorScope := runContinuityWithRestrictedThird(t, func(priorScope model.AccountScope) {
		// The previous account is exhausted (seeded at 0%) and cooling down.
		cooldown.NewTracker().RecordRateLimitForScope(priorScope, time.Hour, nil, "pre-relogin")
	}, func(priorScope model.AccountScope) {
		// Re-login: the durable profile record moves to a new identity version,
		// the auth file now reports the new account, and the fresh probe shows
		// plenty of quota for the new account.
		if _, err := profile.AccountScope("codex", "third", reloggedIdentity); err != nil {
			t.Fatalf("move third identity to %s: %v", reloggedIdentity, err)
		}
		home := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", "codex", "third", "home")
		auth := fmt.Sprintf(`{"tokens":{"account_id":%q}}`, reloggedIdentity)
		if err := os.WriteFile(filepath.Join(home, "auth.json"), []byte(auth), 0o600); err != nil {
			t.Fatalf("rewrite third auth for %s: %v", reloggedIdentity, err)
		}
		reloggedScope, err := profile.AccountScope("codex", "third", reloggedIdentity)
		if err != nil {
			t.Fatalf("resolve relogged scope: %v", err)
		}
		writeThirdUsage(t, reloggedScope, model.UsageLive, reloggedIdentity, 0.60)
	})

	reloggedScope, err := profile.AccountScope("codex", "third", reloggedIdentity)
	if err != nil {
		t.Fatal(err)
	}
	if reloggedScope.Key() == priorScope.Key() {
		t.Fatalf("fixture error: re-login must change the identity scope (%q)", priorScope.Key())
	}

	priorKey := continuityScopeKey(priorScope)
	reloggedKey := continuityScopeKey(reloggedScope)
	cooldowns := persisted.Labels["nexus.continuity_cooldowns"]
	blocked := persisted.Labels["nexus.continuity_blocked"]
	if !strings.Contains(cooldowns, priorKey) {
		t.Fatalf("the previous identity's cooldown must survive the re-login: %q", cooldowns)
	}
	if strings.Contains(cooldowns, reloggedKey) {
		t.Fatalf("the previous identity's cooldown must not be transferred to the new identity: %q", cooldowns)
	}
	if !strings.Contains(blocked, priorKey) {
		t.Fatalf("the previous identity's blocking evidence must survive the re-login: %q", blocked)
	}
	if strings.Contains(blocked, reloggedKey) {
		t.Fatalf("the new identity must not inherit a block it never reported: %q", blocked)
	}

	// The alias of the previous account stays excluded; the new account is a
	// different upstream and may be selected.
	priorAlias := eligibleTestAccount("codex", "third-alias", 0.99)
	priorAlias.Scope = priorScope
	priorAlias.Scope.ProfileID = "third-alias"
	priorAlias.QuotaView.FetchedAt = time.Now().Add(-time.Hour)
	relogged := eligibleTestAccount("codex", "third", 0.80)
	relogged.Scope = reloggedScope
	other := eligibleTestAccount("codex", "other", 0.5)
	other.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "other", AccountID: "acc-other", IdentityVersion: "1"}
	selected, ok := selectContinuityTargetAt(persisted, []ProviderAccount{priorAlias, relogged, other}, false, time.Now())
	if !ok || selected.Profile != "third" {
		t.Fatalf("the re-logged account must remain usable while its predecessor stays blocked: selected=%+v ok=%t", selected, ok)
	}
}
