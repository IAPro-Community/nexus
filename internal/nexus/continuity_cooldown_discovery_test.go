package nexus

import (
	"context"
	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/profile"
	"testing"
	"time"
)

func TestDiscoveredCooldownAffectsContinuitySelection(t *testing.T) {
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	monitoringSelectionEnv(t)
	seedMonitoringSelectionProfile(t, "codex", "cooling", 95)
	seedMonitoringSelectionProfile(t, "codex", "free", 40)
	scope, err := profile.AccountScope("codex", "cooling", "acc-cooling")
	if err != nil {
		t.Fatal(err)
	}
	tracker := cooldown.NewTracker()
	tracker.RecordRateLimitForScope(scope, time.Hour, nil, "synthetic")
	n := openTestNexus(t)
	drivers := driver.NewRegistry()
	drivers.Register(monitoringSelectionDriver{driver.NewFakeDriver()})
	n.drivers = drivers
	accounts, err := n.ListResourcesContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	cooling := findMonitoringSelectionAccount(accounts, "codex", "cooling")
	if cooling.ID == "" || cooling.CooldownUntil == nil || !cooling.CooldownUntil.After(time.Now()) {
		t.Fatalf("persisted cooldown missing from discovered resource: %+v", cooling)
	}
	selected, ok := selectContinuityTarget(registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin"}, accounts, true)
	if !ok || selected.Profile != "free" {
		t.Fatalf("cooldown must prevent continuation: selected=%+v ok=%t", selected, ok)
	}
}

// TestExpiredDiscoveredCooldownIsNotProjected: discovery must not expose a
// past ResetAt as CooldownUntil. An expired durable record would otherwise
// block the identity for every consumer that only tests the pointer.
func TestExpiredDiscoveredCooldownIsNotProjected(t *testing.T) {
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	monitoringSelectionEnv(t)
	seedMonitoringSelectionProfile(t, "codex", "expired", 80)
	scope, err := profile.AccountScope("codex", "expired", "acc-expired")
	if err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Minute)
	tracker := cooldown.NewTracker()
	tracker.RecordRateLimitForScope(scope, time.Minute, &past, "old")
	n := openTestNexus(t)
	drivers := driver.NewRegistry()
	drivers.Register(monitoringSelectionDriver{driver.NewFakeDriver()})
	n.drivers = drivers
	accounts, err := n.ListResourcesContext(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	expired := findMonitoringSelectionAccount(accounts, "codex", "expired")
	if expired.ID == "" {
		t.Fatal("discovery lost the profile with the expired cooldown")
	}
	if expired.CooldownUntil != nil {
		t.Fatalf("expired cooldown must not be projected: %+v", *expired.CooldownUntil)
	}
	if selected, ok := selectContinuityTarget(registry.RuntimeSession{ProviderID: "codex", ProfileID: "origin"}, accounts, true); !ok || selected.Profile != "expired" {
		t.Fatalf("an expired cooldown must not block continuity: selected=%+v ok=%t", selected, ok)
	}
}
