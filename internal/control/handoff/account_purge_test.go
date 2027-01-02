package handoff

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// disposableWriter starts a throwaway process that stands in for the origin
// provider child, so the barrier sees a real live PID without touching any
func disposableWriter(t *testing.T, name string, args ...string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		t.Skipf("cannot start a disposable helper process: %v", err)
	}
	// Reap the child as soon as it exits: an unreaped zombie still answers
	// signal 0, which would make the barrier read a dead writer as alive.
	go func() { _ = cmd.Wait() }()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	return cmd
}
func waitForProcessGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if !registry.IsProcessAlive(pid) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("disposable process %d did not exit", pid)
}

func handoffRegistryWithSource(t *testing.T, runtimeID string, pid int, generation int64) *registry.Registry {
	t.Helper()
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID: runtimeID, ProviderID: "codex", ProfileID: "source",
		ProviderSessionID: "session-purge", Workspace: t.TempDir(),
		State: registry.StateRunning, PID: pid, ProviderGeneration: generation,
	}); err != nil {
		t.Fatal(err)
	}
	return reg
}

// A completed handoff parks its origin in HANDOFF with a terminal journal. That
// row has no writer, no SessionHost and no unresolved recovery, so purge must
// reclaim it instead of leaving dead origins behind until a CleanupStale sweep
// happens to relabel them.
func TestSuccessfulHandoffOriginIsPurgedAfterSettlement(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	writer := disposableWriter(t, "/bin/sleep", "0.2")
	reg := handoffRegistryWithSource(t, "settled-origin", writer.Process.Pid, time.Now().UnixNano())

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: &contextHandoffLauncher{}})
	if _, err := svc.PerformAccountHandoffWithOptions(context.Background(), "settled-origin", "codex:target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"}); err != nil {
		t.Fatalf("handoff must complete: %v", err)
	}
	origin, ok := reg.Get("settled-origin")
	if !ok || origin.State != registry.StateHandoff {
		t.Fatalf("completed handoff must leave a HANDOFF origin: %+v ok=%t", origin, ok)
	}
	operation, found, err := reg.ContinuityOperation("settled-origin")
	if err != nil || !found || operation.Stage != registry.ContinuityCompleted {
		t.Fatalf("origin journal must be terminal after completion: found=%t stage=%s err=%v", found, operation.Stage, err)
	}

	purged, err := reg.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	if purged != 1 {
		t.Fatalf("purge must reclaim the settled HANDOFF origin, purged=%d", purged)
	}
	if _, found := reg.Get("settled-origin"); found {
		t.Fatal("purge kept a HANDOFF origin whose handoff already completed")
	}
	again, err := reg.PurgeInactive()
	if err != nil || again != 0 {
		t.Fatalf("second purge pass must be idempotent: purged=%d err=%v", again, err)
	}
}

// The stop barrier refuses a handoff whose origin still writes. Once that writer
// is gone, the retried release settles the journal and purge reclaims the row;
// nothing is left for a separate cleanup sweep to find.
func TestRefusedBarrierOriginIsReclaimedAfterWriterDeath(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	writer := disposableWriter(t, "/bin/sleep", "60")
	reg := handoffRegistryWithSource(t, "refused-origin", writer.Process.Pid, time.Now().UnixNano())

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	launch := &contextHandoffLauncher{}
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: launch})
	if _, err := svc.PerformAccountHandoffWithOptions(context.Background(), "refused-origin", "codex:target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"}); err == nil {
		t.Fatal("handoff must be refused while the origin writer is alive")
	}
	if launch.calls != 0 {
		t.Fatalf("successor must never start after a barrier refusal: %d launches", launch.calls)
	}
	protected, _ := reg.Get("refused-origin")
	token := protected.Labels["nexus.continuity_claim"]
	if token == "" {
		t.Fatalf("refused barrier must keep the reservation while the writer may run: %+v", protected.Labels)
	}
	if purged, err := reg.PurgeInactive(); err != nil || purged != 0 {
		t.Fatalf("purge removed a refused origin whose writer may still run: purged=%d err=%v", purged, err)
	}

	_ = writer.Process.Kill()
	waitForProcessGone(t, writer.Process.Pid)

	// The release the failed handoff could not complete is retried once the
	// writer is verifiably gone; it must settle the journal, not require a
	// reconcile of a process that no longer exists.
	if err := reg.AbortContinuity("refused-origin", token); err != nil {
		t.Fatalf("release must settle after the writer is proven gone: %v", err)
	}
	settled, _ := reg.Get("refused-origin")
	if hasUnresolvedContinuityForTest(t, reg, "refused-origin") {
		t.Fatalf("journal must be terminal after the retried release: %+v", settled.Labels)
	}
	purged, err := reg.PurgeInactive()
	if err != nil {
		t.Fatal(err)
	}
	if purged != 1 {
		t.Fatalf("purge must reclaim the origin once its writer is gone, purged=%d", purged)
	}
}

// hasUnresolvedContinuityForTest observes the same terminal-journal rule the
// registry applies before deleting a row, through the public operation view.
func hasUnresolvedContinuityForTest(t *testing.T, reg *registry.Registry, runtimeID string) bool {
	t.Helper()
	operation, found, err := reg.ContinuityOperation(runtimeID)
	if err != nil {
		t.Fatalf("read operation: %v", err)
	}
	if !found {
		return false
	}
	return operation.Stage != registry.ContinuityCompleted && operation.Stage != registry.ContinuityAbandoned
}
