package scheduler

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	sdkrouting "github.com/IAPro-Community/IAPro-SDK/routing"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// Score bands keep the entry order strict: binding > priority > fewer open
// sessions > remaining quota > default. Each band is wider than everything the
// bands below it can add up to, so a lower rule never outweighs a higher one.
const (
	busyBand        = 200.0
	maxBusy         = 40
	priorityBand    = 10000.0
	maxPriorityBand = 100
	bindingBand     = 100000000.0
	defaultBoost    = 0.001
)

// planCapacity is how many Plus accounts' worth of Codex usage a plan carries.
// OpenAI sells Pro with 5x or 20x the usage of Plus; "prolite" is taken as the
// smaller one. Other providers report no size that can be compared this way.
func planCapacity(provider, plan string) int {
	if provider != "codex" {
		return 1
	}
	switch strings.ToLower(strings.TrimPrefix(plan, "ChatGPT ")) {
	case "prolite":
		return 5
	case "pro":
		return 20
	}
	return 1
}

// Refusals of the profile itself, which are not quota eligibility reasons.
const (
	reasonDisabled       quota.EligibilityReason = "DISABLED"
	reasonMonitoringOnly quota.EligibilityReason = "MONITORING_ONLY"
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
	Factors      []ScoreFactor         `json:"factors,omitempty"`
	Bound        bool                  `json:"bound"`
	IsDefault    bool                  `json:"is_default"`
	ActiveTier   quota.GroupTier       `json:"active_tier,omitempty"`
	NeedsRefresh bool                  `json:"needs_refresh,omitempty"`
	Projection   quota.QuotaProjection `json:"projection,omitempty"`
	// OpenSessions and RemainingPercent are the evidence the entry order used.
	// RemainingPercent is nil when the account exposes no measured capacity.
	OpenSessions     int      `json:"open_sessions"`
	RemainingPercent *float64 `json:"remaining_percent,omitempty"`
	excluded         bool
	inCooldown       bool
}

// SelectionResult represents the outcome of the smart account selection algorithm.
type SelectionResult struct {
	// Order lists the eligible profiles as they enter; Order[0] is the pick
	// before :balance rotates among exact ties.
	Order                 []string `json:"order"`
	routingParity         bool
	SelectedProfile       *model.Profile        `json:"selected_profile,omitempty"`
	Reason                string                `json:"reason"`
	Evaluations           []CandidateEvaluation `json:"evaluations"`
	ActiveTier            quota.GroupTier       `json:"active_tier,omitempty"`
	UsedAuxiliaryFallback bool                  `json:"used_auxiliary_fallback,omitempty"`
	NeedsRefresh          []model.AccountScope  `json:"needs_refresh,omitempty"`
}

// SelectionRequirements describes constraints known before a provider starts.
type SelectionRequirements struct {
	Model string
}

func requestedModel(requirements []SelectionRequirements) string {
	if len(requirements) == 0 {
		return ""
	}
	return strings.TrimSpace(requirements[0].Model)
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
	load     map[string]int
}

// SetSessionLoad tells the selector how many sessions are open on each
// "provider:profile", so new work spreads across accounts.
func (s *Selector) SetSessionLoad(load map[string]int) {
	s.load = load
}

// identityLoad counts open sessions per upstream identity: aliases of one
// account drain the same quota.
func (s *Selector) identityLoad(provider string, candidates []model.Profile, accounts map[string]model.AccountInfo) map[string]int {
	load := map[string]int{}
	for _, p := range candidates {
		if n := s.load[provider+":"+p.Name]; n > 0 {
			load[identityKeyForProfile(p, accounts[p.Name])] += n
		}
	}
	return load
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
func (s *Selector) SelectBestProfile(ctx context.Context, provider string, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excludeProfiles []string, requirements ...SelectionRequirements) (*SelectionResult, error) {
	excludeProfiles = ExpandIdentityExclusions(candidates, accounts, excludeProfiles)
	boundProfile, boundIdentity := bindingIdentity(workspace, provider, candidates, accounts)
	evals := s.evaluateAll(provider, candidates, accounts, excludeProfiles, boundProfile, boundIdentity, requirements...)
	allEvals := evals
	representatives := representativeEvaluations(evals)
	if len(representatives) != len(evals) {
		profiles := make([]model.Profile, 0, len(representatives))
		for _, ev := range representatives {
			profiles = append(profiles, ev.Profile)
		}
		// Hierarchy must be computed after obsolete aliases are removed: an old
		// positive primary pool must not suppress a current auxiliary pool. The
		// re-evaluation is restricted to the surviving representatives, with the
		// exclusion set re-expanded over exactly those profiles so an excluded
		// identity cannot re-enter through a sibling alias, and a workspace
		// binding is re-anchored on the representative that owns the bound
		// identity, so removing an alias never drops a valid preference.
		boundProfile = boundRepresentativeFor(boundProfile, candidates, profiles, accounts)
		representativeExclusions := ExpandIdentityExclusions(profiles, accounts, excludeProfiles)
		evals = s.evaluateAll(provider, profiles, accounts, representativeExclusions, boundProfile, boundIdentity, requirements...)
	}
	eligible := make([]CandidateEvaluation, 0, len(evals))
	for _, ev := range evals {
		if ev.Eligible {
			eligible = append(eligible, ev)
		}
	}

	// Refresh evidence stays an identity-level signal: aliases outside the
	// representative set cannot schedule a second reprobe for the same pool,
	// and an identity without a representative cannot request refresh at all.
	// Both passes contribute, so the reduced pass never hides a reprobe the
	// full pass requested and vice versa.
	surviving := make(map[string]bool, len(evals))
	for _, ev := range evals {
		surviving[identityKeyOf(ev)] = true
	}
	var needsRefresh []model.AccountScope
	for _, pool := range [][]CandidateEvaluation{allEvals, evals} {
		for _, ev := range pool {
			if !ev.NeedsRefresh || !surviving[identityKeyOf(ev)] {
				continue
			}
			needsRefresh = appendRefreshScope(needsRefresh, refreshScopeOf(provider, ev))
		}
	}
	if len(eligible) == 0 {
		var rejectSummaries []string
		for _, ev := range evals {
			rejectSummaries = append(rejectSummaries, fmt.Sprintf("%s (%s)", ev.Profile.Name, ev.RejectReason))
		}
		if len(rejectSummaries) == 0 {
			// Never return a nil result: callers rely on a non-nil SelectionResult.
			return &SelectionResult{Evaluations: evals, NeedsRefresh: needsRefresh}, fmt.Errorf("no %s profiles configured", provider)
		}
		return &SelectionResult{
			Evaluations: evals, NeedsRefresh: needsRefresh,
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
	order := make([]string, len(eligible))
	for i, ev := range eligible {
		order[i] = ev.Profile.Name
	}
	// RankWithScore delegates tiering, eligibility and ordering to the SDK
	// while keeping the host's priority, binding and session-load score inside
	// the winning quota tier.
	decision := s.rankObserved(provider, requestedModel(requirements), evals)
	parity := decision.Selected != nil && len(decision.Evaluations) == len(evals)
	for i, outcome := range decision.Evaluations {
		if i >= len(evals) || outcome.ProfileID != evals[i].Profile.Name || outcome.Eligible != evals[i].Eligible {
			parity = false
			break
		}
	}
	if parity {
		byName := make(map[string]CandidateEvaluation, len(eligible))
		for _, ev := range eligible {
			byName[ev.Profile.Name] = ev
		}
		if chosen, ok := byName[decision.Selected.ProfileID]; ok {
			best = chosen
		} else {
			parity = false
		}
		if parity {
			rankedOrder := make([]string, 0, len(eligible))
			for _, outcome := range decision.Evaluations {
				if outcome.Eligible {
					rankedOrder = append(rankedOrder, outcome.ProfileID)
				}
			}
			if len(rankedOrder) == len(eligible) {
				sort.Slice(rankedOrder, func(i, j int) bool {
					return byName[rankedOrder[i]].Score > byName[rankedOrder[j]].Score ||
						(byName[rankedOrder[i]].Score == byName[rankedOrder[j]].Score && rankedOrder[i] < rankedOrder[j])
				})
				order = rankedOrder
			}
		}
	}
	if !parity {
		slog.Debug("routing policy differs from SDK", "provider", provider, "policy", "automatic", "reason", decision.ReasonCode)
	}

	reason := strings.Join(best.ScoreBreakdown, ", ")
	if reason == "" {
		reason = "highest available score"
	}
	return &SelectionResult{
		routingParity: parity, SelectedProfile: &best.Profile,
		Reason:                reason,
		Order:                 order,
		Evaluations:           evals,
		ActiveTier:            best.ActiveTier,
		UsedAuxiliaryFallback: best.Projection.AuxiliaryOnly,
		NeedsRefresh:          needsRefresh,
	}, nil
}

func (s *Selector) rankObserved(provider, target string, evals []CandidateEvaluation) sdkrouting.SelectionDecision {
	candidates := make([]sdkrouting.SelectionCandidate, 0, len(evals))
	for _, e := range evals {
		p, a := e.Profile, e.Account
		priority := p.Priority
		if priorities := s.cfg.Priorities[provider]; priorities != nil {
			priority = priorities[p.Name]
		}
		candidates = append(candidates, sdkrouting.SelectionCandidate{
			ProviderID: provider, ProfileID: p.Name, Scope: refreshScopeOf(provider, e),
			Account: a.Email, Plan: a.Plan, Authenticated: a.Authenticated, Health: string(a.Health),
			Disabled:   p.Disabled || p.MonitoringOnly || s.cfg.Disabled[provider][p.Name],
			Excluded:   e.excluded,
			InCooldown: e.inCooldown,
			IsDefault:  e.IsDefault, IsBound: e.Bound, Priority: priority, Snapshot: e.Usage,
		})
	}
	return sdkrouting.RankWithScore(rankRequest(provider, target, false, time.Now()), candidates, func(index int, _, _ float64) float64 {
		return evals[index].Score
	})
}

// EvaluateAll scores all candidate profiles for a provider.
func (s *Selector) EvaluateAll(provider string, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excludeProfiles []string, requirements ...SelectionRequirements) []CandidateEvaluation {
	boundProfile, boundIdentity := bindingIdentity(workspace, provider, candidates, accounts)
	return s.evaluateAll(provider, candidates, accounts, excludeProfiles, boundProfile, boundIdentity, requirements...)
}

// bindingIdentity resolves the workspace binding to its profile name and the
// verified identity that profile owns, so a preference keeps steering the
// selection after obsolete aliases are removed.
func bindingIdentity(workspace, provider string, candidates []model.Profile, accounts map[string]model.AccountInfo) (string, string) {
	bound := strings.TrimSpace(config.GetBinding(workspace, provider))
	if bound == "" {
		return "", ""
	}
	key := ""
	for _, profile := range candidates {
		if profile.Name != bound {
			continue
		}
		key = identityKeyForProfile(profile, accounts[profile.Name])
		break
	}
	if key == "" {
		if scope := accounts[bound].AccountScope; scope.Verifiable() {
			key = scope.Key()
		}
	}
	if strings.HasPrefix(key, "profile:") {
		key = ""
	}
	return bound, key
}

// evaluateAll is EvaluateAll with the workspace binding already resolved, so the
// reduced representative pass keeps a preference that pointed at a dropped alias.
func (s *Selector) evaluateAll(provider string, candidates []model.Profile, accounts map[string]model.AccountInfo, excludeProfiles []string, boundProfile string, boundIdentity string, requirements ...SelectionRequirements) []CandidateEvaluation {
	excludeProfiles = ExpandIdentityExclusions(candidates, accounts, excludeProfiles)
	openSessions := s.identityLoad(provider, candidates, accounts)
	modelName := requestedModel(requirements)
	defaultProfile := s.cfg.Defaults[provider]

	var evals []CandidateEvaluation

	// Hierarquia de grupos de modelo: Gemini (primário) sempre primeiro. Só
	// considera Claude/GPT quando NENHUMA conta tem quota disponível no grupo
	// primário. Dentro do grupo primário, conta é usável se QUALQUER janela
	// tiver quota restante (5h ou weekly), mesmo que a outra esteja zerada.
	//
	// A hierarquia é decidida por identidade verificada (AccountScope.Key) e
	// pela leitura mais recente dela: um alias com leitura antiga não pode
	// manter o pool primário "usável" quando a leitura nova da mesma conta
	// mostra o primário esgotado, nem rebaixar essa leitura. Perfis sem escopo
	// verificável permanecem distintos: nome de exibição e e-mail nunca são
	// chave de identidade.
	excludedSet := make(map[string]bool, len(excludeProfiles))
	for _, name := range excludeProfiles {
		excludedSet[name] = true
	}
	observations := s.identityObservations(provider, candidates, accounts, excludedSet)
	identityPrimaryUsable := make(map[string]bool, len(observations))
	anyPrimaryUsable := false
	for key, observed := range observations {
		if observed.tier == "primary" && observed.usable {
			identityPrimaryUsable[key] = true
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

		identityKey := identityKeyForProfile(p, acc)
		ev := CandidateEvaluation{
			Profile:   p,
			Account:   acc,
			Usage:     snap,
			Bound:     boundProfile == p.Name || (boundIdentity != "" && identityKey == boundIdentity),
			IsDefault: defaultProfile == p.Name,
		}

		// 1. Check Hard Filters
		if isExcluded {
			ev.excluded = true
			ev.Eligible = false
			ev.RejectReason = "excluded in current fallback cycle"
			evals = append(evals, ev)
			continue
		}

		if p.Disabled || p.MonitoringOnly || (s.cfg.Disabled[provider] != nil && s.cfg.Disabled[provider][p.Name]) {
			ev.Eligible = false
			ev.RejectReason = "profile is disabled"
			ev.RejectReasonCode = reasonDisabled
			if p.MonitoringOnly {
				ev.RejectReasonCode = reasonMonitoringOnly
			}
			evals = append(evals, ev)
			continue
		}

		if !acc.Authenticated {
			ev.Eligible = false
			ev.RejectReason = "authentication required"
			ev.RejectReasonCode = quota.ReasonNotAuthenticated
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
		ev.inCooldown = isLimited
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
				if elig.Message != "" {
					ev.RejectReason = elig.Message
				} else {
					ev.RejectReason = fmt.Sprintf("unavailable: %s", qv.AvailabilityLabel())
				}
			}
			evals = append(evals, ev)
			continue
		}
		if available, known := quota.ModelGroupCapacity(provider, modelName, qv); !available {
			ev.Eligible = false
			ev.RejectReasonCode = quota.ReasonExhausted
			if !known || proj.NeedsResetReprobe {
				ev.RejectReasonCode = quota.ReasonUnknownQuota
				ev.NeedsRefresh = true
			}
			ev.RejectReason = "quota indisponível para o grupo do modelo solicitado"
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
			ev.RejectReasonCode = quota.ReasonExhausted
			ev.RejectReason = "quota esgotada: 0% restante em todos os pools de modelo"
			ev.NeedsRefresh = proj.NeedsResetReprobe
			evals = append(evals, ev)
			continue
		}
		if !qv.IsAvailable() {
			ev.Eligible = false
			ev.RejectReasonCode = quota.ReasonUnavailable
			ev.RejectReason = "quota esgotada: conta indisponível"
			ev.NeedsRefresh = proj.NeedsResetReprobe
			evals = append(evals, ev)
			continue
		}

		// Hierarquia de grupos: se há contas com primário usável, ignorar
		// contas que só têm auxiliar. Se não há primário em nenhuma, permitir
		// auxiliar como fallback.
		if modelName == "" && usePrimaryOnly && !identityPrimaryUsable[identityKey] {
			ev.Eligible = false
			ev.RejectReasonCode = quota.ReasonExhausted
			ev.RejectReason = "quota primária esgotada: aguardando fallback para grupo auxiliar"
			ev.NeedsRefresh = proj.NeedsResetReprobe
			evals = append(evals, ev)
			continue
		}
		if modelName == "" && !usePrimaryOnly && !anyPrimaryUsable && !identityPrimaryUsable[identityKey] {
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

		if qv.Status == string(model.UsageUnsupported) {
			breakdown = append(breakdown, "opaque quota")
			factors = append(factors, ScoreFactor{Code: "opaque_quota"})
		} else if qv.AvailReasons.UnknownQuota {
			breakdown = append(breakdown, "unknown quota")
			factors = append(factors, ScoreFactor{Code: "unknown_quota"})
		}

		// Free accounts enter before busy ones; then the most remaining quota.
		// On a larger plan several sessions take the room of one, rounded up so
		// that a free account still comes first.
		ev.OpenSessions = openSessions[identityKey]
		capacity := planCapacity(provider, acc.Plan)
		busy := (ev.OpenSessions + capacity - 1) / capacity
		score += float64(maxBusy-min(busy, maxBusy)) * busyBand

		scoreView := quota.ModelGroupView(provider, modelName, qv)
		_, tier, pointsOK := scoreView.SchedulingPointsAt(time.Now())
		hasWindows := false
		for _, window := range scoreView.AllWindows() {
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
				tierRemaining, remOK = scoreView.AuxiliaryGroupRemaining()
			} else {
				tierRemaining, remOK = scoreView.PrimaryGroupRemaining()
			}
			if !remOK {
				tierRemaining, _ = scoreView.BestGroupRemaining()
			}
			remaining := tierRemaining
			ev.RemainingPercent = &remaining
			score += tierRemaining
			breakdown = append(breakdown, fmt.Sprintf("capacity %.0f%% remaining", tierRemaining))
			factors = append(factors, ScoreFactor{Code: "capacity", Value: tierRemaining})
		} else {
			// Opaque/unmeasured capacity never gets a synthetic percentage and
			// ranks behind measured accounts with the same open sessions.
			breakdown = append(breakdown, "opaque/unmeasured capacity")
			factors = append(factors, ScoreFactor{Code: "unmeasured_capacity"})
		}
		if ev.OpenSessions > 0 {
			breakdown = append(breakdown, fmt.Sprintf("%d open sessions", ev.OpenSessions))
			factors = append(factors, ScoreFactor{Code: "open_sessions", Value: float64(ev.OpenSessions)})
		}
		if busy != ev.OpenSessions {
			breakdown = append(breakdown, fmt.Sprintf("%dx plan: sessions weigh as %d", capacity, busy))
			factors = append(factors, ScoreFactor{Code: "plan_capacity", Value: float64(capacity)})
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
			score += defaultBoost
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
