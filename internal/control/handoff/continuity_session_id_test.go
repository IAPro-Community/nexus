package handoff

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// contextHandoffLauncher records the launch of the successor without starting
// a provider process.
type contextHandoffLauncher struct {
	calls int
	opts  launcher.LaunchOptions
}

func (l *contextHandoffLauncher) Launch(_ context.Context, opts launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	l.calls++
	l.opts = opts
	return &registry.RuntimeSession{
		RuntimeID:         opts.RuntimeID,
		ProviderID:        opts.ProviderID,
		ProfileID:         opts.ProfileID,
		ProviderSessionID: opts.ProviderSessionID,
		AccountScope:      opts.AccountScope,
		Workspace:         opts.Workspace,
		State:             registry.StateRunning,
		PID:               os.Getpid(),
		Labels:            opts.Labels,
	}, nil
}

// TestContextHandoffDoesNotRequireProviderSessionID: a context handoff starts a
// new session with a kickoff prompt, so an unknown provider session id must not
// block it. The native (resumable) account handoff keeps requiring that id.
func TestContextHandoffDoesNotRequireProviderSessionID(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir()) // no git, no Maestro bridge, no provider CLI
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	// A runtime id longer than the IPC socket limit makes the stop request fail
	// immediately, so the test never dials a provider-owned endpoint.
	sourceRuntimeID := "runtime-context-" + strings.Repeat("x", 160)
	workspace := t.TempDir()
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceRuntimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "",
		Workspace:         workspace,
		State:             registry.StateRunning,
		PID:               99999999,
		Labels:            map[string]string{"role": "reviewer"},
	}); err != nil {
		t.Fatal(err)
	}
	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	launch := &contextHandoffLauncher{}
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: launch})

	next, err := svc.PerformContextHandoffWithOptions(context.Background(), sourceRuntimeID, "codex", "target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
	if err != nil {
		t.Fatalf("context handoff must not require a provider session id: %v", err)
	}
	if launch.calls != 1 {
		t.Fatalf("successor was launched %d times", launch.calls)
	}
	if next.ProviderID != "codex" || next.ProfileID != "target" || next.ProviderSessionID != "" {
		t.Fatalf("unexpected successor identity: %+v", next)
	}
	if next.Labels["continuity"] != "CONTEXT_HANDOFF" || next.Labels["nexus.continuity_pending"] != "false" {
		t.Fatalf("successor labels are wrong: %+v", next.Labels)
	}
	if next.Labels["nexus.continuity_claim"] != "" {
		t.Fatalf("successor inherited the origin reservation: %+v", next.Labels)
	}
	origin, ok := reg.Get(sourceRuntimeID)
	if !ok || origin.State != registry.StateHandoff {
		t.Fatalf("origin runtime must be quiesced after the stop barrier: %+v ok=%t", origin, ok)
	}

	// The resumable account handoff keeps the strict requirement.
	nativeRuntimeID := "runtime-account-native"
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         nativeRuntimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "",
		Workspace:         workspace,
		State:             registry.StateRunning,
		PID:               99999999,
	}); err != nil {
		t.Fatal(err)
	}
	_, err = svc.PerformAccountHandoffWithOptions(context.Background(), nativeRuntimeID, "codex:target", ContinuityOptions{Reason: "MANUAL"})
	if err == nil || !strings.Contains(err.Error(), "source provider session ID is unknown") {
		t.Fatalf("native account handoff must still require a provider session id, got %v", err)
	}
}
