//go:build !windows

package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

const (
	sandboxCrashHelperEnv  = "NEXUS_SANDBOX_CRASH_HELPER"
	sandboxSpawnerEnv      = "NEXUS_SANDBOX_SPAWNER_HELPER"
	sandboxSpawnMarksEnv   = "NEXUS_SANDBOX_SPAWN_MARKERS"
	sandboxSpawnDirEnv     = "NEXUS_SANDBOX_SPAWN_DIR"
	sandboxSpawnStopMarker = "descendant.stopped"
)

// TestSandboxSpawnerHelper is the sandboxed command: it starts a detached
// descendant that polls for a stop file and exits by itself, then returns
// without waiting for it. The capture therefore proves only this wrapper.
// No descriptor of the wrapper's stdout/stderr is inherited (they go to the
// null device), and the descendant is never signaled by the test.
func TestSandboxSpawnerHelper(t *testing.T) {
	if os.Getenv(sandboxSpawnerEnv) != "1" {
		return
	}
	dir := os.Getenv(sandboxSpawnDirEnv)
	exe, err := os.Executable()
	if err != nil {
		os.Exit(2)
	}
	child := exec.Command(exe, "-test.run=^TestSandboxDescendantHelper$")
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		os.Exit(3)
	}
	defer devNull.Close()
	child.Stdout = devNull
	child.Stderr = devNull
	child.Stdin = devNull
	child.Env = append(os.Environ(),
		"NEXUS_SANDBOX_DESCENDANT=1",
		"NEXUS_SANDBOX_DESCENDANT_DIR="+dir,
	)
	if err := child.Start(); err != nil {
		os.Exit(4)
	}
	os.Exit(0)
}

// TestSandboxDescendantHelper is the detached descendant: it reports readiness
// and exits when the stop file appears, bounded by its own deadline. It always
// terminates without any signal from the test.
func TestSandboxDescendantHelper(t *testing.T) {
	if os.Getenv("NEXUS_SANDBOX_DESCENDANT") != "1" {
		return
	}
	dir := os.Getenv("NEXUS_SANDBOX_DESCENDANT_DIR")
	if err := os.WriteFile(filepath.Join(dir, "descendant.ready"), []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600); err != nil {
		os.Exit(5)
	}
	stop := filepath.Join(dir, "descendant.stop")
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, err := os.Stat(stop); err == nil {
			_ = os.WriteFile(filepath.Join(dir, sandboxSpawnStopMarker), []byte("stopped\n"), 0600)
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(6)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type sandboxSpawnerBuilder struct{ dir string }

func (b sandboxSpawnerBuilder) BuildCommand(_ context.Context, _ model.Profile, _ []string) (string, []string, []string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", nil, nil, err
	}
	return exe, []string{"-test.run=^TestSandboxSpawnerHelper$"}, append(os.Environ(),
		sandboxSpawnerEnv+"=1",
		sandboxSpawnDirEnv+"="+b.dir,
	), nil
}

// stopDescendant ends the orphan through its own stop file and waits for the
// marker it writes just before exiting. No PID is ever signaled here.
// stopDescendant writes the stop file unconditionally first: a descendant that
// starts late still observes it and exits by itself. It never signals a PID, so
// a recycled PID cannot be targeted. If the descendant never reported
// readiness, the stop file is the only effect and no process is left behind by
// this fixture.
func stopDescendant(t *testing.T, dir string) {
	t.Helper()
	stop := filepath.Join(dir, "descendant.stop")
	marker := filepath.Join(dir, sandboxSpawnStopMarker)
	if _, err := os.Stat(marker); err == nil {
		return
	}
	// Written before any readiness check, so a child that starts between the
	// check and the return still terminates on its own.
	if err := os.WriteFile(stop, []byte("stop\n"), 0600); err != nil {
		t.Fatalf("write descendant stop file: %v", err)
	}
	ready := filepath.Join(dir, "descendant.ready")
	deadline := time.Now().Add(30 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			return
		}
		if raw, err := os.ReadFile(ready); err != nil {
			// The descendant never started: the stop file covers a late start
			// and there is no process to wait for.
			if time.Now().After(deadline) {
				return
			}
		} else if pid, err := strconv.Atoi(strings.TrimSpace(string(raw))); err == nil && pid > 0 {
			// The containment supervisor drains the subtree with SIGKILL, so a
			// descendant that never writes its own marker may simply be gone.
			// ESRCH proves it ended without this fixture signaling it.
			if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("detached descendant did not stop on its own")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// The sandboxed capture runs under a subreaper supervisor. A wrapper that
// exits while leaving a detached descendant behind must not release the profile
// early: the supervisor drains the subtree to ECHILD and only its verified
// attestation returns the reservation to availability.
func TestMonitoringSandboxKeepsBlockForSurvivingDescendant(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("other platforms refuse the run; see TestMonitoringUnmarkedSandboxNoneRunsWorker")
	}
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "fake", "sandbox-descendant")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"fake","name":"sandbox-descendant"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-descendant","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	spawnDir := t.TempDir()
	t.Cleanup(func() { stopDescendant(t, spawnDir) })
	_ = spawnDir

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	result, cleanup, err := RunSandboxedProvider(ctx, sandboxSpawnerBuilder{dir: spawnDir}, model.Profile{Provider: "fake", Name: "sandbox-descendant"}, nil, t.TempDir(), SandboxNone, nil)
	if cleanup != nil {
		defer cleanup()
	}
	if err != nil {
		t.Fatalf("sandboxed run with a surviving descendant: %v", err)
	}
	if result == nil {
		t.Fatal("sandboxed run must return a result")
	}
	// The run only returns after the supervisor drained the detached descendant
	// and attested its subtree empty, so the reservation must be released.
	pending, err := profilepolicy.PendingAdmission("fake", "sandbox-descendant")
	if err != nil {
		t.Fatalf("pending admission: %v", err)
	}
	if pending {
		t.Fatal("the supervisor must drain the detached descendant and prove the subtree empty before releasing the reservation")
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "sandbox-descendant", true); err != nil {
		t.Fatalf("activation must be possible once the supervisor drained the subtree, got %v", err)
	}
}

// TestSandboxCrashWindowHelper runs one sandboxed capture with a worker that
// waits for a gate, so the parent can kill this process inside the spawn window.
func TestSandboxCrashWindowHelper(t *testing.T) {
	if os.Getenv(sandboxCrashHelperEnv) != "1" {
		return
	}
	_, cleanup, err := RunSandboxedProvider(context.Background(), sandboxAdmissionBuilder{}, model.Profile{Provider: "fake", Name: "sandbox-crash"}, nil, t.TempDir(), SandboxNone, nil)
	if cleanup != nil {
		cleanup()
	}
	if err != nil {
		os.Exit(3)
	}
	os.Exit(0)
}

// A crash of the admitting process after provider start asks the containment
// supervisor to stop and drain its subtree. The reservation becomes clear only
// after the supervisor's exact-token emptiness attestation is durable; the
// fixture never signals a provider PID itself.
func TestMonitoringSandboxCrashWindowRecoversAfterSupervisorAttestation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("other platforms refuse the run; see TestMonitoringUnmarkedSandboxNoneRunsWorker")
	}
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "fake", "sandbox-crash")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"fake","name":"sandbox-crash"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-sandbox-crash","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(t.TempDir(), "gate")
	ready := filepath.Join(t.TempDir(), "ready")
	pidFile := filepath.Join(t.TempDir(), "worker.pid")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	helper := exec.Command(exe, "-test.run=^TestSandboxCrashWindowHelper$")
	helper.Env = append(os.Environ(),
		sandboxCrashHelperEnv+"=1",
		"NEXUS_SANDBOX_ADMISSION_GATE="+gate,
		"NEXUS_SANDBOX_ADMISSION_READY="+ready,
		"NEXUS_SANDBOX_ADMISSION_PID="+pidFile,
		"NEXUS_DATA_DIR="+data,
		"AI_CLI_DATA_DIR="+data,
		"AI_MANAGER_DATA_DIR="+data,
	)
	if err := helper.Start(); err != nil {
		t.Fatalf("start sandbox crash helper: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- helper.Wait() }()
	// Release the worker through its own gate so the orphan always ends; the
	// helper process itself is killed and reaped through its own handle.
	t.Cleanup(func() { _ = os.WriteFile(gate, []byte("go\n"), 0600) })
	t.Cleanup(func() { _ = helper.Process.Kill() })
	if err := waitForAdmissionPath(ready, 20*time.Second); err != nil {
		_ = helper.Process.Kill()
		t.Fatalf("sandbox helper never reached its spawn window: %v", err)
	}
	if err := helper.Process.Kill(); err != nil {
		t.Fatalf("kill sandbox helper: %v", err)
	}
	select {
	case <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("sandbox helper did not die")
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if err := profilepolicy.ReconcileAdmissions(); err != nil {
			t.Fatalf("reconcile: %v", err)
		}
		pending, err := profilepolicy.PendingAdmission("fake", "sandbox-crash")
		if err != nil {
			t.Fatalf("pending admission after crash: %v", err)
		}
		if !pending {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("a crashed owner must be recoverable once its supervisor drains and attests the provider subtree")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "sandbox-crash", true); err != nil {
		t.Fatalf("activation must be allowed after verified supervisor recovery: %v", err)
	}
}
