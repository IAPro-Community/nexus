package profilepolicy

import (
	"os"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// A handed-off reservation adopts the runtime's process identities. A runtime
// row that only has a traceable SessionHost (no provider PID yet) must not make
// the durable state unreadable: writing a zero-PID process entry fails strict
// validation on the next read, which turns every later admission and activation
// into ErrAdmissionUnavailable instead of a decision about real processes.
func TestMonitoringHandoffIgnoresAbsentProviderIdentity(t *testing.T) {
	data := admissionFixture(t)
	// Production order matters here: the launcher admits the profile first and
	// only then registers the runtime row. Registering the row before the
	// reservation would model a pre-existing foreign writer of the same
	// profile, which admission refuses on purpose: the row carries no account
	// generation, so nothing proves it belongs to the generation being
	// admitted, and a live writer of an unknown generation must not be joined.
	admission, err := AdmitExecution("codex", "work")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	registerSession(t, data, registry.RuntimeSession{
		RuntimeID:      "rt-host-only",
		ProviderID:     "codex",
		ProfileID:      "work",
		State:          registry.StateRunning,
		HostPID:        os.Getpid(),
		HostGeneration: realProcessGeneration(os.Getpid()),
		Transport:      "ipc",
	})
	if err := admission.RecordProcess("rt-host-only", os.Getpid(), 0, 0, 0); err != nil {
		t.Fatalf("record host process: %v", err)
	}
	if err := admission.HandOffToRuntime("rt-host-only"); err != nil {
		t.Fatalf("handoff with host-only runtime: %v", err)
	}
	// The durable state must stay readable: the next admission decision depends
	// on it, and an incomplete process entry would fail closed forever.
	pending, err := PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("reservation state must stay readable after a host-only handoff: %v", err)
	}
	if !pending {
		t.Fatal("a handed-off reservation whose host is still alive must stay pending")
	}
	if err := ReconcileAdmissions(); err != nil {
		t.Fatalf("reconcile after host-only handoff: %v", err)
	}
	pending, err = PendingAdmission("codex", "work")
	if err != nil {
		t.Fatalf("reservation state must stay readable after reconciliation: %v", err)
	}
	if !pending {
		t.Fatal("reconciliation must keep a reservation whose recorded host is alive")
	}
}
