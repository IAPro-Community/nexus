package handoff

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// The target profile is read for the monitoring marker once, before the origin
// runtime is stopped. A competing instance can activate monitoring after that
// read and before the successor is admitted; the origin is already stopped by
// then, so a late refusal leaves the workspace with no writer and no successor.
// These tests pin the two windows of that race: the caller guard and the launch
// itself. Whatever mechanism reserves the target, the reservation must already
// be held in both.

// monitoringRaceLauncher parks the handoff in the launch window.
type monitoringRaceLauncher struct {
	attempted     chan struct{}
	release       chan struct{}
	activationErr error
	releaseErr    error
	calls         int
	opts          launcher.LaunchOptions
}

func newMonitoringRaceLauncher() *monitoringRaceLauncher {
	return &monitoringRaceLauncher{attempted: make(chan struct{}), release: make(chan struct{})}
}

func (l *monitoringRaceLauncher) Launch(_ context.Context, opts launcher.LaunchOptions) (*registry.RuntimeSession, error) {
	l.calls++
	l.opts = opts
	close(l.attempted)
	<-l.release

	// A competing instance reserves the target for monitoring right now, after
	// the origin stopped and before the successor starts.
	l.activationErr = profilepolicy.SetMonitoringOnly(opts.ProviderID, opts.ProfileID, true)

	// Always undo the reservation this instance made, so the successor can be
	// admitted: the assertion is about who won the race, not about the final
	// policy. Release fails closed for a profile that is now reserved, which is
	// the very behavior under test, so it is recorded rather than fatal.
	if l.activationErr == nil {
		l.releaseErr = profilepolicy.SetMonitoringOnly(opts.ProviderID, opts.ProfileID, false)
	}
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

func registerMonitoringRaceOrigin(t *testing.T, reg *registry.Registry, runtimeID string) {
	t.Helper()
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         runtimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-source",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               99999999, // no live provider process is started
	}); err != nil {
		t.Fatal(err)
	}
}

// TestContextHandoffOwnsTargetBeforeGuard: monitoring activation attempted from
// the caller guard must already be refused. The guard runs after the monitoring
// marker was read and before the origin stops.
func TestContextHandoffOwnsTargetBeforeGuard(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir()) // no git, no Maestro bridge, no provider CLI
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	sourceRuntimeID := "runtime-monitoring-guard-" + strings.Repeat("x", 160)
	registerMonitoringRaceOrigin(t, reg, sourceRuntimeID)

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	launch := &contextHandoffLauncher{}
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: launch})

	var activationErr error
	opts := ContinuityOptions{Reason: "QUOTA_EXHAUSTED", Guard: func(context.Context, registry.RuntimeSession, string, string) error {
		activationErr = profilepolicy.SetMonitoringOnly("codex", "target", true)
		if activationErr == nil {
			t.Cleanup(func() { _ = profilepolicy.SetMonitoringOnly("codex", "target", false) })
		}
		return nil
	}}

	next, err := svc.PerformContextHandoffWithOptions(context.Background(), sourceRuntimeID, "codex", "target", opts)
	if err != nil {
		t.Fatalf("handoff must complete when only a competing activation lost: %v", err)
	}
	if activationErr == nil {
		t.Fatal("monitoring activation must be refused while the handoff owns the target")
	}
	if !errors.Is(activationErr, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation must be refused as busy, got %v", activationErr)
	}
	if next == nil || launch.calls != 1 {
		t.Fatalf("successor must start: calls=%d", launch.calls)
	}
}

// TestContextHandoffOwnsTargetDuringLaunch: monitoring activation attempted
// while the successor is starting must also be refused. The origin is already
// stopped, so letting the reservation win would abandon the workspace.
func TestContextHandoffOwnsTargetDuringLaunch(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	sourceRuntimeID := "runtime-monitoring-launch-" + strings.Repeat("x", 160)
	registerMonitoringRaceOrigin(t, reg, sourceRuntimeID)

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	race := newMonitoringRaceLauncher()
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: race})

	type outcome struct {
		next *registry.RuntimeSession
		err  error
	}
	done := make(chan outcome, 1)
	go func() {
		next, err := svc.PerformContextHandoffWithOptions(context.Background(), sourceRuntimeID, "codex", "target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
		done <- outcome{next: next, err: err}
	}()

	select {
	case <-race.attempted:
	case <-time.After(10 * time.Second):
		t.Fatal("context handoff never reached the launcher")
	}
	close(race.release)
	result := <-done

	if race.releaseErr != nil {
		t.Fatalf("the test must be able to lift its own reservation: %v", race.releaseErr)
	}
	if race.activationErr == nil {
		t.Fatal("monitoring activation must be refused while the successor is starting: the origin is already stopped")
	}
	if !errors.Is(race.activationErr, profilepolicy.ErrProfileBusy) {
		t.Fatalf("activation must be refused as busy, got %v", race.activationErr)
	}
	if result.err != nil {
		t.Fatalf("the origin stopped, so the successor must start: %v", result.err)
	}
	origin, ok := reg.Get(sourceRuntimeID)
	if !ok || origin.State != registry.StateHandoff {
		t.Fatalf("origin must be replaced only by a started successor: %+v ok=%t", origin, ok)
	}
	if result.next == nil || result.next.State != registry.StateRunning {
		t.Fatalf("successor must be running: %+v", result.next)
	}
}

// TestContextHandoffPreservesOriginWhenTargetAlreadyReserved: when the
// reservation is already in place before the handoff starts, the handoff must
// refuse without stopping the origin.
func TestContextHandoffPreservesOriginWhenTargetAlreadyReserved(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	sourceRuntimeID := "runtime-monitoring-pre-" + strings.Repeat("x", 160)
	registerMonitoringRaceOrigin(t, reg, sourceRuntimeID)
	if err := profilepolicy.SetMonitoringOnly("codex", "target", true); err != nil {
		t.Fatalf("reserve target for monitoring: %v", err)
	}
	t.Cleanup(func() { _ = profilepolicy.SetMonitoringOnly("codex", "target", false) })

	drivers := driver.NewRegistry()
	drivers.Register(newContinuityGate(true, ""))
	svc := NewService(Dependencies{Registry: reg, Drivers: drivers, Launcher: refusingLauncher{}})

	_, err := svc.PerformContextHandoffWithOptions(context.Background(), sourceRuntimeID, "codex", "target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
	if err == nil {
		t.Fatal("handoff must refuse a target reserved for monitoring")
	}
	if !errors.Is(err, profilepolicy.ErrMonitoringOnly) && !errors.Is(err, profilepolicy.ErrProfileBusy) {
		t.Fatalf("handoff must refuse for the monitoring reservation, got %v", err)
	}
	origin, ok := reg.Get(sourceRuntimeID)
	if !ok || origin.State != registry.StateRunning {
		t.Fatalf("origin must stay running when the target is refused: %+v ok=%t", origin, ok)
	}
}
