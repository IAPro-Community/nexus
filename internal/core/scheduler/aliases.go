package scheduler

import (
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

func profileScope(profile model.Profile, accounts map[string]model.AccountInfo) model.AccountScope {
	if profile.AccountScope.Verifiable() {
		return profile.AccountScope
	}
	return accounts[profile.Name].AccountScope
}

// ExpandIdentityExclusions excludes every verified alias of an excluded profile.
// Unverified profiles remain distinct: a display email is never an identity key.
func ExpandIdentityExclusions(profiles []model.Profile, accounts map[string]model.AccountInfo, excluded []string) []string {
	if len(excluded) == 0 {
		return excluded
	}
	names := make(map[string]bool, len(excluded))
	identities := make(map[string]bool)
	for _, name := range excluded {
		names[name] = true
	}
	for _, profile := range profiles {
		if !names[profile.Name] {
			continue
		}
		if scope := profileScope(profile, accounts); scope.Verifiable() {
			identities[scope.Key()] = true
		}
	}
	if len(identities) == 0 {
		return excluded
	}
	out := append([]string(nil), excluded...)
	for _, profile := range profiles {
		if names[profile.Name] {
			continue
		}
		if scope := profileScope(profile, accounts); scope.Verifiable() && identities[scope.Key()] {
			out = append(out, profile.Name)
		}
	}
	return out
}

// betterAlias prefers executable profiles, refreshable observations and
// effective workspace bindings before freshness and stable tie-breaks.
func betterAlias(candidate, current CandidateEvaluation) bool {
	if candidate.Eligible != current.Eligible {
		return candidate.Eligible
	}
	if !candidate.Eligible && candidate.NeedsRefresh != current.NeedsRefresh {
		return candidate.NeedsRefresh
	}
	if candidate.Eligible {
		candidateBound, currentBound := hasEffectiveBinding(candidate), hasEffectiveBinding(current)
		if candidateBound != currentBound {
			return candidateBound
		}
	}
	if !candidate.Usage.FetchedAt.Equal(current.Usage.FetchedAt) {
		return candidate.Usage.FetchedAt.After(current.Usage.FetchedAt)
	}
	if candidate.Score != current.Score {
		return candidate.Score > current.Score
	}
	return candidate.Profile.Name < current.Profile.Name
}

func measuredCapacityBlock(ev CandidateEvaluation) bool {
	return !ev.Eligible && !ev.NeedsRefresh && !ev.Usage.FetchedAt.IsZero() &&
		(ev.RejectReasonCode == quota.ReasonExhausted || ev.RejectReasonCode == quota.ReasonRateLimited)
}

// identityObservation is the newest capacity reading of one verified identity.
// The model-group hierarchy is an identity decision: one alias reading a stale
// positive pool must not outvote the newer reading of the same account.
type identityObservation struct {
	fetchedAt time.Time
	tier      string // "primary" | "aux" | "none" | "unknown"
	usable    bool   // the newest reading may be dispatched
}

// identityObservations keeps, per verified identity, the newest capacity
// reading among its aliases. Only a dispatchable candidate describes capacity:
// a disabled, monitoring-only, excluded, unauthenticated or cooling alias
// reports an access state and never decides the identity's tier. Unverified
// profiles stay distinct, so a display name or email is never an identity key.
func (s *Selector) identityObservations(provider string, candidates []model.Profile, accounts map[string]model.AccountInfo, excluded map[string]bool) map[string]identityObservation {
	observations := make(map[string]identityObservation)
	for _, p := range candidates {
		if !strings.EqualFold(strings.TrimSpace(p.Provider), provider) {
			continue
		}
		if excluded[p.Name] {
			continue
		}
		acc, hasAcc := accounts[p.Name]
		if !hasAcc {
			acc = model.AccountInfo{Health: model.HealthUnknown}
		}
		if p.Disabled || p.MonitoringOnly || (s.cfg.Disabled[provider] != nil && s.cfg.Disabled[provider][p.Name]) || !acc.Authenticated {
			continue
		}
		scope := p.AccountScope
		if !scope.Verifiable() {
			scope = acc.AccountScope
		}
		snap := acc.Usage
		if (snap.ProviderID == "" || snap.ProfileID == "") && s.quotaEng != nil {
			if scope.Verifiable() {
				snap, _ = s.quotaEng.GetCachedUsageForScope(scope)
			} else {
				snap, _ = s.quotaEng.GetCachedUsage(provider, p.Name)
			}
		}
		if (snap.ProfileID != "" && snap.ProfileID != p.Name) ||
			(snap.ProviderID != "" && !strings.EqualFold(snap.ProviderID, provider)) {
			// A reading attributed to another profile is not evidence about this
			// account, so the alias cannot move the identity's tier.
			continue
		}
		limited := false
		if scope.Verifiable() {
			limited, _ = s.cooldown.IsRateLimitedForScope(scope)
		} else {
			limited, _ = s.cooldown.IsRateLimited(provider, p.Name)
		}
		qv := quota.BuildQuotaView(snap, acc.Email, acc.Plan)
		elig := quota.EvaluateEligibility(quota.EligibilityInput{
			View:          qv,
			Authenticated: acc.Authenticated,
			Health:        string(acc.Health),
			InCooldown:    limited,
		})
		if elig.Reason == quota.ReasonCooldown {
			// A cooldown is a temporary access block, never evidence about the
			// pool: it must not decide the tier nor hide another identity.
			continue
		}
		observed := identityObservation{fetchedAt: snap.FetchedAt, usable: elig.Eligible}
		primRem, primOk := qv.PrimaryGroupRemaining()
		auxRem, auxOk := qv.AuxiliaryGroupRemaining()
		switch {
		case primOk && primRem > 0:
			observed.tier = "primary"
		case auxOk && auxRem > 0:
			observed.tier = "aux"
		case primOk || auxOk:
			observed.tier = "none"
		default:
			observed.tier = "unknown"
		}
		key := identityKeyForProfile(p, acc)
		if previous, ok := observations[key]; ok {
			if observed.fetchedAt.Before(previous.fetchedAt) {
				continue
			}
			if observed.fetchedAt.Equal(previous.fetchedAt) {
				// Equal timestamps that disagree must not promote the identity.
				if observed.tier != previous.tier {
					observed.tier = "unknown"
				}
				observed.usable = observed.usable && previous.usable
			}
		}
		observations[key] = observed
	}
	return observations
}

func hasEffectiveBinding(ev CandidateEvaluation) bool {
	for _, factor := range ev.Factors {
		if factor.Code == "bound" {
			return true
		}
	}
	return false
}

// representativeEvaluations keeps one seat per verified identity. The seat must
// stay executable and keep the account-level evidence the other aliases carry:
// a newer measured exhaustion supersedes older capacity, an equal-timestamp
// exhaustion does not displace an eligible alias, and refresh evidence raised by
// any alias survives the reduction because it describes the account, not the
// alias.
func representativeEvaluations(evaluations []CandidateEvaluation) []CandidateEvaluation {
	result := make([]CandidateEvaluation, 0, len(evaluations))
	byIdentity := make(map[string]int)
	exhausted := make(map[string]CandidateEvaluation)
	newestEligible := make(map[string]CandidateEvaluation)
	needsRefresh := make(map[string]bool)
	for _, ev := range evaluations {
		scope := ev.Profile.AccountScope
		if !scope.Verifiable() {
			scope = ev.Account.AccountScope
		}
		if !scope.Verifiable() {
			result = append(result, ev)
			continue
		}
		key := scope.Key()
		needsRefresh[key] = needsRefresh[key] || ev.NeedsRefresh
		if measuredCapacityBlock(ev) {
			if previous, ok := exhausted[key]; !ok || ev.Usage.FetchedAt.After(previous.Usage.FetchedAt) {
				exhausted[key] = ev
			}
		}
		if ev.Eligible {
			// Keep the newest eligible reading as a value, never as an index into
			// the input: it is compared against and later written into the dense
			// result slice, whose positions differ from the input positions.
			if previous, ok := newestEligible[key]; !ok ||
				ev.Usage.FetchedAt.After(previous.Usage.FetchedAt) ||
				(ev.Usage.FetchedAt.Equal(previous.Usage.FetchedAt) && betterAlias(ev, previous)) {
				newestEligible[key] = ev
			}
		}
		if idx, exists := byIdentity[key]; exists {
			if betterAlias(ev, result[idx]) {
				result[idx] = ev
			}
			continue
		}
		byIdentity[key] = len(result)
		result = append(result, ev)
	}
	for key, idx := range byIdentity {
		seat := result[idx]
		if latest, ok := exhausted[key]; ok {
			newest, hasNewest := newestEligible[key]
			switch {
			case hasNewest && !latest.Usage.FetchedAt.After(newest.Usage.FetchedAt):
				// A reading at least as new as the exhaustion supersedes it; at
				// equal timestamps the eligible reading still wins.
				seat = newest
			case seat.Eligible && !seat.Usage.FetchedAt.After(latest.Usage.FetchedAt):
				seat = latest
			}
		}
		if needsRefresh[key] {
			seat.NeedsRefresh = true
		}
		result[idx] = seat
	}
	return result
}

func (s *Selector) representativeProfiles(provider, workspace string, profiles []model.Profile, accounts map[string]model.AccountInfo, excluded []string, requirements []SelectionRequirements) ([]model.Profile, []model.AccountScope) {
	all := s.EvaluateAll(provider, workspace, profiles, accounts, excluded, requirements...)
	var refresh []model.AccountScope
	for _, ev := range all {
		if ev.NeedsRefresh {
			scope := profileScope(ev.Profile, accounts)
			if scope.ProviderID == "" {
				scope.ProviderID = provider
			}
			if scope.ProfileID == "" {
				scope.ProfileID = ev.Profile.Name
			}
			refresh = appendRefreshScope(refresh, scope)
		}
	}
	evals := representativeEvaluations(all)
	result := make([]model.Profile, 0, len(evals))
	for _, ev := range evals {
		result = append(result, ev.Profile)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, refresh
}

func appendRefreshScope(scopes []model.AccountScope, scope model.AccountScope) []model.AccountScope {
	for _, existing := range scopes {
		if existing == scope || (existing.Verifiable() && scope.Verifiable() && existing.Key() == scope.Key()) {
			return scopes
		}
	}
	return append(scopes, scope)
}

// identityKeyForProfile is the canonical grouping key of a candidate: the
// verified account scope when the profile carries one, its account scope
// otherwise. Unverified profiles stay distinct, so a display name or email is
// never used to merge two accounts.
func identityKeyForProfile(profile model.Profile, account model.AccountInfo) string {
	scope := profile.AccountScope
	if !scope.Verifiable() {
		scope = account.AccountScope
	}
	if scope.Verifiable() {
		return scope.Key()
	}
	return "profile:" + profile.Name
}

// identityKeyOf is identityKeyForProfile for an evaluated candidate.
func identityKeyOf(ev CandidateEvaluation) string {
	return identityKeyForProfile(ev.Profile, ev.Account)
}

// refreshScopeOf is the scope a consumer must reprobe for an evaluation whose
// evidence needs refreshing.
func refreshScopeOf(provider string, ev CandidateEvaluation) model.AccountScope {
	scope := ev.Profile.AccountScope
	if !scope.Verifiable() {
		scope = ev.Account.AccountScope
	}
	if scope.ProviderID == "" {
		scope.ProviderID = provider
	}
	if scope.ProfileID == "" {
		scope.ProfileID = ev.Profile.Name
	}
	return scope
}

// boundRepresentativeFor maps a workspace binding onto the representative that
// now owns the bound identity: dropping an obsolete alias must not drop a
// preference that still points at the same upstream account.
func boundRepresentativeFor(bound string, candidates, representatives []model.Profile, accounts map[string]model.AccountInfo) string {
	bound = strings.TrimSpace(bound)
	if bound == "" {
		return ""
	}
	for _, profile := range representatives {
		if profile.Name == bound {
			return bound
		}
	}
	key := ""
	for _, profile := range candidates {
		if profile.Name != bound {
			continue
		}
		key = identityKeyForProfile(profile, accounts[profile.Name])
		break
	}
	if key == "" || strings.HasPrefix(key, "profile:") {
		return bound
	}
	for _, profile := range representatives {
		if identityKeyForProfile(profile, accounts[profile.Name]) == key {
			return profile.Name
		}
	}
	return bound
}
