package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

const continuityOperationLabel = "nexus.continuity_operation"

var ErrContinuityRecoveryRequired = errors.New("continuity operation requires explicit recovery")

type ContinuityStage string

const (
	ContinuityPrepared            ContinuityStage = "PREPARED"
	ContinuitySourceStopping      ContinuityStage = "SOURCE_STOPPING"
	ContinuitySourceQuiesced      ContinuityStage = "SOURCE_QUIESCED"
	ContinuityTargetStarting      ContinuityStage = "TARGET_STARTING"
	ContinuitySuccessorRegistered ContinuityStage = "SUCCESSOR_REGISTERED"
	ContinuityCompleted           ContinuityStage = "COMPLETED"
	ContinuityAbandoned           ContinuityStage = "ABANDONED"
)

// ContinuityOperation is a durable, secret-free recovery record. It lives in
// the source runtime row so updates share runtimes.json's atomic write and
// cross-process lock. Provider session IDs, CLI arguments and credentials are
// intentionally omitted; they remain in their existing guarded stores.
type ContinuityOperation struct {
	ID                   string             `json:"id"`
	Token                string             `json:"token"`
	Reason               string             `json:"reason,omitempty"`
	Stage                ContinuityStage    `json:"stage"`
	Kind                 string             `json:"kind"`
	LineageID            string             `json:"lineage_id,omitempty"`
	SourceRuntimeID      string             `json:"source_runtime_id"`
	SourceProvider       string             `json:"source_provider"`
	SourceProfile        string             `json:"source_profile"`
	SourceAccountScope   model.AccountScope `json:"source_account_scope,omitempty"`
	SourcePID            int                `json:"source_pid,omitempty"`
	SourceGeneration     int64              `json:"source_generation,omitempty"`
	SourceHostPID        int                `json:"source_host_pid,omitempty"`
	SourceHostGeneration int64              `json:"source_host_generation,omitempty"`
	SourceState          RuntimeState       `json:"source_state"`
	OwnerPID             int                `json:"owner_pid,omitempty"`
	OwnerGeneration      int64              `json:"owner_generation,omitempty"`
	TargetProvider       string             `json:"target_provider"`
	TargetProfile        string             `json:"target_profile"`
	PlannedSuccessorID   string             `json:"planned_successor_id,omitempty"`
	SuccessorRuntimeID   string             `json:"successor_runtime_id,omitempty"`
	CheckpointID         string             `json:"checkpoint_id,omitempty"`
	Outcome              string             `json:"outcome,omitempty"`
	CreatedAt            time.Time          `json:"created_at"`
	UpdatedAt            time.Time          `json:"updated_at"`
}

type ContinuityRecoveryStatus string

const (
	ContinuityRecoveryNoop       ContinuityRecoveryStatus = "NOOP"
	ContinuityRecoveryInProgress ContinuityRecoveryStatus = "IN_PROGRESS"
	ContinuityRecoveryAbandoned  ContinuityRecoveryStatus = "ABANDONED"
	ContinuityRecoverySuccessor  ContinuityRecoveryStatus = "SUCCESSOR_RECONCILED"
	ContinuityRecoveryAmbiguous  ContinuityRecoveryStatus = "AMBIGUOUS"
)

type ContinuityRecovery struct {
	Status    ContinuityRecoveryStatus `json:"status"`
	Operation ContinuityOperation      `json:"operation,omitempty"`
	Successor *RuntimeSession          `json:"successor,omitempty"`
}

func continuityStageRank(stage ContinuityStage) int {
	switch stage {
	case ContinuityPrepared:
		return 1
	case ContinuitySourceStopping:
		return 2
	case ContinuitySourceQuiesced:
		return 3
	case ContinuityTargetStarting:
		return 4
	case ContinuitySuccessorRegistered:
		return 5
	case ContinuityCompleted:
		return 6
	case ContinuityAbandoned:
		return 7
	default:
		return 0
	}
}

func decodeContinuityOperation(session RuntimeSession) (ContinuityOperation, bool, error) {
	var operation ContinuityOperation
	if session.Labels == nil || strings.TrimSpace(session.Labels[continuityOperationLabel]) == "" {
		return operation, false, nil
	}
	if err := json.Unmarshal([]byte(session.Labels[continuityOperationLabel]), &operation); err != nil {
		return operation, true, fmt.Errorf("decode continuity operation for runtime %s: %w", session.RuntimeID, err)
	}
	if operation.ID == "" || operation.Token == "" || operation.SourceRuntimeID != session.RuntimeID || continuityStageRank(operation.Stage) == 0 {
		return operation, true, fmt.Errorf("continuity operation for runtime %s is malformed", session.RuntimeID)
	}
	return operation, true, nil
}

// hasUnresolvedContinuity protects recovery state from cleanup. A malformed
// journal, an orphan reservation, or any nonterminal operation must remain in
// the registry until reconciliation settles it. Completed and abandoned
// journals are safe to remove even when their historical claim labels remain.
func hasUnresolvedContinuity(session RuntimeSession) bool {
	operation, found, err := decodeContinuityOperation(session)
	if err != nil {
		return true
	}
	if found {
		claim := session.Labels[continuityClaimLabel]
		if (claim != "" && claim != operation.Token) ||
			(session.Labels[continuityPendingLabel] == "true" && claim != operation.Token) {
			return true
		}
		return operation.Stage != ContinuityCompleted && operation.Stage != ContinuityAbandoned
	}
	return session.Labels[continuityPendingLabel] == "true" || session.Labels[continuityClaimLabel] != ""
}

func encodeContinuityOperation(operation ContinuityOperation) (string, error) {
	data, err := json.Marshal(operation)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func sameContinuitySource(operation ContinuityOperation, session RuntimeSession) bool {
	return operation.SourceRuntimeID == session.RuntimeID &&
		operation.SourceProvider == session.ProviderID &&
		operation.SourceProfile == session.ProfileID &&
		operation.SourceAccountScope == session.AccountScope &&
		operation.SourcePID == session.PID &&
		operation.SourceGeneration == session.ProviderGeneration &&
		operation.SourceHostPID == session.HostPID &&
		operation.SourceHostGeneration == session.HostGeneration
}

func continuitySessionActive(state RuntimeState) bool {
	switch state {
	case StateRunning, StateWaiting, StateStarting, StateDetached, StateApproval:
		return true
	default:
		return false
	}
}

// continuityRestoredSourceState never represents a possibly live source as
// inactive. A malformed or missing original state falls back to RUNNING because
// the provider PID is still a possible writer.
func continuityRestoredSourceState(state RuntimeState) RuntimeState {
	if continuitySessionActive(state) {
		return state
	}
	return StateRunning
}

// BeginContinuity persists every recovery-critical identity before the handoff
// performs an external stop or launches its successor. It is idempotent for
// the same token and operation ID, and refuses to replace another operation.
func (r *Registry) BeginContinuity(operation ContinuityOperation) error {
	if operation.ID == "" || operation.Token == "" || operation.SourceRuntimeID == "" ||
		operation.SourceProvider == "" || operation.SourceProfile == "" ||
		operation.TargetProvider == "" || operation.TargetProfile == "" {
		return errors.New("continuity operation identity is incomplete")
	}
	if operation.Stage == "" {
		operation.Stage = ContinuityPrepared
	}
	if operation.Stage != ContinuityPrepared {
		return fmt.Errorf("new continuity operation must start in %s", ContinuityPrepared)
	}
	if operation.CreatedAt.IsZero() {
		operation.CreatedAt = time.Now()
	}
	if operation.OwnerPID <= 0 {
		operation.OwnerPID = os.Getpid()
	}
	if operation.OwnerGeneration <= 0 {
		// This incarnation fence is conservative: quick PID reuse can delay
		// recovery, but cannot clear an operation owned by a live process.
		operation.OwnerGeneration = time.Now().UnixNano()
	}
	operation.UpdatedAt = operation.CreatedAt
	r.mu.Lock()
	defer r.mu.Unlock()
	var opErr error
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		session, ok := fresh[operation.SourceRuntimeID]
		if !ok {
			opErr = fmt.Errorf("runtime %q not found", operation.SourceRuntimeID)
			return
		}
		if session.Labels == nil || session.Labels[continuityPendingLabel] != "true" || session.Labels[continuityClaimLabel] != operation.Token {
			opErr = errors.New("continuity operation does not own the source reservation")
			return
		}
		if existing, found, err := decodeContinuityOperation(session); err != nil {
			opErr = err
			return
		} else if found {
			if existing.ID == operation.ID && existing.Token == operation.Token {
				return
			}
			if existing.Stage != ContinuityAbandoned && existing.Stage != ContinuityCompleted {
				opErr = fmt.Errorf("runtime %s already has continuity operation %s", session.RuntimeID, existing.ID)
				return
			}
		}
		if operation.SourceProvider != session.ProviderID || operation.SourceProfile != session.ProfileID ||
			operation.SourceAccountScope != session.AccountScope || operation.SourcePID != session.PID ||
			operation.SourceGeneration != session.ProviderGeneration || operation.SourceHostPID != session.HostPID ||
			operation.SourceHostGeneration != session.HostGeneration {
			opErr = errors.New("continuity source identity changed before operation was recorded")
			return
		}
		operation.SourceState = session.State
		encoded, err := encodeContinuityOperation(operation)
		if err != nil {
			opErr = err
			return
		}
		session.Labels[continuityOperationLabel] = encoded
		session.UpdatedAt = time.Now()
		fresh[session.RuntimeID] = session
	})
	if err != nil {
		return err
	}
	return opErr
}

// UpdateContinuity advances a recorded operation under the same durable
// registry lock as its reservation. The stage can never move backwards.
func (r *Registry) UpdateContinuity(runtimeID, token string, update ContinuityOperation) error {
	if runtimeID == "" || token == "" || update.Stage == "" {
		return errors.New("runtime, token and continuity stage are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var updateErr error
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		session, ok := fresh[runtimeID]
		if !ok {
			updateErr = fmt.Errorf("runtime %q not found", runtimeID)
			return
		}
		operation, found, err := decodeContinuityOperation(session)
		if err != nil {
			updateErr = err
			return
		}
		if !found || operation.Token != token {
			updateErr = errors.New("continuity operation is not held by the caller")
			return
		}
		if operation.Stage == ContinuityCompleted || operation.Stage == ContinuityAbandoned {
			updateErr = fmt.Errorf("continuity operation %s is terminal at %s", operation.ID, operation.Stage)
			return
		}
		if session.Labels[continuityClaimLabel] != token || session.Labels[continuityPendingLabel] != "true" {
			updateErr = errors.New("continuity reservation was lost")
			return
		}
		if continuityStageRank(update.Stage) < continuityStageRank(operation.Stage) {
			updateErr = fmt.Errorf("continuity stage cannot move backward from %s to %s", operation.Stage, update.Stage)
			return
		}
		if update.ID != "" && update.ID != operation.ID {
			updateErr = errors.New("continuity operation ID changed")
			return
		}
		if update.SourceRuntimeID != "" && update.SourceRuntimeID != runtimeID {
			updateErr = errors.New("continuity source runtime ID changed")
			return
		}
		if update.TargetProvider != "" {
			operation.TargetProvider = update.TargetProvider
		}
		if update.TargetProfile != "" {
			operation.TargetProfile = update.TargetProfile
		}
		if update.PlannedSuccessorID != "" {
			operation.PlannedSuccessorID = update.PlannedSuccessorID
		}
		if update.SuccessorRuntimeID != "" {
			operation.SuccessorRuntimeID = update.SuccessorRuntimeID
		}
		if update.LineageID != "" {
			operation.LineageID = update.LineageID
		}
		if update.CheckpointID != "" {
			operation.CheckpointID = update.CheckpointID
		}
		if update.Kind != "" {
			operation.Kind = update.Kind
		}
		if update.Outcome != "" {
			operation.Outcome = update.Outcome
		}
		operation.Stage = update.Stage
		operation.UpdatedAt = time.Now()
		encoded, err := encodeContinuityOperation(operation)
		if err != nil {
			updateErr = err
			return
		}
		session.Labels[continuityOperationLabel] = encoded
		session.UpdatedAt = time.Now()
		fresh[runtimeID] = session
	})
	if err != nil {
		return err
	}
	return updateErr
}

// ContinuityOperation returns the authoritative operation journal, if any.
func (r *Registry) ContinuityOperation(runtimeID string) (ContinuityOperation, bool, error) {
	session, err := r.GetAuthoritative(runtimeID)
	if err != nil {
		return ContinuityOperation{}, false, err
	}
	return decodeContinuityOperation(session)
}

// AbortContinuity marks a handoff abandoned and releases its reservation only
// before successor launch begins. Once TARGET_STARTING is durable, only
// ReconcileContinuity may settle the operation; a timeout cannot release it.
func (r *Registry) AbortContinuity(runtimeID, token string) error {
	if runtimeID == "" || token == "" {
		return errors.New("runtime and claim token are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var abortErr error
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		session, ok := fresh[runtimeID]
		if !ok || session.Labels[continuityClaimLabel] != token {
			return
		}
		operation, found, err := decodeContinuityOperation(session)
		if err != nil {
			abortErr = err
			return
		}
		providerMayStillWrite := session.ProviderLive() || IsProcessAlive(session.PID)
		if found && providerMayStillWrite {
			session.State = continuityRestoredSourceState(operation.SourceState)
			session.UpdatedAt = time.Now()
			fresh[runtimeID] = session
		}
		if found && continuityStageRank(operation.Stage) >= continuityStageRank(ContinuityTargetStarting) {
			abortErr = ErrContinuityRecoveryRequired
			return
		}
		if found {
			if continuityStageRank(operation.Stage) >= continuityStageRank(ContinuitySourceStopping) &&
				providerMayStillWrite {
				abortErr = fmt.Errorf("source runtime %s may still write during continuity recovery: %w", runtimeID, ErrContinuityRecoveryRequired)
				return
			}
			if continuityStageRank(operation.Stage) >= continuityStageRank(ContinuitySourceStopping) && !session.HostLive() {
				session.State = StateStopped
			}
			operation.Stage = ContinuityAbandoned
			operation.Outcome = "ABORTED_BEFORE_SUCCESSOR_LAUNCH"
			operation.UpdatedAt = time.Now()
			encoded, err := encodeContinuityOperation(operation)
			if err != nil {
				abortErr = err
				return
			}
			session.Labels[continuityOperationLabel] = encoded
		}
		session.Labels[continuityPendingLabel] = "false"
		delete(session.Labels, continuityClaimLabel)
		delete(session.Labels, continuityReasonLabel)
		// This is the narrow crash window between claiming and writing the
		// operation record. No handoff side effect is permitted in that gap.
		session.UpdatedAt = time.Now()
		fresh[runtimeID] = session
	})
	if err != nil {
		return err
	}
	return abortErr
}

func recoveryTargetID(operation ContinuityOperation) string {
	if operation.SuccessorRuntimeID != "" {
		return operation.SuccessorRuntimeID
	}
	return operation.PlannedSuccessorID
}

// ReconcileContinuity safely settles a durable handoff after restart or before
// retry. A live registered successor is adopted and its metadata is completed;
// an unambiguous pre-launch operation is abandoned. Any state in which a new
// writer might exist but cannot be identified remains reserved and returns an
// explicit recovery error.
func (r *Registry) ReconcileContinuity(runtimeID string) (ContinuityRecovery, error) {
	if strings.TrimSpace(runtimeID) == "" {
		return ContinuityRecovery{}, errors.New("runtime ID is required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var result ContinuityRecovery
	var reconcileErr error
	err := r.saveLocked(func(fresh map[string]RuntimeSession) {
		source, exists := fresh[runtimeID]
		if !exists {
			result.Status = ContinuityRecoveryNoop
			return
		}
		operation, found, err := decodeContinuityOperation(source)
		if err != nil {
			reconcileErr = err
			result.Status = ContinuityRecoveryAmbiguous
			return
		}
		if !found {
			if source.Labels[continuityPendingLabel] == "true" || source.Labels[continuityClaimLabel] != "" {
				reconcileErr = fmt.Errorf("continuity reservation for runtime %s has no durable operation record: %w", runtimeID, ErrContinuityRecoveryRequired)
				result.Status = ContinuityRecoveryAmbiguous
				return
			}
			result.Status = ContinuityRecoveryNoop
			return
		}
		result.Operation = operation
		if operation.Stage == ContinuityCompleted {
			if id := recoveryTargetID(operation); id != "" {
				if successor, ok := fresh[id]; ok {
					copy := cloneRuntimeSession(successor)
					result.Successor = &copy
				}
			}
			result.Status = ContinuityRecoverySuccessor
			return
		}
		if operation.Stage == ContinuityAbandoned {
			result.Status = ContinuityRecoveryAbandoned
			return
		}
		if operation.OwnerPID > 0 && IsProcessAliveWithGeneration(operation.OwnerPID, operation.OwnerGeneration) {
			result.Status = ContinuityRecoveryInProgress
			return
		}
		if !sameContinuitySource(operation, source) {
			reconcileErr = fmt.Errorf("continuity source identity changed for runtime %s: %w", runtimeID, ErrContinuityRecoveryRequired)
			result.Status = ContinuityRecoveryAmbiguous
			return
		}

		if successorID := recoveryTargetID(operation); successorID != "" {
			if successor, ok := fresh[successorID]; ok {
				if successor.ProviderID != operation.TargetProvider || successor.ProfileID != operation.TargetProfile ||
					(successor.ParentRuntimeID != "" && successor.ParentRuntimeID != source.RuntimeID) {
					reconcileErr = fmt.Errorf("registered continuity successor %s has a conflicting identity: %w", successorID, ErrContinuityRecoveryRequired)
					result.Status = ContinuityRecoveryAmbiguous
					return
				}
				if !successor.HostLive() && !successor.ProviderLive() {
					reconcileErr = fmt.Errorf("registered continuity successor %s is not verifiably live: %w", successorID, ErrContinuityRecoveryRequired)
					result.Status = ContinuityRecoveryAmbiguous
					return
				}
				if successor.Labels == nil {
					successor.Labels = map[string]string{}
				}
				successor.ParentRuntimeID = source.RuntimeID
				successor.HandoffType = operation.Kind
				successor.LineageID = operation.LineageID
				if operation.Kind == "account" && successor.ProviderSessionID == "" {
					successor.ProviderSessionID = source.ProviderSessionID
				}
				continuityLabel := "NATIVE_RESUME_UNVERIFIED"
				if operation.Kind == "context" {
					continuityLabel = "CONTEXT_HANDOFF"
				}
				if operation.Outcome == "ROLLED_BACK" {
					continuityLabel = "ROLLBACK_RECOVERY"
				}
				successor.Labels["continuity"] = continuityLabel
				successor.Labels["nexus.continuity_replaces_runtime"] = source.RuntimeID
				successor.Labels[continuityPendingLabel] = "false"
				delete(successor.Labels, continuityClaimLabel)
				if successor.State == StateStarting {
					successor.State = StateRunning
				}
				successor.UpdatedAt = time.Now()
				fresh[successorID] = successor
				source.State = StateHandoff
				operation.Stage = ContinuityCompleted
				operation.SuccessorRuntimeID = successorID
				operation.UpdatedAt = time.Now()
				encoded, err := encodeContinuityOperation(operation)
				if err != nil {
					reconcileErr = err
					return
				}
				if source.Labels == nil {
					source.Labels = map[string]string{}
				}
				source.Labels[continuityOperationLabel] = encoded
				fresh[runtimeID] = source
				copy := cloneRuntimeSession(successor)
				result.Successor = &copy
				result.Operation = operation
				result.Status = ContinuityRecoverySuccessor
				return
			}
		}

		providerMayStillWrite := source.ProviderLive() || IsProcessAlive(source.PID)
		if providerMayStillWrite {
			source.State = continuityRestoredSourceState(operation.SourceState)
			source.UpdatedAt = time.Now()
			fresh[runtimeID] = source
		}

		if continuityStageRank(operation.Stage) >= continuityStageRank(ContinuityTargetStarting) {
			reconcileErr = fmt.Errorf("continuity operation %s may have launched an unregistered successor: %w", operation.ID, ErrContinuityRecoveryRequired)
			result.Status = ContinuityRecoveryAmbiguous
			return
		}
		if continuityStageRank(operation.Stage) >= continuityStageRank(ContinuitySourceStopping) && providerMayStillWrite {
			reconcileErr = fmt.Errorf("continuity source runtime %s may still write: %w", runtimeID, ErrContinuityRecoveryRequired)
			result.Status = ContinuityRecoveryAmbiguous
			return
		}

		// Before TARGET_STARTING is durably written no target launch is allowed.
		// Therefore a live source can be restored, and a dead source is provably
		// abandoned with no successor writer.
		if providerMayStillWrite || source.HostLive() {
			if continuitySessionActive(source.State) || source.State == StateStopping || source.State == StateHandoff {
				if continuitySessionActive(operation.SourceState) {
					source.State = operation.SourceState
				} else {
					source.State = StateRunning
				}
			}
		} else {
			source.State = StateStopped
		}
		if source.Labels == nil {
			source.Labels = map[string]string{}
		}
		source.Labels[continuityPendingLabel] = "false"
		delete(source.Labels, continuityClaimLabel)
		delete(source.Labels, continuityReasonLabel)
		operation.Stage = ContinuityAbandoned
		operation.Outcome = "ABORTED_BEFORE_SUCCESSOR_LAUNCH"
		operation.UpdatedAt = time.Now()
		encoded, err := encodeContinuityOperation(operation)
		if err != nil {
			reconcileErr = err
			return
		}
		source.Labels[continuityOperationLabel] = encoded
		source.UpdatedAt = time.Now()
		fresh[runtimeID] = source
		result.Operation = operation
		result.Status = ContinuityRecoveryAbandoned
	})
	if err != nil {
		return result, err
	}
	if reconcileErr != nil {
		return result, reconcileErr
	}
	return result, nil
}

// ReconcilePendingContinuities scans the durable registry at service startup.
// It returns all discovered outcomes and stops on the first ambiguous journal;
// callers must keep the related runtime blocked and surface the error.
func (r *Registry) ReconcilePendingContinuities() ([]ContinuityRecovery, error) {
	var recoveries []ContinuityRecovery
	for _, session := range r.List() {
		// An orphan claim can be the narrow gap between ClaimContinuity and
		// BeginContinuity while its owner is still in preflight. Do not guess
		// that its owner died here; the new claimant will remain blocked and
		// require explicit reconciliation until a journal exists.
		if session.Labels[continuityOperationLabel] == "" {
			continue
		}
		recovery, err := r.ReconcileContinuity(session.RuntimeID)
		recoveries = append(recoveries, recovery)
		if err != nil {
			return recoveries, err
		}
	}
	return recoveries, nil
}
