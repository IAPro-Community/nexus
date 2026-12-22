package handoff

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// FormatKickoffPrompt produces a clean, honest initial prompt for the target provider from a WorkCheckpoint.
func FormatKickoffPrompt(cp WorkCheckpoint) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "=== IAPro Nexus Context Handoff (from %s:%s) ===\n", strings.ToUpper(cp.SourceProvider), cp.SourceProfile)
	fmt.Fprintf(&sb, "Workspace: %s\n", cp.Workspace)
	if cp.SourceModel != "" {
		fmt.Fprintf(&sb, "Previous Model: %s\n", cp.SourceModel)
	}
	if cp.GitBranch != "" {
		fmt.Fprintf(&sb, "Active Git Branch: %s\n", cp.GitBranch)
	}
	if len(cp.ChangedFiles) > 0 {
		fmt.Fprintf(&sb, "Modified Files (%d):\n", len(cp.ChangedFiles))
		for _, f := range cp.ChangedFiles {
			fmt.Fprintf(&sb, " - %s\n", f)
		}
	}
	if cp.GitDiffStat != "" {
		sb.WriteString("Git Diff Summary:\n" + cp.GitDiffStat + "\n")
	}
	if cp.Goal != "" {
		fmt.Fprintf(&sb, "Current Goal / Task: %s\n", cp.Goal)
	}
	if len(cp.MaestroContext.ReadOrder) > 0 {
		sb.WriteString("Maestro continuity contract:\n")
		sb.WriteString("Read these workspace files in order before changing anything:\n")
		for _, path := range cp.MaestroContext.ReadOrder {
			status := ""
			for _, file := range cp.MaestroContext.Files {
				if file.Path == path {
					status = " [" + file.Status + "]"
					break
				}
			}
			fmt.Fprintf(&sb, " - %s%s\n", path, status)
		}
		sb.WriteString("Reconcile Git status and the checkpoint before repeating work.\n")
	}
	if cp.Pack != nil {
		// The typed pack leads with constraints and pending work, which the
		// successor needs before it re-reads any transcript. RenderShort labels
		// unverified tests explicitly, so this text can never imply a green run.
		sb.WriteString(cp.Pack.RenderShort())
	}
	sb.WriteString("==================================================\n")
	sb.WriteString("Please inspect the modified files and continue the ongoing task in this workspace.")
	return security.Redact(sb.String())
}

// PerformContextHandoff creates a new session on a DIFFERENT provider using a captured WorkCheckpoint.
func PerformContextHandoff(ctx context.Context, sourceRuntimeID, targetProvider, targetProfile string) (*registry.RuntimeSession, error) {
	return defaultService().PerformContextHandoff(ctx, sourceRuntimeID, targetProvider, targetProfile)
}

// PerformContextHandoff creates a new session using owned control-plane
// dependencies and a fresh continuity reservation.
func (s *Service) PerformContextHandoff(ctx context.Context, sourceRuntimeID, targetProvider, targetProfile string) (*registry.RuntimeSession, error) {
	return s.PerformContextHandoffWithOptions(ctx, sourceRuntimeID, targetProvider, targetProfile, ContinuityOptions{Reason: "MANUAL"})
}

// PerformContextHandoffWithOptions creates a new session under the single
// persistent continuity reservation described by opts.
func (s *Service) PerformContextHandoffWithOptions(ctx context.Context, sourceRuntimeID, targetProvider, targetProfile string, opts ContinuityOptions) (*registry.RuntimeSession, error) {
	reg := s.registry
	source, err := reg.GetAuthoritative(sourceRuntimeID)
	if err != nil {
		return nil, err
	}
	// Acquire the single persistent reservation before any external effect.
	reservation, claimed, err := s.reserveContinuity(sourceRuntimeID, opts)
	if err != nil {
		return nil, err
	}
	defer reservation.release()
	source = claimed

	// 1. Resolve Target Profile using Smart Account Selector if unspecified
	if targetProfile == "" {
		cfg, cfgErr := config.LoadConfig()
		if cfgErr != nil {
			return nil, fmt.Errorf("resolve handoff configuration: %w", cfgErr)
		}
		qEng := quota.NewEngine(5 * time.Minute)
		cdTracker := cooldown.NewTracker()
		sel := scheduler.NewSelector(cfg, qEng, cdTracker)
		sel.SetSessionLoad(registry.DefaultRegistry().SessionLoad())

		allProfiles, listErr := profile.List()
		if listErr != nil {
			return nil, fmt.Errorf("list handoff profiles: %w", listErr)
		}
		var candidates []model.Profile
		accounts := make(map[string]model.AccountInfo)
		for _, p := range allProfiles {
			if p.Provider == targetProvider {
				candidates = append(candidates, p)
				accounts[p.Name] = profile.GetAccountInfo(targetProvider, p.Name)
			}
		}

		if len(candidates) == 0 {
			return nil, fmt.Errorf("no configured profiles for handoff provider %s", targetProvider)
		}
		res, selectErr := sel.SelectBestProfile(ctx, targetProvider, source.Workspace, candidates, accounts, nil)
		if selectErr != nil {
			return nil, fmt.Errorf("no eligible handoff profile for %s: %w", targetProvider, selectErr)
		}
		if res == nil || res.SelectedProfile == nil || res.SelectedProfile.Name == "" {
			return nil, fmt.Errorf("no eligible handoff profile for %s", targetProvider)
		}
		eligible := false
		for _, evaluation := range res.Evaluations {
			if evaluation.Profile.Name == res.SelectedProfile.Name && evaluation.Eligible {
				eligible = true
				break
			}
		}
		if !eligible || res.SelectedProfile.Disabled || res.SelectedProfile.MonitoringOnly {
			return nil, fmt.Errorf("no eligible handoff profile for %s", targetProvider)
		}
		targetProfile = res.SelectedProfile.Name
	}

	// 2. Validate Target Authentication
	info := profile.GetAccountInfo(targetProvider, targetProfile)
	if !info.Authenticated {
		return nil, fmt.Errorf("target provider profile %s:%s is not authenticated", targetProvider, targetProfile)
	}

	// 3. Capture Safe Work Checkpoint
	cp := CaptureWorkCheckpoint(source.Workspace, source.RuntimeID, source.ProviderID, source.ProfileID, source.ProviderSessionID, source.Model, source.LastTaskSummary)
	if _, err := SaveCheckpoint(cp); err != nil {
		return nil, fmt.Errorf("context handoff aborted: failed to persist work checkpoint: %w", err)
	}

	kickoffPrompt := FormatKickoffPrompt(cp)
	maestroContextState := "DEGRADED"
	if brief, err := fetchMaestroContextBrief(ctx, source.Workspace, cp.Goal); err == nil {
		kickoffPrompt += "\n\n=== Canonical Maestro Context (digest verified) ===\n" + brief + "\n=== End Maestro Context ===\n"
		maestroContextState = "READY"
	} else {
		// The current beta accepts old standalone Maestro installations, but
		// never labels unavailable semantic context as successfully hydrated.
		slog.Warn("Maestro context unavailable for cross-provider handoff", "error", err)
		kickoffPrompt += "\nMaestro context: DEGRADED. Rehydrate the canonical DEV/ documents before editing.\n"
	}

	// 4. Get Target Driver & Build Kickoff Command
	d, err := s.drivers.Get(targetProvider)
	if err != nil {
		return nil, fmt.Errorf("target driver error: %w", err)
	}

	extraArgs, err := d.BuildKickoffArgs(ctx, model.Profile{Name: targetProfile, Provider: targetProvider}, kickoffPrompt)
	if err != nil {
		return nil, fmt.Errorf("failed to construct kickoff arguments: %w", err)
	}

	// 4b. Resolve model for target provider
	targetModel := ResolveTargetModel(source.Model, source.ProviderID, targetProvider)
	newRuntimeID := fmt.Sprintf("%s-continue-%s", targetProvider, ids.NewRuntimeID())
	lineageID := fmt.Sprintf("lin-ctx-%s", ids.NewRuntimeID())
	operation := registry.ContinuityOperation{
		ID:                   "continuity-" + newContinuityToken(),
		Token:                reservation.token,
		Reason:               opts.Reason,
		Stage:                registry.ContinuityPrepared,
		Kind:                 "context",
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
		CheckpointID:         cp.CheckpointID,
		CreatedAt:            time.Now(),
	}
	if err := reservation.begin(operation); err != nil {
		return nil, fmt.Errorf("context handoff aborted before source stop: persist recovery record: %w", err)
	}

	// 5. Revalidate the reservation, origin identity, target and caller guard
	// immediately before stopping the source, and take the target's execution
	// admission for the rest of the handoff. A revocation, lost reservation or
	// ineligible target preserves the origin runtime untouched. Holding the
	// admission here is what refuses a concurrent monitoring activation in the
	// window between the policy read and the launch; letting it win would leave
	// a stopped origin with no successor. A context handoff starts a new session
	// from the checkpoint, so an unknown provider session id is not a
	// continuity risk here.
	// Releasing here is unconditional: Launch adopts the reservation on success
	// (Release then reports a handed-off record and removes nothing) and
	// releases it on failure. Every path that never reaches Launch needs this
	// cleanup, and Release never removes a record that still protects a live
	// process.
	targetAdmission, successorLabels, revalErr := s.revalidateBeforeStop(ctx, reservation, source, targetProvider, targetProfile, false, opts)
	if revalErr != nil {
		return nil, revalErr
	}
	defer func() { _ = targetAdmission.Release() }()
	// A known provider PID is required to prove the writer has stopped.
	if source.PID <= 0 {
		return nil, fmt.Errorf("context handoff aborted (FAILED_SAFE): source runtime %s has no verifiable provider PID", sourceRuntimeID)
	}
	if err := reservation.advance(registry.ContinuityOperation{Stage: registry.ContinuitySourceStopping}); err != nil {
		return nil, fmt.Errorf("context handoff aborted before source stop: persist stop stage: %w", err)
	}
	client, err := protocol.NewClient(sourceRuntimeID)
	if err == nil {
		_ = client.Stop()
		_ = client.Close()
	}
	stopped := waitForProcessStop(ctx, source.PID, 2*time.Second)
	if err := ctx.Err(); err != nil {
		_ = reg.UpdateState(sourceRuntimeID, contextHandoffSourceState(source))
		return nil, fmt.Errorf("context handoff canceled before target start: %w", err)
	}
	// Stop acknowledgements alone do not guarantee the workspace is safe.
	if !stopped || registry.IsProcessAlive(source.PID) {
		_ = reg.UpdateState(sourceRuntimeID, contextHandoffSourceState(source))
		return nil, fmt.Errorf("context handoff aborted (FAILED_SAFE): source runtime %s did not stop; refusing a concurrent workspace writer", sourceRuntimeID)
	}
	if err := reg.UpdateState(sourceRuntimeID, registry.StateHandoff); err != nil {
		return nil, fmt.Errorf("context handoff source stopped but state persistence failed: %w", err)
	}
	if err := reservation.advance(registry.ContinuityOperation{Stage: registry.ContinuitySourceQuiesced}); err != nil {
		return nil, fmt.Errorf("context handoff source stopped but recovery stage persistence failed: %w", err)
	}

	// 6. Launch Target Supervised Runtime via unified launcher (persistent host)
	if err := reservation.advance(registry.ContinuityOperation{
		Stage:              registry.ContinuityTargetStarting,
		PlannedSuccessorID: newRuntimeID,
		LineageID:          lineageID,
		CheckpointID:       cp.CheckpointID,
		Kind:               "context",
	}); err != nil {
		return nil, fmt.Errorf("context handoff source stopped but target launch was not attempted: persist target stage: %w", err)
	}

	launchLabels := continuityReservationLabels(source.Labels)
	for key, value := range successorLabels {
		launchLabels[key] = value
	}
	newSession, err := s.launcher.Launch(ctx, launcher.LaunchOptions{
		RuntimeID:    newRuntimeID,
		AgentID:      source.AgentID,
		ProjectID:    source.ProjectID,
		ProjectName:  source.ProjectName,
		ProviderID:   targetProvider,
		ProfileID:    targetProfile,
		AccountScope: info.AccountScope,
		Workspace:    source.Workspace,
		Args:         extraArgs,
		Model:        targetModel,
		Standalone:   false,
		Labels:       launchLabels,
		Admission:    targetAdmission,
	})
	if err != nil {
		// A stopped process cannot be restored by changing a registry label.
		_ = reg.UpdateState(sourceRuntimeID, registry.StateStopped)
		return nil, fmt.Errorf("context handoff target failed to start (FAILED_SAFE): %w; source runtime is stopped; checkpoint %s is available for explicit recovery", err, cp.CheckpointID)
	}

	newSession.ParentRuntimeID = source.RuntimeID
	newSession.HandoffType = "context"
	newSession.LineageID = lineageID
	if newSession.Labels == nil {
		newSession.Labels = map[string]string{}
	}
	newSession.Labels["continuity"] = "CONTEXT_HANDOFF"
	newSession.Labels["maestro_context"] = maestroContextState
	newSession.Labels["nexus.continuity_pending"] = "false"
	if err := reg.Register(*newSession); err != nil {
		return nil, fmt.Errorf("context handoff successor is running but metadata persistence failed; recovery required: %w", err)
	}
	if err := reservation.advance(registry.ContinuityOperation{
		Stage:              registry.ContinuitySuccessorRegistered,
		SuccessorRuntimeID: newSession.RuntimeID,
	}); err != nil {
		return nil, fmt.Errorf("context handoff successor is running but operation update failed; recovery required: %w", err)
	}

	// 7. Record Lineage
	if err := RecordLineage(LineageRecord{
		LineageID:               lineageID,
		SourceRuntimeID:         source.RuntimeID,
		SourceProviderSessionID: source.ProviderSessionID,
		TargetRuntimeID:         newSession.RuntimeID,
		Type:                    "CONTEXT_HANDOFF",
		CreatedAt:               time.Now(),
		CheckpointID:            cp.CheckpointID,
	}); err != nil {
		slog.Warn("Failed to record lineage during context handoff", "err", err)
	}
	if err := reservation.advance(registry.ContinuityOperation{
		Stage:              registry.ContinuityCompleted,
		SuccessorRuntimeID: newSession.RuntimeID,
		Outcome:            "COMPLETED",
	}); err != nil {
		return nil, fmt.Errorf("context handoff successor is running but completion journal failed; recovery required: %w", err)
	}

	events.DefaultBus().Publish(newContextHandoffCompletedEvent(lineageID, source, *newSession, cp.CheckpointID))

	reservation.complete()
	return newSession, nil
}

// contextHandoffSourceState reports process reality after a failed stop.
func contextHandoffSourceState(source registry.RuntimeSession) registry.RuntimeState {
	if source.PID <= 0 {
		return registry.StateStale
	}
	if registry.IsProcessAlive(source.PID) {
		return source.State
	}
	return registry.StateStopped
}

func newContextHandoffCompletedEvent(lineageID string, source, target registry.RuntimeSession, checkpointID string) events.Event {
	return events.NewEventWithCorrelation(
		lineageID,
		target.RuntimeID,
		target.ProviderID,
		target.ProfileID,
		events.EventHandoffCompleted,
		fmt.Sprintf("Context handoff completed from %s to %s", source.RuntimeID, target.RuntimeID),
		map[string]any{"source_id": source.RuntimeID, "target_id": target.RuntimeID, "checkpoint_id": checkpointID, "continuity": "CONTEXT_HANDOFF"},
	)
}

// ResolveTargetModel determines whether the source model can be safely used on the target provider.
// If both providers are identical, the model is preserved unconditionally.
// If providers differ, we test whether the target provider's driver supports model overrides
// via ApplyLaunchConfiguration dry-run. If unsupported, returns "" to fall back cleanly to target default.
func ResolveTargetModel(sourceModel, sourceProvider, targetProvider string) string {
	sourceModel = strings.TrimSpace(sourceModel)
	if sourceModel == "" {
		return ""
	}
	if strings.EqualFold(sourceProvider, targetProvider) {
		return sourceModel
	}
	if _, err := driver.ApplyLaunchConfiguration(targetProvider, sourceModel, nil, nil); err != nil {
		return ""
	}
	return sourceModel
}
