package handoff

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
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

func driverRegistryWith(d *continuityGate) *driver.Registry {
	drivers := driver.NewRegistry()
	drivers.Register(d)
	return drivers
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

// TestContinuityCancellationPreservesOriginBeforeTargetStart: a canceled caller
// must never stop the origin, persist an operation or launch a successor.
func TestContinuityCancellationPreservesOriginBeforeTargetStart(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	sourceRuntimeID := "runtime-cancel-" + strings.Repeat("x", 160)
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceRuntimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-cancel",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               99999999,
		Labels:            map[string]string{"role": "reviewer"},
	}); err != nil {
		t.Fatal(err)
	}
	launch := &contextHandoffLauncher{}
	svc := NewService(Dependencies{Registry: reg, Drivers: driverRegistryWith(newContinuityGate(true, "")), Launcher: launch})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.PerformContextHandoffWithOptions(ctx, sourceRuntimeID, "codex", "target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Fatalf("canceled context must abort before target start, got %v", err)
	}
	if launch.calls != 0 {
		t.Fatalf("canceled handoff launched %d successors", launch.calls)
	}
	origin, ok := reg.Get(sourceRuntimeID)
	if !ok || origin.State != registry.StateRunning || origin.ProviderID != "codex" || origin.ProfileID != "source" {
		t.Fatalf("origin must be preserved after cancellation: %+v ok=%t", origin, ok)
	}
	if origin.Labels["nexus.continuity_pending"] == "true" || origin.Labels["nexus.continuity_claim"] != "" {
		t.Fatalf("cancellation left a continuity reservation behind: %+v", origin.Labels)
	}
}

// TestContinuityContextHandoffPersistsCheckpointAndAgentIdentity proves the
// successful context handoff captures a durable checkpoint, preserves the
// Agent/project identity and starts exactly one successor.
func TestContinuityContextHandoffPersistsCheckpointAndAgentIdentity(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	sourceRuntimeID := "runtime-context-checkpoint-" + strings.Repeat("x", 140)
	const (
		agentID   = "agent-context-handoff"
		projectID = "project-context-handoff"
	)
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceRuntimeID,
		AgentID:           agentID,
		ProjectID:         projectID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-checkpoint",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               99999999,
		Labels:            map[string]string{"role": "reviewer", "nexus.continuity_hops": "1"},
	}); err != nil {
		t.Fatal(err)
	}
	launch := &contextHandoffLauncher{}
	svc := NewService(Dependencies{Registry: reg, Drivers: driverRegistryWith(newContinuityGate(true, "")), Launcher: launch})
	next, err := svc.PerformContextHandoffWithOptions(context.Background(), sourceRuntimeID, "codex", "target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
	if err != nil {
		t.Fatalf("context handoff must complete in this fixture: %v", err)
	}
	if launch.calls != 1 {
		t.Fatalf("successor launched %d times", launch.calls)
	}
	if launch.opts.AgentID != agentID || launch.opts.ProjectID != projectID {
		t.Fatalf("context launch lost Agent/project identity: %+v", launch.opts)
	}
	if next.ProviderID != "codex" || next.ProfileID != "target" {
		t.Fatalf("unexpected successor: %+v", next)
	}
	dataDir, dataErr := config.DataDir()
	if dataErr != nil {
		t.Fatal(dataErr)
	}
	checkpointFiles, globErr := filepath.Glob(filepath.Join(dataDir, "checkpoints", "cp-*.json"))
	if globErr != nil || len(checkpointFiles) == 0 {
		t.Fatalf("context handoff did not persist a checkpoint: files=%v err=%v", checkpointFiles, globErr)
	}
	raw, readErr := os.ReadFile(checkpointFiles[0])
	if readErr != nil {
		t.Fatal(readErr)
	}
	var cp WorkCheckpoint
	if jsonErr := json.Unmarshal(raw, &cp); jsonErr != nil {
		t.Fatalf("decode persisted checkpoint: %v", jsonErr)
	}
	if cp.SourceRuntimeID != sourceRuntimeID || cp.SourceProvider != "codex" || cp.SourceProfile != "source" || cp.Workspace == "" {
		t.Fatalf("persisted checkpoint lost source identity: %+v", cp)
	}
	lineageFiles, lineageErr := filepath.Glob(filepath.Join(dataDir, "lineage", "lin-ctx-*.json"))
	if lineageErr != nil || len(lineageFiles) == 0 {
		t.Fatalf("context handoff did not persist lineage: files=%v err=%v", lineageFiles, lineageErr)
	}
	lineageRaw, readErr := os.ReadFile(lineageFiles[0])
	if readErr != nil {
		t.Fatal(readErr)
	}
	var lineage LineageRecord
	if jsonErr := json.Unmarshal(lineageRaw, &lineage); jsonErr != nil {
		t.Fatalf("decode persisted lineage: %v", jsonErr)
	}
	if lineage.CheckpointID != cp.CheckpointID || lineage.Type != "CONTEXT_HANDOFF" {
		t.Fatalf("lineage does not reference the persisted checkpoint: %+v cp=%s", lineage, cp.CheckpointID)
	}
}

// TestContinuityCancellationPreservesOriginAndLeavesRecoveryExplicit proves that
// canceling while the origin is being stopped never launches a successor and
// leaves the live origin intact with the unresolved journal explicit.
func TestContinuityCancellationPreservesOriginAndLeavesRecoveryExplicit(t *testing.T) {
	isolateContinuityFixture(t)
	t.Setenv("PATH", t.TempDir())
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	child := exec.Command(os.Args[0], "-test.run=^TestContinuityHelperProcess$")
	child.Env = append(os.Environ(), "NEXUS_CONTINUITY_HELPER_ROLE=sleep")
	if err := child.Start(); err != nil {
		t.Fatalf("start disposable source process: %v", err)
	}
	reaped := make(chan struct{})
	go func() {
		_, _ = child.Process.Wait()
		close(reaped)
	}()
	t.Cleanup(func() {
		_ = child.Process.Kill()
		<-reaped
	})
	sourceRuntimeID := "runtime-cancel-stop-" + strings.Repeat("x", 140)
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:         sourceRuntimeID,
		ProviderID:        "codex",
		ProfileID:         "source",
		ProviderSessionID: "session-cancel-stop",
		Workspace:         t.TempDir(),
		State:             registry.StateRunning,
		PID:               child.Process.Pid,
		Labels:            map[string]string{"role": "reviewer"},
	}); err != nil {
		t.Fatal(err)
	}
	launch := &contextHandoffLauncher{}
	svc := NewService(Dependencies{
		Registry: reg,
		Drivers:  driverRegistryWith(newContinuityGate(true, "")),
		Launcher: launch,
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		_, err := svc.PerformAccountHandoffWithOptions(ctx, sourceRuntimeID, "codex:target", ContinuityOptions{Reason: "QUOTA_EXHAUSTED"})
		done <- err
	}()

	deadline := time.Now().Add(3 * time.Second)
	stopping := false
	for time.Now().Before(deadline) {
		operation, found, err := reg.ContinuityOperation(sourceRuntimeID)
		if err == nil && found && operation.Stage == registry.ContinuitySourceStopping {
			stopping = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !stopping {
		t.Fatal("handoff never reached SOURCE_STOPPING")
	}
	cancel()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "canceled before target start") {
			t.Fatalf("canceled handoff must abort before target start, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("canceled handoff did not return")
	}
	if launch.calls != 0 {
		t.Fatalf("canceled handoff launched %d successors", launch.calls)
	}
	origin, ok := reg.Get(sourceRuntimeID)
	if !ok || origin.State != registry.StateRunning || origin.ProviderID != "codex" || origin.ProfileID != "source" {
		t.Fatalf("origin must be preserved after cancellation: %+v ok=%t", origin, ok)
	}
	if !registry.IsProcessAlive(child.Process.Pid) {
		t.Fatal("disposable source process was killed by a canceled handoff")
	}
	token := origin.Labels["nexus.continuity_claim"]
	if token == "" {
		t.Fatal("live origin should keep the unresolved reservation for explicit recovery")
	}
	if err := reg.AbortContinuity(sourceRuntimeID, token); err == nil || !strings.Contains(err.Error(), "recovery") {
		t.Fatalf("abort must refuse while the source may still write, got %v", err)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-reaped
	if err := reg.AbortContinuity(sourceRuntimeID, token); err != nil {
		t.Fatalf("abort must settle after the source writer exits: %v", err)
	}
	cleared, ok := reg.Get(sourceRuntimeID)
	if !ok || cleared.Labels["nexus.continuity_pending"] == "true" || cleared.Labels["nexus.continuity_claim"] != "" {
		t.Fatalf("settled origin still holds a reservation: %+v ok=%t", cleared, ok)
	}
}
