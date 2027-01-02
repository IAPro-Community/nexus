//go:build !windows

package profilepolicy

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

const admissionWindowChildEnv = "NEXUS_ADMISSION_WINDOW_CHILD"

// TestMonitoringOpaqueWindowChildHelper covers the window between the
// reservation and the first recorded identity: the child may already exist
// while the reservation knows no process. It reserves opaque, records nothing
// and exits without releasing.
func TestMonitoringOpaqueWindowChildHelper(t *testing.T) {
	if os.Getenv(admissionWindowChildEnv) != "1" {
		return
	}
	if _, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true}); err != nil {
		fmt.Fprintf(os.Stderr, "opaque window admit: %v\n", err)
		os.Exit(2)
	}
	os.Exit(0)
}

// A crash inside the Start→RecordProcess window must keep the profile blocked:
// nothing proves that the child the crash may have created has ended.
func TestMonitoringOpaqueCrashBeforeRecordingKeepsBlock(t *testing.T) {
	data := admissionFixture(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestMonitoringOpaqueWindowChildHelper$")
	cmd.Env = append(os.Environ(),
		admissionWindowChildEnv+"=1",
		"NEXUS_DATA_DIR="+data,
		"AI_CLI_DATA_DIR="+data,
		"AI_MANAGER_DATA_DIR="+data,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("opaque window child: %v (%s)", err, out)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a crash before any identity was recorded must keep the reservation")
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("activation must stay refused after a crash in the spawn window, got %v", err)
	}
}

// A failed identity recording leaves an opaque reservation with no process. The
// caller cannot prove that the child it started ended, so releasing on the
// clean return would reopen the profile while that child may still write.
func TestMonitoringOpaqueReleaseKeepsBlockForUnrecordedLiveChild(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true})
	if err != nil {
		t.Fatalf("admit opaque: %v", err)
	}
	// A real child process, supervised by this fixture: Kill+Wait below always
	// targets the handle os/exec handed back, never a PID read from a file.
	sleepBin, err := exec.LookPath("sleep")
	if err != nil {
		t.Skipf("sleep binary unavailable: %v", err)
	}
	child := exec.Command(sleepBin, "120")
	if err := child.Start(); err != nil {
		t.Fatalf("start child: %v", err)
	}
	childDone := make(chan error, 1)
	go func() { childDone <- child.Wait() }()
	t.Cleanup(func() {
		_ = child.Process.Kill()
		select {
		case <-childDone:
		case <-time.After(10 * time.Second):
		}
	})
	// The recording failed (or never happened); the reservation holds no
	// identity, but a child of this execution is alive.
	if err := admission.Release(); err != nil && !errors.Is(err, ErrAdmissionUnavailable) {
		t.Fatalf("release after a failed recording: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("release must not free a reservation whose unrecorded child may still be writing")
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("activation must stay refused while the unrecorded child is alive, got %v", err)
	}
}
