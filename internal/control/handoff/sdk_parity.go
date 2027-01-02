package handoff

import (
	"fmt"

	"github.com/IAPro-Community/IAPro-SDK/routing"
)

// SDKParityStatus classifies how one local handoff state relates to the SDK's
// canonical phase machine.
type SDKParityStatus string

const (
	// SDKParityExact means the local state is the SDK phase.
	SDKParityExact SDKParityStatus = "EXACT"
	// SDKParityRefinement means the local state is a finer-grained stage that
	// lives inside one SDK phase.
	SDKParityRefinement SDKParityStatus = "REFINEMENT"
	// SDKParityLocalOnly means the SDK has no equivalent phase. These states are
	// deliberately local and must never be presented as SDK-validated.
	SDKParityLocalOnly SDKParityStatus = "LOCAL_ONLY"
)

// SDKPhaseMapping is one row of the parity table.
type SDKPhaseMapping struct {
	Local  HandoffState
	Phase  routing.HandoffPhase
	Status SDKParityStatus
	// Note explains a divergence. Empty for an exact match.
	Note string
}

// sdkPhaseTable is the single source of truth for local↔SDK phase parity. It
// is a table rather than a switch so the divergences can be asserted, counted
// and reviewed instead of being buried in control flow.
var sdkPhaseTable = []SDKPhaseMapping{
	{HandoffRequested, routing.HandoffRequested, SDKParityExact, ""},
	{HandoffPreflight, routing.HandoffRequested, SDKParityRefinement,
		"the SDK starts at request time; preflight is a local validation stage inside it"},
	{HandoffTargetValidated, routing.HandoffValidated, SDKParityExact, ""},
	{HandoffCheckpointed, routing.HandoffCheckpointed, SDKParityExact, ""},
	{HandoffSourceQuiesced, routing.HandoffQuiesced, SDKParityExact, ""},
	{HandoffTargetStarting, routing.HandoffStarting, SDKParityExact, ""},
	{HandoffTargetResumed, routing.HandoffStarting, SDKParityRefinement,
		"the SDK has no separate launched stage: a running process is not proof of resume"},
	{HandoffContinuityUnverified, routing.HandoffStarting, SDKParityRefinement,
		"the SDK refuses Verified without provider confirmation, so an unverified resume stays in STARTING"},
	{HandoffVerified, routing.HandoffVerified, SDKParityExact, ""},
	{HandoffCompleted, routing.HandoffCompleted, SDKParityExact, ""},
	{HandoffRollback, routing.HandoffRollback, SDKParityExact, ""},
	{HandoffRollingBack, routing.HandoffRollback, SDKParityRefinement,
		"the SDK models the rollback destination, not an in-progress rollback stage"},
	{HandoffRolledBack, routing.HandoffRolledBack, SDKParityExact, ""},
	{HandoffFailedUnsafe, routing.HandoffUnsafe, SDKParityExact, ""},
	{HandoffFailedSafe, "", SDKParityLocalOnly,
		"a safe abort preserves the origin and produces no external effect, so the SDK machine has no phase for it"},
}

// SDKPhaseMappingFor returns the parity row for a local state.
func SDKPhaseMappingFor(state HandoffState) (SDKPhaseMapping, bool) {
	for _, row := range sdkPhaseTable {
		if row.Local == state {
			return row, true
		}
	}
	return SDKPhaseMapping{}, false
}

// SDKPhaseFor returns the SDK phase a local state belongs to. A local-only
// state returns false: callers must handle it explicitly rather than treating
// it as a validated phase.
func SDKPhaseFor(state HandoffState) (routing.HandoffPhase, bool) {
	row, ok := SDKPhaseMappingFor(state)
	if !ok || row.Status == SDKParityLocalOnly {
		return "", false
	}
	return row.Phase, true
}

// sdkPhaseRank orders the SDK phases so a regression to an earlier phase is
// visible.
func sdkPhaseRank(phase routing.HandoffPhase) int {
	switch phase {
	case routing.HandoffRequested:
		return 1
	case routing.HandoffValidated:
		return 2
	case routing.HandoffCheckpointed:
		return 3
	case routing.HandoffQuiesced:
		return 4
	case routing.HandoffStarting:
		return 5
	case routing.HandoffVerified:
		return 6
	case routing.HandoffCompleted:
		return 7
	case routing.HandoffRollback:
		return 8
	case routing.HandoffRolledBack:
		return 9
	case routing.HandoffUnsafe:
		return 10
	default:
		return 0
	}
}

// SDKCompletionPhase answers the question the SDK machine actually asks: may a
// handoff claim completion? The SDK requires ProviderConfirmed. Local evidence
// reaches that only at proof level L2 or better, so a lower level stays in
// STARTING — a launched, unverified successor — and is never reported as a
// completed continuity.
func SDKCompletionPhase(proof ContinuityProof) routing.HandoffPhase {
	if proof.Level >= ProofL2 && proof.Binding.AllowsAutomaticSwitch() {
		return routing.HandoffVerified
	}
	return routing.HandoffStarting
}

// SDKTransitionAllowed reports whether the SDK machine would accept moving
// between two local states. Same-phase moves are local refinements; a
// local-only state is never validated by the SDK and returns an explicit
// refusal rather than a silent pass.
func SDKTransitionAllowed(from, to HandoffState) error {
	fromRow, ok := SDKPhaseMappingFor(from)
	if !ok {
		return fmt.Errorf("local handoff state %q is absent from the parity table", from)
	}
	toRow, ok := SDKPhaseMappingFor(to)
	if !ok {
		return fmt.Errorf("local handoff state %q is absent from the parity table", to)
	}
	if fromRow.Status == SDKParityLocalOnly || toRow.Status == SDKParityLocalOnly {
		return fmt.Errorf("%s -> %s touches a local-only state the SDK cannot validate", from, to)
	}
	if fromRow.Phase == toRow.Phase {
		return nil
	}
	forward := sdkPhaseRank(toRow.Phase) == sdkPhaseRank(fromRow.Phase)+1
	rollback := toRow.Phase == routing.HandoffRollback || toRow.Phase == routing.HandoffUnsafe
	if forward || rollback {
		return nil
	}
	return fmt.Errorf("SDK refuses %s (%s) -> %s (%s)", from, fromRow.Phase, to, toRow.Phase)
}

// ValidateAgainstSDK replays a recorded sequence of local states against the
// SDK machine, naming the first divergence.
func ValidateAgainstSDK(states []HandoffState) error {
	for i := 1; i < len(states); i++ {
		if err := SDKTransitionAllowed(states[i-1], states[i]); err != nil {
			return fmt.Errorf("step %d: %w", i, err)
		}
	}
	return nil
}
