//go:build linux

package profilepolicy

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// This regression pins the remaining descendant-lifetime hole of the opaque
// admission contract: a reservation whose *recorded* process is already proven
// dead must not be freed while a descendant it never registered may still be
// writing. The fixture never signals a PID it did not start: the leader is
// ended through its own gate file and reaped through the os/exec handle, and the
// surviving descendant ends through its own stop file.
const (
	descendantLeaderEnv   = "NEXUS_ADMISSION_DESCENDANT_LEADER"
	descendantLeaderReady = "NEXUS_ADMISSION_DESCENDANT_READY"
	descendantLeaderGate  = "NEXUS_ADMISSION_DESCENDANT_GATE"
	descendantChildEnv    = "NEXUS_ADMISSION_DESCENDANT_CHILD"
	descendantPIDsEnv     = "NEXUS_ADMISSION_DESCENDANT_PIDS"
	descendantStopEnv     = "NEXUS_ADMISSION_DESCENDANT_STOP"
	descendantMarkerEnv   = "NEXUS_ADMISSION_DESCENDANT_STOPPED"
)

// TestAdmissionDescendantLeaderHelper is the recorded execution process: it
// leads its own process group, starts a real child and exits as soon as the
// gate file appears, leaving that child alive. The child therefore keeps the
// group observable after the recorded identity is gone.
func TestAdmissionDescendantLeaderHelper(t *testing.T) {
	if os.Getenv(descendantLeaderEnv) != "1" {
		return
	}
	ready := os.Getenv(descendantLeaderReady)
	gate := os.Getenv(descendantLeaderGate)
	pids := os.Getenv(descendantPIDsEnv)
	exe, err := os.Executable()
	if err != nil {
		os.Exit(2)
	}
	child := exec.Command(exe, "-test.run=^TestAdmissionDescendantChildHelper$")
	child.Env = append(os.Environ(),
		descendantChildEnv+"=1",
		descendantStopEnv+"="+os.Getenv(descendantStopEnv),
		descendantMarkerEnv+"="+os.Getenv(descendantMarkerEnv),
	)
	// nil writers would still inherit this process's own descriptors through
	// os.Environ only; explicit null-device handles keep the test's pipes open
	// state independent from the descendant.
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		os.Exit(3)
	}
	defer devNull.Close()
	child.Stdin = devNull
	child.Stdout = devNull
	child.Stderr = devNull
	if err := child.Start(); err != nil {
		os.Exit(4)
	}
	if err := os.WriteFile(pids, []byte(fmt.Sprintf("%d\n%d\n", os.Getpid(), child.Process.Pid)), 0600); err != nil {
		os.Exit(5)
	}
	if err := os.WriteFile(ready, []byte("ready\n"), 0600); err != nil {
		os.Exit(6)
	}
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, err := os.Stat(gate); err == nil {
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(7)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestAdmissionDescendantChildHelper is the descendant the reservation never
// registers. It exits by itself when the stop file appears and never needs a
// signal, so the fixture cannot target a recycled PID.
func TestAdmissionDescendantChildHelper(t *testing.T) {
	if os.Getenv(descendantChildEnv) != "1" {
		return
	}
	stop := os.Getenv(descendantStopEnv)
	marker := os.Getenv(descendantMarkerEnv)
	deadline := time.Now().Add(120 * time.Second)
	for {
		if _, err := os.Stat(stop); err == nil {
			_ = os.WriteFile(marker, []byte("stopped\n"), 0600)
			os.Exit(0)
		}
		if time.Now().After(deadline) {
			os.Exit(1)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type admissionDescendantFixture struct {
	leader *exec.Cmd
	done   chan error
	dir    string
	gate   string
	stop   string
	marker string
}

// startAdmissionDescendantFixture starts the recorded leader in its own process
// group and waits until both its identity and the descendant identity are
// published.
func startAdmissionDescendantFixture(t *testing.T) *admissionDescendantFixture {
	t.Helper()
	dir := t.TempDir()
	ready := filepath.Join(dir, "leader.ready")
	gate := filepath.Join(dir, "leader.exit")
	pids := filepath.Join(dir, "pids")
	stop := filepath.Join(dir, "descendant.stop")
	marker := filepath.Join(dir, "descendant.stopped")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestAdmissionDescendantLeaderHelper$")
	cmd.Env = append(os.Environ(),
		descendantLeaderEnv+"=1",
		descendantLeaderReady+"="+ready,
		descendantLeaderGate+"="+gate,
		descendantPIDsEnv+"="+pids,
		descendantStopEnv+"="+stop,
		descendantMarkerEnv+"="+marker,
	)
	// The leader owns a fresh process group: every descendant that does not
	// deliberately leave it stays observable through the group after the
	// leader itself is gone.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	devNull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	cmd.Stdin = devNull
	cmd.Stdout = devNull
	cmd.Stderr = devNull
	if err := cmd.Start(); err != nil {
		t.Fatalf("start descendant fixture leader: %v", err)
	}
	fixture := &admissionDescendantFixture{leader: cmd, done: make(chan error, 1), dir: dir, gate: gate, stop: stop, marker: marker}
	go func() { fixture.done <- cmd.Wait() }()
	t.Cleanup(func() { fixture.cleanup(t) })
	deadline := time.Now().Add(20 * time.Second)
	for {
		if _, err := os.Stat(ready); err == nil {
			return fixture
		}
		if time.Now().After(deadline) {
			t.Fatal("descendant fixture leader never became ready")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// endLeader releases the leader through its gate and proves it was reaped, so
// the recorded identity is gone rather than merely unreadable.
func (f *admissionDescendantFixture) endLeader(t *testing.T, leaderPID int) {
	t.Helper()
	if err := os.WriteFile(f.gate, []byte("exit\n"), 0600); err != nil {
		t.Fatalf("release leader: %v", err)
	}
	select {
	case <-f.done:
	case <-time.After(20 * time.Second):
		_ = f.leader.Process.Kill()
		select {
		case <-f.done:
		case <-time.After(10 * time.Second):
			t.Fatal("descendant fixture leader ignored its gate")
		}
	}
	deadline := time.Now().Add(10 * time.Second)
	for !processGone(leaderPID, 0) {
		if time.Now().After(deadline) {
			t.Fatalf("recorded leader pid %d is still observable after reaping", leaderPID)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// stopDescendant ends the unregistered descendant through its own stop file and
// waits for the marker it writes just before exiting, then proves the whole
// group is empty.
func (f *admissionDescendantFixture) stopDescendant(t *testing.T, group int) {
	t.Helper()
	// Unconditional: a descendant that starts late still observes the file and
	// exits by itself. Nothing is signaled here, so a recycled PID cannot be
	// targeted.
	if err := os.WriteFile(f.stop, []byte("stop\n"), 0600); err != nil {
		t.Fatalf("write descendant stop file: %v", err)
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		if _, err := os.Stat(f.marker); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("unregistered descendant did not stop on its own")
		}
		time.Sleep(5 * time.Millisecond)
	}
	deadline = time.Now().Add(20 * time.Second)
	for {
		if err := syscall.Kill(-group, 0); errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("observed descendant group %d is still alive after the descendant stopped", group)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (f *admissionDescendantFixture) cleanup(t *testing.T) {
	// Neither write needs the leader alive. Kills only the handle this fixture
	// started; the descendant is never signaled.
	_ = os.WriteFile(f.gate, []byte("exit\n"), 0600)
	_ = os.WriteFile(f.stop, []byte("stop\n"), 0600)
	if f.leader.Process != nil {
		_ = f.leader.Process.Kill()
	}
	select {
	case <-f.done:
	case <-time.After(10 * time.Second):
	}
}

func readDescendantPIDs(t *testing.T, fixture *admissionDescendantFixture) (int, int) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixture.dir, "pids"))
	if err != nil {
		t.Fatalf("read fixture pids: %v", err)
	}
	fields := strings.Fields(string(raw))
	if len(fields) != 2 {
		t.Fatalf("fixture pids file is malformed: %q", raw)
	}
	leader, err := strconv.Atoi(fields[0])
	if err != nil || leader <= 0 {
		t.Fatalf("invalid leader pid %q", fields[0])
	}
	descendant, err := strconv.Atoi(fields[1])
	if err != nil || descendant <= 0 {
		t.Fatalf("invalid descendant pid %q", fields[1])
	}
	return leader, descendant
}

// P1: the reservation must not be freed by the death of the identity it
// recorded while a descendant it never registered can still be writing. The
// recorded leader is reaped here, so liveness alone proves nothing. This layer
// has no portable containment proof (a process group is not a tree, a
// descendant may setsid), so the opaque reservation must stay blocked after
// the observed descendant ends too: availability returns only through an
// explicit operator recovery after verifying no provider process is writing.
func TestMonitoringOpaqueDescendantScopeKeepsBlockAfterRecordedChildDies(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true})
	if err != nil {
		t.Fatalf("admit opaque: %v", err)
	}
	fixture := startAdmissionDescendantFixture(t)
	leaderPID, descendantPID := readDescendantPIDs(t, fixture)

	// Fixture integrity: the leader really owns the group and the descendant
	// really inherited it. Without this the scenario would prove nothing about
	// descendants.
	leaderGroup, err := syscall.Getpgid(leaderPID)
	if err != nil {
		t.Fatalf("read leader process group: %v", err)
	}
	if leaderGroup != leaderPID {
		t.Fatalf("fixture leader %d must lead its own group, got group %d", leaderPID, leaderGroup)
	}
	descendantGroup, err := syscall.Getpgid(descendantPID)
	if err != nil {
		t.Fatalf("read descendant process group: %v", err)
	}
	if descendantGroup != leaderPID {
		t.Fatalf("fixture descendant %d must be in the leader group %d, got %d", descendantPID, leaderPID, descendantGroup)
	}
	descendantGeneration, err := ProcessStartGeneration(descendantPID)
	if err != nil {
		t.Fatalf("capture descendant identity: %v", err)
	}

	if err := admission.RecordExecutionProcess(leaderPID); err != nil {
		t.Fatalf("record execution process: %v", err)
	}

	// The recorded identity dies and is reaped; the unregistered descendant
	// stays alive and is never signaled by this fixture.
	fixture.endLeader(t, leaderPID)
	if current, err := ProcessStartGeneration(descendantPID); err != nil || current != descendantGeneration {
		t.Fatalf("descendant %d must still be the process the fixture started: %v", descendantPID, err)
	}

	if err := admission.Release(); err != nil && !errors.Is(err, ErrAdmissionUnavailable) {
		t.Fatalf("release while a descendant survives: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending admission: %v", err)
	}
	if !pending {
		t.Fatal("release must not free a reservation whose recorded child died while an unregistered descendant survives")
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("activation must stay refused while an unregistered descendant survives, got %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err = PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending admission after reconcile: %v", err)
	}
	if !pending {
		t.Fatal("reconciliation must not free a reservation while an unregistered descendant may still write")
	}

	// The descendant stops and its whole observed group is empty. That is
	// still not a proof about descendants the reservation never registered
	// (a setsid child leaves the group), so the opaque reservation stays
	// pending and activation stays refused; no automatic path reopens it.
	fixture.stopDescendant(t, leaderGroup)
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile after descendant end: %v", err)
	}
	pending, err = PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending admission after descendant end: %v", err)
	}
	if !pending {
		t.Fatal("an opaque reservation must not be freed even after the observed descendant ends: descendant absence is unproven")
	}
	activationErr := SetMonitoringOnly("codex", "work", true)
	if !errors.Is(activationErr, ErrProfileBusy) {
		t.Fatalf("activation must stay refused until an operator clears the opaque reservation, got %v", activationErr)
	}
	if !strings.Contains(activationErr.Error(), "opaque") ||
		!strings.Contains(activationErr.Error(), "control admission --list --verify") ||
		!strings.Contains(activationErr.Error(), "control admission --clear") {
		t.Fatalf("refusal must explain the opaque block and the operator recovery commands, got %q", activationErr.Error())
	}
}
