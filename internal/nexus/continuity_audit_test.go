package nexus

import (
	"context"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// A completed automatic switch must leave an auditable record in the governance
// chain: the decision, the reason and the proof level the resume reached. The
// chain is append-only, so the entry cannot be edited afterwards.
func TestContinuitySwitchIsAuditedInGovernanceChain(t *testing.T) {
	root := monitoringSelectionEnv(t)
	for _, key := range []string{"NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	seedMonitoringSelectionProfile(t, "codex", "source", 0)
	seedMonitoringSelectionProfile(t, "codex", "dest", 95)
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
	drivers := driver.NewRegistry()
	drivers.Register(gate)
	n.drivers = drivers

	sourceRuntimeID := "runtime-audit-" + strings.Repeat("z", 120)
	sourceScope, scopeErr := profile.AccountScope("codex", "source", "acc-source")
	if scopeErr != nil {
		t.Fatal(scopeErr)
	}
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
		Labels:            map[string]string{"nexus.session_binding": "confirmed", "nexus.session_binding_source": "protocol"},
	}); err != nil {
		t.Fatal(err)
	}

	next, decision, err := NewContinuityController(n).ContinueRuntime(context.Background(), sourceRuntimeID, ContinuityQuotaExhausted)
	if err != nil {
		t.Fatalf("handoff must complete in this fixture: %v", err)
	}
	if decision.Mode != "ACCOUNT_HANDOFF" {
		t.Fatalf("unexpected mode %q", decision.Mode)
	}
	st := n.Store()
	if st == nil {
		t.Fatal("missing store")
	}
	entries, err := st.ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected exactly one audit entry for the switch, got %d: %+v", len(entries), entries)
	}
	entry := entries[0]
	if entry.Actor != "continuity-controller" || entry.Action != "continuity.switch" {
		t.Fatalf("unexpected entry identity: %+v", entry)
	}
	if entry.Subject != next.RuntimeID {
		t.Fatalf("subject = %q, want successor runtime %q", entry.Subject, next.RuntimeID)
	}
	if entry.Decision != "ACCOUNT_HANDOFF" {
		t.Fatalf("decision = %q, want ACCOUNT_HANDOFF", entry.Decision)
	}
	if !strings.Contains(entry.Reason, "proof=L1") {
		t.Fatalf("reason must record the proof level, got %q", entry.Reason)
	}
	if !strings.Contains(entry.Reason, "from=codex:source to=codex:dest") {
		t.Fatalf("reason must record source and target, got %q", entry.Reason)
	}
	if report, err := st.VerifyAuditChain(); err != nil || report.Entries != 1 {
		t.Fatalf("audit chain must verify: %+v %v", report, err)
	}
	// The entry must not contain prompt or credential material.
	for _, forbidden := range []string{"session-source", "prompt", "token"} {
		if strings.Contains(strings.ToLower(entry.Reason), forbidden) {
			t.Fatalf("audit reason leaks %q: %s", forbidden, entry.Reason)
		}
	}
}

// A refused switch must not fabricate an audit entry: the chain records what
// happened, not what was attempted and failed.
func TestRefusedContinuitySwitchAppendsNoAuditEntry(t *testing.T) {
	root := monitoringSelectionEnv(t)
	for _, key := range []string{"NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	seedMonitoringSelectionProfile(t, "codex", "source", 0)
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	cfg.AutomaticFallback = true
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	n := openTestNexus(t)
	reg := n.runtimeRegistry()
	sourceRuntimeID := "runtime-refused-" + strings.Repeat("w", 100)
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceRuntimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-source",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               deadContinuityPID,
		Labels:            map[string]string{"nexus.session_binding": "inferred", "nexus.session_binding_source": "filesystem"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := NewContinuityController(n).ContinueRuntime(context.Background(), sourceRuntimeID, ContinuityQuotaExhausted); err == nil {
		t.Fatal("an inferred binding must refuse the switch")
	}
	entries, err := n.Store().ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("a refused switch must not append an audit entry, got %+v", entries)
	}
}
