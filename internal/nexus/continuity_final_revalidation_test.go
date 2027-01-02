package nexus

import (
	"context"
	"strings"
	"sync"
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

// deadContinuityPID is never a live process, so the stop barrier of a handoff
// succeeds without touching a provider.
const deadContinuityPID = 99999999

// finalRevalidationDriver runs one hook while the handoff is in preflight:
// after the controller's initial discovery and before the guard revalidates
// against a fresh inventory. It is the deterministic seam for "an extra
// identity became restricted while the handoff was being prepared".
type finalRevalidationDriver struct {
	monitoringSelectionDriver
	once sync.Once
	hook func()
}

func (d *finalRevalidationDriver) CanResume(ctx context.Context, p model.Profile, sessionID string) (bool, string) {
	d.once.Do(func() {
		if d.hook != nil {
			d.hook()
		}
	})
	return d.monitoringSelectionDriver.CanResume(ctx, p, sessionID)
}

// runContinuityWithLateRestriction performs an automatic account handoff whose
// destination stays eligible, while a third identity becomes restricted only
// during preflight. It returns the persisted successor and the third scope.
func runContinuityWithLateRestriction(t *testing.T, hook func(thirdScope model.AccountScope)) (registry.RuntimeSession, model.AccountScope) {
	t.Helper()
	root := monitoringSelectionEnv(t)
	for _, key := range []string{"NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	seedMonitoringSelectionProfile(t, "codex", "source", 0)
	seedMonitoringSelectionProfile(t, "codex", "dest", 95)
	seedMonitoringSelectionProfile(t, "codex", "third", 20)
	sourceScope, err := profile.AccountScope("codex", "source", "acc-source")
	if err != nil {
		t.Fatal(err)
	}
	thirdScope, err := profile.AccountScope("codex", "third", "acc-third")
	if err != nil {
		t.Fatal(err)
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
	gate.hook = func() { hook(thirdScope) }
	drivers := driver.NewRegistry()
	drivers.Register(gate)
	n.drivers = drivers

	// A runtime id beyond the IPC socket limit makes the stop request fail
	// immediately instead of dialing an endpoint that does not exist.
	sourceRuntimeID := "runtime-final-revalidation-" + strings.Repeat("x", 120)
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
		t.Fatalf("handoff must proceed while only an unrelated identity is restricted: %v", err)
	}
	if decision.Mode != "ACCOUNT_HANDOFF" {
		t.Fatalf("unexpected continuity mode %q", decision.Mode)
	}
	persisted, ok := reg.Get(next.RuntimeID)
	if !ok {
		t.Fatalf("successor runtime %s was not persisted", next.RuntimeID)
	}
	return persisted, thirdScope
}

// TestContinuitySuccessorPersistsFinalRevalidationCooldown: a cooldown that the
// guard discovers only by re-discovering the inventory immediately before the
// stop must reach the successor. Otherwise the next hop loses the restriction
// once the reporting profile disappears.
func TestContinuitySuccessorPersistsFinalRevalidationCooldown(t *testing.T) {
	persisted, thirdScope := runContinuityWithLateRestriction(t, func(thirdScope model.AccountScope) {
		cooldown.NewTracker().RecordRateLimitForScope(thirdScope, time.Hour, nil, "synthetic")
	})
	cooldowns := persisted.Labels["nexus.continuity_cooldowns"]
	if !strings.Contains(cooldowns, continuityScopeKey(thirdScope)) {
		t.Fatalf("successor must persist the cooldown the final revalidation observed: %q", cooldowns)
	}

	// Next hop: the reporter profile is gone. An alias of the restricted
	// upstream must still be excluded, even with a better positive reading.
	alias := eligibleTestAccount("codex", "third-alias", 0.99)
	alias.Scope = thirdScope
	alias.Scope.ProfileID = "third-alias"
	other := eligibleTestAccount("codex", "other", 0.5)
	other.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "other", AccountID: "acc-other", IdentityVersion: "1"}
	selected, ok := selectContinuityTargetAt(persisted, []ProviderAccount{alias, other}, false, time.Now())
	if !ok || selected.Profile != "other" {
		t.Fatalf("cooldown observed before the stop must exclude the alias on the next hop: selected=%+v ok=%t", selected, ok)
	}
}

// TestContinuitySuccessorPersistsFinalRevalidationExhaustion: exhaustion that
// the guard measures only during the final revalidation must reach the
// successor's blocking evidence, so an alias with an older positive reading
// cannot be selected by the following hop.
func TestContinuitySuccessorPersistsFinalRevalidationExhaustion(t *testing.T) {
	persisted, thirdScope := runContinuityWithLateRestriction(t, func(thirdScope model.AccountScope) {
		zero := 0.0
		if err := quota.NewEngine(quota.DefaultTTL).SaveUsageForScope(thirdScope, model.UsageSnapshot{
			ProviderID: "codex",
			ProfileID:  "third",
			Status:     model.UsageLive,
			Source:     model.SourceCLIOutput,
			FetchedAt:  time.Now().UTC(),
			Account:    "acc-third",
			Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &zero}},
		}); err != nil {
			t.Errorf("persist third-identity exhaustion: %v", err)
		}
	})
	blocked := persisted.Labels["nexus.continuity_blocked"]
	if !strings.Contains(blocked, continuityScopeKey(thirdScope)) {
		t.Fatalf("successor must persist the exhaustion the final revalidation measured: %q", blocked)
	}
	if strings.Contains(blocked, "acc-third") {
		t.Fatalf("blocking evidence must stay pseudonymized: %q", blocked)
	}

	alias := eligibleTestAccount("codex", "third-alias", 0.99)
	alias.Scope = thirdScope
	alias.Scope.ProfileID = "third-alias"
	alias.QuotaView.FetchedAt = time.Now().Add(-time.Minute)
	other := eligibleTestAccount("codex", "other", 0.5)
	other.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "other", AccountID: "acc-other", IdentityVersion: "1"}
	selected, ok := selectContinuityTargetAt(persisted, []ProviderAccount{alias, other}, false, time.Now())
	if !ok || selected.Profile != "other" {
		t.Fatalf("exhaustion observed before the stop must exclude the alias on the next hop: selected=%+v ok=%t", selected, ok)
	}
}
