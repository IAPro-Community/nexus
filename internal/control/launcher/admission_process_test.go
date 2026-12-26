package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// Child helper environment. The children re-execute this test binary, so the
// admission serialization really happens between separate OS processes that
// share one data directory: no in-process mutex can fake the cross-process
// ordering the task demands.
const (
	admissionChildModeEnv      = "NEXUS_ADMISSION_CHILD_MODE"
	admissionChildGateEnv      = "NEXUS_ADMISSION_GATE"
	admissionChildGoEnv        = "NEXUS_ADMISSION_GO"
	admissionChildReadyEnv     = "NEXUS_ADMISSION_READY"
	admissionChildStopEnv      = "NEXUS_ADMISSION_STOP"
	admissionChildProviderEnv  = "NEXUS_ADMISSION_PROVIDER"
	admissionChildProfileEnv   = "NEXUS_ADMISSION_PROFILE"
	admissionChildWorkspaceEnv = "NEXUS_ADMISSION_WORKSPACE"
	admissionChildHoldPIDEnv   = "NEXUS_ADMISSION_HOLD_PID"
)

// Child exit codes keep the parent assertions readable even when the child
// crashes before it can report an outcome file.
const (
	childExitMonitoringRefused = 10
	childExitLaunchFailed      = 11
	childExitActivationRefused = 20
	childExitActivationFailed  = 22
	childExitActivationOk      = 30
	childExitAdmitOk           = 40
	childExitAdmitBusy         = 50
	childExitAdmitUnavailable  = 60
	childExitHoldStopped       = 45
	childExitHoldFailed        = 46
	childExitReconcileOk       = 70
	childExitReconcileFailed   = 72
)

type admissionGateDriver struct{ *driver.FakeDriver }

// BuildCommand runs inside the launch window: the launcher has already
// acquired the admission reservation when this hook runs, which is exactly the
// window the parent inspects.
func (d *admissionGateDriver) BuildCommand(_ context.Context, _ model.Profile, _ []string) (string, []string, []string, error) {
	if gate := os.Getenv(admissionChildGateEnv); gate != "" {
		if err := os.WriteFile(gate, []byte("admitted\n"), 0600); err != nil {
			return "", nil, nil, err
		}
		if goPath := os.Getenv(admissionChildGoEnv); goPath != "" {
			if err := waitForAdmissionPath(goPath, 15*time.Second); err != nil {
				return "", nil, nil, err
			}
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return "", nil, nil, err
	}
	return exe, []string{"-test.run=^TestMonitoringWorkerProcessHelper$"}, os.Environ(), nil
}

// TestMonitoringAdmissionHelperProcess is the multiprocess body.
func TestMonitoringAdmissionHelperProcess(t *testing.T) {
	mode := os.Getenv(admissionChildModeEnv)
	if mode == "" {
		return
	}
	provider := os.Getenv(admissionChildProviderEnv)
	profile := os.Getenv(admissionChildProfileEnv)
	workspace := os.Getenv(admissionChildWorkspaceEnv)
	if provider == "" || profile == "" {
		t.Fatalf("child needs provider/profile, got %q/%q", provider, profile)
	}
	switch mode {
	case "launch":
		drivers := driver.NewRegistry()
		drivers.Register(&admissionGateDriver{FakeDriver: driver.NewFakeDriver()})
		l := NewLauncher()
		l.drivers = drivers
		sess, err := l.Launch(context.Background(), LaunchOptions{
			ProviderID: provider,
			ProfileID:  profile,
			Workspace:  workspace,
			Standalone: true,
			Timeout:    5 * time.Second,
		})
		if err != nil {
			if errors.Is(err, profilepolicy.ErrMonitoringOnly) {
				os.Exit(childExitMonitoringRefused)
			}
			fmt.Fprintf(os.Stderr, "launch child failed: %v\n", err)
			os.Exit(childExitLaunchFailed)
		}
		if ready := os.Getenv(admissionChildReadyEnv); ready != "" {
			if err := os.WriteFile(ready, []byte(sess.RuntimeID+"\n"), 0600); err != nil {
				fmt.Fprintf(os.Stderr, "ready file: %v\n", err)
				os.Exit(childExitLaunchFailed)
			}
		}
		if stop := os.Getenv(admissionChildStopEnv); stop != "" {
			if err := waitForAdmissionPath(stop, 15*time.Second); err != nil {
				fmt.Fprintf(os.Stderr, "stop gate: %v\n", err)
				os.Exit(childExitLaunchFailed)
			}
		}
		_ = l.Stop(sess.RuntimeID)
		if err := waitForAdmissionSessionEnd(l.reg, sess.RuntimeID, 15*time.Second); err != nil {
			fmt.Fprintf(os.Stderr, "runtime end: %v\n", err)
			os.Exit(childExitLaunchFailed)
		}
		os.Exit(0)
	case "activate":
		err := profilepolicy.SetMonitoringOnly(provider, profile, true)
		switch {
		case err == nil:
			os.Exit(childExitActivationOk)
		case errors.Is(err, profilepolicy.ErrProfileBusy):
			os.Exit(childExitActivationRefused)
		default:
			fmt.Fprintf(os.Stderr, "activation child failed: %v\n", err)
			os.Exit(childExitActivationFailed)
		}
	case "admit":
		_, err := profilepolicy.AdmitExecution(provider, profile)
		switch {
		case err == nil:
			os.Exit(childExitAdmitOk)
		case errors.Is(err, profilepolicy.ErrProfileBusy):
			os.Exit(childExitAdmitBusy)
		case errors.Is(err, profilepolicy.ErrAdmissionUnavailable):
			os.Exit(childExitAdmitUnavailable)
		default:
			fmt.Fprintf(os.Stderr, "admit child failed: %v\n", err)
			os.Exit(childExitLaunchFailed)
		}
	case "hold":
		// Reserve and record this process's own real identity, then stay alive
		// without releasing. The reservation is fully attributable to a live
		// process that may still write, so a restart must keep it blocked until
		// that process's death is proven.
		admission, err := profilepolicy.AdmitExecution(provider, profile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "hold child admit failed: %v\n", err)
			os.Exit(childExitHoldFailed)
		}
		if err := admission.RecordProcess("", os.Getpid(), 0, 0, 0); err != nil {
			fmt.Fprintf(os.Stderr, "hold child record process: %v\n", err)
			os.Exit(childExitHoldFailed)
		}
		if pidFile := os.Getenv(admissionChildHoldPIDEnv); pidFile != "" {
			if err := os.WriteFile(pidFile, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600); err != nil {
				fmt.Fprintf(os.Stderr, "hold child pid file: %v\n", err)
				os.Exit(childExitHoldFailed)
			}
		}
		time.Sleep(60 * time.Second)
		os.Exit(childExitHoldStopped)
	case "admit-crash":
		// Reserve, record a provably dead process identity and vanish without
		// releasing: the restarted parent must reconcile only the dead proof.
		admission, err := profilepolicy.AdmitExecution(provider, profile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "admit-crash child failed: %v\n", err)
			os.Exit(childExitLaunchFailed)
		}
		// RecordProcess derives the real start generation itself (and tolerates
		// platforms that cannot expose one), so recording the child PID is
		// enough to make its absence provable after this process exits.
		if err := admission.RecordProcess("", os.Getpid(), 0, 0, 0); err != nil {
			fmt.Fprintf(os.Stderr, "record process: %v\n", err)
			os.Exit(childExitLaunchFailed)
		}
		os.Exit(childExitAdmitOk)
	case "reconcile":
		if err := profilepolicy.ReconcileAdmissions(); err != nil {
			fmt.Fprintf(os.Stderr, "reconcile child failed: %v\n", err)
			os.Exit(childExitReconcileFailed)
		}
		os.Exit(childExitReconcileOk)
	}
	os.Exit(childExitLaunchFailed)
}

func admissionDataDir(t *testing.T, profiles ...string) string {
	t.Helper()
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	names := append([]string{"sample"}, profiles...)
	for _, name := range names {
		root := filepath.Join(data, "profiles", "fake", name)
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"provider":"fake","name":%q}`, name)
		if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return data
}

func startAdmissionChild(t *testing.T, data string, mode string, extraEnv ...string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestMonitoringAdmissionHelperProcess$")
	cmd.Env = append(os.Environ(),
		"NEXUS_DATA_DIR="+data,
		"AI_CLI_DATA_DIR="+data,
		"AI_MANAGER_DATA_DIR="+data,
		admissionChildModeEnv+"="+mode,
		admissionChildProviderEnv+"=fake",
		admissionChildProfileEnv+"=sample",
	)
	cmd.Env = append(cmd.Env, extraEnv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return cmd
}

// runAdmissionChild reports the child exit code; a clean exit is code 0.
func runAdmissionChild(t *testing.T, data string, mode string, extraEnv ...string) int {
	t.Helper()
	cmd := startAdmissionChild(t, data, mode, extraEnv...)
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err == nil {
			return 0
		}
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("child %s did not run: %v", mode, err)
		}
		return exitErr.ExitCode()
	case <-time.After(30 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("child %s timed out", mode)
		return -1
	}
}

func waitForAdmissionPath(path string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if _, err := os.Stat(path); err == nil {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for %s", path)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func admissionCounter(t *testing.T, counter string) int {
	t.Helper()
	raw, err := os.ReadFile(counter)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		t.Fatal(err)
	}
	return strings.Count(string(raw), "started\n")
}

func admissionMarker(t *testing.T, data string) bool {
	t.Helper()
	_, err := os.Lstat(filepath.Join(data, "profiles", "fake", "sample", "monitoring-only"))
	if err != nil {
		if os.IsNotExist(err) {
			return false
		}
		t.Fatal(err)
	}
	return true
}

func mustReadAdmissionFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// waitForAdmissionSessionEnd waits until the runtime row reaches a terminal
// state, so the restarted child observes a finished session instead of a
// still-active one. The launcher's Stop already waited for the processes.
func waitForAdmissionSessionEnd(reg *registry.Registry, runtimeID string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		session, ok := reg.Get(runtimeID)
		if !ok {
			return nil
		}
		switch session.State {
		case registry.StateStopped, registry.StateFailed, registry.StateStale:
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("runtime %s stayed %s", runtimeID, session.State)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestMonitoringAdmissionAcrossProcesses is the canonical multiprocess
// regression for the monitoring-only admission race.
func TestMonitoringAdmissionAcrossProcesses(t *testing.T) {
	t.Run("reserved launch blocks activation, single victory, one worker", func(t *testing.T) {
		data := admissionDataDir(t)
		registry.ResetDefaultRegistryForTest()
		t.Cleanup(registry.ResetDefaultRegistryForTest)
		counter := filepath.Join(t.TempDir(), "starts")
		t.Setenv("NEXUS_MONITOR_TEST_COUNTER", counter)
		gate := filepath.Join(t.TempDir(), "gate")
		goPath := filepath.Join(t.TempDir(), "go")
		ready := filepath.Join(t.TempDir(), "ready")
		stop := filepath.Join(t.TempDir(), "stop")
		workspace := t.TempDir()
		launcher := startAdmissionChild(t, data, "launch",
			"NEXUS_MONITOR_TEST_COUNTER="+counter,
			admissionChildGateEnv+"="+gate,
			admissionChildGoEnv+"="+goPath,
			admissionChildReadyEnv+"="+ready,
			admissionChildStopEnv+"="+stop,
			admissionChildWorkspaceEnv+"="+workspace,
		)
		launcherDone := make(chan error, 1)
		go func() { launcherDone <- launcher.Wait() }()

		if err := waitForAdmissionPath(gate, 15*time.Second); err != nil {
			_ = launcher.Process.Kill()
			t.Fatalf("launch child never reserved: %v", err)
		}
		if got := admissionCounter(t, counter); got != 0 {
			_ = launcher.Process.Kill()
			t.Fatalf("worker must not start while the launch window is open, got %d", got)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationRefused {
			_ = launcher.Process.Kill()
			t.Fatalf("activation during the launch window must be refused, exit=%d", code)
		}
		if admissionMarker(t, data) {
			_ = launcher.Process.Kill()
			t.Fatal("refused activation must not write the marker")
		}
		if err := os.WriteFile(goPath, []byte("go\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := waitForAdmissionPath(ready, 15*time.Second); err != nil {
			_ = launcher.Process.Kill()
			t.Fatalf("launch child never reported the runtime: %v", err)
		}
		deadline := time.Now().Add(10 * time.Second)
		for admissionCounter(t, counter) < 1 {
			if time.Now().After(deadline) {
				_ = launcher.Process.Kill()
				t.Fatal("worker did not start after admission")
			}
			time.Sleep(10 * time.Millisecond)
		}
		runtimeID := strings.TrimSpace(mustReadAdmissionFile(t, ready))
		reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
		session, ok := reg.Get(runtimeID)
		if !ok {
			_ = launcher.Process.Kill()
			t.Fatal("launched runtime must be traceable in the registry")
		}
		if !session.IsActive() {
			_ = launcher.Process.Kill()
			t.Fatalf("runtime must stay active during activation attempts, got %s", session.State)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationRefused {
			_ = launcher.Process.Kill()
			t.Fatalf("activation with a traceable runtime must be refused, exit=%d", code)
		}
		if admissionMarker(t, data) {
			_ = launcher.Process.Kill()
			t.Fatal("refused activation must not write the marker")
		}
		if err := os.WriteFile(stop, []byte("stop\n"), 0600); err != nil {
			t.Fatal(err)
		}
		select {
		case err := <-launcherDone:
			if err != nil {
				t.Fatalf("launch child exited with error: %v", err)
			}
		case <-time.After(20 * time.Second):
			_ = launcher.Process.Kill()
			t.Fatal("launch child did not stop in time")
		}
		if got := admissionCounter(t, counter); got != 1 {
			t.Fatalf("exactly one work process must have started, got %d", got)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationOk {
			t.Fatalf("activation must succeed once the runtime ended, exit=%d", code)
		}
		if !admissionMarker(t, data) {
			t.Fatal("successful activation must persist the marker")
		}
	})

	t.Run("activation wins the race and admission is refused", func(t *testing.T) {
		data := admissionDataDir(t)
		registry.ResetDefaultRegistryForTest()
		t.Cleanup(registry.ResetDefaultRegistryForTest)
		counter := filepath.Join(t.TempDir(), "starts")
		t.Setenv("NEXUS_MONITOR_TEST_COUNTER", counter)
		workspace := t.TempDir()
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationOk {
			t.Fatalf("activation must win the race first, exit=%d", code)
		}
		launcher := startAdmissionChild(t, data, "launch",
			"NEXUS_MONITOR_TEST_COUNTER="+counter,
			admissionChildWorkspaceEnv+"="+workspace,
		)
		done := make(chan error, 1)
		go func() { done <- launcher.Wait() }()
		select {
		case err := <-done:
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != childExitMonitoringRefused {
				t.Fatalf("admission must lose the race after activation, err=%v", err)
			}
		case <-time.After(30 * time.Second):
			_ = launcher.Process.Kill()
			t.Fatal("refused launch child did not exit in time")
		}
		if got := admissionCounter(t, counter); got != 0 {
			t.Fatalf("losing launch must not start any work process, got %d", got)
		}
	})

	t.Run("restart keeps the block while the holder process is alive", func(t *testing.T) {
		data := admissionDataDir(t)
		registry.ResetDefaultRegistryForTest()
		t.Cleanup(registry.ResetDefaultRegistryForTest)
		pidFile := filepath.Join(t.TempDir(), "holder.pid")
		holder := startAdmissionChild(t, data, "hold", admissionChildHoldPIDEnv+"="+pidFile)
		holderDone := make(chan error, 1)
		go func() { holderDone <- holder.Wait() }()
		stopHolder := func() {
			_ = holder.Process.Kill()
			<-holderDone
		}
		t.Cleanup(func() {
			_ = holder.Process.Kill()
		})
		if err := waitForAdmissionPath(pidFile, 15*time.Second); err != nil {
			t.Fatalf("hold child never recorded its reservation: %v", err)
		}
		holderPID, err := strconv.Atoi(strings.TrimSpace(mustReadAdmissionFile(t, pidFile)))
		if err != nil || holderPID <= 0 {
			t.Fatalf("holder pid file invalid: %v", err)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationRefused {
			t.Fatalf("restart must preserve the block while the holder process lives, exit=%d", code)
		}
		if code := runAdmissionChild(t, data, "reconcile"); code != childExitReconcileOk {
			t.Fatalf("reconcile child failed, exit=%d", code)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationRefused {
			t.Fatalf("a live holder must stay blocked after reconciliation, exit=%d", code)
		}
		stopHolder()
		if code := runAdmissionChild(t, data, "reconcile"); code != childExitReconcileOk {
			t.Fatalf("reconcile after holder death failed, exit=%d", code)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationOk {
			t.Fatalf("proven dead holder must be reconciled, exit=%d", code)
		}
	})

	t.Run("proven dead process identity is reconciled", func(t *testing.T) {
		data := admissionDataDir(t)
		registry.ResetDefaultRegistryForTest()
		t.Cleanup(registry.ResetDefaultRegistryForTest)
		if code := runAdmissionChild(t, data, "admit-crash"); code != childExitAdmitOk {
			t.Fatalf("admit-crash child failed, exit=%d", code)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationRefused {
			t.Fatalf("crashed reservation must keep blocking before reconciliation, exit=%d", code)
		}
		if code := runAdmissionChild(t, data, "reconcile"); code != childExitReconcileOk {
			t.Fatalf("reconcile of a proven dead owner failed, exit=%d", code)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationOk {
			t.Fatalf("proven dead reservation must be reconciled, exit=%d", code)
		}
	})

	t.Run("read errors fail closed in a separate process", func(t *testing.T) {
		data := admissionDataDir(t)
		registry.ResetDefaultRegistryForTest()
		t.Cleanup(registry.ResetDefaultRegistryForTest)
		if err := os.WriteFile(filepath.Join(data, "monitoring-admission.json"), []byte("{not-json"), 0600); err != nil {
			t.Fatal(err)
		}
		if code := runAdmissionChild(t, data, "admit"); code != childExitAdmitUnavailable {
			t.Fatalf("admission must fail closed on an unreadable state, exit=%d", code)
		}
		if code := runAdmissionChild(t, data, "activate"); code != childExitActivationFailed {
			t.Fatalf("activation must fail closed on an unreadable state, exit=%d", code)
		}
	})
}
