package profilepolicy

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// The child helper re-executes this test binary, so the reservation block
// really is observed from a separate OS process sharing one data directory.
const (
	admissionChildDoneEnv       = "NEXUS_ADMISSION_CHILD_DONE"
	admissionSessionHostEnv     = "NEXUS_ADMISSION_SESSION_HOST"
	admissionSessionHostPIDEnv  = "NEXUS_ADMISSION_SESSION_HOST_PID"
	admissionSessionHostStopEnv = "NEXUS_ADMISSION_SESSION_HOST_STOP"
)

func admissionFixture(t *testing.T) string {
	t.Helper()
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "codex", "work")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"work"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-1","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	return data
}

func admissionFileFor(data string) string {
	return filepath.Join(data, admissionFileName)
}

func writeActiveSession(t *testing.T, data string, runtimeID string, state registry.RuntimeState) {
	t.Helper()
	writeActiveSessionWithHost(t, data, runtimeID, state, os.Getpid())
}

func writeActiveSessionWithHost(t *testing.T, data string, runtimeID string, state registry.RuntimeState, hostPID int) {
	t.Helper()
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:  runtimeID,
		ProviderID: "codex",
		ProfileID:  "work",
		State:      state,
		HostPID:    hostPID,
		Transport:  "ipc",
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAdmissionExplainsUnknownActiveRuntimeGeneration(t *testing.T) {
	data := admissionFixture(t)
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:  "rt-legacy",
		ProviderID: "codex",
		ProfileID:  "work",
		State:      registry.StateRunning,
		HostPID:    os.Getpid(),
		StartedAt:  time.Now().Add(-time.Minute),
		Transport:  "ipc",
	}); err != nil {
		t.Fatal(err)
	}

	_, err := AdmitExecution("codex", "work")
	if !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("admission error = %v, want ErrProfileBusy", err)
	}
	if !strings.Contains(err.Error(), "active runtime with unknown account generation") {
		t.Fatalf("admission error should explain missing runtime generation, got %v", err)
	}
}

func TestAdmissionAllowsLegacyRuntimeWhenCurrentGenerationPredatesIt(t *testing.T) {
	data := admissionFixture(t)
	writeActiveSession(t, data, "rt-same-generation", registry.StateRunning)

	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("same-generation legacy runtime should not block admission: %v", err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release admission: %v", err)
	}
}

// TestMonitoringSessionHostHelper is a real child process used as the
// SessionHost identity of a runtime row. A test cannot model "the session
// ended" by rewriting a row that still names its own live process: that is a
// claim, not proof, and admission correctly keeps blocking.
func TestMonitoringSessionHostHelper(t *testing.T) {
	if os.Getenv(admissionSessionHostEnv) != "1" {
		return
	}
	if pidFile := os.Getenv(admissionSessionHostPIDEnv); pidFile != "" {
		if err := os.WriteFile(pidFile, []byte(fmt.Sprintf("%d\n", os.Getpid())), 0600); err != nil {
			os.Exit(2)
		}
	}
	stop := os.Getenv(admissionSessionHostStopEnv)
	deadline := time.Now().Add(60 * time.Second)
	for {
		if _, err := os.Stat(stop); err == nil {
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(1)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type admissionSessionHost struct {
	cmd  *exec.Cmd
	done chan error
	pid  int
}

// startAdmissionSessionHost spawns a real, alive SessionHost child and reports
// its PID. stop kills it and reaps it, so later liveness probes observe a
// proven-dead identity instead of a zombie.
func startAdmissionSessionHost(t *testing.T) *admissionSessionHost {
	t.Helper()
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "host.pid")
	stopFile := filepath.Join(dir, "host.stop")
	cmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringSessionHostHelper$")
	cmd.Env = append(os.Environ(),
		admissionSessionHostEnv+"=1",
		admissionSessionHostPIDEnv+"="+pidFile,
		admissionSessionHostStopEnv+"="+stopFile,
	)
	if err := cmd.Start(); err != nil {
		t.Fatalf("start session host: %v", err)
	}
	host := &admissionSessionHost{cmd: cmd, done: make(chan error, 1), pid: cmd.Process.Pid}
	go func() { host.done <- cmd.Wait() }()
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		select {
		case <-host.done:
		case <-time.After(10 * time.Second):
		}
	})
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, err := os.Stat(pidFile); err == nil {
			return host
		}
		if time.Now().After(deadline) {
			t.Fatal("session host child never reported its pid")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// stop ends the session host and proves the end by reaping the child.
func (h *admissionSessionHost) stop(t *testing.T) {
	t.Helper()
	if err := h.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		t.Fatalf("stop session host: %v", err)
	}
	select {
	case <-h.done:
	case <-time.After(15 * time.Second):
		t.Fatal("session host child did not exit")
	}
	deadline := time.Now().Add(15 * time.Second)
	for processGone(h.pid, 0) == false {
		if time.Now().After(deadline) {
			t.Fatalf("session host pid %d is still observable after reaping", h.pid)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestMonitoringAdmissionActivation is the canonical regression for the
// monitoring-only admission serialization. Every other package in the task-16
// matrix reaches this behavior through its own entrypoint test.
func TestMonitoringAdmissionActivation(t *testing.T) {
	t.Run("reserved execution blocks activation and never writes the marker", func(t *testing.T) {
		admissionFixture(t)
		admission, err := AdmitExecution("codex", "work")
		if err != nil {
			t.Fatalf("admit execution: %v", err)
		}
		pending, err := PendingAdmission("codex", "work")
		if err != nil {
			t.Fatalf("pending admission: %v", err)
		}
		if !pending {
			t.Fatal("admission must stay pending while the caller holds it")
		}
		if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
			t.Fatalf("activation must be refused while execution is reserved, got %v", err)
		}
		if err := CheckExecution("codex", "work"); err != nil {
			t.Fatalf("refused activation must not write the marker: %v", err)
		}
		if err := admission.Release(); err != nil {
			t.Fatalf("release: %v", err)
		}
		if err := SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatalf("activation must succeed after execution ended: %v", err)
		}
	})

	t.Run("active session blocks activation and stays alive", func(t *testing.T) {
		data := admissionFixture(t)
		host := startAdmissionSessionHost(t)
		writeActiveSessionWithHost(t, data, "rt-monitor-admission-live", registry.StateRunning, host.pid)
		if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
			t.Fatalf("activation must be refused while a session is active, got %v", err)
		}
		reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
		session, ok := reg.Get("rt-monitor-admission-live")
		if !ok {
			t.Fatal("activation refusal must not remove the active session")
		}
		if !session.IsActive() {
			t.Fatalf("activation refusal must not terminate the active session, got %s", session.State)
		}
		if session.HostPID != host.pid {
			t.Fatalf("activation refusal must leave the session host untouched, got pid %d", session.HostPID)
		}
		if err := CheckExecution("codex", "work"); err != nil {
			t.Fatalf("refused activation must not write the marker: %v", err)
		}
		// A terminal state alone is a claim. Prove termination by ending the
		// child and reaping it, then let the row report the same fact.
		host.stop(t)
		reg2 := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
		if err := reg2.UpdateState("rt-monitor-admission-live", registry.StateStopped); err != nil {
			t.Fatalf("session end: %v", err)
		}
		if err := SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatalf("activation must succeed after the session provably ended: %v", err)
		}
	})

	t.Run("concurrent same generation admissions stay allowed", func(t *testing.T) {
		// Sessions of one verified identity must keep working in parallel: the
		// reservation only fences the monitoring switch, it must not serialize
		// ordinary sessions of the same profile generation.
		admissionFixture(t)
		first, err := AdmitExecution("codex", "work")
		if err != nil {
			t.Fatalf("first admission: %v", err)
		}
		second, err := AdmitExecution("codex", "work")
		if err != nil {
			t.Fatalf("second admission of the same generation must stay allowed: %v", err)
		}
		pending, err := PendingAdmission("codex", "work")
		if err != nil {
			t.Fatalf("pending admission: %v", err)
		}
		if !pending {
			t.Fatal("activation must stay fenced while any admission is pending")
		}
		if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
			t.Fatalf("activation must be refused while any reservation is pending, got %v", err)
		}
		if err := second.Release(); err != nil {
			t.Fatalf("release second: %v", err)
		}
		pending, err = PendingAdmission("codex", "work")
		if err != nil {
			t.Fatalf("pending admission: %v", err)
		}
		if !pending {
			t.Fatal("releasing one reservation must keep the other pending")
		}
		if err := first.Release(); err != nil {
			t.Fatalf("release first: %v", err)
		}
		pending, err = PendingAdmission("codex", "work")
		if err != nil {
			t.Fatalf("pending admission: %v", err)
		}
		if pending {
			t.Fatal("all reservations released must clear the pending state")
		}
		if err := SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatalf("activation must succeed after all executions ended: %v", err)
		}
	})

	t.Run("previous generation reservation blocks a second writer", func(t *testing.T) {
		// The profile was removed and recreated (generation 06) while the old
		// generation still had a live writer: the new incarnation must stay
		// blocked until the absence of the previous writer is proven, instead of
		// silently allowing a second writer.
		data := admissionFixture(t)
		root := filepath.Join(data, "profiles", "codex", "old")
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"old"}`), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-old","identity_version":"1"}`), 0600); err != nil {
			t.Fatal(err)
		}
		legacy, err := AdmitExecution("codex", "old")
		if err != nil {
			t.Fatalf("legacy admission: %v", err)
		}
		_ = legacy
		// Recreate the profile identity under the same name with a new generation.
		if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-new","identity_version":"1"}`), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := AdmitExecution("codex", "old"); !errors.Is(err, ErrProfileBusy) {
			t.Fatalf("new generation must stay blocked while the previous generation may still write, got %v", err)
		}
		if err := SetMonitoringOnly("codex", "old", true); !errors.Is(err, ErrProfileBusy) {
			t.Fatalf("activation must stay refused while the previous generation may still write, got %v", err)
		}
	})
}

// TestMonitoringAdmissionReconciliation proves that a reservation is released
// only when the owning process identity is proven dead. An owner that is alive
// (or whose identity cannot be proven) keeps blocking, no matter how old the
// reservation is: no timeout ever releases it.
func TestMonitoringAdmissionReconciliation(t *testing.T) {
	data := admissionFixture(t)

	// A real child reserves and then vanishes without releasing.
	deadCmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringAdmissionDeadHolderHelper$")
	deadCmd.Env = append(os.Environ(), "NEXUS_ADMISSION_DEAD_HOLDER=1", "NEXUS_DATA_DIR="+data)
	if err := deadCmd.Start(); err != nil {
		t.Fatalf("start dead holder child: %v", err)
	}
	if err := deadCmd.Wait(); err != nil {
		t.Fatalf("dead holder child: %v", err)
	}

	// On restart the reservation is still on disk, and production paths must
	// reconcile only after proving the owner is gone. This holder registered no
	// execution process, so owner death is full proof and activation recovers
	// without an explicit ReconcileAdmissions call.
	pending, err := PendingAdmission("codex", "dead-holder")
	if err != nil {
		t.Fatalf("pending admission after crash: %v", err)
	}
	if !pending {
		t.Fatal("restarted process must still observe the crashed reservation")
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err = PendingAdmission("codex", "dead-holder")
	if err != nil {
		t.Fatalf("pending admission after reconcile: %v", err)
	}
	if pending {
		t.Fatal("proven dead owner must be reconciled, not kept blocking")
	}
	if err := SetMonitoringOnly("codex", "dead-holder", true); err != nil {
		t.Fatalf("activation must succeed after reconciliation: %v", err)
	}

	// A live owner keeps blocking no matter how old the reservation is.
	liveRoot := filepath.Join(data, "profiles", "codex", "live-holder")
	if err := os.MkdirAll(liveRoot, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(liveRoot, "profile.json"), []byte(`{"provider":"codex","name":"live-holder"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(liveRoot, "account-scope.json"), []byte(`{"account_id":"acct-live","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	live, err := AdmitExecution("codex", "live-holder")
	if err != nil {
		t.Fatalf("admit live holder: %v", err)
	}
	raw, err := os.ReadFile(admissionFileFor(data))
	if err != nil {
		t.Fatalf("read admission state: %v", err)
	}
	var stale admissionState
	if err := json.Unmarshal(raw, &stale); err != nil {
		t.Fatalf("parse admission state: %v", err)
	}
	for i := range stale.Admissions {
		if stale.Admissions[i].Profile == "live-holder" {
			stale.Admissions[i].CreatedAt = time.Now().Add(-72 * time.Hour)
		}
	}
	encoded, err := json.Marshal(stale)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(admissionFileFor(data), encoded, 0600); err != nil {
		t.Fatal(err)
	}
	if err := SetMonitoringOnly("codex", "live-holder", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("activation must be refused while the live holder still owns the profile, got %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err = PendingAdmission("codex", "live-holder")
	if err != nil {
		t.Fatalf("pending admission after reconcile: %v", err)
	}
	if !pending {
		t.Fatal("reconcile must never release a reservation whose owner identity is still alive")
	}
	if err := live.Release(); err != nil {
		t.Fatalf("release live holder: %v", err)
	}
}

// TestMonitoringAdmissionFailsClosedOnReadErrors covers the fail-closed rule:
// an unreadable admission state (corrupt JSON) must not grant execution and
// must refuse activation until the state is readable again.
func TestMonitoringAdmissionFailsClosedOnReadErrors(t *testing.T) {
	data := admissionFixture(t)
	if err := os.WriteFile(admissionFileFor(data), []byte("{not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := AdmitExecution("codex", "work"); !errors.Is(err, ErrAdmissionUnavailable) {
		t.Fatalf("admission must fail closed on an unreadable state, got %v", err)
	}
	if err := SetMonitoringOnly("codex", "work", true); err == nil {
		t.Fatal("activation must fail closed while the admission state is unreadable")
	}
	if err := os.Remove(admissionFileFor(data)); err != nil {
		t.Fatal(err)
	}
	if err := SetMonitoringOnly("codex", "work", true); err != nil {
		t.Fatalf("activation must recover once the state is readable again: %v", err)
	}
}

// TestMonitoringAdmissionDeadHolderHelper is the child body used by the
// reconciliation test: it reserves a profile and exits without releasing,
// simulating a crash of the admitting process.
func TestMonitoringAdmissionDeadHolderHelper(t *testing.T) {
	if os.Getenv("NEXUS_ADMISSION_DEAD_HOLDER") != "1" {
		return
	}
	data := os.Getenv("NEXUS_DATA_DIR")
	if data == "" {
		t.Fatal("NEXUS_DATA_DIR is required")
	}
	root := filepath.Join(data, "profiles", "codex", "dead-holder")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"codex","name":"dead-holder"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(`{"account_id":"acct-dead","identity_version":"1"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := AdmitExecution("codex", "dead-holder"); err != nil {
		t.Fatalf("child admission: %v", err)
	}
	if done := os.Getenv(admissionChildDoneEnv); done != "" {
		_ = os.WriteFile(done, []byte("reserved\n"), 0600)
	}
	// Exit without releasing: the reservation must survive the crash.
	os.Exit(0)
}
