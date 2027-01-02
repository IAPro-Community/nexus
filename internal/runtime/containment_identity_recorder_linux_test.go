//go:build linux

package runtime

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// recorderFixture prepares one reservable profile in a private data directory.
func recorderFixture(t *testing.T) {
	t.Helper()
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "codex", "direct")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte("{}\n"), 0600); err != nil {
		t.Fatal(err)
	}
}

// deadProcessIdentity returns the identity of a child this process started and
// reaped, so a fixture can name a supervisor that is provably gone.
func deadProcessIdentity(t *testing.T) (int, int64) {
	t.Helper()
	cmd := exec.Command("/bin/true")
	if err := cmd.Start(); err != nil {
		t.Fatalf("start fixture child: %v", err)
	}
	pid := cmd.Process.Pid
	generation, err := profilepolicy.ProcessStartGeneration(pid)
	if err != nil {
		t.Fatalf("capture fixture identity: %v", err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatalf("reap fixture child: %v", err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		if _, err := profilepolicy.ProcessStartGeneration(pid); err != nil {
			return pid, generation
		}
		if time.Now().After(deadline) {
			t.Fatalf("fixture child %d is still observable after reaping", pid)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// beginRecorderReservation admits the profile, begins containment and returns
// the token the recorder observes.
func beginRecorderReservation(t *testing.T) (*profilepolicy.Admission, containment.Token) {
	t.Helper()
	admission, err := profilepolicy.AdmitExecution("codex", "direct")
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	token, err := profilepolicy.PrepareContainmentRun()
	if err != nil {
		t.Fatalf("prepare containment: %v", err)
	}
	if err := admission.BeginContainment(token); err != nil {
		t.Fatalf("begin containment: %v", err)
	}
	return admission, token
}

func publishedStartedRecord(t *testing.T, token containment.Token, supervisorPID int, generation int64, providerPID int) []byte {
	t.Helper()
	raw, err := json.Marshal(containment.Started{
		Kind:                 containment.Subreaper,
		Nonce:                token.Nonce,
		SupervisorPID:        supervisorPID,
		SupervisorGeneration: generation,
		StartedAt:            time.Now().UTC(),
		ProviderPID:          providerPID,
	})
	if err != nil {
		t.Fatalf("marshal started record: %v", err)
	}
	return raw
}

func writeAttestation(t *testing.T, token containment.Token, supervisorPID int, generation int64) {
	t.Helper()
	raw, err := json.Marshal(containment.Proof{
		Kind:                 containment.Subreaper,
		Nonce:                token.Nonce,
		SupervisorPID:        supervisorPID,
		SupervisorGeneration: generation,
		EmptyAt:              time.Now().UTC(),
	})
	if err != nil {
		t.Fatalf("marshal attestation: %v", err)
	}
	if err := os.WriteFile(token.ProofPath, raw, 0600); err != nil {
		t.Fatalf("write attestation: %v", err)
	}
}

func recordedProviderPID(t *testing.T, admission *profilepolicy.Admission, pid int) bool {
	t.Helper()
	entries, err := profilepolicy.ListAdmissions()
	if err != nil {
		t.Fatalf("list admissions: %v", err)
	}
	for _, entry := range entries {
		if entry.ID != admission.ID() {
			continue
		}
		for _, proc := range entry.Processes {
			if proc.PID == pid {
				return true
			}
		}
	}
	return false
}

// A provider identity published while the turn runs is recorded before the
// caller can release the reservation, and the recorder stops writing when the
// turn ends: a publication after that point neither panics nor resurrects a
// removed record.
func TestPublishedIdentityRecorderStopsBeforeRelease(t *testing.T) {
	recorderFixture(t)
	admission, token := beginRecorderReservation(t)
	supervisorPID, generation := deadProcessIdentity(t)
	stop := startPublishedProviderIdentityRecorder(admission, token, 5*time.Second)

	if err := os.WriteFile(token.StartedPath, publishedStartedRecord(t, token, supervisorPID, generation, os.Getpid()), 0600); err != nil {
		t.Fatalf("publish started record: %v", err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for !recordedProviderPID(t, admission, os.Getpid()) {
		if time.Now().After(deadline) {
			t.Fatal("the recorder never recorded the published provider identity")
		}
		time.Sleep(5 * time.Millisecond)
	}
	stop()
	writeAttestation(t, token, supervisorPID, generation)
	if err := admission.Release(); err != nil {
		t.Fatalf("release with verified attestation: %v", err)
	}
	if pending, err := admission.Pending(); err != nil || pending {
		t.Fatalf("verified contained turn must release its reservation, pending=%v err=%v", pending, err)
	}
	// A late publication after the turn ended must be discarded silently.
	if err := os.WriteFile(token.StartedPath, publishedStartedRecord(t, token, supervisorPID, generation, os.Getpid()), 0600); err != nil {
		t.Fatalf("republish started record: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if pending, err := profilepolicy.PendingAdmission("codex", "direct"); err != nil || pending {
		t.Fatalf("a late publication must not recreate the reservation, pending=%v err=%v", pending, err)
	}
}

// A short turn can end before the supervisor publishes the provider identity.
// Stopping the recorder then must not leave a writer behind: a later
// publication is ignored and the reservation still releases on its attestation.
func TestPublishedIdentityRecorderStopsWithoutLateWrite(t *testing.T) {
	recorderFixture(t)
	admission, token := beginRecorderReservation(t)
	supervisorPID, generation := deadProcessIdentity(t)
	stop := startPublishedProviderIdentityRecorder(admission, token, 5*time.Second)
	stop()

	if err := os.WriteFile(token.StartedPath, publishedStartedRecord(t, token, supervisorPID, generation, os.Getpid()), 0600); err != nil {
		t.Fatalf("publish late started record: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if recordedProviderPID(t, admission, os.Getpid()) {
		t.Fatal("a stopped recorder must not write a late provider identity")
	}
	writeAttestation(t, token, supervisorPID, generation)
	if err := admission.Release(); err != nil {
		t.Fatalf("release with verified attestation: %v", err)
	}
	if pending, err := admission.Pending(); err != nil || pending {
		t.Fatalf("reservation must release after the stopped turn, pending=%v err=%v", pending, err)
	}
}
