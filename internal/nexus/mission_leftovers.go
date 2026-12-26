package nexus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	leftoverMissionReason        = "left from before missions were turned on; resume it to continue"
	missionFeatureDisabledReason = "missions were turned off in Settings"
)

// holdLeftoverMissions checks durable work once before first-time default-on
// recovery. Existing work is held for the user to choose; pending schedules
// stay intact and require an explicit confirmation before the scheduler starts.
func (n *Nexus) holdLeftoverMissions(ctx context.Context) bool {
	saved, err := readFeatureSettings()
	if enabled, source := resolveFeature(FeatureMissions, saved, err); !enabled || source != FeatureFromDefault {
		return true
	}
	r := n.Runner()
	return holdLeftoverMissionsSafely(ctx, missionLeftoverOps{
		hold:        holdMissionsForConfirmation,
		releaseHold: releaseMissionsStartupHold,
		listRuns:    r.ListRuns,
		pauseRun: func(ctx context.Context, runID, reason string) error {
			_, err := r.PauseRunForSafety(ctx, runID, reason)
			return err
		},
		listSchedules: func() ([]store.MissionSchedule, error) {
			st, err := n.OpenProject()
			if err != nil {
				return nil, err
			}
			return st.ListMissionSchedules("")
		},
	})
}

type missionLeftoverOps struct {
	hold          func() (bool, error)
	releaseHold   func() (bool, error)
	listRuns      func(context.Context) ([]*runner.MissionRun, error)
	pauseRun      func(context.Context, string, string) error
	listSchedules func() ([]store.MissionSchedule, error)
}

func holdLeftoverMissionsSafely(ctx context.Context, ops missionLeftoverOps) bool {
	// Close the admission gate before inspecting old work. Any failure below
	// leaves it closed, so startup cannot recover or schedule work by accident.
	held, err := ops.hold()
	if err != nil {
		slog.Warn("leftover missions could not be held", "error", err)
		return false
	}
	if !held {
		// Another process or an environment override changed the setting after
		// the initial check. Do not overwrite that choice or pause its work.
		return true
	}
	runs, err := ops.listRuns(ctx)
	if err != nil {
		slog.Warn("leftover missions could not be checked", "error", err)
		return false
	}
	safe := true
	leftoverWork := false
	for _, run := range runs {
		if run == nil || runner.IsTerminalState(run.State) || run.State == runner.StatePaused || run.State == runner.StateBlockedNeedsUser {
			continue
		}
		leftoverWork = true
		if err := ops.pauseRun(ctx, run.ID, leftoverMissionReason); err != nil {
			slog.Warn("leftover mission could not be paused", "run", run.ID, "error", err)
			safe = false
		}
	}
	schedules, err := ops.listSchedules()
	if err != nil {
		slog.Warn("leftover schedules could not be checked", "error", err)
		return false
	}
	for _, schedule := range schedules {
		if schedule.Status == store.SchedulePending {
			leftoverWork = true
		}
	}
	if !safe {
		return false
	}
	if leftoverWork {
		// Preserve pending schedules and leave admission closed. The settings UI
		// asks for confirmation before enabling Missions can dispatch them.
		return false
	}
	if _, err := ops.releaseHold(); err != nil {
		slog.Warn("missions setting could not be saved", "error", err)
		return false
	}
	return true
}

// PauseActiveMissionRuns closes existing execution after the feature gate has
// been saved off. It attempts every active run and reports all failures.
func (n *Nexus) PauseActiveMissionRuns(ctx context.Context) error {
	runs, err := n.Runner().ListRuns(ctx)
	if err != nil {
		return err
	}
	var pauseErrors []error
	var errorsMu sync.Mutex
	var workers sync.WaitGroup
	semaphore := make(chan struct{}, 4)
	var cancelErr error

pauseRuns:
	for _, run := range runs {
		if run == nil || runner.IsTerminalState(run.State) || run.State == runner.StatePaused {
			continue
		}
		owner, ownerErr := runner.CanonicalExecutionOwner(run.ExecutionOwner)
		if ownerErr != nil {
			errorsMu.Lock()
			pauseErrors = append(pauseErrors, fmt.Errorf("cannot determine owner for Mission run %s: %w", run.ID, ownerErr))
			errorsMu.Unlock()
			continue
		}
		if owner != runner.ExecutionOwnerNexus {
			slog.Info("Nexus feature-off pause skipped externally owned Mission", "run", run.ID, "owner", owner)
			continue
		}
		runID := run.ID
		select {
		case semaphore <- struct{}{}:
		case <-ctx.Done():
			cancelErr = ctx.Err()
			break pauseRuns
		}
		workers.Add(1)
		go func() {
			defer workers.Done()
			defer func() { <-semaphore }()
			paused, err := n.PauseMissionRun(ctx, runID, missionFeatureDisabledReason)
			if err != nil {
				latest, readErr := n.Runner().GetRun(ctx, runID)
				if readErr == nil && latest != nil && runner.IsTerminalState(latest.State) {
					if stopErr := n.confirmMissionRunRuntimesStopped(ctx, runID); stopErr == nil {
						return
					} else {
						err = errors.Join(err, stopErr)
					}
				}
				errorsMu.Lock()
				pauseErrors = append(pauseErrors, err)
				errorsMu.Unlock()
				return
			}
			if paused != nil && paused.State == runner.StatePaused && paused.PausedReason == missionFeatureDisabledReason {
				n.publishMissionPause(paused, missionFeatureDisabledReason)
			}
		}()
	}
	workers.Wait()
	errorsMu.Lock()
	defer errorsMu.Unlock()
	return errors.Join(append(pauseErrors, cancelErr)...)
}

func (n *Nexus) publishMissionPause(run *runner.MissionRun, reason string) {
	if run == nil || run.State != runner.StatePaused {
		return
	}
	runtimeID, provider, profile, agentID := "", "", "", ""
	if run.CurrentPkgIndex >= 0 && run.CurrentPkgIndex < len(run.PackageRuns) {
		pkg := run.PackageRuns[run.CurrentPkgIndex]
		runtimeID, provider, profile, agentID = pkg.AssignedRuntime, pkg.Provider, pkg.Profile, pkg.AssignedAgent
	}
	eventData := map[string]any{"reason": reason, "run_id": run.ID}
	if run.ProjectID != "" {
		eventData["project_id"] = run.ProjectID
	}
	if agentID != "" {
		eventData["agent_id"] = agentID
	}
	summary := "Mission paused"
	if reason == missionFeatureDisabledReason {
		summary = "Mission paused because Missions were turned off"
	}
	events.DefaultBus().Publish(events.NewEventWithCorrelation(
		run.ID, runtimeID, provider, profile, events.EventMissionPaused, summary, eventData,
	))
	if n.st != nil {
		if err := NewMissionNotificationService(n.st, nil).ObserveRun(run); err != nil {
			slog.Warn("Mission pause notification observation deferred", "run", run.ID, "error", security.Redact(err.Error()))
		}
	}
}

// MissionWorkNeedsConfirmation reports durable Mission work that could resume
// or consume provider quota after the feature is enabled again.
func (n *Nexus) MissionWorkNeedsConfirmation(ctx context.Context) (bool, error) {
	if AdvancedFeatureSnapshot().MissionsHeld {
		return true, nil
	}
	runs, err := n.Runner().ListRuns(ctx)
	if err != nil {
		return false, err
	}
	for _, run := range runs {
		if run == nil || runner.IsTerminalState(run.State) || run.State == runner.StateBlockedNeedsUser {
			continue
		}
		if run.State != runner.StatePaused || run.PausedReason == leftoverMissionReason || run.PausedReason == missionFeatureDisabledReason {
			return true, nil
		}
	}
	schedules, err := n.ListMissionSchedules(ctx, "")
	if err != nil {
		return false, err
	}
	for _, schedule := range schedules {
		if schedule.Status == store.SchedulePending {
			return true, nil
		}
	}
	return false, nil
}
