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
	// The entry order is the same as automatic selection; :balance only takes
	// turns between accounts that tie at the top of it.
	result, err := s.SelectBestProfile(ctx, provider, workspace, candidates, accounts, excludeProfiles, requirements...)
	if err != nil || result == nil || result.SelectedProfile == nil {
		return s.noBalancedSelection(provider, result, err)
	}
	return s.rotateLoadAwareSelection(provider, result, accounts), nil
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
		if ev.Score < bestScoreFor(result.Evaluations)-2*defaultBoost {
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

// noBalancedSelection adds the next known reset of the exhausted accounts to
// the refusal, so the caller can say when it is worth trying again.
func (s *Selector) noBalancedSelection(provider string, result *SelectionResult, cause error) (*SelectionResult, error) {
	if result == nil {
		return nil, cause
	}
	var nextReset time.Time
	now := time.Now()
	var reasons []string
	for _, ev := range result.Evaluations {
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
		result.Reason = strings.Join(reasons, ", ")
	}
	if !nextReset.IsZero() {
		result.Reason += "; next known reset: " + nextReset.UTC().Format(time.RFC3339)
	}
	return result, fmt.Errorf("no eligible %s profiles for balanced rotation: %s", provider, result.Reason)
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
