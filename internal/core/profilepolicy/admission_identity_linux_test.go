//go:build linux

package profilepolicy

import (
	"errors"
	"os"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// findPermissionDeniedPID locates a live process that signal 0 cannot reach
// because of EPERM: this exercises the real permission-denied liveness path
// instead of assuming a fixed PID (PID 1 may not be denied in every sandbox).
func findPermissionDeniedPID(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/proc")
	if err != nil {
		t.Skipf("cannot inspect /proc for a permission-denied process: %v", err)
	}
	self := os.Getpid()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		pid, err := strconv.Atoi(entry.Name())
		if err != nil || pid <= 0 || pid == self {
			continue
		}
		if errors.Is(syscall.Kill(pid, 0), syscall.EPERM) {
			return pid
		}
	}
	t.Skip("no live process returns EPERM to signal 0 in this environment")
	return 0
}

// Finding 8 and 9: process identity checks must fail closed on EPERM/uncertain
// liveness and must never confuse a logical timestamp token with the real
// process start generation.
func TestProcessGoneFailClosedAndRealIdentity(t *testing.T) {
	epremPID := findPermissionDeniedPID(t)
	if processGone(epremPID, 0) {
		t.Fatalf("EPERM on signal 0 to pid %d must not be treated as a dead process", epremPID)
	}
	dead := deadTestPID(t)
	if !processGone(dead, 0) {
		t.Fatalf("ESRCH for dead pid %d must be treated as gone", dead)
	}
	realGen, err := ProcessStartGeneration(os.Getpid())
	if err != nil {
		t.Fatalf("process start generation: %v", err)
	}
	if processGone(os.Getpid(), realGen) {
		t.Fatal("a live process with its real start generation must not be gone")
	}
	logical := time.Now().UnixNano()
	if logical%10_000_000 == 0 {
		logical++
	}
	if logical == realGen {
		t.Fatal("logical token must differ from the real start generation for this test")
	}

	admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	defer func() { _ = admission.Release() }()
	if err := admission.RecordProcess("rt-real-identity", os.Getpid(), logical, 0, 0); err != nil {
		t.Fatalf("record process: %v", err)
	}
	st, err := readAdmissionState()
	if err != nil {
		t.Fatalf("read admission state: %v", err)
	}
	found := false
	for _, rec := range st.Admissions {
		if rec.ID != admission.ID() {
			continue
		}
		for _, proc := range rec.Processes {
			if proc.Role != "host" {
				continue
			}
			found = true
			if proc.Generation != realGen {
				t.Fatalf("recorded process generation = %d, want real start generation %d", proc.Generation, realGen)
			}
		}
	}
	if !found {
		t.Fatal("recorded host process not found in admission state")
	}
}
