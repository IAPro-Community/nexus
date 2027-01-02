package nexus

import (
	"strings"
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

// staleAccount is rejected by the resource ranking only for its quota reading.
func staleAccount(provider, profile string) ProviderAccount {
	return ProviderAccount{Provider: provider, Profile: profile, DisplayName: profile, Authenticated: true, Available: true, Health: "healthy"}
}

func queueItem(provider, profile string, position int) EntryOrderItem {
	return EntryOrderItem{Provider: provider, Profile: profile, Position: position}
}

func TestApplyEntryOrderPicksFirstOfTheQueue(t *testing.T) {
	ok := func(provider, profile string) ResourceCandidate {
		return ResourceCandidate{Account: staleAccount(provider, profile), Eligible: true}
	}
	stale := ResourceCandidate{Account: staleAccount("claude", "ia1"), RejectionReason: "unknown"}
	fresh := func(ranked bool) RecommendationResult {
		result := RecommendationResult{Candidates: []ResourceCandidate{ok("claude", "ia5"), ok("codex", "x"), stale}, Explanation: "old"}
		if ranked {
			first := result.Candidates[0]
			result.Recommended = &first
		}
		return result
	}
	order := []EntryOrderItem{queueItem("claude", "ia1", 1), queueItem("claude", "ia5", 2)}
	for _, ranked := range []bool{true, false} {
		result := fresh(ranked)
		ApplyEntryOrder(&result, order)
		if r := result.Recommended; r == nil || r.Account.Profile != "ia1" || !r.Eligible || r.RejectionReason != "" {
			t.Fatalf("ranked=%v recommended=%+v, want ia1", ranked, result.Recommended)
		}
		if !strings.Contains(result.Explanation, "ia1") {
			t.Fatalf("explanation=%q", result.Explanation)
		}
	}

	// Nobody in the claude queue: the next ranked provider answers.
	result := fresh(true)
	ApplyEntryOrder(&result, []EntryOrderItem{queueItem("claude", "ia5", 0)})
	if r := result.Recommended; r == nil || r.Account.Provider != "codex" {
		t.Fatalf("recommended=%+v, want codex", r)
	}

	result = fresh(true)
	ApplyEntryOrder(&result, []EntryOrderItem{queueItem("claude", "ia5", 0), queueItem("codex", "x", 0)})
	if result.Recommended != nil || result.Explanation == "old" {
		t.Fatalf("recommended=%+v explanation=%q, want none", result.Recommended, result.Explanation)
	}
}

func TestApplyEntryOrderKeepsHardRejections(t *testing.T) {
	unavailable := staleAccount("claude", "gone")
	unavailable.Available, unavailable.Health = false, "unavailable"
	result := RecommendationResult{
		Requirements: TaskRequirements{RuntimeAffinity: &RuntimeAffinityPolicy{}},
		Candidates: []ResourceCandidate{
			{Account: unavailable, RejectionReason: "not installed"},
			{Account: staleAccount("claude", "other"), RejectionReason: "pin"},
			{Account: staleAccount("claude", "pinned"), RejectionReason: "stale"},
		},
	}
	result.Requirements.RuntimeAffinity.Profile.Mode, result.Requirements.RuntimeAffinity.Profile.Value = AffinityPin, "pinned"
	ApplyEntryOrder(&result, []EntryOrderItem{queueItem("claude", "gone", 1), queueItem("claude", "other", 2), queueItem("claude", "pinned", 3)})
	if r := result.Recommended; r == nil || r.Account.Profile != "pinned" {
		t.Fatalf("recommended=%+v, want pinned", result.Recommended)
	}
}
