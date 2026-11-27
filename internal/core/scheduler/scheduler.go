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

// CandidateEvaluation holds the scoring breakdown for a single candidate profile.
type CandidateEvaluation struct {
	Profile        model.Profile         `json:"profile"`
	Account        model.AccountInfo     `json:"account"`
	Usage          model.UsageSnapshot   `json:"usage"`
	Score          float64               `json:"score"`
	Eligible       bool                  `json:"eligible"`
	RejectReason   string                `json:"reject_reason,omitempty"`
	ScoreBreakdown []string              `json:"score_breakdown"`
	Bound          bool                  `json:"bound"`
	IsDefault      bool                  `json:"is_default"`
	ActiveTier     quota.GroupTier       `json:"active_tier,omitempty"`
	NeedsRefresh   bool                  `json:"needs_refresh,omitempty"`
	Projection     quota.QuotaProjection `json:"projection,omitempty"`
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
				if ev.Eligible {
					continue // already handled by eligible path above
				}
				// Only consider quota-related rejection reasons for last resort.
				if ev.RejectReason != "" &&
					!strings.Contains(ev.RejectReason, "desatualizada") &&
					!strings.Contains(ev.RejectReason, "stale") &&
					!strings.Contains(ev.RejectReason, "unknown") &&
					!strings.Contains(ev.RejectReason, "inelegível") &&
					!strings.Contains(ev.RejectReason, "quota esgotada") &&
					!strings.Contains(ev.RejectReason, "conta indisponível") {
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
			if acc.Authenticated && !isLimited && (elig.Reason == quota.ReasonUnknownQuota || elig.Reason == quota.ReasonStaleQuota || proj.NeedsResetReprobe) {
				ev.NeedsRefresh = true
			}
			if elig.Reason == quota.ReasonCooldown && rec != nil {
				ev.RejectReason = fmt.Sprintf("rate limited until %s (%s)", rec.ResetAt.Format("15:04"), rec.Reason)
			} else if elig.Message != "" {
				ev.RejectReason = elig.Message
			} else {
				ev.RejectReason = fmt.Sprintf("unavailable: %s", qv.AvailabilityLabel())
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
			ev.RejectReason = "quota esgotada: 0% restante em todos os pools de modelo"
			ev.NeedsRefresh = proj.NeedsResetReprobe
			evals = append(evals, ev)
			continue
		}
		if !qv.IsAvailable() {
			ev.Eligible = false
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

		// 2. Score Calculation
		score := 100.0 // Base availability score
		var breakdown []string
		breakdown = append(breakdown, "authenticated")

		// Opaque quota is routable but never capacity evidence. UNKNOWN is
		// rejected by the canonical eligibility gate before scoring.
		if qv.Status == string(model.UsageUnsupported) {
			score -= 10.0
			breakdown = append(breakdown, "opaque quota (-10.0)")
		} else if qv.AvailReasons.UnknownQuota {
			score -= 10.0
			breakdown = append(breakdown, "unknown quota (-10.0)")
		}

		// Capacity ranking is an internal scheduler signal. It may encode model
		// family breadth and therefore must never be presented as a percentage.
		capacityRank, bottleneckKind, avgRemaining := quota.BottleneckScore(&qv)
		hasWindows := false
		for _, window := range qv.AllWindows() {
			if window.Kind != "unknown" {
				hasWindows = true
				break
			}
		}

		if hasWindows {
			capScore := capacityRank * 10.0
			score += capScore

			bestRemaining, _ := qv.BestGroupRemaining()
			minPct, _ := qv.Bottleneck()
			if !qv.HasMultipleGroups() {
				breakdown = append(breakdown, fmt.Sprintf("%.0f%% quota remaining (+%.1f capacity rank)", bestRemaining, capScore))
			} else {
				breakdown = append(breakdown, fmt.Sprintf("capacity rank %.0f (best pool: %.0f%%, min: %.0f%% [%s], avg: %.0f%%) (+%.1f)", capacityRank, bestRemaining, minPct, bottleneckKind, avgRemaining, capScore))
			}
		} else {
			// Opaque/unmeasured capacity never gets a synthetic percentage and
			// must not outrank a resource backed by measured positive quota.
			breakdown = append(breakdown, "opaque/unmeasured capacity (+0.0)")
		}

		// User Configured Priority
		priority := p.Priority
		if s.cfg.Priorities[provider] != nil {
			priority = s.cfg.Priorities[provider][p.Name]
		}
		if priority != 0 {
			pScore := float64(priority) * 10.0
			score += pScore
			breakdown = append(breakdown, fmt.Sprintf("priority %d (+%.1f)", priority, pScore))
		}

		// Project / Workspace Binding Boost
		if ev.Bound {
			score += 50.0
			breakdown = append(breakdown, "workspace bound (+50.0)")
		}

		// Default Profile Boost (Used as minor tie-breaker)
		if ev.IsDefault {
			score += 1.0
			breakdown = append(breakdown, "default profile (+1.0)")
		}

		// Recency / Plan Type (Used as minor tie-breaker)
		if acc.Plan == "ChatGPT Pro" || acc.Plan == "Google AI Pro" {
			score += 2.0
			breakdown = append(breakdown, "pro tier (+2.0)")
		}

		ev.Score = score
		ev.ScoreBreakdown = breakdown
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
