package scheduler

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	sdkrouting "github.com/IAPro-Community/IAPro-SDK/routing"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

const rotationStateFile = "account-rotation.json"

type rotationState struct {
	LastSelected      map[string]string `json:"last_selected"`
	LastSelectedScope map[string]string `json:"last_selected_scope,omitempty"`
}

// SelectNextBalancedProfile delegates tier-aware :balanced ranking and cursor
// rotation to the shared IAPro-SDK routing engine, persisting the rotation
// cursor under a cross-process file lock.
func (s *Selector) SelectNextBalancedProfile(
	ctx context.Context,
	provider string,
	workspace string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	excludeProfiles []string,
	requirements ...SelectionRequirements,
) (*SelectionResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	provider = strings.ToLower(strings.TrimSpace(provider))
	// Turn-taking spreads equally idle accounts; with open sessions the
	// load-aware ranking decides, but ties at the top still rotate through the
	// persisted cursor so concurrent launches never concentrate on one name.
	if len(s.identityLoad(provider, candidates, accounts)) > 0 {
		result, err := s.SelectBestProfile(ctx, provider, workspace, candidates, accounts, excludeProfiles, requirements...)
		if err != nil || result == nil || result.SelectedProfile == nil {
			return result, err
		}
		return s.rotateLoadAwareSelection(provider, result, accounts), nil
	}
	modelName := requestedModel(requirements)
	boundProfile := config.GetBinding(workspace, provider)
	defaultProfile := s.cfg.Defaults[provider]
	originalCandidates := candidates
	excludeProfiles = ExpandIdentityExclusions(candidates, accounts, excludeProfiles)
	candidates, refresh := s.representativeProfiles(provider, workspace, candidates, accounts, excludeProfiles, requirements)
	// The representative of an identity can be a different alias than the bound
	// profile. Keep the preference: it points at the same upstream account.
	boundProfile = boundRepresentativeFor(boundProfile, originalCandidates, candidates, accounts)

	excludedSet := make(map[string]bool, len(excludeProfiles))
	for _, ex := range excludeProfiles {
		excludedSet[ex] = true
	}

	profileByName := make(map[string]model.Profile, len(candidates))
	routingCandidates := make([]sdkrouting.SelectionCandidate, 0, len(candidates))

	// Hierarquia de grupos de modelo para AGY:
	// - Gemini (primário) sempre primeiro: só considera Claude/GPT quando
	//   NENHUMA conta tem quota disponível no grupo primário.
	// - Dentro do grupo primário, conta é usável se QUALQUER janela tiver
	//   quota restante (5h ou weekly), mesmo que a outra esteja zerada.
	// - Contas sem dados de grupo (UNKNOWN/STALE) são deixadas passar para
	//   que o SDK as avalie e as coloquem em NeedsRefresh quando apropriado.
	//
	// A hierarquia é uma decisão por identidade verificada (AccountScope.Key)
	// sobre a leitura mais recente dela, calculada sobre todos os aliases antes
	// da redução de representantes: um alias obsoleto não pode promover o
	// primário nem rebaixar a leitura nova da mesma conta, e um cooldown é
	// bloqueio de acesso, não evidência sobre o pool.
	observations := s.identityObservations(provider, originalCandidates, accounts, excludedSet)
	groupTier := make(map[string]string, len(observations)) // "primary" | "aux" | "none" | "unknown"
	anyPrimaryUsable := false
	for key, observed := range observations {
		tier := observed.tier
		if tier == "" {
			tier = "unknown"
		}
		groupTier[key] = tier
		if tier == "primary" && observed.usable {
			anyPrimaryUsable = true
		}
	}

	// Decide quais candidatos são elegíveis com base na hierarquia de grupos.
	usePrimaryOnly := anyPrimaryUsable
	for _, p := range candidates {
		if !strings.EqualFold(strings.TrimSpace(p.Provider), provider) {
			continue
		}
		profileByName[p.Name] = p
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
		if (snap.ProviderID == "" || snap.ProfileID == "") && s.quotaEng != nil {
			if scope.Verifiable() {
				snap, _ = s.quotaEng.GetCachedUsageForScope(scope)
			} else {
				snap, _ = s.quotaEng.GetCachedUsage(provider, p.Name)
			}
		}
		if (snap.ProfileID != "" && snap.ProfileID != p.Name) ||
			(snap.ProviderID != "" && !strings.EqualFold(snap.ProviderID, provider)) ||
			(snap.Source == model.SourceNone && snap.Status != model.UsageUnsupported && snap.Status != "") {
			snap = model.UsageSnapshot{
				ProviderID: provider,
				ProfileID:  p.Name,
				Status:     model.UsageUnknown,
				Source:     model.SourceNone,
			}
		}

		// Aplicar hierarquia: se há contas com primário usável, ignorar
		// contas que só têm auxiliar. Contas sem dados de grupo (unknown)
		// são deixadas passar para que o SDK as avalie e coloque em
		// NeedsRefresh quando apropriado. Contas com grupo "none" (dados
		// de grupo mas sem quota) são ignoradas quando há primário usável.
		candidateTier := groupTier[identityKeyForProfile(p, acc)]
		if candidateTier == "" {
			candidateTier = "unknown"
		}
		if modelName == "" && usePrimaryOnly && candidateTier != "primary" && candidateTier != "unknown" {
			continue
		}
		if modelName == "" && !usePrimaryOnly && !anyPrimaryUsable && candidateTier == "none" {
			continue
		}

		// Skip accounts with known exhausted quota (0% remaining across all
		// pools with measurable data) so balanced rotation never picks a
		// zero-quota leader while sibling accounts still have capacity.
		qvCheck := quota.BuildQuotaView(snap, acc.Email, acc.Plan)
		eligibility := quota.EvaluateEligibility(quota.EligibilityInput{View: qvCheck, Authenticated: acc.Authenticated, Health: string(acc.Health)})
		if (strings.EqualFold(provider, "codex") || modelName != "") && (eligibility.Reason == quota.ReasonUnknownQuota || eligibility.Reason == quota.ReasonStaleQuota) {
			snap.Status = model.UsageUnknown
			snap.Windows = nil
		} else if available, known := quota.ModelGroupCapacity(provider, modelName, qvCheck); !available {
			if known && !qvCheck.ProjectionAt(time.Now(), quota.DefaultTTL, acc.Authenticated, string(acc.Health)).NeedsResetReprobe {
				continue
			}
			// Keep the candidate visible to the SDK for a refresh without
			// using another model group's capacity.
			snap.Status = model.UsageUnknown
			snap.Windows = nil
		}
		// The skip below and the ranking candidate must describe the same
		// observation: rebuild the view from the snapshot actually handed to the
		// SDK instead of keeping the pre-rewrite view.
		qvCheck = quota.BuildQuotaView(snap, acc.Email, acc.Plan)
		if bestRemaining, hasRemaining := qvCheck.BestGroupRemaining(); hasRemaining && bestRemaining <= 0 {
			continue
		}

		var isLimited bool
		if s.cooldown != nil {
			if scope.Verifiable() {
				isLimited, _ = s.cooldown.IsRateLimitedForScope(scope)
			} else {
				isLimited, _ = s.cooldown.IsRateLimited(provider, p.Name)
			}
		}
		priority := p.Priority
		if s.cfg.Priorities[provider] != nil {
			priority = s.cfg.Priorities[provider][p.Name]
		}
		disabled := p.Disabled || p.MonitoringOnly || (s.cfg.Disabled[provider] != nil && s.cfg.Disabled[provider][p.Name])

		routingCandidates = append(routingCandidates, sdkrouting.SelectionCandidate{
			Scope:         scope,
			ProviderID:    provider,
			ProfileID:     p.Name,
			Account:       acc.Email,
			Plan:          acc.Plan,
			Authenticated: acc.Authenticated,
			Disabled:      disabled,
			Excluded:      excludedSet[p.Name],
			InCooldown:    isLimited,
			Health:        string(acc.Health),
			Priority:      priority,
			IsDefault:     defaultProfile == p.Name,
			IsBound:       boundProfile == p.Name,
			Snapshot:      snap,
		})
	}

	// Keep the exact observation each candidate was ranked with; consumers of
	// the evaluations must see the same Usage/Projection the SDK decided on.
	routed := make(map[string]sdkrouting.SelectionCandidate, len(routingCandidates))
	for _, candidate := range routingCandidates {
		routed[candidate.ProfileID] = candidate
	}

	now := time.Now()
	req := rankRequest(provider, modelName, true, now)
	decision := sdkrouting.RankAndSelect(req, routingCandidates)
	for _, scope := range refresh {
		decision.NeedsRefresh = appendRefreshScope(decision.NeedsRefresh, scope)
	}

	if err := ctx.Err(); err != nil {
		return buildBalancedSelectionResult(decision, profileByName, accounts, routed), err
	}
	if decision.Selected == nil {
		return s.noBalancedSelection(provider, workspace, candidates, accounts, excludeProfiles, requirements, decision, profileByName, routed)
	}

	stateDir, err := config.StateDir()
	if err != nil {
		return buildBalancedSelectionResult(decision, profileByName, accounts, routed), fmt.Errorf("resolve account rotation state: %w", err)
	}
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return buildBalancedSelectionResult(decision, profileByName, accounts, routed), fmt.Errorf("create account rotation state: %w", err)
	}
	statePath := filepath.Join(stateDir, rotationStateFile)
	unlock, err := acquireRotationLock(statePath + ".lock")
	if err != nil {
		return buildBalancedSelectionResult(decision, profileByName, accounts, routed), err
	}
	defer func() { _ = unlock() }()

	state := rotationState{LastSelected: make(map[string]string)}
	if data, readErr := os.ReadFile(statePath); readErr == nil {
		if err := json.Unmarshal(data, &state); err != nil {
			return buildBalancedSelectionResult(decision, profileByName, accounts, routed), fmt.Errorf("decode account rotation state: %w", err)
		}
		if state.LastSelected == nil {
			state.LastSelected = make(map[string]string)
		}
		if state.LastSelectedScope == nil {
			state.LastSelectedScope = make(map[string]string)
		}
	} else if !os.IsNotExist(readErr) {
		return buildBalancedSelectionResult(decision, profileByName, accounts, routed), fmt.Errorf("read account rotation state: %w", err)
	}

	req.LastSelectedID = state.LastSelected[provider]
	// The representative can change as observations age or profiles disappear.
	// Translate the persisted identity back to this invocation's representative.
	if lastScope := state.LastSelectedScope[provider]; lastScope != "" {
		for _, candidate := range candidates {
			if scope := profileScope(candidate, accounts); scope.Verifiable() && scope.Key() == lastScope {
				req.LastSelectedID = candidate.Name
				break
			}
		}
	}
	decision = sdkrouting.RankAndSelect(req, routingCandidates)
	for _, scope := range refresh {
		decision.NeedsRefresh = appendRefreshScope(decision.NeedsRefresh, scope)
	}
	if decision.Selected == nil {
		return s.noBalancedSelection(provider, workspace, candidates, accounts, excludeProfiles, requirements, decision, profileByName, routed)
	}

	state.LastSelected[provider] = decision.Selected.ProfileID
	if state.LastSelectedScope == nil {
		state.LastSelectedScope = make(map[string]string)
	}
	if selected := profileByName[decision.Selected.ProfileID]; selected.Name != "" {
		if scope := profileScope(selected, accounts); scope.Verifiable() {
			state.LastSelectedScope[provider] = scope.Key()
		} else {
			delete(state.LastSelectedScope, provider)
		}
	}
	if err := writeRotationState(statePath, state); err != nil {
		return buildBalancedSelectionResult(decision, profileByName, accounts, routed), err
	}
	return buildBalancedSelectionResult(decision, profileByName, accounts, routed), nil
}

// rotateLoadAwareSelection runs the ordinary rotation cursor on top of the
// load-aware ranking. SelectBestProfile already folded open-session load into
// each candidate score; this helper only chooses among the top-scored leaders
// using the same persisted cursor as the balanced SDK path, so equal-load
// launches do not concentrate deterministically on the first profile name.
// The cursor only breaks ties: when its state cannot be read or saved, the
// already selected account is returned so the launch still proceeds.
func (s *Selector) rotateLoadAwareSelection(provider string, result *SelectionResult, accounts map[string]model.AccountInfo) *SelectionResult {
	if result == nil || result.SelectedProfile == nil {
		return result
	}
	best := *result.SelectedProfile
	leaders := make([]CandidateEvaluation, 0, len(result.Evaluations))
	for _, ev := range result.Evaluations {
		if !ev.Eligible {
			continue
		}
		if ev.Score < bestScoreFor(result.Evaluations)-1e-9 {
			continue
		}
		leaders = append(leaders, ev)
	}
	if len(leaders) == 0 {
		leaders = append(leaders, CandidateEvaluation{Profile: best, Eligible: true})
	}
	sort.Slice(leaders, func(i, j int) bool { return leaders[i].Profile.Name < leaders[j].Profile.Name })

	stateDir, err := config.StateDir()
	if err != nil {
		return result
	}
	if err := os.MkdirAll(stateDir, 0700); err != nil {
		return result
	}
	statePath := filepath.Join(stateDir, rotationStateFile)
	unlock, err := acquireRotationLock(statePath + ".lock")
	if err != nil {
		return result
	}
	defer func() { _ = unlock() }()

	state := rotationState{LastSelected: make(map[string]string)}
	if data, readErr := os.ReadFile(statePath); readErr == nil {
		if err := json.Unmarshal(data, &state); err != nil {
			return result
		}
	} else if !os.IsNotExist(readErr) {
		return result
	}
	if state.LastSelected == nil {
		state.LastSelected = make(map[string]string)
	}
	if state.LastSelectedScope == nil {
		state.LastSelectedScope = make(map[string]string)
	}

	lastID := state.LastSelected[provider]
	if lastScope := state.LastSelectedScope[provider]; lastScope != "" {
		for _, leader := range leaders {
			if scope := profileScope(leader.Profile, accounts); scope.Verifiable() && scope.Key() == lastScope {
				lastID = leader.Profile.Name
				break
			}
		}
	}
	chosenIdx := 0
	if lastID != "" {
		for i, leader := range leaders {
			if leader.Profile.Name == lastID {
				chosenIdx = (i + 1) % len(leaders)
				break
			}
		}
	}
	chosen := leaders[chosenIdx].Profile
	state.LastSelected[provider] = chosen.Name
	if scope := profileScope(chosen, accounts); scope.Verifiable() {
		state.LastSelectedScope[provider] = scope.Key()
	} else {
		delete(state.LastSelectedScope, provider)
	}
	if err := writeRotationState(statePath, state); err != nil {
		return result
	}
	result.SelectedProfile = &chosen
	return result
}

func bestScoreFor(evals []CandidateEvaluation) float64 {
	best := -1.0
	for _, ev := range evals {
		if ev.Eligible && ev.Score > best {
			best = ev.Score
		}
	}
	if best < 0 {
		return 0
	}
	return best
}

// noBalancedSelection retains evidence for accounts omitted from ranking
// because their measured capacity is exhausted, including the next reset.
func (s *Selector) noBalancedSelection(provider, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excluded []string, requirements []SelectionRequirements, decision sdkrouting.SelectionDecision, profileByName map[string]model.Profile, routed map[string]sdkrouting.SelectionCandidate) (*SelectionResult, error) {
	res := buildBalancedSelectionResult(decision, profileByName, accounts, routed)
	evals := s.EvaluateAll(provider, workspace, candidates, accounts, excluded, requirements...)
	if len(res.Evaluations) == 0 {
		res.Evaluations = evals
	}
	var nextReset time.Time
	now := time.Now()
	var reasons []string
	for _, ev := range evals {
		if ev.RejectReason != "" {
			reasons = append(reasons, ev.Profile.Name+" ("+ev.RejectReason+")")
		}
		if ev.RejectReasonCode != quota.ReasonExhausted {
			continue
		}
		for _, window := range ev.Usage.Windows {
			if window.RemainingPercent == nil || *window.RemainingPercent != 0 || window.ResetTime == nil || !window.ResetTime.After(now) {
				continue
			}
			if nextReset.IsZero() || window.ResetTime.Before(nextReset) {
				nextReset = *window.ResetTime
			}
		}
	}
	if len(reasons) > 0 {
		res.Reason = strings.Join(reasons, ", ")
	}
	if !nextReset.IsZero() {
		res.Reason += "; next known reset: " + nextReset.UTC().Format(time.RFC3339)
	}
	return res, fmt.Errorf("no eligible %s profiles for balanced rotation: %s", provider, res.Reason)
}

func buildBalancedSelectionResult(
	decision sdkrouting.SelectionDecision,
	profileByName map[string]model.Profile,
	accounts map[string]model.AccountInfo,
	routed map[string]sdkrouting.SelectionCandidate,
) *SelectionResult {
	evals := make([]CandidateEvaluation, 0, len(decision.Evaluations))
	for _, out := range decision.Evaluations {
		p := profileByName[out.ProfileID]
		acc := accounts[out.ProfileID]
		// Report the observation the candidate was actually ranked with: a
		// snapshot rewritten to UNKNOWN must not be exposed as the original
		// measured reading while its projection says otherwise.
		snap := acc.Usage
		inCooldown := false
		if candidate, ok := routed[out.ProfileID]; ok {
			snap = candidate.Snapshot
			inCooldown = candidate.InCooldown
		}
		// The rotation decision carries the reject text from the SDK; the typed
		// code is recomputed here with the same gate SelectBestProfile uses so
		// callers can branch on the reason instead of the message.
		rejectCode := quota.EligibilityReason("")
		if !out.Eligible {
			qv := quota.BuildQuotaView(snap, acc.Email, acc.Plan)
			rejectCode = quota.EvaluateEligibility(quota.EligibilityInput{
				View:          qv,
				Authenticated: acc.Authenticated,
				Health:        string(acc.Health),
				InCooldown:    inCooldown,
			}).Reason
		}
		evals = append(evals, CandidateEvaluation{
			Profile:          p,
			Account:          acc,
			Usage:            snap,
			Score:            out.Score,
			Eligible:         out.Eligible,
			RejectReason:     out.RejectReason,
			RejectReasonCode: rejectCode,
			ScoreBreakdown:   out.ScoreBreakdown,
			ActiveTier:       out.ActiveTier,
			NeedsRefresh:     out.NeedsRefresh,
			Projection:       out.Projection,
		})
	}
	var selected *model.Profile
	if decision.Selected != nil {
		p := profileByName[decision.Selected.ProfileID]
		selected = &p
	}
	return &SelectionResult{
		SelectedProfile:       selected,
		Reason:                decision.Explanation,
		Evaluations:           evals,
		ActiveTier:            decision.ActiveTier,
		UsedAuxiliaryFallback: decision.UsedAuxiliaryFallback,
		NeedsRefresh:          decision.NeedsRefresh,
	}
}

func writeRotationState(path string, state rotationState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encode account rotation state: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".account-rotation-*.tmp")
	if err != nil {
		return fmt.Errorf("create account rotation state temp file: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0600); err != nil {
		_ = temp.Close()
		return fmt.Errorf("secure account rotation state: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		_ = temp.Close()
		return fmt.Errorf("write account rotation state: %w", err)
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("sync account rotation state: %w", err)
	}
	if err := temp.Close(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("close account rotation state: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("replace account rotation state: %w", err)
	}
	return nil
}

func rankRequest(provider, modelName string, balanced bool, now time.Time) sdkrouting.SelectionRequest {
	targetModel := ""
	if providerSpec, ok := spec.Get(provider); ok && modelName != "" {
		if _, mapped := providerSpec.ResolveGroupForModel(modelName); mapped {
			targetModel = modelName
		}
	}
	return sdkrouting.SelectionRequest{
		ProviderID:  provider,
		TargetModel: targetModel,
		Balanced:    balanced,
		TieEpsilon:  0.01,
		Now:         now,
	}
}
