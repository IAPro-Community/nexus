package profilepolicy

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

const (
	launchOwnerEnv = "NEXUS_LAUNCH_INTENT_OWNER"
	launchChildEnv = "NEXUS_LAUNCH_INTENT_CHILD"
)

// TestLaunchIntentChildHelper stands in for a provider. It ends when the test
// opens its gate, so the test never signals a PID read from a file.
func TestLaunchIntentChildHelper(t *testing.T) {
	dir := os.Getenv(launchChildEnv)
	if dir == "" {
		return
	}
	if err := os.WriteFile(filepath.Join(dir, "started"), nil, 0o600); err != nil {
		os.Exit(2)
	}
	for deadline := time.Now().Add(60 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(filepath.Join(dir, "gate")); err == nil {
			break
		}
	}
	os.Exit(0)
}

// TestLaunchIntentOwnerHelper dies like a killed Nexus: before the provider
// starts, or after it started and before its PID was recorded.
func TestLaunchIntentOwnerHelper(t *testing.T) {
	mode := os.Getenv(launchOwnerEnv)
	if mode == "" {
		return
	}
	if _, err := AdmitExecution("codex", "work"); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	child := exec.Command(os.Args[0], "-test.run=^TestLaunchIntentChildHelper$")
	child.Env = append(os.Environ(), launchOwnerEnv+"=")
	if _, err := BeginActiveLaunch("codex", "work", child); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	}
	if mode == "before-start" {
		os.Exit(0)
	}
	if err := child.Start(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(4)
	}
	os.Exit(0)
}

func crashLaunchOwner(t *testing.T, data, dir, mode string) {
	t.Helper()
	owner := exec.Command(os.Args[0], "-test.run=^TestLaunchIntentOwnerHelper$")
	owner.Env = append(os.Environ(), launchOwnerEnv+"="+mode, launchChildEnv+"="+dir,
		"NEXUS_DATA_DIR="+data, "AI_CLI_DATA_DIR="+data, "AI_MANAGER_DATA_DIR="+data)
	owner.Stderr = os.Stderr
	if err := owner.Run(); err != nil {
		t.Fatalf("launch owner: %v", err)
	}
}

func TestLaunchCrashBeforeRecordingKeepsBlockUntilProviderExits(t *testing.T) {
	data := admissionFixture(t)
	dir := t.TempDir()
	gate := filepath.Join(dir, "gate")
	t.Cleanup(func() { _ = os.WriteFile(gate, nil, 0o600) })
	crashLaunchOwner(t, data, dir, "after-start")

	entries, err := ListAdmissions()
	if err != nil || len(entries) != 1 || len(entries[0].Processes) != 0 || entries[0].ProvenEmpty {
		t.Fatalf("expected one unproven reservation without a recorded process, got %+v (%v)", entries, err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatal(err)
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("profile was freed while the unrecorded provider runs: %v", err)
	}

	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(dir, "started")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("provider never started")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("profile was freed while the unrecorded provider runs: %v", err)
	}
	if err := os.WriteFile(gate, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for {
		err := SetMonitoringOnly("codex", "work", true)
		if err == nil {
			break
		}
		if !errors.Is(err, ErrProfileBusy) || time.Now().After(deadline) {
			t.Fatalf("profile stayed blocked after the provider exited: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	assertNoLaunchIntents(t, data)
}

func TestLaunchCrashBeforeStartFreesProfile(t *testing.T) {
	data := admissionFixture(t)
	crashLaunchOwner(t, data, t.TempDir(), "before-start")
	if err := SetMonitoringOnly("codex", "work", true); err != nil {
		t.Fatalf("a launch that never started must not block the profile: %v", err)
	}
	assertNoLaunchIntents(t, data)
}

func TestLaunchRecordsProviderAndDropsIntent(t *testing.T) {
	data := admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	child := exec.Command(os.Args[0], "-test.run=^TestLaunchIntentChildHelper$")
	child.Env = append(os.Environ(), launchChildEnv+"="+dir)
	launch, err := BeginActiveLaunch("codex", "work", child)
	if err != nil {
		t.Fatal(err)
	}
	defer launch.Finish()
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	launch.Started(child.Process.Pid)
	assertNoLaunchIntents(t, data)
	if err := admission.Release(); err != nil {
		t.Fatal(err)
	}
	if pending, err := admission.Pending(); err != nil || !pending {
		t.Fatalf("release dropped a live provider: pending=%v err=%v", pending, err)
	}
	if err := os.WriteFile(filepath.Join(dir, "gate"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := child.Wait(); err != nil {
		t.Fatal(err)
	}
	launch.Finish()
	if err := admission.Release(); err != nil {
		t.Fatal(err)
	}
	if pending, err := admission.Pending(); err != nil || pending {
		t.Fatalf("finished launch still blocks the profile: pending=%v err=%v", pending, err)
	}
}

func TestLaunchWithoutReservationCreatesNoState(t *testing.T) {
	data := admissionFixture(t)
	cmd := exec.Command(os.Args[0])
	launch, err := BeginActiveLaunch("codex", "work", cmd)
	if err != nil {
		t.Fatal(err)
	}
	launch.Started(os.Getpid())
	launch.Finish()
	if len(cmd.ExtraFiles) != 0 {
		t.Fatal("a launch without a reservation must not pass files to the child")
	}
	assertNoLaunchIntents(t, data)
}

func assertNoLaunchIntents(t *testing.T, data string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(data, launchIntentDirName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("launch intents left behind: %v", entries)
	}
}
