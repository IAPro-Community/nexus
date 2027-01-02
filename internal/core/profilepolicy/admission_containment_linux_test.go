//go:build linux

package profilepolicy

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/containment"
)

// writeContainmentProof writes the attestation a containment supervisor produces
// after it drained its own subtree. The fixture never signals a process.
func writeContainmentProof(t *testing.T, path string, proof containment.Proof) {
	t.Helper()
	raw, err := json.Marshal(proof)
	if err != nil {
		t.Fatalf("marshal attestation: %v", err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatalf("write attestation: %v", err)
	}
}

// reapedChildIdentity returns the identity of a child this process started and
// already reaped, so the recorded supervisor is provably gone. The fixture never
// signals a PID it did not start.
func reapedChildIdentity(t *testing.T) (int, int64) {
	t.Helper()
	cmd := exec.Command("/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start child: %v", err)
	}
	pid := cmd.Process.Pid
	generation := realProcessGeneration(pid)
	if err := cmd.Wait(); err != nil {
		t.Fatalf("reap child: %v", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for !processGone(pid, generation) {
		if time.Now().After(deadline) {
			t.Fatalf("child pid %d is still observable after reaping", pid)
		}
		time.Sleep(2 * time.Millisecond)
	}
	return pid, generation
}
func TestMonitoringOpaqueReservationReleasesWithContainmentProof(t *testing.T) {
	data := admissionFixture(t)
	proofPath := filepath.Join(data, "containment-proof.json")
	pid, generation := reapedChildIdentity(t)
	writeContainmentProof(t, proofPath, containment.Proof{
		Kind:                 containment.Subreaper,
		Nonce:                "nonce-release",
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	})
	_, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment: &containment.Token{
			Kind:                 containment.Subreaper,
			SupervisorPID:        pid,
			SupervisorGeneration: generation,
			ProofPath:            proofPath,
			Nonce:                "nonce-release",
		},
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if pending {
		t.Fatal("a reservation whose containment re-verifies as empty must be released")
	}
	if err := SetMonitoringOnly("codex", "work", true); err != nil {
		t.Fatalf("activation must succeed once containment is proven empty: %v", err)
	}
}

// Without containment evidence the same shape must stay blocked: the opaque flag
// is not a promise that a primitive owned the subtree.
func TestMonitoringOpaqueReservationWithoutContainmentStaysBlocked(t *testing.T) {
	admissionFixture(t)
	if _, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true}); err != nil {
		t.Fatalf("admit opaque: %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("an opaque reservation without containment evidence must stay blocked")
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("activation must stay refused without containment proof, got %v", err)
	}
}

// A containment token that verifies as empty must also let a synchronous release
// end the reservation, so direct paths do not depend on reconciliation timing.
func TestMonitoringOpaqueReleaseUsesContainmentProof(t *testing.T) {
	data := admissionFixture(t)
	proofPath := filepath.Join(data, "containment-proof.json")
	pid, generation := reapedChildIdentity(t)
	writeContainmentProof(t, proofPath, containment.Proof{
		Kind:                 containment.Subreaper,
		Nonce:                "nonce-release-now",
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	})
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment: &containment.Token{
			Kind:                 containment.Subreaper,
			SupervisorPID:        pid,
			SupervisorGeneration: generation,
			ProofPath:            proofPath,
			Nonce:                "nonce-release-now",
		},
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release with containment proof: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if pending {
		t.Fatal("release must drop an opaque reservation whose containment is proven empty")
	}
}

// A containment token that does not verify (mismatched nonce) must keep the
// reservation, otherwise a stale attestation could reopen a live subtree.
func TestMonitoringOpaqueReleaseRejectsUnprovenContainment(t *testing.T) {
	data := admissionFixture(t)
	proofPath := filepath.Join(data, "containment-proof.json")
	pid, generation := reapedChildIdentity(t)
	writeContainmentProof(t, proofPath, containment.Proof{
		Kind:                 containment.Subreaper,
		Nonce:                "other-run",
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	})
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment: &containment.Token{
			Kind:                 containment.Subreaper,
			SupervisorPID:        pid,
			SupervisorGeneration: generation,
			ProofPath:            proofPath,
			Nonce:                "expected",
		},
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release must stay a no-op instead of failing: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("release must keep a reservation whose containment does not verify")
	}
}

func TestAdmissionContainmentCanAbortOnlyBeforeSupervisorStart(t *testing.T) {
	data := admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	token, err := PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare token: %v", err)
	}
	if err := admission.BeginContainment(token); err != nil {
		t.Fatalf("begin containment: %v", err)
	}
	if stored, ok := admission.ContainmentToken(); !ok || stored.Nonce != token.Nonce {
		t.Fatalf("containment token was not bound to the admission: %#v, %v", stored, ok)
	}
	if err := admission.AbortContainmentBeforeStart(); err != nil {
		t.Fatalf("abort before supervisor start: %v", err)
	}
	if _, ok := admission.ContainmentToken(); ok {
		t.Fatal("aborted start must remove the in-memory containment token")
	}
	if pending, err := admission.Pending(); err != nil || !pending {
		t.Fatalf("abort only removes opacity; Release still owns the reservation, pending=%v err=%v", pending, err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release after verified pre-start abort: %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || pending {
		t.Fatalf("reservation must recover after a start failure, pending=%v err=%v", pending, err)
	}
	if _, err := os.Stat(filepath.Dir(token.StartedPath)); err != nil {
		t.Fatalf("test fixture should keep its run directory under the data dir %s: %v", data, err)
	}
}

func TestAdmissionContainmentAbortRefusesPublishedSupervisor(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	token, err := PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare token: %v", err)
	}
	if err := admission.BeginContainment(token); err != nil {
		t.Fatalf("begin containment: %v", err)
	}
	if err := os.WriteFile(token.StartedPath, []byte("started\n"), 0600); err != nil {
		t.Fatalf("publish supervisor marker: %v", err)
	}
	if err := admission.AbortContainmentBeforeStart(); err == nil {
		t.Fatal("abort must refuse once the supervisor published its identity")
	}
	if pending, err := admission.Pending(); err != nil || !pending {
		t.Fatalf("published supervisor evidence must remain reserved, pending=%v err=%v", pending, err)
	}
}

func TestAdmissionPreStartCrashCanBeReconciledOnlyAfterOwnerExit(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	token, err := PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare containment: %v", err)
	}
	if err := admission.BeginContainment(token); err != nil {
		t.Fatalf("begin containment: %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile while owner is alive: %v", err)
	}
	if pending, err := admission.Pending(); err != nil || !pending {
		t.Fatalf("a live owner may still start its helper; reservation must stay pending, pending=%v err=%v", pending, err)
	}
	deadPID, deadGeneration := reapedChildIdentity(t)
	st, err := readAdmissionState()
	if err != nil {
		t.Fatalf("read durable reservation: %v", err)
	}
	for i := range st.Admissions {
		if st.Admissions[i].ID == admission.ID() {
			st.Admissions[i].Owner = admissionOwner{PID: deadPID, Generation: deadGeneration}
		}
	}
	if err := writeAdmissionState(st); err != nil {
		t.Fatalf("persist simulated crashed owner: %v", err)
	}
	if proven, reason, err := AdmissionVerdict(admission.ID()); err != nil || !proven {
		t.Fatalf("owner-dead exact token should prove provider never started, proven=%v reason=%q err=%v", proven, reason, err)
	}
	preview, err := PreviewClearAdmission(admission.ID())
	if err != nil {
		t.Fatalf("preview clear after proven pre-start crash: %v", err)
	}
	if !preview.Clearable || !preview.ProvenEmpty {
		t.Fatalf("verified pre-start crash must be recoverable: %#v", preview)
	}
	if err := ClearAdmission(admission.ID(), true); err != nil {
		t.Fatalf("clear exact-token pre-start crash: %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || pending {
		t.Fatalf("pre-start crash recovery must remove the admission, pending=%v err=%v", pending, err)
	}
}

func TestAdmissionReconcileRecoversOwnerDeadPreStartReservation(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	token, err := PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare containment: %v", err)
	}
	if err := admission.BeginContainment(token); err != nil {
		t.Fatalf("begin containment: %v", err)
	}
	deadPID, deadGeneration := reapedChildIdentity(t)
	st, err := readAdmissionState()
	if err != nil {
		t.Fatalf("read durable reservation: %v", err)
	}
	for i := range st.Admissions {
		if st.Admissions[i].ID == admission.ID() {
			st.Admissions[i].Owner = admissionOwner{PID: deadPID, Generation: deadGeneration}
		}
	}
	if err := writeAdmissionState(st); err != nil {
		t.Fatalf("persist simulated crashed owner: %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile exact-token no-start reservation: %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || pending {
		t.Fatalf("reconciliation must release only the proven no-start reservation, pending=%v err=%v", pending, err)
	}
	if err := SetMonitoringOnly("codex", "work", true); err != nil {
		t.Fatalf("monitoring should activate after pre-start crash recovery: %v", err)
	}
}

func TestAdmissionContainmentCannotReplaceExistingToken(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	first, err := PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare first token: %v", err)
	}
	if err := admission.BeginContainment(first); err != nil {
		t.Fatalf("begin first containment: %v", err)
	}
	second, err := PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare second token: %v", err)
	}
	if err := admission.BeginContainment(second); err == nil {
		t.Fatal("a direct execution must not replace containment evidence for an earlier subtree")
	}
	stored, ok := admission.ContainmentToken()
	if !ok || stored.Nonce != first.Nonce {
		t.Fatalf("the original token must remain bound, got %#v, %v", stored, ok)
	}
}

// A supervisor that published its started marker crossed the pre-provider
// boundary: an owner death must not be read as "provider never started". Only
// the drained attestation proves emptiness; without it the reservation stays
// blocked through Release and reconciliation, and with it the reservation is
// released.
func TestContainmentStartedMarkerWithoutAttestationStaysBlocked(t *testing.T) {
	admissionFixture(t)
	token, err := PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare containment: %v", err)
	}
	supervisorPID, supervisorGeneration := reapedChildIdentity(t)
	startedRaw, err := json.Marshal(containment.Started{
		Kind:                 containment.Subreaper,
		Nonce:                token.Nonce,
		SupervisorPID:        supervisorPID,
		SupervisorGeneration: supervisorGeneration,
		StartedAt:            time.Now().UTC(),
		ProviderPID:          supervisorPID,
	})
	if err != nil {
		t.Fatalf("marshal started record: %v", err)
	}
	if err := os.WriteFile(token.StartedPath, startedRaw, 0600); err != nil {
		t.Fatalf("publish started marker: %v", err)
	}
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true, Containment: &token})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	// Simulate the crashed owner: the supervisor published, the owner is gone
	// and no attestation exists.
	st, err := readAdmissionState()
	if err != nil {
		t.Fatalf("read admission state: %v", err)
	}
	for i := range st.Admissions {
		if st.Admissions[i].ID == admission.ID() {
			st.Admissions[i].Owner = admissionOwner{PID: supervisorPID, Generation: supervisorGeneration}
		}
	}
	if err := writeAdmissionState(st); err != nil {
		t.Fatalf("persist crashed owner: %v", err)
	}
	if proven, reason, err := AdmissionVerdict(admission.ID()); err != nil || proven {
		t.Fatalf("a published marker without attestation must stay unproven, proven=%v reason=%q err=%v", proven, reason, err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release without attestation: %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile without attestation: %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || !pending {
		t.Fatalf("owner death with a published marker must not release the reservation, pending=%v err=%v", pending, err)
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("activation must stay refused until the attestation proves the subtree empty, got %v", err)
	}
	// The supervisor drained and attested: now the reservation is releasable.
	writeContainmentProof(t, token.ProofPath, containment.Proof{
		Kind:                 containment.Subreaper,
		Nonce:                token.Nonce,
		SupervisorPID:        supervisorPID,
		SupervisorGeneration: supervisorGeneration,
		EmptyAt:              time.Now().UTC(),
	})
	if err := admission.Release(); err != nil {
		t.Fatalf("release with verified attestation: %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || pending {
		t.Fatalf("a verified empty attestation must release the reservation, pending=%v err=%v", pending, err)
	}
}
