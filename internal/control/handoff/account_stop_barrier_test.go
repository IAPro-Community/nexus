package handoff

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// TestAccountHandoffRefusesSourceThatMayStillWrite pins the H3 stop barrier
// against live-origin shapes whose writer cannot be ruled out:
//
//   - a legacy row without a ProviderGeneration: PID reuse is unprovable, so the
//     bare live PID keeps the barrier closed;
//   - a row whose recorded generation matches the live process: the
//     generation-aware probe still proves the writer is alive.
//
// A recorded generation that provably predates the live PID is PID reuse rather
// than a writer, and must not block a safe handoff; that rule lives in
// account_generation_barrier_test.go.
func TestAccountHandoffRefusesSourceThatMayStillWrite(t *testing.T) {
	for _, tc := range []struct {
		name       string
		generation int64
	}{
		{"legacy row without generation", 0},
		{"recorded generation matches the live writer", time.Now().UnixNano()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			isolateContinuityFixture(t)
			t.Setenv("PATH", t.TempDir()) // no git, no Maestro bridge, no provider CLI
			reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
			// A runtime id longer than the IPC socket limit makes the stop request
			// fail immediately, so the test never dials a provider-owned endpoint.
			sourceRuntimeID := "runtime-account-barrier-" + strings.Repeat("x", 160)
			if err := reg.Register(registry.RuntimeSession{
				RuntimeID:          sourceRuntimeID,
				ProviderID:         "codex",
				ProfileID:          "source",
				ProviderSessionID:  "session-barrier",
				Workspace:          t.TempDir(),
				State:              registry.StateRunning,
				PID:                os.Getpid(),
				ProviderGeneration: tc.generation,
			}); err != nil {
				t.Fatal(err)
			}
			source, _ := reg.Get(sourceRuntimeID)
			if !sourceMayStillWrite(source) {
				t.Fatalf("fixture must leave a possible writer: %+v", source)
			}

			launch := &contextHandoffLauncher{}
			drivers := driver.NewRegistry()
			drivers.Register(newContinuityGate(true, ""))
			svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: launch})

			_, err := svc.PerformAccountHandoffWithOptions(context.Background(), sourceRuntimeID, "codex:target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
			if err == nil || !strings.Contains(err.Error(), "did not stop within policy") {
				t.Fatalf("account handoff must refuse while the source writer is not verifiably stopped, got %v", err)
			}
			if launch.calls != 0 {
				t.Fatalf("successor must never start while the source may still write the session: %d launches", launch.calls)
			}
			origin, ok := reg.Get(sourceRuntimeID)
			if !ok || origin.State != registry.StateRunning {
				t.Fatalf("origin runtime must be preserved after the barrier refusal: %+v ok=%t", origin, ok)
			}
		})
	}
}
