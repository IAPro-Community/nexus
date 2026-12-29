package nexus

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

func TestEntryOrderNumbersQueueAndExplainsTheRest(t *testing.T) {
	profiles := []model.Profile{{Provider: "claude", Name: "a"}, {Provider: "claude", Name: "b"}, {Provider: "claude", Name: "c"}, {Provider: "claude", Name: "d"}}
	remaining := 71.0
	got := EntryOrder(&scheduler.SelectionResult{
		Order: []string{"b", "a"},
		Evaluations: []scheduler.CandidateEvaluation{
			{Profile: profiles[0], Eligible: true, OpenSessions: 1},
			{Profile: profiles[1], Eligible: true, RemainingPercent: &remaining},
			{Profile: profiles[2], RejectReason: "stale", RejectReasonCode: quota.ReasonUnknownQuota},
		},
	}, profiles)
	want := map[string]struct {
		position int
		code     string
	}{"a": {2, ""}, "b": {1, ""}, "c": {0, string(quota.ReasonUnknownQuota)}, "d": {0, "same_account"}}
	if len(got) != len(want) || got[0].Profile != "b" || got[1].Profile != "a" {
		t.Fatalf("items=%+v", got)
	}
	for _, item := range got {
		if w := want[item.Profile]; item.Position != w.position || item.ReasonCode != w.code || item.Provider != "claude" {
			t.Fatalf("%s=%+v, want %+v", item.Profile, item, w)
		}
	}
	if got[0].RemainingPercent == nil || *got[0].RemainingPercent != 71 || got[1].OpenSessions != 1 {
		t.Fatalf("evidence lost: %+v", got[:2])
	}
}

func TestApplyEntryOrderPicksFirstOfTheQueue(t *testing.T) {
	candidate := func(provider, profile string) ResourceCandidate {
		return ResourceCandidate{Account: ProviderAccount{Provider: provider, Profile: profile}, Eligible: true}
	}
	rejected := candidate("claude", "ia1")
	rejected.Eligible, rejected.RejectionReason = false, "unknown"
	result := RecommendationResult{Candidates: []ResourceCandidate{candidate("claude", "ia5"), candidate("codex", "x"), rejected}}
	first := result.Candidates[0]
	result.Recommended = &first

	ApplyEntryOrder(&result, []EntryOrderItem{{Provider: "claude", Profile: "ia1", Position: 1}, {Provider: "claude", Profile: "ia5", Position: 2}})
	if r := result.Recommended; r == nil || r.Account.Profile != "ia1" || !r.Eligible || r.RejectionReason != "" {
		t.Fatalf("recommended=%+v, want ia1", result.Recommended)
	}

	// Nobody in the claude queue: the next ranked provider answers.
	ApplyEntryOrder(&result, []EntryOrderItem{{Provider: "claude", Profile: "ia5"}})
	if r := result.Recommended; r == nil || r.Account.Provider != "codex" {
		t.Fatalf("recommended=%+v, want codex", r)
	}

	ApplyEntryOrder(&result, []EntryOrderItem{{Provider: "claude", Profile: "ia5"}, {Provider: "codex", Profile: "x"}})
	if result.Recommended != nil {
		t.Fatalf("recommended=%+v, want none", result.Recommended)
	}
}
