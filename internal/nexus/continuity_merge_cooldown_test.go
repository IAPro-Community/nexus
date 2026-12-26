package nexus

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// cooldownDeadlineForScope parses nexus.continuity_cooldowns and returns the
// deadline recorded for one identity scope.
func cooldownDeadlineForScope(t *testing.T, label string, scope model.AccountScope) (time.Time, bool) {
	t.Helper()
	want := continuityScopeKey(scope)
	for _, entry := range strings.Split(label, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		key, rawUntil, ok := strings.Cut(entry, "=")
		if !ok || key != want {
			continue
		}
		nanos, err := strconv.ParseInt(rawUntil, 10, 64)
		if err != nil {
			t.Fatalf("cooldown entry %q is not a deadline: %v", entry, err)
		}
		return time.Unix(0, nanos), true
	}
	return time.Time{}, false
}

// writeExhaustedThirdUsage persists an attributable 0% reading for the third
// identity with an exact observation time, so a test controls which
// observation is newer without ever writing evidence from the future.
func writeExhaustedThirdUsage(t *testing.T, scope model.AccountScope, fetchedAt time.Time) {
	t.Helper()
	zero := 0.0
	if err := quota.NewEngine(quota.DefaultTTL).SaveUsageForScope(scope, model.UsageSnapshot{
		ProviderID: "codex",
		ProfileID:  scope.ProfileID,
		Status:     model.UsageLive,
		Source:     model.SourceCLIOutput,
		Confidence: model.UsageConfidenceHigh,
		FetchedAt:  fetchedAt.UTC(),
		Account:    "acc-third",
		Windows:    []model.UsageWindow{{Kind: "5h", Group: "claude_gpt", RemainingPercent: &zero}},
	}); err != nil {
		t.Fatalf("persist third-identity reading: %v", err)
	}
}

// TestContinuityMergeKeepsLongerCooldownWhenFinalQuotaWins: two observations of
// the same identity may disagree about the cooldown deadline. The newer quota
// reading wins the measurement, but it must not shorten a cooldown the earlier
// inventory already knew about: a shorter timer would resume the account while
// the provider is still rate-limiting it.
func TestContinuityMergeKeepsLongerCooldownWhenFinalQuotaWins(t *testing.T) {
	persisted, thirdScope := runContinuityWithRestrictedThird(t, func(priorScope model.AccountScope) {
		// The selection inventory knows an older measured reading (still inside
		// the trust window) and a long cooldown for the third identity.
		writeExhaustedThirdUsage(t, priorScope, time.Now().Add(-2*time.Minute))
		cooldown.NewTracker().RecordRateLimitForScope(priorScope, 3*time.Hour, nil, "long")
	}, func(priorScope model.AccountScope) {
		// The final revalidation measures the same identity again: strictly
		// newer quota evidence, but a much shorter cooldown. The explicit reset
		// is a provider signal, so the tracker accepts the shorter deadline.
		writeExhaustedThirdUsage(t, priorScope, time.Now())
		reset := time.Now().Add(10 * time.Minute)
		cooldown.NewTracker().RecordRateLimitForScope(priorScope, 0, &reset, "short")
	})

	deadline, ok := cooldownDeadlineForScope(t, persisted.Labels["nexus.continuity_cooldowns"], thirdScope)
	if !ok {
		t.Fatalf("the third identity's cooldown must reach the successor: %q", persisted.Labels["nexus.continuity_cooldowns"])
	}
	if remaining := time.Until(deadline); remaining < time.Hour {
		t.Fatalf("the newer quota reading must not shorten the cooldown timer: %s remaining in %q", remaining, persisted.Labels["nexus.continuity_cooldowns"])
	}

	// The longer timer keeps excluding the alias on the next hop.
	alias := eligibleTestAccount("codex", "third-alias", 0.99)
	alias.Scope = thirdScope
	alias.Scope.ProfileID = "third-alias"
	alias.QuotaView.FetchedAt = time.Now().Add(-time.Hour)
	other := eligibleTestAccount("codex", "other", 0.5)
	other.Scope = model.AccountScope{ProviderID: "codex", ProfileID: "other", AccountID: "acc-other", IdentityVersion: "1"}
	selected, found := selectContinuityTargetAt(persisted, []ProviderAccount{alias, other}, false, time.Now())
	if !found || selected.Profile != "other" {
		t.Fatalf("the preserved cooldown must exclude the alias: selected=%+v ok=%t", selected, found)
	}
}
