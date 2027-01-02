package scheduler

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// representativeForIdentity returns the representative evaluation an identity
// kept after alias reduction.
func representativeForIdentity(t *testing.T, evaluations []CandidateEvaluation, key string) (CandidateEvaluation, bool) {
	t.Helper()
	for _, evaluation := range evaluations {
		if identityKeyOf(evaluation) == key {
			return evaluation, true
		}
	}
	return CandidateEvaluation{}, false
}

// candidateWithScope builds a scored evaluation for one alias of an identity.
func candidateWithScope(name string, scope model.AccountScope, at time.Time, eligible bool, code string) CandidateEvaluation {
	return CandidateEvaluation{
		Profile:          model.Profile{Provider: scope.ProviderID, Name: name, AccountScope: scope},
		Account:          model.AccountInfo{Authenticated: true, AccountScope: scope},
		Usage:            model.UsageSnapshot{FetchedAt: at},
		Eligible:         eligible,
		RejectReasonCode: quota.EligibilityReason(code),
	}
}

// TestRepresentativeKeepsRecoveryAfterOlderExhaustion: when an identity reports
// an older measured exhaustion and a newer eligible alias, the newer reading is
// the representative. The exhaustion map and the dense representative slice are
// different index spaces, so a recovery alias listed after an unverified entry
// must still be the survivor.
func TestRepresentativeKeepsRecoveryAfterOlderExhaustion(t *testing.T) {
	now := time.Now()
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "a", AccountID: "same", IdentityVersion: "1"}
	aliasScope := scope
	aliasScope.ProfileID = "recovered"
	unverified := CandidateEvaluation{
		Profile: model.Profile{Provider: "agy", Name: "legacy"},
		Account: model.AccountInfo{Authenticated: true},
		Usage:   model.UsageSnapshot{FetchedAt: now},
	}
	exhausted := candidateWithScope("a", scope, now.Add(-2*time.Minute), false, "EXHAUSTED")
	recovered := candidateWithScope("recovered", aliasScope, now, true, "")

	reduced := representativeEvaluations([]CandidateEvaluation{unverified, exhausted, recovered})
	if len(reduced) != 2 {
		t.Fatalf("expected one representative per identity plus the unverified candidate: %+v", reduced)
	}
	representative, found := representativeForIdentity(t, reduced, identityKeyOf(recovered))
	if !found {
		t.Fatalf("the identity lost its representative: %+v", reduced)
	}
	if !representative.Eligible || representative.Profile.Name != "recovered" {
		t.Fatalf("the newer eligible alias must survive the older exhaustion: %+v", representative)
	}
}

// TestRepresentativeKeepsExhaustionOverStaleAlias: the opposite order must not
// revive the identity. A newer measured exhaustion stays the representative even
// when a stale positive alias is also present.
func TestRepresentativeKeepsExhaustionOverStaleAlias(t *testing.T) {
	now := time.Now()
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "alias", AccountID: "same", IdentityVersion: "1"}
	exhaustedScope := scope
	exhaustedScope.ProfileID = "a"
	stale := candidateWithScope("alias", scope, now.Add(-time.Minute), true, "")
	exhausted := candidateWithScope("a", exhaustedScope, now, false, "EXHAUSTED")

	reduced := representativeEvaluations([]CandidateEvaluation{stale, exhausted})
	representative, found := representativeForIdentity(t, reduced, identityKeyOf(stale))
	if !found {
		t.Fatalf("the identity lost its representative: %+v", reduced)
	}
	if representative.Eligible || representative.Profile.Name != "a" || representative.RejectReasonCode != "EXHAUSTED" {
		t.Fatalf("the newer measured exhaustion must own the identity: %+v", representative)
	}
}

func TestRepresentativeKeepsBoundPositiveWhenExhaustionTimestampTies(t *testing.T) {
	now := time.Now()
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "bound", AccountID: "same", IdentityVersion: "1"}
	exhaustedScope := scope
	exhaustedScope.ProfileID = "exhausted"
	bound := candidateWithScope("bound", scope, now, true, "")
	bound.Bound = true
	bound.Factors = []ScoreFactor{{Code: "bound"}}
	exhausted := candidateWithScope("exhausted", exhaustedScope, now, false, string(quota.ReasonExhausted))

	reduced := representativeEvaluations([]CandidateEvaluation{bound, exhausted})
	representative, found := representativeForIdentity(t, reduced, identityKeyOf(bound))
	if !found || representative.Profile.Name != "bound" || !representative.Eligible || !representative.Bound {
		t.Fatalf("equal-timestamp exhaustion must not displace the eligible bound alias: %+v", reduced)
	}
}

// TestSelectableRecoveryAliasAfterOlderExhaustion runs the same shape through
// the selector, so the reduced representative is what actually gets executed.
func TestSelectableRecoveryAliasAfterOlderExhaustion(t *testing.T) {
	for _, balanced := range []bool{false, true} {
		t.Run(map[bool]string{false: "automatic", true: "balanced"}[balanced], func(t *testing.T) {
			selector, ctx, _, _ := balancedTestInputs(t)
			now := time.Now()
			a, exhausted := aliasProfileAccount("a", "same", 0, now.Add(-2*time.Minute))
			recovered, freshPositive := aliasProfileAccount("recovered", "same", 80, now)
			rival, other := aliasProfileAccount("rival", "other", 60, now)
			profiles := []model.Profile{a, recovered, rival}
			accounts := map[string]model.AccountInfo{"a": exhausted, "recovered": freshPositive, "rival": other}

			var result *SelectionResult
			var err error
			if balanced {
				result, err = selector.SelectNextBalancedProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			} else {
				result, err = selector.SelectBestProfile(ctx, "agy", t.TempDir(), profiles, accounts, nil)
			}
			if err != nil || result == nil || result.SelectedProfile == nil || result.SelectedProfile.Name != "recovered" {
				t.Fatalf("the recovery alias must remain the identity representative: result=%+v err=%v", result, err)
			}
		})
	}
}

// TestRepresentativeNewerAliasExhaustionOverridesBinding: binding only ranks
// eligible aliases; it cannot override newer measured exhaustion from another
// alias of the same verified account.
func TestRepresentativeNewerAliasExhaustionOverridesBinding(t *testing.T) {
	now := time.Now()
	scope := model.AccountScope{ProviderID: "agy", ProfileID: "bound", AccountID: "same", IdentityVersion: "1"}
	drainedScope := scope
	drainedScope.ProfileID = "drained"
	bound := candidateWithScope("bound", scope, now.Add(-time.Second), true, "")
	bound.Bound = true
	bound.Factors = []ScoreFactor{{Code: "bound"}}
	drained := candidateWithScope("drained", drainedScope, now, false, "EXHAUSTED")

	reduced := representativeEvaluations([]CandidateEvaluation{bound, drained})
	representative, found := representativeForIdentity(t, reduced, identityKeyOf(bound))
	if !found {
		t.Fatalf("the identity lost its representative: %+v", reduced)
	}
	if representative.Eligible || representative.Profile.Name != "drained" {
		t.Fatalf("a valid binding must not override newer account exhaustion: %+v", representative)
	}
}
