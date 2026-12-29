package launcher

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestMain(m *testing.M) {
	// The sandbox provider run executes this same binary as a containment
	// supervisor; dispatch it before the test harness treats the argv as tests.
	if ok, args := containment.IsSupervisorInvocation(os.Args[1:]); ok {
		os.Exit(containment.RunSupervisor(args))
	}
	// Helper subprocesses inherit the parent's isolated data dir through
	// NEXUS_TEST_DATA_DIR instead of creating a throwaway dir they will never
	// remove (they exit inside the helper test body before TestMain cleanup).
	testDir := os.Getenv("NEXUS_TEST_DATA_DIR")
	ownedDir := false
	if testDir == "" {
		if dir, err := os.MkdirTemp("", "ai-control-launcher-test-*"); err == nil {
			testDir = dir
			ownedDir = true
			_ = os.Setenv("NEXUS_TEST_DATA_DIR", testDir)
		}
	}
	if testDir != "" {
		_ = os.Setenv("AI_MANAGER_DATA_DIR", testDir)
		_ = os.Setenv("AI_CLI_DATA_DIR", testDir)
	}
	registry.ResetDefaultRegistryForTest()
	code := m.Run()
	registry.ResetDefaultRegistryForTest()
	CloseSharedHostBridges()
	if ownedDir {
		_ = os.RemoveAll(testDir)
	}
	os.Exit(code)
}

type failBuildCommandDriver struct {
	*driver.FakeDriver
}

func (d *failBuildCommandDriver) ProviderID() string { return "fake" }

func (d *failBuildCommandDriver) BuildCommand(context.Context, model.Profile, []string) (string, []string, []string, error) {
	return "", nil, nil, fmt.Errorf("logical provider binary is intentionally unavailable on host")
}

func TestCustomTargetProviderProcessHelper(t *testing.T) {
	if os.Getenv("GO_WANT_CUSTOM_TARGET_PROVIDER") != "1" {
		return
	}
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

func TestRuntimeLauncherCustomTargetDoesNotRequireProviderBinaryOnHost(t *testing.T) {
	l := NewLauncher()
	drivers := driver.NewRegistry()
	drivers.Register(&failBuildCommandDriver{FakeDriver: driver.NewFakeDriver()})
	l.drivers = drivers

	// CI runners under load can exceed a 3s handshake; a tight timeout here
	// kills the whole test binary ("signal: killed") instead of failing the
	// single test. 15s keeps the test fast while tolerating load.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	template := fmt.Sprintf(`"%s" -test.run=TestCustomTargetProviderProcessHelper {args}`, filepath.ToSlash(exe))

	sess, err := l.Launch(ctx, LaunchOptions{
		RuntimeID:  "rt-custom-target-no-provider-bin",
		ProviderID: "fake",
		ProfileID:  "default",
		Workspace:  t.TempDir(),
		Standalone: true,
		Timeout:    10 * time.Second,
		Environment: map[string]string{
			"GO_WANT_CUSTOM_TARGET_PROVIDER": "1",
		},
		Options: map[string]any{
			"execution_adapter": "command_template",
			"command_template":  template,
			"target_kind":       "custom",
		},
	})
	if err != nil {
		t.Fatalf("custom target unexpectedly required provider BuildCommand: %v", err)
	}
	if sess.ProviderID != "fake" || sess.Binary == "" {
		t.Fatalf("logical provider/session metadata lost: %#v", sess)
	}
	if sess.Labels["nexus.execution_adapter"] != "command_template" ||
		sess.Labels["nexus.target_kind"] != "custom" {
		t.Fatalf("custom target metadata missing from runtime session: %#v", sess.Labels)
	}
	if err := l.Stop(sess.RuntimeID); err != nil {
		// Standalone stop may report the protocol close as part of teardown;
		// the important assertion is that launch succeeded without BuildCommand.
		t.Logf("custom target stop: %v", err)
	}
}

func TestRuntimeLauncher_StandaloneLaunchAndHandshake(t *testing.T) {
	l := NewLauncher()
	l.drivers = driver.NewRegistry()
	l.drivers.Register(driver.NewFakeDriver())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	runtimeID := "rt-launcher-test"
	opts := LaunchOptions{
		RuntimeID:  runtimeID,
		ProviderID: "fake",
		ProfileID:  "default",
		Workspace:  os.TempDir(),
		Standalone: true,
		Timeout:    3 * time.Second,
		Labels:     map[string]string{"nexus.interactive_lead": "true"},
	}

	sess, err := l.Launch(ctx, opts)
	if err != nil {
		t.Fatalf("launcher failed: %v", err)
	}
	if sess.RuntimeID != runtimeID {
		t.Errorf("expected runtime ID %s, got %s", runtimeID, sess.RuntimeID)
	}
	if sess.State != "RUNNING" {
		t.Errorf("expected state RUNNING, got %s", sess.State)
	}
	if sess.PID <= 0 {
		t.Errorf("expected provider PID from status handshake, got %d", sess.PID)
	}
	if sess.HostPID <= 0 {
		t.Errorf("expected host PID from status handshake, got %d", sess.HostPID)
	}
	if sess.ProviderGeneration <= 0 {
		t.Errorf("expected non-zero provider generation from status handshake, got %d", sess.ProviderGeneration)
	}
	if sess.HostGeneration <= 0 {
		t.Errorf("expected non-zero host generation from status handshake, got %d", sess.HostGeneration)
	}
	if sess.Labels["nexus.interactive_lead"] != "true" {
		t.Fatalf("expected launcher labels to persist, got %#v", sess.Labels)
	}

	persisted, ok := l.reg.Get(runtimeID)
	if !ok {
		t.Fatalf("expected launched runtime %s in registry", runtimeID)
	}
	if persisted.PID != sess.PID || persisted.ProviderGeneration != sess.ProviderGeneration {
		t.Fatalf("registry lost provider identity: persisted pid=%d generation=%d, returned pid=%d generation=%d", persisted.PID, persisted.ProviderGeneration, sess.PID, sess.ProviderGeneration)
	}
	if persisted.HostPID != sess.HostPID || persisted.HostGeneration != sess.HostGeneration {
		t.Fatalf("registry lost host identity: persisted host=%d generation=%d, returned host=%d generation=%d", persisted.HostPID, persisted.HostGeneration, sess.HostPID, sess.HostGeneration)
	}
}

func TestKillProcessTerminatesChild(t *testing.T) {
	cmd := startLongRunningTestProcess(t)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	KillProcess(pid)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("process was not killed")
	}
	if registry.IsProcessAlive(pid) {
		t.Fatal("killed PID still reports alive")
	}
}

func TestForceKillSessionDoesNotSignalCurrentProcess(t *testing.T) {
	currentPID := os.Getpid()
	sess := registry.RuntimeSession{
		RuntimeID: "rt-self-protection",
		PID:       currentPID,
		HostPID:   currentPID,
		State:     registry.StateRunning,
	}
	if err := forceKillSession(sess.RuntimeID, sess, true); err != nil {
		t.Fatalf("self-protection force kill returned error: %v", err)
	}
	if sessionProcessAlive(sess, true) {
		t.Fatal("current Nexus process identity must not be treated as a killable runtime child")
	}
}

func TestForceKillSessionRemovesGenerationVerifiedHost(t *testing.T) {
	cmd := startLongRunningTestProcess(t)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	sess := registry.RuntimeSession{
		RuntimeID:      "rt-force-kill",
		HostPID:        pid,
		HostGeneration: time.Now().UnixNano(),
		State:          registry.StateStarting,
	}
	if err := forceKillSession(sess.RuntimeID, sess, true); err != nil {
		t.Fatalf("forceKillSession rejected verified host: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("host PID %d still alive after forceKillSession", pid)
	}
	if registry.IsProcessAlive(pid) {
		t.Fatalf("reaped host PID %d still reports alive", pid)
	}
}

func TestForceKillSessionRejectsLiveProcessWithoutGeneration(t *testing.T) {
	cmd := startLongRunningTestProcess(t)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}()
	sess := registry.RuntimeSession{
		RuntimeID: "rt-force-kill-no-generation",
		HostPID:   cmd.Process.Pid,
		State:     registry.StateStarting,
	}
	if err := forceKillSession(sess.RuntimeID, sess, true); err == nil {
		t.Fatal("expected forceKillSession to fail closed without host generation")
	}
	if !registry.IsProcessAlive(cmd.Process.Pid) {
		t.Fatal("unverified host PID was killed")
	}
}

func TestForceKillSessionRemovesGenerationVerifiedProvider(t *testing.T) {
	cmd := startLongRunningTestProcess(t)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	pid := cmd.Process.Pid
	sess := registry.RuntimeSession{
		RuntimeID:          "rt-force-kill-provider",
		PID:                pid,
		ProviderGeneration: time.Now().UnixNano(),
		HostPID:            os.Getpid(),
		State:              registry.StateStarting,
	}
	if err := forceKillSession(sess.RuntimeID, sess, true); err != nil {
		t.Fatalf("forceKillSession rejected verified provider: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatalf("provider PID %d still alive after forceKillSession", pid)
	}
	if registry.IsProcessAlive(pid) {
		t.Fatalf("reaped provider PID %d still reports alive", pid)
	}
}

func TestLaunchMissingWorkspaceDirectoryFails(t *testing.T) {
	l := NewLauncher()
	drivers := driver.NewRegistry()
	drivers.Register(driver.NewFakeDriver())
	l.drivers = drivers

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	missingDir := filepath.Join(t.TempDir(), "non-existent-workspace")
	_, err := l.Launch(ctx, LaunchOptions{
		RuntimeID:  "rt-missing-ws",
		ProviderID: "fake",
		ProfileID:  "default",
		Workspace:  missingDir,
	})
	if err == nil {
		t.Fatal("expected Launch to fail for non-existent workspace directory, got nil")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("expected 'does not exist' error, got: %v", err)
	}
}

func TestDefaultLauncherRebindsToCurrentRegistrySingleton(t *testing.T) {
	previous := registry.DefaultRegistry()
	t.Cleanup(registry.ResetDefaultRegistryForTest)
	registry.ResetDefaultRegistryForTest()

	rebound := registry.DefaultRegistry()
	if rebound == previous {
		t.Fatal("reset did not replace the default registry")
	}
	if got := Default().reg; got != rebound {
		t.Fatal("launcher.Default() kept a stale registry captured before the reset")
	}
}
