package handoff

import (
	"os"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func proofTestSession() *registry.RuntimeSession {
	return &registry.RuntimeSession{
		RuntimeID: "rt-proof",
		PID:       os.Getpid(),
		State:     registry.StateRunning,
	}
}

// The level must reflect only the evidence supplied. Provider acknowledgement
// and history checks are separate facts and cannot be assumed.
func TestAssessResumeProofLevels(t *testing.T) {
	sess := proofTestSession()
	args := []string{"resume", "sess-1"}

	l1 := AssessResumeProof(sess, args, "sess-1", ResumeEvidence{
		Provider:          "codex",
		DiscoveredVia:     "resume-arguments",
		BindingConfidence: string(BindingConfirmed),
	})
	if l1.Level != ProofL1 {
		t.Fatalf("level = %s, want L1 (no provider acknowledgement yet): %v", l1.Level, l1.Reasons)
	}
	if l1.AllowsAutomaticSwitch() {
		t.Fatal("L1 must not authorize an automatic switch")
	}

	prefix := strings.Repeat("a", 64)
	l2 := AssessResumeProof(sess, args, "sess-1", ResumeEvidence{
		Provider:             "codex",
		BindingConfidence:    string(BindingConfirmed),
		ProviderAcknowledged: true,
		HistoryVerified:      true,
		TurnCount:            12,
		PrefixHash:           prefix,
	})
	if l2.Level != ProofL2 {
		t.Fatalf("level = %s, want L2: %v", l2.Level, l2.Reasons)
	}
	// A boolean with no positive history is not L2 evidence.
	missingHistory := AssessResumeProof(sess, args, "sess-1", ResumeEvidence{
		Provider:             "codex",
		BindingConfidence:    string(BindingConfirmed),
		ProviderAcknowledged: true,
		HistoryVerified:      true,
		CanaryMatched:        true,
		TurnCompleted:        true,
	})
	if missingHistory.Level != ProofL1 {
		t.Fatalf("level = %s, want L1 when turn count and prefix hash are absent: %v", missingHistory.Level, missingHistory.Reasons)
	}
	malformed := AssessResumeProof(sess, args, "sess-1", ResumeEvidence{
		Provider:             "codex",
		BindingConfidence:    string(BindingConfirmed),
		ProviderAcknowledged: true,
		HistoryVerified:      true,
		TurnCount:            3,
		PrefixHash:           "not-a-digest",
	})
	if malformed.Level != ProofL1 {
		t.Fatalf("level = %s, want L1 for a malformed prefix hash", malformed.Level)
	}
	if !l2.AllowsAutomaticSwitch() {
		t.Fatal("L2 with a confirmed binding must authorize an automatic switch")
	}

	l4 := AssessResumeProof(sess, args, "sess-1", ResumeEvidence{
		Provider:             "codex",
		BindingConfidence:    string(BindingConfirmed),
		ProviderAcknowledged: true,
		HistoryVerified:      true,
		TurnCount:            12,
		PrefixHash:           prefix,
		CanaryMatched:        true,
		TurnCompleted:        true,
	})
	if l4.Level != ProofL4 {
		t.Fatalf("level = %s, want L4: %v", l4.Level, l4.Reasons)
	}
}

// A failed prerequisite must stop the ladder: no later evidence can promote a
// proof whose earlier step did not happen.
func TestAssessResumeProofStopsAtFirstFailure(t *testing.T) {
	args := []string{"resume", "sess-1"}

	notRunning := proofTestSession()
	notRunning.State = registry.StateStopped
	if got := AssessResumeProof(notRunning, args, "sess-1", ResumeEvidence{ProviderAcknowledged: true, HistoryVerified: true, CanaryMatched: true, TurnCompleted: true}); got.Level != ProofNone {
		t.Fatalf("level = %s, want NONE for a stopped target", got.Level)
	}

	wrongArgs := AssessResumeProof(proofTestSession(), []string{"resume", "sess-other"}, "sess-1", ResumeEvidence{ProviderAcknowledged: true, HistoryVerified: true, CanaryMatched: true, TurnCompleted: true})
	if wrongArgs.Level != ProofL0 {
		t.Fatalf("level = %s, want L0 when resume args reference another session", wrongArgs.Level)
	}

	dead := &registry.RuntimeSession{RuntimeID: "rt-dead", PID: 99999999, State: registry.StateRunning}
	if got := AssessResumeProof(dead, args, "sess-1", ResumeEvidence{}); got.Level != ProofNone {
		t.Fatalf("level = %s, want NONE for a dead process", got.Level)
	}
	if got := AssessResumeProof(nil, args, "sess-1", ResumeEvidence{}); got.Level != ProofNone {
		t.Fatalf("level = %s, want NONE for a nil session", got.Level)
	}
}

// An inferred binding came from scanning provider files. Even a complete proof
// must not authorize an unattended switch from it.
func TestInferredBindingNeverAllowsAutomaticSwitch(t *testing.T) {
	proof := AssessResumeProof(proofTestSession(), []string{"resume", "sess-1"}, "sess-1", ResumeEvidence{
		Provider:             "codex",
		DiscoveredVia:        "filesystem",
		BindingConfidence:    string(BindingInferred),
		ProviderAcknowledged: true,
		HistoryVerified:      true,
		TurnCount:            5,
		PrefixHash:           strings.Repeat("b", 64),
		CanaryMatched:        true,
		TurnCompleted:        true,
	})
	if proof.Level != ProofL4 {
		t.Fatalf("level = %s, want L4: %v", proof.Level, proof.Reasons)
	}
	if proof.AllowsAutomaticSwitch() {
		t.Fatal("an inferred binding must never authorize an automatic switch, even at L4")
	}
}

func TestParseProofLevelRejectsUnknown(t *testing.T) {
	for _, raw := range []string{"L0", "l1", "L2", "L3", "L4", ""} {
		if _, err := ParseProofLevel(raw); err != nil {
			t.Fatalf("ParseProofLevel(%q): %v", raw, err)
		}
	}
	if _, err := ParseProofLevel("L9"); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("expected an error for an unknown level, got %v", err)
	}
}
