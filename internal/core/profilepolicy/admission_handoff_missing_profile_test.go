package profilepolicy

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// A reservation captures the profile generation it was admitted under. If the
// profile root disappears before the handoff, the captured writer is no longer
// attributable to any on-disk incarnation: transferring responsibility to a
// runtime row would make the reservation unable to prove whose work it fences,
// and a later recreation of the name would look like the same generation. The
// handoff must fail instead of silently succeeding.
func TestMonitoringHandoffRefusesWhenProfileGenerationDisappeared(t *testing.T) {
	data := admissionFixture(t)
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	registerSession(t, data, registry.RuntimeSession{
		RuntimeID:          "rt-handoff-missing",
		ProviderID:         "codex",
		ProfileID:          "work",
		State:              registry.StateRunning,
		PID:                os.Getpid(),
		ProviderGeneration: realProcessGeneration(os.Getpid()),
		HostPID:            os.Getpid(),
		HostGeneration:     1,
		Transport:          "ipc",
	})
	if err := admission.RecordProcess("rt-handoff-missing", os.Getpid(), 0, os.Getpid(), 0); err != nil {
		t.Fatalf("record process: %v", err)
	}
	if err := os.RemoveAll(filepath.Join(data, "profiles", "codex", "work")); err != nil {
		t.Fatalf("remove profile root: %v", err)
	}
	if err := admission.HandOffToRuntime("rt-handoff-missing"); !errors.Is(err, ErrProfileBusy) {
		t.Fatalf("handoff must refuse a reservation whose profile generation disappeared, got %v", err)
	}
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("pending: %v", err)
	}
	if !pending {
		t.Fatal("a refused handoff must keep the reservation")
	}
}
