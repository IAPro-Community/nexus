package nexus

import (
	"context"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// TestContinuityRefusesInferredSessionBinding: a provider session id that came
// from scanning the provider's files is not proof of which conversation will be
// resumed. Unattended account switching must refuse before stopping the origin.
func TestContinuityRefusesInferredSessionBinding(t *testing.T) {
	root := monitoringSelectionEnv(t)
	for _, key := range []string{"NEXUS_CONFIG_DIR", "AI_CLI_CONFIG_DIR", "NEXUS_STATE_DIR", "AI_CLI_STATE_DIR"} {
		t.Setenv(key, root)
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
	reg := n.runtimeRegistry()
	// The id is long enough that a stop request cannot reach an IPC endpoint,
	// so the test observes the guard rather than a provider process.
	runtimeID := "runtime-inferred-binding-" + strings.Repeat("y", 110)
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         runtimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-guessed",
		AccountScope:      model.AccountScope{ProviderID: "codex", ProfileID: "source", AccountID: "acc-source", IdentityVersion: "1"},
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               deadContinuityPID,
		Labels: map[string]string{
			"nexus.session_binding":        "inferred",
			"nexus.session_binding_source": "filesystem",
		},
	}); err != nil {
		t.Fatal(err)
	}

	_, _, err = NewContinuityController(n).ContinueRuntime(context.Background(), runtimeID, ContinuityQuotaExhausted)
	if err == nil || !strings.Contains(err.Error(), "inferred") {
		t.Fatalf("continuity must refuse an inferred binding, got %v", err)
	}
	still, ok := reg.Get(runtimeID)
	if !ok || still.State != registry.StateRunning {
		t.Fatalf("origin runtime must be preserved, got %+v ok=%t", still, ok)
	}
	if still.Labels["nexus.continuity_operation"] != "" {
		t.Fatalf("refused handoff must not persist a continuity operation: %+v", still.Labels)
	}
}
