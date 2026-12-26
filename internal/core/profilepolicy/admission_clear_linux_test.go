//go:build linux

package profilepolicy

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/containment"
)

func containmentTokenFixture(t *testing.T, data, runID string) containment.Token {
	t.Helper()
	pid, generation := reapedChildIdentity(t)
	proofPath := filepath.Join(data, "containment", runID+".empty.json")
	if err := os.MkdirAll(filepath.Dir(proofPath), 0700); err != nil {
		t.Fatal(err)
	}
	writeContainmentProof(t, proofPath, containment.Proof{
		Kind:                 containment.Subreaper,
		Nonce:                runID,
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	})
	return containment.Token{
		Kind:                 containment.Subreaper,
		SupervisorPID:        pid,
		SupervisorGeneration: generation,
		ProofPath:            proofPath,
		Nonce:                runID,
	}
}

// Regression: a runtime row of the same profile that records no process
// identity (PID 0) is ambiguous, never absence. Clearing must stay refused even
// when the reservation's containment proof verifies.
func TestClearAdmissionRefusesAmbiguousRuntimeRows(t *testing.T) {
	data := admissionFixture(t)
	token := containmentTokenFixture(t, data, "run-ambiguous")
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment:    &token,
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	// A terminal row with no recorded process identity at all is ambiguous:
	// zero PIDs cannot prove that no process of the profile is alive.
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:  "rt-ambiguous",
		ProviderID: "codex",
		ProfileID:  "work",
		State:      registry.StateStopped,
	}); err != nil {
		t.Fatalf("write runtime row: %v", err)
	}
	preview, err := PreviewClearAdmission(admission.ID())
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !preview.ProvenEmpty || !preview.ActiveRuntime || preview.Clearable {
		t.Fatalf("preview must refuse an unproven runtime row, got %+v", preview)
	}
	if !strings.Contains(preview.Reason, "live or ambiguous") {
		t.Fatalf("preview reason must explain the ambiguous identity, got %q", preview.Reason)
	}
	if err := ClearAdmission(admission.ID(), true); err == nil {
		t.Fatal("clear must refuse while a runtime row records no process identity")
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a refused clear must keep the reservation")
	}
}

// Regression: an unreadable runtime registry cannot prove the absence of a
// runtime, so both preview and clear must fail closed.
func TestClearAdmissionRefusesCorruptRuntimeRegistry(t *testing.T) {
	data := admissionFixture(t)
	token := containmentTokenFixture(t, data, "run-corrupt")
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment:    &token,
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	if err := os.WriteFile(filepath.Join(data, "runtimes.json"), []byte("{not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewClearAdmission(admission.ID()); !errors.Is(err, ErrAdmissionUnavailable) {
		t.Fatalf("preview must fail closed on a corrupt runtime registry, got %v", err)
	}
	if err := ClearAdmission(admission.ID(), true); !errors.Is(err, ErrAdmissionUnavailable) {
		t.Fatalf("clear must fail closed on a corrupt runtime registry, got %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a corrupt runtime registry must never clear the reservation")
	}
}

// PreviewClearAdmission must apply the HandedOff verdict instead of assuming an
// opaque record: a live recorded process is not releasable, while an empty
// process set is.
func TestPreviewClearAdmissionHandedOffRecord(t *testing.T) {
	admissionFixture(t)
	now := time.Now().UTC()
	write := func(id string, processes []admissionProcess) {
		t.Helper()
		if err := writeAdmissionState(admissionState{Admissions: []admissionRecord{{
			ID:        id,
			Provider:  "codex",
			Profile:   "work",
			Owner:     admissionOwner{PID: os.Getpid(), Generation: realProcessGeneration(os.Getpid())},
			Processes: processes,
			HandedOff: true,
			CreatedAt: now,
			UpdatedAt: now,
		}}}); err != nil {
			t.Fatalf("write admission state: %v", err)
		}
	}

	write("handed-live", []admissionProcess{{Role: "provider", PID: os.Getpid(), Generation: realProcessGeneration(os.Getpid())}})
	preview, err := PreviewClearAdmission("handed-live")
	if err != nil {
		t.Fatalf("preview live handed-off: %v", err)
	}
	if preview.ProvenEmpty || preview.Clearable {
		t.Fatalf("a handed-off reservation with a live recorded process is not releasable: %+v", preview)
	}

	write("handed-empty", nil)
	preview, err = PreviewClearAdmission("handed-empty")
	if err != nil {
		t.Fatalf("preview empty handed-off: %v", err)
	}
	if !preview.ProvenEmpty || !preview.Clearable {
		t.Fatalf("a handed-off reservation with no recorded process is releasable: %+v", preview)
	}
}

// Regression: releasing one run must remove only that run's evidence. Another
// stored reservation keeps its files until it is released as well.
func TestReleasedContainmentEvidenceIsRemovedAndOtherRunsPreserved(t *testing.T) {
	data := admissionFixture(t)
	first := containmentTokenFixture(t, data, "run-first")
	second := containmentTokenFixture(t, data, "run-second")
	firstAdmission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true, Containment: &first})
	if err != nil {
		t.Fatalf("admit first: %v", err)
	}
	if _, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true, Containment: &second}); err != nil {
		t.Fatalf("admit second: %v", err)
	}
	if err := firstAdmission.Release(); err != nil {
		t.Fatalf("release first: %v", err)
	}
	if _, err := os.Stat(first.ProofPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("released run evidence must be removed, stat err=%v", err)
	}
	if _, err := os.Stat(second.ProofPath); err != nil {
		t.Fatalf("another run's evidence must be preserved: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("the second reservation must still be pending")
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if _, err := os.Stat(second.ProofPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("reconciled run evidence must be removed, stat err=%v", err)
	}
	pending, err = PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending after reconcile: %v", err)
	}
	if pending {
		t.Fatal("reconcile must release the second proven reservation")
	}
}

// ClearAdmission has the same cleanup contract as Release.
func TestClearAdmissionRemovesReleasedEvidence(t *testing.T) {
	data := admissionFixture(t)
	token := containmentTokenFixture(t, data, "run-clear")
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true, Containment: &token})
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if err := ClearAdmission(admission.ID(), true); err != nil {
		t.Fatalf("clear with verified proof: %v", err)
	}
	if _, err := os.Stat(token.ProofPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("cleared run evidence must be removed, stat err=%v", err)
	}
}

// A corrupt admission state decode must not be confused with an empty one.
func TestClearAdmissionRefusesCorruptAdmissionState(t *testing.T) {
	data := admissionFixture(t)
	if err := os.WriteFile(filepath.Join(data, admissionFileName), []byte("{not-json"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := PreviewClearAdmission("any"); !errors.Is(err, ErrAdmissionUnavailable) {
		t.Fatalf("preview must fail closed on a corrupt admission state, got %v", err)
	}
}

// Regression: the attestation decides release, not the caller's timeout. A
// reservation whose containment proof verifies empty is released by Release and
// reconciliation even after a timeout; one without proof stays blocked.
func TestContainedReservationReleaseFollowsVerifiedProof(t *testing.T) {
	data := admissionFixture(t)
	token := containmentTokenFixture(t, data, "run-timeout")
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment:    &token,
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	// A timeout is just an early end of the caller; the supervisor's proof is
	// what authorizes release.
	if err := admission.Release(); err != nil {
		t.Fatalf("release with verified proof: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending after release: %v", err)
	}
	if pending {
		t.Fatal("a reservation with a verified empty attestation must be released even after a timeout")
	}
	if _, err := os.Stat(token.ProofPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("release must remove the released run evidence, stat err=%v", err)
	}
	if err := SetMonitoringOnly("codex", "work", true); err != nil {
		t.Fatalf("activation must succeed once the proof released the reservation: %v", err)
	}
}

// Without containment proof a reservation stays blocked through Release,
// reconciliation and activation, no matter how much time passed.
func TestContainedReservationWithoutProofStaysBlocked(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true})
	if err != nil {
		t.Fatalf("admit opaque: %v", err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release without proof: %v", err)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a reservation without containment proof must stay blocked")
	}
	if err := SetMonitoringOnly("codex", "work", true); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("activation must stay refused without containment proof, got %v", err)
	}
}

// Regression: a terminal runtime row with a live process blocks the clear.
// ProviderGeneration/HostGeneration are logical tokens, never comparable with
// the real /proc start time, so a live PID must block regardless of them.
func TestClearAdmissionRefusesLiveTerminalRuntimeRow(t *testing.T) {
	data := admissionFixture(t)
	token := containmentTokenFixture(t, data, "run-live-row")
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment:    &token,
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	livePID := os.Getpid()
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:          "rt-live-terminal",
		ProviderID:         "codex",
		ProfileID:          "work",
		State:              registry.StateStopped,
		PID:                livePID,
		ProviderGeneration: time.Now().UnixNano(),
		HostPID:            livePID,
		HostGeneration:     time.Now().UnixNano(),
	}); err != nil {
		t.Fatalf("write runtime row: %v", err)
	}
	preview, err := PreviewClearAdmission(admission.ID())
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !preview.ProvenEmpty || !preview.ActiveRuntime || preview.Clearable {
		t.Fatalf("a terminal row with a live process must block the clear: %+v", preview)
	}
	if err := ClearAdmission(admission.ID(), true); err == nil {
		t.Fatal("clear must refuse while a terminal runtime row still has a live process")
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a refused clear must keep the reservation")
	}
}

// Regression: a terminal runtime row whose recorded PIDs are proven dead must
// not block the clear, even when the logical generations do not match the real
// process start time (they never do).
func TestClearAdmissionAllowsDeadTerminalRuntimeRow(t *testing.T) {
	data := admissionFixture(t)
	token := containmentTokenFixture(t, data, "run-dead-row")
	admission, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{
		OpaqueChildren: true,
		Containment:    &token,
	})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	// The reaped fixture PID is proven dead; the generations are logical tokens.
	reg := registry.NewRegistry(filepath.Join(data, "runtimes.json"))
	if err := reg.Register(registry.RuntimeSession{
		RuntimeID:          "rt-dead-terminal",
		ProviderID:         "codex",
		ProfileID:          "work",
		State:              registry.StateStopped,
		PID:                token.SupervisorPID,
		ProviderGeneration: time.Now().UnixNano(),
		HostPID:            token.SupervisorPID,
		HostGeneration:     time.Now().UnixNano(),
	}); err != nil {
		t.Fatalf("write runtime row: %v", err)
	}
	preview, err := PreviewClearAdmission(admission.ID())
	if err != nil {
		t.Fatalf("preview: %v", err)
	}
	if !preview.ProvenEmpty || !preview.Clearable {
		t.Fatalf("a terminal row with proven-dead PIDs must not block the clear: %+v", preview)
	}
	if err := ClearAdmission(admission.ID(), true); err != nil {
		t.Fatalf("clear with dead terminal runtime row: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if pending {
		t.Fatal("clear must remove the reservation when the runtime processes are proven dead")
	}
}

// Compatibility: a version 1 state written by the timeout experiment carries
// requires_explicit_clear, a field this build dropped. Reading it must discard
// that field instead of failing the whole state, while any other unknown field
// still fails closed.
func TestAdmissionStateReadsLegacyTimeoutFlag(t *testing.T) {
	data := admissionFixture(t)
	pid, generation := reapedChildIdentity(t)
	legacy := `{"version":1,"admissions":[{"id":"legacy-1","provider":"codex","profile":"work","owner":{"pid":` +
		itoa(pid) + `,"generation":` + itoa64(generation) + `},"opaque_children":true,"requires_explicit_clear":true,"created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}]}`
	if err := os.WriteFile(admissionFileFor(data), []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	entries, err := ListAdmissions()
	if err != nil {
		t.Fatalf("legacy v1 state with requires_explicit_clear must stay readable: %v", err)
	}
	if len(entries) != 1 || entries[0].ID != "legacy-1" || !entries[0].OpaqueChildren {
		t.Fatalf("legacy record must decode without the dropped flag, got %+v", entries)
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile after legacy decode: %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a legacy opaque reservation without containment proof must stay blocked")
	}
}

func itoa(n int) string {
	return strconv.Itoa(n)
}

func itoa64(n int64) string {
	return strconv.FormatInt(n, 10)
}

// Operator recovery: a reservation whose containment proof verifies empty is
// clearable through the preview→clear flow, and an opaque reservation with no
// containment evidence is refused by both, with a reason that names the
// missing proof instead of a silent block.
func TestOperatorClearFlowProvesEmptyAndRefusesUnproven(t *testing.T) {
	data := admissionFixture(t)
	token := containmentTokenFixture(t, data, "run-operator")
	proven, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true, Containment: &token})
	if err != nil {
		t.Fatalf("admit with containment: %v", err)
	}
	preview, err := PreviewClearAdmission(proven.ID())
	if err != nil {
		t.Fatalf("preview proven reservation: %v", err)
	}
	if !preview.ProvenEmpty || !preview.Clearable {
		t.Fatalf("a verified-empty containment proof must be clearable, got %#v", preview)
	}
	if err := ClearAdmission(proven.ID(), true); err != nil {
		t.Fatalf("clear proven reservation: %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || pending {
		t.Fatalf("cleared reservation must be gone, pending=%v err=%v", pending, err)
	}

	unproven, err := AdmitExecutionWithOptions("codex", "work", AdmissionOptions{OpaqueChildren: true})
	if err != nil {
		t.Fatalf("admit opaque: %v", err)
	}
	preview, err = PreviewClearAdmission(unproven.ID())
	if err != nil {
		t.Fatalf("preview opaque reservation: %v", err)
	}
	if preview.Clearable {
		t.Fatalf("an opaque reservation without containment evidence must never be clearable, got %#v", preview)
	}
	if !strings.Contains(preview.Reason, "containment") {
		t.Fatalf("the refusal must explain the missing containment evidence, got %q", preview.Reason)
	}
	if err := ClearAdmission(unproven.ID(), true); err == nil || !strings.Contains(err.Error(), "blocked") {
		t.Fatalf("clear must refuse the unproven reservation with its reason, got %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || !pending {
		t.Fatalf("a refused clear must keep the reservation, pending=%v err=%v", pending, err)
	}
}
