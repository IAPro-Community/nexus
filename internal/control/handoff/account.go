package handoff

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/host"
	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// HandoffState represents the phase in the transactional account handoff process.
type HandoffState string

const (
	HandoffRequested       HandoffState = "REQUESTED"
	HandoffPreflight       HandoffState = "PREFLIGHT"
	HandoffTargetValidated HandoffState = "TARGET_VALIDATED"
	HandoffCheckpointed    HandoffState = "CHECKPOINTED"
	HandoffSourceQuiesced  HandoffState = "SOURCE_QUIESCED"
	HandoffTargetStarting  HandoffState = "TARGET_STARTING"
	HandoffTargetResumed   HandoffState = "TARGET_RESUMED"
	// HandoffContinuityUnverified means the runtime and resume arguments were
	// verified locally, but the provider did not expose a confirmation channel.
	// HandoffVerified is reserved for a future provider-level acknowledgement.
	HandoffContinuityUnverified HandoffState = "NATIVE_RESUME_UNVERIFIED"
	HandoffVerified             HandoffState = "VERIFIED"
	HandoffCompleted            HandoffState = "COMPLETED"
	HandoffRollback             HandoffState = "ROLLBACK_REQUIRED"
	HandoffRollingBack          HandoffState = "ROLLING_BACK"
	HandoffRolledBack           HandoffState = "ROLLED_BACK"
	HandoffFailedSafe           HandoffState = "FAILED_SAFE"
	HandoffFailedUnsafe         HandoffState = "FAILED_UNSAFE"
)

// Transaction encapsulates the context and state of an account handoff attempt.
type Transaction struct {
	State          HandoffState
	SourceSession  registry.RuntimeSession
	TargetProvider string
	TargetProfile  string
	Checkpoint     WorkCheckpoint
	TargetSession  *registry.RuntimeSession
	TargetHost     *host.SessionHost
	Error          error
}

// PerformAccountHandoff executes a safe, transactional account handoff to another profile of the SAME provider.
func PerformAccountHandoff(ctx context.Context, sourceRuntimeID, targetSpec string) (*registry.RuntimeSession, error) {
	return defaultService().PerformAccountHandoff(ctx, sourceRuntimeID, targetSpec)
}

// PerformAccountHandoff executes a safe account handoff using owned
// control-plane dependencies and a fresh continuity reservation.
func (s *Service) PerformAccountHandoff(ctx context.Context, sourceRuntimeID, targetSpec string) (*registry.RuntimeSession, error) {
	return s.PerformAccountHandoffWithOptions(ctx, sourceRuntimeID, targetSpec, ContinuityOptions{Reason: "MANUAL"})
}

// PerformAccountHandoffWithOptions executes a safe account handoff under the
// single persistent continuity reservation described by opts.
func (s *Service) PerformAccountHandoffWithOptions(ctx context.Context, sourceRuntimeID, targetSpec string, opts ContinuityOptions) (*registry.RuntimeSession, error) {
	tx := &Transaction{
		State: HandoffRequested,
	}

	reg := s.registry
	source, err := reg.GetAuthoritative(sourceRuntimeID)
	if err != nil {
		return nil, err
	}
	tx.SourceSession = source

	// 1. Parse target "provider:profile" or "profile"
	targetProvider := source.ProviderID
	targetProfile := targetSpec
	if idx := strings.Index(targetSpec, ":"); idx != -1 {
		targetProvider = targetSpec[:idx]
		targetProfile = targetSpec[idx+1:]
	}
	tx.TargetProvider = targetProvider
	tx.TargetProfile = targetProfile

	// 2. Strict Provider match validation
	if targetProvider != source.ProviderID {
		return nil, fmt.Errorf("account handoff requires matching provider (source: %s, target: %s). Use cross-provider context handoff instead", source.ProviderID, targetProvider)
	}

	// 3. Strict Profile difference validation
	if targetProfile == source.ProfileID {
		return nil, fmt.Errorf("target profile is identical to current active profile %q", source.ProfileID)
	}

	// 4. Strict Session ID presence validation
	if strings.TrimSpace(source.ProviderSessionID) == "" {
		return nil, fmt.Errorf("handoff unavailable: source provider session ID is unknown. Cannot guarantee session continuity")
	}

	adapter, ok := profile.Registry().Get(targetProvider)
	if !ok || !adapter.Capabilities().CrossAccountResume {
		return nil, fmt.Errorf("cross-account resume is not supported for provider %s", targetProvider)
	}

	// 5. Acquire the single persistent continuity reservation before any
	// external effect. Manual, terminal and monitor paths all converge here;
	// a concurrent actor is refused instead of running a second handoff.
	reservation, claimed, err := s.reserveContinuity(sourceRuntimeID, opts)
	if err != nil {
		return nil, err
	}
	defer reservation.release()
	source = claimed
	tx.SourceSession = source

	tx.State = HandoffPreflight

	// 5. Preflight: Target Profile Authentication & Driver Capabilities
	info := profile.GetAccountInfo(targetProvider, targetProfile)
	if !info.Authenticated {
		return nil, fmt.Errorf("target profile %s:%s is not authenticated", targetProvider, targetProfile)
	}

	d, err := s.drivers.Get(targetProvider)
	if err != nil {
		return nil, fmt.Errorf("target driver error: %w", err)
	}

	canResume, reason := d.CanResume(ctx, model.Profile{Name: targetProfile, Provider: targetProvider}, source.ProviderSessionID)
	if !canResume {
		return nil, fmt.Errorf("resume unavailable for %s:%s: %s", targetProvider, targetProfile, reason)
	}

	resumeArgs, err := d.BuildResumeArgs(ctx, model.Profile{Name: targetProfile, Provider: targetProvider}, source.ProviderSessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to construct resume arguments: %w", err)
	}

	if strings.TrimSpace(source.Model) != "" {
		snap := profile.PeekUsageSnapshot(targetProvider, targetProfile)
		if err := checkHandoffQuota(targetProvider, targetProfile, source.Model, snap, time.Now()); err != nil {
			return nil, err
		}
	}
	tx.State = HandoffTargetValidated

	// 6. Capture work checkpoint
	tx.Checkpoint = CaptureWorkCheckpoint(source.Workspace, source.RuntimeID, source.ProviderID, source.ProfileID, source.ProviderSessionID, source.Model, "")
	if _, err := SaveCheckpoint(tx.Checkpoint); err != nil {
		tx.State = HandoffFailedSafe
		return nil, fmt.Errorf("account handoff aborted: failed to persist mandatory work checkpoint: %w (FAILED_SAFE)", err)
	}
	tx.State = HandoffCheckpointed
	newRuntimeID := fmt.Sprintf("%s-handoff-%s", targetProvider, ids.NewRuntimeID())
	lineageID := fmt.Sprintf("lin-%s-%s", targetProvider, ids.NewRuntimeID())
	operation := registry.ContinuityOperation{
		ID:                   "continuity-" + newContinuityToken(),
		Token:                reservation.token,
		Reason:               opts.Reason,
		Stage:                registry.ContinuityPrepared,
		Kind:                 "account",
		LineageID:            lineageID,
		SourceRuntimeID:      source.RuntimeID,
		SourceProvider:       source.ProviderID,
		SourceProfile:        source.ProfileID,
		SourceAccountScope:   source.AccountScope,
		SourcePID:            source.PID,
		SourceGeneration:     source.ProviderGeneration,
		SourceHostPID:        source.HostPID,
		SourceHostGeneration: source.HostGeneration,
		TargetProvider:       targetProvider,
		TargetProfile:        targetProfile,
		PlannedSuccessorID:   newRuntimeID,
		CheckpointID:         tx.Checkpoint.CheckpointID,
		CreatedAt:            time.Now(),
	}
	if err := reservation.begin(operation); err != nil {
		tx.State = HandoffFailedSafe
		return nil, fmt.Errorf("account handoff aborted before source stop: registry failed to persist recovery record: %w", err)
	}

	// 7. Revalidate the reservation, origin identity, target and caller guard
	// immediately before stopping the source, and take the target's execution
	// admission for the rest of the handoff. A revocation, lost reservation or
	// ineligible target preserves the origin runtime untouched. Holding the
	// admission here refuses a concurrent monitoring activation in the window
	// between the policy read and the launch: letting it win would leave a
	// stopped origin with no successor.
	//
	// Releasing here is unconditional: Launch adopts the reservation on success
	// (Release then reports a handed-off record and removes nothing) and
	// releases it on failure. Every path that never reaches Launch needs this
	// cleanup, and Release never removes a record that still protects a live
	// process.
	targetAdmission, successorLabels, revalErr := s.revalidateBeforeStop(ctx, reservation, source, targetProvider, targetProfile, true, opts)
	if revalErr != nil {
		tx.State = HandoffFailedSafe
		return nil, revalErr
	}
	defer func() { _ = targetAdmission.Release() }()
	// Quiesce and gracefully stop source runtime. A missing provider PID
	// cannot be used as proof that the session is safe to resume elsewhere.
	if source.PID <= 0 {
		tx.State = HandoffFailedSafe
		return nil, fmt.Errorf("account handoff aborted (FAILED_SAFE): source runtime %s has no verifiable provider PID", sourceRuntimeID)
	}
	if err := reservation.advance(registry.ContinuityOperation{Stage: registry.ContinuitySourceStopping}); err != nil {
		tx.State = HandoffFailedSafe
		return nil, fmt.Errorf("account handoff aborted before source stop: persist stop stage: %w", err)
	}
	requestSourceStop(ctx, sourceRuntimeID)
	// Wait up to 2 seconds for source process to stop, while honoring caller
	// cancellation before starting the target runtime.
	waitForProcessStop(ctx, source.PID, 2*time.Second)
	if err := ctx.Err(); err != nil {
		tx.State = HandoffFailedSafe
		_ = reg.UpdateState(sourceRuntimeID, contextHandoffSourceState(source))
		return nil, fmt.Errorf("account handoff canceled before target start: %w", err)
	}
	// Source stop is a hard barrier (H3): never start the target while the source
	// may still be a writer for the same provider session.
	if sourceMayStillWrite(source) {
		tx.State = HandoffFailedSafe
		_ = reg.UpdateState(sourceRuntimeID, contextHandoffSourceState(source))
		return nil, fmt.Errorf("account handoff aborted (FAILED_SAFE): source runtime %s did not stop within policy; refusing to start target while source may still write the session", sourceRuntimeID)
	}
	if err := reg.UpdateState(sourceRuntimeID, registry.StateHandoff); err != nil {
		tx.State = HandoffFailedSafe
		return nil, fmt.Errorf("account handoff source stopped but state persistence failed: %w", err)
	}
	if err := reservation.advance(registry.ContinuityOperation{Stage: registry.ContinuitySourceQuiesced}); err != nil {
		tx.State = HandoffFailedSafe
		return nil, fmt.Errorf("account handoff source stopped but recovery stage persistence failed: %w", err)
	}
	tx.State = HandoffSourceQuiesced

	// 8. Start target runtime using unified launcher
	tx.State = HandoffTargetStarting
	if err := reservation.advance(registry.ContinuityOperation{
		Stage:              registry.ContinuityTargetStarting,
		PlannedSuccessorID: newRuntimeID,
		LineageID:          lineageID,
		CheckpointID:       tx.Checkpoint.CheckpointID,
		Kind:               "account",
	}); err != nil {
		return nil, fmt.Errorf("account handoff source stopped but target launch was not attempted: persist target stage: %w", err)
	}

	launchLabels := continuityReservationLabels(source.Labels)
	for key, value := range successorLabels {
		launchLabels[key] = value
	}
	targetSession, err := s.launcher.Launch(ctx, launcher.LaunchOptions{
		RuntimeID:         newRuntimeID,
		AgentID:           source.AgentID,
		ProjectID:         source.ProjectID,
		ProjectName:       source.ProjectName,
		ProviderID:        targetProvider,
		ProfileID:         targetProfile,
		AccountScope:      info.AccountScope,
		ProviderSessionID: source.ProviderSessionID,
		Workspace:         source.Workspace,
		Args:              resumeArgs,
		Model:             source.Model,
		Standalone:        false,
		Labels:            launchLabels,
		Admission:         targetAdmission,
	})
	if err != nil {
		tx.State = HandoffRollback
		return nil, tx.rollback(ctx, d, source, s, fmt.Errorf("failed to start target runtime: %w", err))
	}

	tx.TargetSession = targetSession
	tx.State = HandoffTargetResumed

	// Verify continuity before claiming VERIFIED: the target must be running and
	// its resume command must actually reference the source session ID.
	if ok, reason := VerifyResumeContinuity(targetSession, resumeArgs, source.ProviderSessionID); !ok {
		tx.State = HandoffRollback
		// Never orphan the freshly launched target before rolling the source back.
		stopRuntime(targetSession.RuntimeID)
		return nil, tx.rollback(ctx, d, source, s, fmt.Errorf("resume continuity verification failed: %s", reason))
	}

	// The proof level is derived from the evidence this path actually observed:
	// a live RUNNING target whose resume arguments reference the source session
	// id. Provider acknowledgement and history checks are unavailable here, so
	// the record claims L1 and never more.
	proof := AssessResumeProof(targetSession, resumeArgs, source.ProviderSessionID, ResumeEvidence{
		Provider:          targetProvider,
		DiscoveredVia:     "resume-arguments",
		BindingConfidence: string(BindingConfirmed),
		Workspace:         source.Workspace,
	})

	targetSession.ProviderSessionID = source.ProviderSessionID
	targetSession.State = registry.StateRunning
	targetSession.ParentRuntimeID = source.RuntimeID
	targetSession.HandoffType = "account"
	targetSession.LineageID = lineageID
	if targetSession.Labels == nil {
		targetSession.Labels = map[string]string{}
	}
	targetSession.Labels["continuity"] = string(HandoffContinuityUnverified)
	targetSession.Labels["nexus.continuity_proof"] = proof.Level.String()
	// The SDK's canonical phase is recorded next to the local state so an
	// auditor can see that this successor sits in STARTING, not COMPLETED:
	// the SDK requires provider confirmation before it accepts completion, and
	// this path only has local evidence.
	if phase := SDKCompletionPhase(proof); phase != "" {
		targetSession.Labels["nexus.sdk_handoff_phase"] = string(phase)
	}
	targetSession.Labels["nexus.continuity_replaces_runtime"] = source.RuntimeID
	// The successor is not itself pending continuity: an attached CLI that
	// follows into it must exit immediately when it later ends, not wait for
	// another successor that will never come. It must not inherit the origin
	// reservation token either; only the reason survives as diagnostics.
	targetSession.Labels["nexus.continuity_pending"] = "false"
	delete(targetSession.Labels, "nexus.continuity_claim")
	if err := reg.Register(*targetSession); err != nil {
		return nil, fmt.Errorf("account handoff successor is running but metadata persistence failed; recovery required: %w", err)
	}
	if err := reservation.advance(registry.ContinuityOperation{
		Stage:              registry.ContinuitySuccessorRegistered,
		SuccessorRuntimeID: targetSession.RuntimeID,
	}); err != nil {
		return nil, fmt.Errorf("account handoff successor is running but operation update failed; recovery required: %w", err)
	}
	tx.State = HandoffContinuityUnverified

	// 10. Record Lineage. The proof level was computed before the successor was
	// registered, so the label and the lineage record agree.
	if err := RecordLineage(LineageRecord{
		LineageID:               lineageID,
		SourceRuntimeID:         source.RuntimeID,
		SourceProviderSessionID: source.ProviderSessionID,
		TargetRuntimeID:         targetSession.RuntimeID,
		TargetProviderSessionID: targetSession.ProviderSessionID,
		Type:                    "ACCOUNT_HANDOFF",
		CreatedAt:               time.Now(),
		CheckpointID:            tx.Checkpoint.CheckpointID,
		ProofLevel:              proof.Level.String(),
		BindingConfidence:       string(proof.Binding.Confidence),
	}); err != nil {
		slog.Warn("Failed to record lineage during account handoff", "err", err)
	}
	if err := reservation.advance(registry.ContinuityOperation{
		Stage:              registry.ContinuityCompleted,
		SuccessorRuntimeID: targetSession.RuntimeID,
		Outcome:            "COMPLETED",
	}); err != nil {
		return nil, fmt.Errorf("account handoff successor is running but completion journal failed; recovery required: %w", err)
	}

	tx.State = HandoffCompleted
	reservation.complete()

	events.DefaultBus().Publish(events.NewEventWithCorrelation(
		lineageID,
		targetSession.RuntimeID,
		targetSession.ProviderID,
		targetSession.ProfileID,
		events.EventHandoffCompleted,
		fmt.Sprintf("Account handoff completed from %s to %s", source.RuntimeID, targetSession.RuntimeID),
		map[string]any{"source_id": source.RuntimeID, "target_id": targetSession.RuntimeID, "session_id": targetSession.ProviderSessionID, "continuity": string(HandoffContinuityUnverified)},
	))

	return targetSession, nil
}

// sourceMayStillWrite reports whether the origin may still be writing the
// provider session, so the handoff never starts a second writer.
//
// A recorded ProviderGeneration is the process identity: the generation-aware
// probe proves PID reuse when the live process started after the recorded
// generation, and it keeps a live process born inside the launch window
// (generation slack) fenced. Trusting the bare PID there would keep a recycled
// PID blocking every future handoff of the provider session.
//
// Legacy rows carry no generation, so PID reuse cannot be proven at all. Those
// rows keep the conservative union: any live PID is still a possible writer.
func sourceMayStillWrite(source registry.RuntimeSession) bool {
	if source.ProviderGeneration != 0 {
		return registry.IsProcessAliveWithGeneration(source.PID, source.ProviderGeneration)
	}
	return source.ProviderLive() || registry.IsProcessAlive(source.PID)
}

func (tx *Transaction) rollback(ctx context.Context, d driver.ControlDriver, source registry.RuntimeSession, s *Service, cause error) error {
	tx.State = HandoffRollingBack
	reg := s.registry

	if registry.IsProcessAlive(source.PID) {
		_ = reg.UpdateState(source.RuntimeID, registry.StateRunning)
		tx.State = HandoffRolledBack
		return fmt.Errorf("handoff failed (%w); source session remained alive and was restored to RUNNING (FAILED_SAFE)", cause)
	}

	// Try to restore source session
	resumeArgs, err := d.BuildResumeArgs(ctx, model.Profile{Name: source.ProfileID, Provider: source.ProviderID}, source.ProviderSessionID)
	if err != nil {
		tx.State = HandoffFailedUnsafe
		return fmt.Errorf("handoff failed (%w) and rollback command build failed: %v (FAILED_UNSAFE)", cause, err)
	}

	recoverRuntimeID := fmt.Sprintf("%s-recovered-%s", source.ProviderID, ids.NewRuntimeID())
	if token := source.Labels["nexus.continuity_claim"]; token != "" {
		// The original target launch failed after the source was stopped. Move
		// the durable plan to the rollback runtime before creating it so a crash
		// during rollback can still identify the only permitted successor.
		if err := reg.UpdateContinuity(source.RuntimeID, token, registry.ContinuityOperation{
			Stage:              registry.ContinuityTargetStarting,
			Kind:               "rollback",
			TargetProvider:     source.ProviderID,
			TargetProfile:      source.ProfileID,
			PlannedSuccessorID: recoverRuntimeID,
			Outcome:            "ROLLBACK_PENDING",
		}); err != nil {
			tx.State = HandoffFailedUnsafe
			return fmt.Errorf("handoff failed (%w); rollback was not launched because recovery journal could not be updated: %v (RECOVERY_REQUIRED)", cause, err)
		}
	}
	recoverSession, err := s.launcher.Launch(ctx, rollbackLaunchOptions(source, recoverRuntimeID, resumeArgs))
	if err != nil {
		tx.State = HandoffFailedUnsafe
		return fmt.Errorf("handoff failed (%w) and rollback execution failed: %v (FAILED_UNSAFE)", cause, err)
	}

	recoverSession.ParentRuntimeID = source.RuntimeID
	recoverSession.HandoffType = "rollback"
	if err := reg.Register(*recoverSession); err != nil {
		tx.State = HandoffFailedUnsafe
		return fmt.Errorf("handoff failed (%w); rollback runtime %s is running but could not be registered: %v (RECOVERY_REQUIRED)", cause, recoverRuntimeID, err)
	}
	if token := source.Labels["nexus.continuity_claim"]; token != "" {
		if err := reg.UpdateContinuity(source.RuntimeID, token, registry.ContinuityOperation{
			Stage:              registry.ContinuitySuccessorRegistered,
			Kind:               "rollback",
			TargetProvider:     source.ProviderID,
			TargetProfile:      source.ProfileID,
			PlannedSuccessorID: recoverRuntimeID,
			SuccessorRuntimeID: recoverRuntimeID,
			Outcome:            "ROLLED_BACK",
		}); err != nil {
			tx.State = HandoffFailedUnsafe
			return fmt.Errorf("handoff failed (%w); rollback runtime %s is running but recovery journal update failed: %v (RECOVERY_REQUIRED)", cause, recoverRuntimeID, err)
		}
		if err := reg.UpdateContinuity(source.RuntimeID, token, registry.ContinuityOperation{
			Stage:              registry.ContinuityCompleted,
			Kind:               "rollback",
			TargetProvider:     source.ProviderID,
			TargetProfile:      source.ProfileID,
			SuccessorRuntimeID: recoverRuntimeID,
			Outcome:            "ROLLED_BACK",
		}); err != nil {
			tx.State = HandoffFailedUnsafe
			return fmt.Errorf("handoff failed (%w); rollback runtime %s is running but recovery completion failed: %v (RECOVERY_REQUIRED)", cause, recoverRuntimeID, err)
		}
	}

	tx.State = HandoffRolledBack
	return fmt.Errorf("handoff failed (%w); successfully restored source session on recovery runtime %s (ROLLED_BACK)", cause, recoverRuntimeID)
}

// rollbackLaunchOptions retains the identity and resource scope of the
// original Agent. Recovery is a new runtime generation, not a new Agent.
func rollbackLaunchOptions(source registry.RuntimeSession, runtimeID string, resumeArgs []string) launcher.LaunchOptions {
	return launcher.LaunchOptions{
		RuntimeID:         runtimeID,
		AgentID:           source.AgentID,
		ProjectID:         source.ProjectID,
		ProjectName:       source.ProjectName,
		Title:             source.Title,
		ProviderID:        source.ProviderID,
		ProfileID:         source.ProfileID,
		AccountScope:      source.AccountScope,
		ProviderSessionID: source.ProviderSessionID,
		Workspace:         source.Workspace,
		Args:              resumeArgs,
		Model:             source.Model,
		Standalone:        false,
		Labels:            continuityReservationLabels(source.Labels),
	}
}

// stopRuntime forcefully terminates a freshly started runtime so a failed
// handoff never orphans a live target holding the provider session.
func stopRuntime(runtimeID string) {
	if runtimeID == "" {
		return
	}
	if c, err := protocol.NewClient(runtimeID); err == nil {
		_, _ = c.Send(protocol.CmdTerminate, nil)
		_ = c.Close()
	}
}
