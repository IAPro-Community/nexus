package nexus

import (
	"context"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/profile"
)

type turnDriver struct {
	monitoringSelectionDriver
	idle *bool
}

func (d turnDriver) TurnIdle(model.Profile, int) bool { return *d.idle }

// TestPreventiveSwitchEndToEnd drives the whole controller and handoff path with
// a fake provider: a terminal session on a nearly spent account moves to another
// account, keeping its conversation, only once the agent is idle.
func TestPreventiveSwitchEndToEnd(t *testing.T) {
	root := monitoringSelectionEnv(t)
	for _, key := range []string{"NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
	}
	seedMonitoringSelectionProfile(t, "codex", "source", 8)
	seedMonitoringSelectionProfile(t, "codex", "nearly", 15)
	seedMonitoringSelectionProfile(t, "codex", "dest", 80)
	scope, err := profile.AccountScope("codex", "source", "acc-source")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	// Preventive switching must work with only its own opt-in; automatic
	// fallback stays off and only authorizes exhaustion/rate-limit handoffs.
	cfg.AutomaticFallback = false
	cfg.PreventiveSwitching = true
	if err := config.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}

	n := openTestNexus(t)
	idle := false
	drivers := driver.NewRegistry()
	drivers.Register(turnDriver{monitoringSelectionDriver{driver.NewFakeDriver()}, &idle})
	n.drivers = drivers

	sourceID := "runtime-preventive-" + strings.Repeat("x", 120)
	reg := n.runtimeRegistry()
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "conversation-1",
		AccountScope:      scope,
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		ControlLevel:      registry.ControlLevelTerminal,
		PID:               deadContinuityPID,
		Labels:            map[string]string{"nexus.session_binding": "confirmed"},
	}); err != nil {
		t.Fatal(err)
	}
	controller := NewContinuityController(n)

	if _, _, err := controller.ContinueRuntime(context.Background(), sourceID, ContinuityApproachingLimit); err == nil {
		t.Fatal("a working agent must not be switched")
	}
	if current, _ := reg.Get(sourceID); current.State != registry.StateRunning {
		t.Fatalf("source state=%s, want untouched", current.State)
	}

	idle = true
	if err := reg.SetLabel(sourceID, registry.LabelInputDraft, "true"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := controller.ContinueRuntime(context.Background(), sourceID, ContinuityApproachingLimit); err == nil {
		t.Fatal("a session with unsent input must not be switched")
	}
	if err := reg.SetLabel(sourceID, registry.LabelInputDraft, "false"); err != nil {
		t.Fatal(err)
	}
	next, decision, err := controller.ContinueRuntime(context.Background(), sourceID, ContinuityApproachingLimit)
	if err != nil {
		t.Fatalf("idle session must switch: %v", err)
	}
	if decision.TargetProfile != "dest" || next.ProfileID != "dest" {
		t.Fatalf("target=%q, want the account with a clear margin", decision.TargetProfile)
	}
	if next.ProviderSessionID != "conversation-1" || next.ParentRuntimeID != sourceID {
		t.Fatalf("successor lost the conversation: %+v", next)
	}
	if next.Labels["nexus.continuity_hops"] != "1" || next.Labels["nexus.continuity_switched_at"] == "" {
		t.Fatalf("successor labels=%v", next.Labels)
	}
}
