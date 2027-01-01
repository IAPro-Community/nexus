package nexus

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// An automatic account change resumes the conversation without proof that the
// provider accepted it, exactly like a manual one, and must say so.
func TestAutomaticAccountSwitchKeepsTheUnverifiedResumeNotice(t *testing.T) {
	persisted, _ := runContinuityWithLateRestriction(t, func(model.AccountScope) {})
	if got := persisted.Labels["continuity"]; got != string(handoff.HandoffContinuityUnverified) {
		t.Fatalf("continuity=%q, want %q", got, handoff.HandoffContinuityUnverified)
	}
}
