package profilepolicy

import "testing"

// A late identity write must never resurrect a reservation that was already
// released or reconciled: the recorder discards it without an error.
func TestRecordExecutionProcessIfPendingDiscardsReleasedReservation(t *testing.T) {
	admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if err := admission.Release(); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := admission.RecordExecutionProcessIfPending(424242); err != nil {
		t.Fatalf("a late identity for a released reservation must be discarded silently, got %v", err)
	}
	if pending, err := PendingAdmission("codex", "work"); err != nil || pending {
		t.Fatalf("a late identity must not recreate the reservation, pending=%v err=%v", pending, err)
	}
	entries, err := ListAdmissions()
	if err != nil {
		t.Fatalf("list admissions: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("released reservation must not reappear, got %+v", entries)
	}
}
