package handoff

import (
	"strings"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/routing"
)

// Every local state must appear in the parity table exactly once. A missing row
// is a silent divergence the SDK machine could never validate.
func TestParityTableCoversEveryHandoffState(t *testing.T) {
	states := []HandoffState{
		HandoffRequested, HandoffPreflight, HandoffTargetValidated, HandoffCheckpointed,
		HandoffSourceQuiesced, HandoffTargetStarting, HandoffTargetResumed,
		HandoffContinuityUnverified, HandoffVerified, HandoffCompleted,
		HandoffRollback, HandoffRollingBack, HandoffRolledBack,
		HandoffFailedSafe, HandoffFailedUnsafe,
	}
	seen := map[HandoffState]int{}
	for _, row := range sdkPhaseTable {
		seen[row.Local]++
	}
	for _, state := range states {
		switch seen[state] {
		case 0:
			t.Errorf("local state %q is absent from the parity table", state)
		case 1:
		default:
			t.Errorf("local state %q appears %d times in the parity table", state, seen[state])
		}
	}
	if len(sdkPhaseTable) != len(states) {
		t.Fatalf("parity table has %d rows for %d local states", len(sdkPhaseTable), len(states))
	}
}

// Every divergence must be labeled and explained. An unexplained divergence is
// how two state machines drift apart without anyone noticing.
func TestParityTableLabelsEveryDivergence(t *testing.T) {
	for _, row := range sdkPhaseTable {
		switch row.Status {
		case SDKParityExact:
			if row.Note != "" {
				t.Errorf("%s is exact but carries a note: %q", row.Local, row.Note)
			}
		case SDKParityRefinement, SDKParityLocalOnly:
			if strings.TrimSpace(row.Note) == "" {
				t.Errorf("%s is %s without an explanation", row.Local, row.Status)
			}
		default:
			t.Errorf("%s has unknown parity status %q", row.Local, row.Status)
		}
	}
}

// The local-only state must not be reachable through the SDK-facing helper.
func TestLocalOnlyStateIsNotReportedAsAnSDKPhase(t *testing.T) {
	if _, ok := SDKPhaseFor(HandoffFailedSafe); ok {
		t.Fatal("FAILED_SAFE is local-only and must not be presented as an SDK phase")
	}
	if _, ok := SDKPhaseFor(HandoffState("BOGUS")); ok {
		t.Fatal("an unknown state must not map to a phase")
	}
	if err := SDKTransitionAllowed(HandoffCheckpointed, HandoffFailedSafe); err == nil || !strings.Contains(err.Error(), "local-only") {
		t.Fatalf("a local-only transition must be refused explicitly, got %v", err)
	}
}

// The real account-handoff path must be accepted by the SDK machine at every
// step until the point where provider confirmation becomes mandatory.
func TestAccountHandoffSequenceIsAcceptedUntilProviderConfirmation(t *testing.T) {
	sequence := []HandoffState{
		HandoffRequested,
		HandoffPreflight,
		HandoffTargetValidated,
		HandoffCheckpointed,
		HandoffSourceQuiesced,
		HandoffTargetStarting,
		HandoffTargetResumed,
		HandoffContinuityUnverified,
	}
	if err := ValidateAgainstSDK(sequence); err != nil {
		t.Fatalf("account handoff diverges before provider confirmation: %v", err)
	}
	// Completion is refused from an unverified resume: the SDK requires
	// provider confirmation, and the local path does not have it.
	if err := SDKTransitionAllowed(HandoffContinuityUnverified, HandoffCompleted); err == nil {
		t.Fatal("completing from NATIVE_RESUME_UNVERIFIED must be refused by the SDK machine")
	}
}

// SDKCompletionPhase is the bridge: a local proof below L2 may not claim
// completion.
func TestSDKCompletionPhaseRequiresProviderConfirmation(t *testing.T) {
	l1 := ContinuityProof{Level: ProofL1, Binding: SessionBinding{Confidence: BindingConfirmed, ProviderSessionID: "s"}}
	if phase := SDKCompletionPhase(l1); phase != routing.HandoffStarting {
		t.Fatalf("L1 must stay in STARTING, got %s", phase)
	}
	l2Inferred := ContinuityProof{Level: ProofL2, Binding: SessionBinding{Confidence: BindingInferred, ProviderSessionID: "s"}}
	if phase := SDKCompletionPhase(l2Inferred); phase != routing.HandoffStarting {
		t.Fatalf("an inferred binding must stay in STARTING even at L2, got %s", phase)
	}
	l2 := ContinuityProof{Level: ProofL2, Binding: SessionBinding{Confidence: BindingConfirmed, ProviderSessionID: "s"}}
	if phase := SDKCompletionPhase(l2); phase != routing.HandoffVerified {
		t.Fatalf("L2 with a confirmed binding must reach VERIFIED, got %s", phase)
	}
}

func TestSDKParityRejectsSkippedStages(t *testing.T) {
	if err := SDKTransitionAllowed(HandoffCheckpointed, HandoffTargetResumed); err == nil {
		t.Fatal("skipping SOURCE_QUIESCED and TARGET_STARTING must be refused")
	}
	if err := SDKTransitionAllowed(HandoffCompleted, HandoffRequested); err == nil {
		t.Fatal("going backwards from COMPLETED must be refused")
	}
	if err := SDKTransitionAllowed(HandoffTargetStarting, HandoffRolledBack); err == nil {
		t.Fatal("ROLLED_BACK requires the ROLLBACK phase first")
	}
	if err := SDKTransitionAllowed(HandoffTargetStarting, HandoffRollback); err != nil {
		t.Fatalf("rollback from a started target must be allowed: %v", err)
	}
	if err := SDKTransitionAllowed(HandoffRollback, HandoffRolledBack); err != nil {
		t.Fatalf("rollback completion must be allowed: %v", err)
	}
	if err := SDKTransitionAllowed(HandoffTargetStarting, HandoffFailedUnsafe); err != nil {
		t.Fatalf("unsafe failure must be allowed: %v", err)
	}
}
