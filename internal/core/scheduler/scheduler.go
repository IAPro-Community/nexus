package scheduler

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	sdkrouting "github.com/IAPro-Community/IAPro-SDK/routing"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// Score bands keep the decision order strict: binding > priority > capacity >
// default. Capacity points stay below 1000 (see quota SchedulingPointsAt), so
// a user priority can never be outweighed by quota, and a binding can never be
// outweighed by priority.
const (
	priorityBand    = 1000.0
	maxPriorityBand = 100
	bindingBand     = 1000000.0
)

// bindingMinRemaining is the remaining-quota floor, in percent, below which a
// workspace binding stops overriding capacity ranking.
func (s *Selector) bindingMinRemaining() float64 {
	if s.cfg.BindingMinRemaining > 0 {
		return s.cfg.BindingMinRemaining
	}
	return config.DefaultBindingMinRemaining
}

// ScoreFactor is one localizable reason behind a candidate score. Value and
// Floor carry the numbers the reason refers to (percentages, priority level).
type ScoreFactor struct {
	Code  string  `json:"code"`
	Value float64 `json:"value,omitempty"`
	Floor float64 `json:"floor,omitempty"`
}

// CandidateEvaluation holds the scoring breakdown for a single candidate profile.
type CandidateEvaluation struct {
	Profile      model.Profile       `json:"profile"`
	Account      model.AccountInfo   `json:"account"`
	Usage        model.UsageSnapshot `json:"usage"`
	Score        float64             `json:"score"`
	Eligible     bool                `json:"eligible"`
	RejectReason string              `json:"reject_reason,omitempty"`
	// RejectReasonCode is the typed form of RejectReason. Callers must branch on
	// this code, never on the message text: the message is localized and the
	// reason is what routes a launch.
	RejectReasonCode quota.EligibilityReason `json:"reject_reason_code,omitempty"`
	ScoreBreakdown   []string                `json:"score_breakdown"`
	// Factors is the structured form of ScoreBreakdown for localized rendering.
	Factors            []ScoreFactor         `json:"factors,omitempty"`
	Bound              bool                  `json:"bound"`
	IsDefault          bool                  `json:"is_default"`
	ActiveTier         quota.GroupTier       `json:"active_tier,omitempty"`
	NeedsRefresh       bool                  `json:"needs_refresh,omitempty"`
	Projection         quota.QuotaProjection `json:"projection,omitempty"`
	lastResortEligible bool
}

// SelectionResult represents the outcome of the smart account selection algorithm.
type SelectionResult struct {
	SelectedProfile       *model.Profile        `json:"selected_profile,omitempty"`
	Reason                string                `json:"reason"`
	Evaluations           []CandidateEvaluation `json:"evaluations"`
	ActiveTier            quota.GroupTier       `json:"active_tier,omitempty"`
	UsedAuxiliaryFallback bool                  `json:"used_auxiliary_fallback,omitempty"`
	NeedsRefresh          []model.AccountScope  `json:"needs_refresh,omitempty"`
}

// QuotaUnverifiable reports whether automatic selection failed because no
// candidate had verifiable quota (unknown or stale evidence). Automatic callers
// use this instead of matching error text, which is localized.
func (r *SelectionResult) QuotaUnverifiable() bool {
	if r == nil {
		return false
	}
	for _, ev := range r.Evaluations {
		if ev.Eligible {
			continue
		}
		if ev.RejectReasonCode == quota.ReasonUnknownQuota || ev.RejectReasonCode == quota.ReasonStaleQuota {
			return true
		}
	}
	return false
}

// Selector scores and picks the optimal account for an execution request.
type Selector struct {
	cfg      config.Config
	quotaEng *quota.Engine
	cooldown *cooldown.Tracker
}

// NewSelector creates a new Selector instance.
func NewSelector(cfg config.Config, q *quota.Engine, cd *cooldown.Tracker) *Selector {
	if cd == nil {
		cd = cooldown.NewTracker()
	}
	return &Selector{
		cfg:      cfg,
		quotaEng: q,
		cooldown: cd,
	}
}

// SelectBestProfile evaluates candidate profiles and selects the optimal account.
func (s *Selector) SelectBestProfile(ctx context.Context, provider string, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excludeProfiles []string) (*SelectionResult, error) {
	evals := s.EvaluateAll(provider, workspace, candidates, accounts, excludeProfiles)

	var eligible []CandidateEvaluation
	for _, ev := range evals {
		if ev.Eligible {
			eligible = append(eligible, ev)
		}
	}

	if len(eligible) == 0 {
		// When every Codex rate-limit read is unavailable, old 30-day quotas
		// must not choose the "best" account. Preserve only an explicit
		// workspace binding or configured default. Never silently choose an
		// arbitrary account when neither preference exists.
		if provider == "codex" {
			var preferred *CandidateEvaluation
			for i := range evals {
				ev := &evals[i]
				if !ev.Bound && !ev.IsDefault {
					continue
				}
				if ev.Profile.Disabled || (s.cfg.Disabled[provider] != nil && s.cfg.Disabled[provider][ev.Profile.Name]) {
					continue
				}
				excluded := false
				for _, name := range excludeProfiles {
					if name == ev.Profile.Name {
						excluded = true
						break
					}
				}
				if excluded || !ev.Account.Authenticated || ev.Account.Health != model.HealthHealthy {
					continue
				}
				scope := ev.Profile.AccountScope
				if !scope.Verifiable() {
					scope = ev.Account.AccountScope
				}
				limited := false
				if scope.Verifiable() {
					limited, _ = s.cooldown.IsRateLimitedForScope(scope)
				} else {
					limited, _ = s.cooldown.IsRateLimited(provider, ev.Profile.Name)
				}
				if limited {
					continue
				}
				view := quota.BuildQuotaView(ev.Usage, ev.Account.Email, ev.Account.Plan)
				// An explicit workspace binding or default remains a safe
				// continuity fallback when the only evidence is outdated.
				// Never rank or choose an arbitrary account using its old quota.
				staleEstimate := view.Status == string(model.UsageEstimated) &&
					!view.FetchedAt.IsZero() && time.Since(view.FetchedAt) > quota.DefaultTTL
				if view.Status != string(model.UsageUnknown) && !staleEstimate {
					continue
				}
				if preferred == nil || (ev.Bound && !preferred.Bound) {
					preferred = ev
				}
			}
			if preferred != nil {
				return &SelectionResult{
					SelectedProfile: &preferred.Profile,
					Reason:          "Codex quota unverified; using explicit workspace binding/default without capacity ranking",
					Evaluations:     evals,
				}, nil
			}
		}

		// When NO account has verifiable quota (all UNKNOWN/STALE), fall back to
		// any authenticated profile as a last resort rather than failing hard.
		// This avoids blocking the user entirely when quota probes cannot run.
		// Codex keeps its own stricter fail-closed path above; this path applies
		// only to non-Codex providers.
		if provider != "codex" {
			var lastResort *CandidateEvaluation
			for i := range evals {
				ev := &evals[i]
				if !ev.Account.Authenticated {
					continue
				}
				if ev.Profile.Disabled || (s.cfg.Disabled[provider] != nil && s.cfg.Disabled[provider][ev.Profile.Name]) {
					continue
				}
				excluded := false
				for _, name := range excludeProfiles {
					if name == ev.Profile.Name {
						excluded = true
						break
					}
				}
				if excluded {
					continue
				}
				if ev.Eligible || !ev.lastResortEligible {
					continue
				}
				if lastResort == nil || (ev.Bound && !lastResort.Bound) || (ev.IsDefault && !lastResort.Bound && !lastResort.IsDefault) {
					lastResort = ev
				}
			}
			if lastResort != nil {
				return &SelectionResult{
					SelectedProfile: &lastResort.Profile,
					Reason:          "quota unverified for all profiles; using authenticated profile as last resort",
					Evaluations:     evals,
				}, nil
			}
		}

		// Check if non-disabled profiles exist where auth can be attempted on launch.
		// Excluded profiles from the current fallback cycle must never be
		// re-offered here, otherwise A↔B ping-pong becomes possible.
		excluded := make(map[string]bool, len(excludeProfiles))
		for _, name := range excludeProfiles {
			excluded[name] = true
		}
		var fallbackCandidates []CandidateEvaluation
		for _, ev := range evals {
			if excluded[ev.Profile.Name] {
				continue
			}
			if !ev.Profile.Disabled && ev.RejectReason == "authentication required" {
				fallbackCandidates = append(fallbackCandidates, ev)
			}
		}

		if len(fallbackCandidates) > 0 {
			var best CandidateEvaluation
			foundBest := false
			for _, c := range fallbackCandidates {
				if c.Bound {
					best = c
					foundBest = true
					break
				}
			}
			if !foundBest {
				for _, c := range fallbackCandidates {
					if c.IsDefault {
						best = c
						foundBest = true
						break
					}
				}
			}
			if !foundBest {
				best = fallbackCandidates[0]
			}

			return &SelectionResult{
				SelectedProfile: &best.Profile,
				Reason:          "default profile fallback",
				Evaluations:     evals,
			}, nil
		}

		var rejectSummaries []string
		for _, ev := range evals {
			rejectSummaries = append(rejectSummaries, fmt.Sprintf("%s (%s)", ev.Profile.Name, ev.RejectReason))
		}
		if len(rejectSummaries) == 0 {
			// Never return a nil result: callers rely on a non-nil SelectionResult.
			return &SelectionResult{Evaluations: evals}, fmt.Errorf("no %s profiles configured", provider)
		}
		return &SelectionResult{
			Evaluations: evals,
		}, fmt.Errorf("no usable %s profiles available: %s", provider, strings.Join(rejectSummaries, ", "))
	}

	// Only recent LIVE/CACHED quota observations can reach this automatic
	// ranking. Capacity and existing priority determine ranking within that tier.
	sort.Slice(eligible, func(i, j int) bool {
		if eligible[i].Score != eligible[j].Score {
			return eligible[i].Score > eligible[j].Score
		}
		return eligible[i].Profile.Name < eligible[j].Profile.Name
	})

	best := eligible[0]
	reason := strings.Join(best.ScoreBreakdown, ", ")
	if reason == "" {
		reason = "highest available score"
	}
	var needsRefresh []model.AccountScope
	for _, ev := range evals {
		if ev.NeedsRefresh {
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
			needsRefresh = append(needsRefresh, scope)
		}
	}
	return &SelectionResult{
		SelectedProfile:       &best.Profile,
		Reason:                reason,
		Evaluations:           evals,
		ActiveTier:            best.ActiveTier,
		UsedAuxiliaryFallback: best.Projection.AuxiliaryOnly,
		NeedsRefresh:          needsRefresh,
	}, nil
}

var _ = sdkrouting.RankAndSelect

// EvaluateAll scores all candidate profiles for a provider.
func (s *Selector) EvaluateAll(provider string, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excludeProfiles []string) []CandidateEvaluation {
	boundProfile := config.GetBinding(workspace, provider)
	defaultProfile := s.cfg.Defaults[provider]

	var evals []CandidateEvaluation

	// Hierarquia de grupos de modelo: Gemini (primário) sempre primeiro.
	// Só considera Claude/GPT quando NENHUMA conta tem quota disponível no
	// grupo primário. Dentro do grupo primário, conta é usável se QUALQUER
	// janela tiver quota restante (5h ou weekly), mesmo que a outra esteja zerada.
	primaryUsable := make(map[string]bool)
	anyPrimaryUsable := false
	for _, p := range candidates {
		if p.Provider != provider {
			continue
		}
		acc, hasAcc := accounts[p.Name]
		if !hasAcc {
			continue
		}
		snap := acc.Usage
		scope := p.AccountScope
		if !scope.Verifiable() {
			scope = acc.AccountScope
		}
		if snap.ProviderID == "" || snap.ProfileID == "" {
			if scope.Verifiable() {
				snap, _ = s.quotaEng.GetCachedUsageForScope(scope)
			} else {
				snap, _ = s.quotaEng.GetCachedUsage(provider, p.Name)
			}
		}
		qvHier := quota.BuildQuotaView(snap, acc.Email, acc.Plan)
		primRem, primOk := qvHier.PrimaryGroupRemaining()
		if primOk && primRem > 0 {
			primaryUsable[p.Name] = true
			anyPrimaryUsable = true
		}
	}
	usePrimaryOnly := anyPrimaryUsable

	for _, p := range candidates {
		if p.Provider != provider {
			continue
		}

		acc, hasAcc := accounts[p.Name]
		if !hasAcc {
			acc = model.AccountInfo{
				Authenticated: false,
				Health:        model.HealthUnknown,
			}
		}

		snap := acc.Usage
		scope := p.AccountScope
		if !scope.Verifiable() {
			scope = acc.AccountScope
		}
		if snap.ProviderID == "" || snap.ProfileID == "" {
			if scope.Verifiable() {
				snap, _ = s.quotaEng.GetCachedUsageForScope(scope)
			} else {
				// Compatibility for callers constructing in-memory profiles. All
				// persisted profiles are backfilled with AccountScope by profile.List.
				snap, _ = s.quotaEng.GetCachedUsage(provider, p.Name)
			}
		}
		isExcluded := false
		for _, ex := range excludeProfiles {
			if ex == p.Name {
				isExcluded = true
				break
			}
		}

		ev := CandidateEvaluation{
			Profile:   p,
			Account:   acc,
			Usage:     snap,
			Bound:     boundProfile == p.Name,
			IsDefault: defaultProfile == p.Name,
		}

		// 1. Check Hard Filters
		if isExcluded {
			ev.Eligible = false
			ev.RejectReason = "excluded in current fallback cycle"
			evals = append(evals, ev)
			continue
		}

		if p.Disabled || (s.cfg.Disabled[provider] != nil && s.cfg.Disabled[provider][p.Name]) {
			ev.Eligible = false
			ev.RejectReason = "profile is disabled"
			evals = append(evals, ev)
			continue
		}

		if !acc.Authenticated {
			ev.Eligible = false
			ev.RejectReason = "authentication required"
			evals = append(evals, ev)
			continue
		}

		var isLimited bool
		var rec *cooldown.Record
		if scope.Verifiable() {
			isLimited, rec = s.cooldown.IsRateLimitedForScope(scope)
		} else {
			isLimited, rec = s.cooldown.IsRateLimited(provider, p.Name)
		}
		qv := quota.BuildQuotaView(snap, acc.Email, acc.Plan)
		proj := qv.ProjectionAt(time.Now(), quota.DefaultTTL, acc.Authenticated, string(acc.Health))
		ev.Projection = proj
		ev.ActiveTier = proj.ActiveTier
		elig := quota.EvaluateEligibility(quota.EligibilityInput{
			View:          qv,
			Authenticated: acc.Authenticated,
			Health:        string(acc.Health),
			InCooldown:    isLimited,
		})
		if !elig.Eligible {
			ev.Eligible = false
			ev.RejectReasonCode = elig.Reason
			if acc.Authenticated && !isLimited && (elig.Reason == quota.ReasonUnknownQuota || elig.Reason == quota.ReasonStaleQuota || proj.NeedsResetReprobe) {
				ev.NeedsRefresh = true
			}
			if elig.Reason == quota.ReasonCooldown && rec != nil {
				ev.RejectReason = fmt.Sprintf("rate limited until %s (%s)", rec.ResetAt.Format("15:04"), rec.Reason)
			} else {
				if elig.Reason == quota.ReasonUnknownQuota || elig.Reason == quota.ReasonStaleQuota || elig.Reason == quota.ReasonExhausted || elig.Reason == quota.ReasonUnavailable {
					ev.lastResortEligible = true
				}
				if elig.Message != "" {
					ev.RejectReason = elig.Message
				} else {
					ev.RejectReason = fmt.Sprintf("unavailable: %s", qv.AvailabilityLabel())
				}
			}
			evals = append(evals, ev)
			continue
		}
		if proj.NeedsResetReprobe {
			ev.NeedsRefresh = true
		}

		ev.Eligible = true

		// Reject accounts with known exhausted quota (0% remaining across all
		// pools with measurable data). Unknown/stale quota is already rejected
		// by the eligibility gate above, but a known 0% must never be
		// auto-selected: it would steer every launch to an empty account while
		// sibling accounts with available quota stay unused.
		bestRemaining, hasRemaining := qv.BestGroupRemaining()
		if hasRemaining && bestRemaining <= 0 {
			ev.Eligible = false
			ev.lastResortEligible = true
			ev.RejectReasonCode = quota.ReasonExhausted
			ev.RejectReason = "quota esgotada: 0% restante em todos os pools de modelo"
			ev.NeedsRefresh = proj.NeedsResetReprobe
			evals = append(evals, ev)
			continue
		}
		if !qv.IsAvailable() {
			ev.Eligible = false
			ev.lastResortEligible = true
			ev.RejectReasonCode = quota.ReasonUnavailable
			ev.RejectReason = "quota esgotada: conta indisponível"
			ev.NeedsRefresh = proj.NeedsResetReprobe
			evals = append(evals, ev)
			continue
		}

		// Hierarquia de grupos: se há contas com primário usável, ignorar
		// contas que só têm auxiliar. Se não há primário em nenhuma, permitir
		// auxiliar como fallback.
		if usePrimaryOnly && !primaryUsable[p.Name] {
			ev.Eligible = false
			ev.RejectReasonCode = quota.ReasonExhausted
			ev.RejectReason = "quota primária esgotada: aguardando fallback para grupo auxiliar"
			ev.NeedsRefresh = proj.NeedsResetReprobe
			evals = append(evals, ev)
			continue
		}
		if !usePrimaryOnly && !anyPrimaryUsable && !primaryUsable[p.Name] {
			// Nenhum perfil tem primário usável; permitir apenas quem tem auxiliar
			auxRem, auxOk := qv.AuxiliaryGroupRemaining()
			if !auxOk || auxRem <= 0 {
				ev.Eligible = false
				ev.RejectReason = "sem quota disponível em nenhum grupo de modelo"
				ev.NeedsRefresh = proj.NeedsResetReprobe
				evals = append(evals, ev)
				continue
			}
		}

		// 2. Score Calculation. The decision order is explicit and encoded in
		// magnitude bands, so a lower rule can never outweigh a higher one:
		//   workspace binding > user priority > capacity (reset-aware) > default.
		score := 100.0 // Base availability score
		var breakdown []string
		breakdown = append(breakdown, "authenticated")
		var factors []ScoreFactor

		// Opaque quota is routable but never capacity evidence. UNKNOWN is
		// rejected by the canonical eligibility gate before scoring.
		if qv.Status == string(model.UsageUnsupported) {
			score -= 10.0
			breakdown = append(breakdown, "opaque quota (-10.0)")
			factors = append(factors, ScoreFactor{Code: "opaque_quota"})
		} else if qv.AvailReasons.UnknownQuota {
			score -= 10.0
			breakdown = append(breakdown, "unknown quota (-10.0)")
			factors = append(factors, ScoreFactor{Code: "unknown_quota"})
		}

		// Capacity ranking is an internal scheduler signal. It never becomes a
		// public percentage. Quota whose limiting window resets soon is worth
		// more, so it is spent before quota that would otherwise be lost.
		now := time.Now()
		points, tier, pointsOK := qv.SchedulingPointsAt(now)
		hasWindows := false
		for _, window := range qv.AllWindows() {
			if window.Kind != "unknown" {
				hasWindows = true
				break
			}
		}
		measured := hasWindows && pointsOK
		var tierRemaining float64
		if measured {
			var remOK bool
			if tier == quota.GroupTierAuxiliary {
				tierRemaining, remOK = qv.AuxiliaryGroupRemaining()
			} else {
				tierRemaining, remOK = qv.PrimaryGroupRemaining()
			}
			if !remOK {
				tierRemaining, _ = qv.BestGroupRemaining()
			}
			score += points
			breakdown = append(breakdown, fmt.Sprintf("capacity %.0f%% remaining", tierRemaining))
			factors = append(factors, ScoreFactor{Code: "capacity", Value: tierRemaining})
			if urgency := qv.ReplenishUrgencyForTierAt(tier, now); urgency >= 0.05 {
				breakdown = append(breakdown, "quota resets soon, spend first")
				factors = append(factors, ScoreFactor{Code: "resets_soon"})
			}
		} else {
			// Opaque/unmeasured capacity never gets a synthetic percentage and
			// must not outrank a resource backed by measured positive quota.
			breakdown = append(breakdown, "opaque/unmeasured capacity")
			factors = append(factors, ScoreFactor{Code: "unmeasured_capacity"})
		}

		// User configured priority outranks capacity.
		priority := p.Priority
		if s.cfg.Priorities[provider] != nil {
			priority = s.cfg.Priorities[provider][p.Name]
		}
		if priority > maxPriorityBand {
			priority = maxPriorityBand
		} else if priority < -maxPriorityBand {
			priority = -maxPriorityBand
		}
		if priority != 0 {
			score += float64(priority) * priorityBand
			breakdown = append(breakdown, fmt.Sprintf("priority %d", priority))
			factors = append(factors, ScoreFactor{Code: "priority", Value: float64(priority)})
		}

		// A workspace binding outranks priority while the bound account still
		// has meaningful capacity; below the floor it stops steering launches.
		if ev.Bound {
			floor := s.bindingMinRemaining()
			if !measured || tierRemaining >= floor {
				score += bindingBand
				breakdown = append(breakdown, "workspace bound")
				factors = append(factors, ScoreFactor{Code: "bound"})
			} else {
				breakdown = append(breakdown, fmt.Sprintf("workspace binding ignored: %.0f%% left (minimum %.0f%%)", tierRemaining, floor))
				factors = append(factors, ScoreFactor{Code: "binding_ignored", Value: tierRemaining, Floor: floor})
			}
		}

		// Default Profile Boost (minor tie-breaker)
		if ev.IsDefault {
			score += 1.0
			breakdown = append(breakdown, "default profile")
			factors = append(factors, ScoreFactor{Code: "default"})
		}

		ev.Score = score
		ev.ScoreBreakdown = breakdown
		ev.Factors = factors
		evals = append(evals, ev)
	}

	return evals
}

// ExplainSelection produces a formatted textual explanation of candidate evaluations.
func (s *Selector) ExplainSelection(ctx context.Context, provider string, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo) string {
	res, _ := s.SelectBestProfile(ctx, provider, workspace, candidates, accounts, nil)
	if res == nil || len(res.Evaluations) == 0 {
		return fmt.Sprintf("No profiles configured for provider %s.", provider)
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "=== Smart Account Selection Explanation: %s ===\n", strings.ToUpper(provider))
	sb.WriteString("Evaluation of all candidate profiles:\n\n")
	if res.SelectedProfile != nil {
		fmt.Fprintf(&sb, "Optimal Choice: %s (Reason: %s)\n\n", res.SelectedProfile.Name, res.Reason)
	}

	fmt.Fprintf(&sb, "%-18s %-10s %-8s %s\n", "PROFILE", "ELIGIBLE", "SCORE", "BREAKDOWN / REJECTION")
	for _, ev := range res.Evaluations {
		elig := "YES"
		if !ev.Eligible {
			elig = "NO"
		}
		detail := strings.Join(ev.ScoreBreakdown, ", ")
		if !ev.Eligible {
			detail = "REJECTED: " + ev.RejectReason
		}
		fmt.Fprintf(&sb, "%-18s %-10s %-8.1f %s\n", ev.Profile.Name, elig, ev.Score, detail)
	}

	return sb.String()
}
