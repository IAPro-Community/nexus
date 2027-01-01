package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	ScheduleAt                   = "AT"
	ScheduleAfterRun             = "AFTER_RUN"
	ScheduleWhenResources        = "WHEN_RESOURCES"
	staleMissionScheduleClaimAge = 30 * time.Minute
)

type missionSchedulePayload struct {
	AgentID               string                  `json:"agent_id,omitempty"`
	PlanRevision          int                     `json:"plan_revision"`
	Contract              runner.AutonomyContract `json:"contract"`
	CostConfirmationToken string                  `json:"cost_confirmation_token,omitempty"`
}

func (n *Nexus) ScheduleMission(ctx context.Context, planID string, args ...interface{}) (*store.MissionSchedule, error) {
	var approved int
	var mode string
	var scheduledFor *time.Time
	var afterRunID, agentID string
	var contract runner.AutonomyContract
	if len(args) == 6 {
		approved, _ = args[0].(int)
		mode, _ = args[1].(string)
		scheduledFor, _ = args[2].(*time.Time)
		afterRunID, _ = args[3].(string)
		agentID, _ = args[4].(string)
		contract, _ = args[5].(runner.AutonomyContract)
	} else if len(args) == 5 {
		mode, _ = args[0].(string)
		scheduledFor, _ = args[1].(*time.Time)
		afterRunID, _ = args[2].(string)
		agentID, _ = args[3].(string)
		contract, _ = args[4].(runner.AutonomyContract)
	} else {
		return nil, fmt.Errorf("invalid schedule arguments")
	}
	return n.ScheduleMissionWithOptions(ctx, planID, approved, mode, scheduledFor, afterRunID, agentID, contract, MissionAdmissionOptions{})
}

// ScheduleMissionWithOptions is the typed product boundary for durable Mission
// scheduling. The legacy variadic facade remains for CLI/domain compatibility,
// while UI/API callers can bind an exact revision and budget confirmation.
func (n *Nexus) ScheduleMissionWithOptions(ctx context.Context, planID string, approved int, mode string, scheduledFor *time.Time, afterRunID, agentID string, contract runner.AutonomyContract, options MissionAdmissionOptions) (*store.MissionSchedule, error) {
	if err := RequireAdvancedFeature(FeatureMissions); err != nil {
		return nil, err
	}
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	plan, err := st.GetWorkPlan(planID)
	if err != nil {
		return nil, err
	}
	mode = strings.ToUpper(strings.TrimSpace(mode))
	switch mode {
	case ScheduleAt:
		if scheduledFor == nil {
			return nil, fmt.Errorf("scheduled_for is required for AT schedule")
		}
		t := scheduledFor.UTC()
		scheduledFor = &t
	case ScheduleAfterRun:
		if strings.TrimSpace(afterRunID) == "" {
			return nil, fmt.Errorf("after_run_id is required for AFTER_RUN schedule")
		}
		if _, err := n.Runner().GetRun(ctx, afterRunID); err != nil {
			return nil, fmt.Errorf("dependency mission run not found: %w", err)
		}
	case ScheduleWhenResources:
	default:
		return nil, fmt.Errorf("unsupported schedule mode %q", mode)
	}
	if approved == 0 {
		approved = plan.CurrentRevision
	}
	if _, _, err := loadWorkPlanRevision(st, plan.ID, approved); err != nil {
		return nil, fmt.Errorf("approved schedule revision %d is unavailable: %w", approved, err)
	}
	payload, err := json.Marshal(missionSchedulePayload{
		AgentID:               agentID,
		PlanRevision:          approved,
		Contract:              normalizeAutonomyContract(contract, ""),
		CostConfirmationToken: strings.TrimSpace(options.CostConfirmationToken),
	})
	if err != nil {
		return nil, err
	}
	return st.CreateMissionSchedule(store.MissionSchedule{
		PlanID: plan.ID, ProjectID: plan.ProjectID, Mode: mode, ScheduledFor: scheduledFor,
		AfterRunID: afterRunID, ContractJSON: string(payload),
	})
}

func (n *Nexus) ListMissionSchedules(ctx context.Context, projectID string) ([]store.MissionSchedule, error) {
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	return st.ListMissionSchedules(projectID)
}

func (n *Nexus) CancelMissionSchedule(ctx context.Context, id string) error {
	st, err := n.OpenProject()
	if err != nil {
		return err
	}
	return st.CancelPendingMissionSchedule(ctx, id)
}

func (n *Nexus) StartScheduleLoop() {
	if !AdvancedFeatureEnabled(FeatureMissions) {
		return
	}
	n.startMissionScheduleLoop(n.processMissionSchedules)
}

func (n *Nexus) startMissionScheduleLoop(process func(context.Context) error) {
	n.schedulerMu.Lock()
	if n.schedulerStarted || n.schedulerStopped {
		n.schedulerMu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	n.schedulerStarted = true
	n.scheduleCancel = cancel
	n.scheduleDone = done
	n.schedulerMu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			if err := process(ctx); err != nil && ctx.Err() == nil {
				slog.Warn("Mission scheduler pass failed", "error", security.Redact(err.Error()))
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
}

func (n *Nexus) stopMissionScheduleLoop(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	n.schedulerMu.Lock()
	n.schedulerStopped = true
	cancel, done := n.scheduleCancel, n.scheduleDone
	if cancel != nil {
		cancel()
		n.scheduleCancel = nil
	}
	n.schedulerMu.Unlock()
	if done == nil {
		return nil
	}
	select {
	case <-done:
		return nil
	default:
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (n *Nexus) startScheduledMissionRun(ctx context.Context, planID string, revision int, agentID string, contract runner.AutonomyContract, options MissionAdmissionOptions) (*runner.MissionRun, error) {
	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	frozen, _, err := loadWorkPlanRevision(st, planID, revision)
	if err != nil {
		return nil, fmt.Errorf("load scheduled plan revision: %w", err)
	}
	// Checked again when the run is created; here it gives the real reason before
	// the resources that the active run is using refuse the schedule.
	if err := requireNoActiveMissionRun(st, planID); err != nil {
		return nil, err
	}
	accounts, resourceErr := n.ListResourcesContext(ctx)
	preview, err := n.previewPlanExecutionWithContract(ctx, st, frozen, accounts, resourceErr, contract, true)
	if err != nil {
		return nil, fmt.Errorf("refresh scheduled execution preview: %w", err)
	}
	if err := validateApprovedExecutionPreview(preview, planID, revision); err != nil {
		return nil, err
	}
	preflight := &FlowPreflightReport{
		PlanID:      planID,
		Revision:    revision,
		Ready:       true,
		Strict:      true,
		GeneratedAt: time.Now().UTC(),
		Checks:      []FlowPreflightCheck{},
	}
	preflight, err = n.strictAdmissionForPlan(ctx, *frozen, preflight, true)
	if err != nil {
		return nil, fmt.Errorf("run strict preflight for scheduled mission: %w", err)
	}
	if !preflight.Ready {
		return nil, fmt.Errorf("scheduled mission blocked by strict preflight")
	}
	if err := validateCostBudgetAdmission(ctx, st, frozen, options.CostConfirmationToken); err != nil {
		return nil, err
	}
	return n.startMissionRunAtRevisionWithAdmission(ctx, frozen, revision, agentID, contract, true, true, preflight, preview)
}

func (n *Nexus) processMissionSchedules(ctx context.Context) error {
	return n.processMissionSchedulesAt(ctx, time.Now().UTC())
}

func (n *Nexus) processMissionSchedulesAt(ctx context.Context, now time.Time) error {
	if !AdvancedFeatureEnabled(FeatureMissions) {
		return nil
	}
	st, err := n.OpenProject()
	if err != nil {
		return err
	}
	failedClaims, err := st.FailStaleUnboundMissionScheduleClaims(now.Add(-staleMissionScheduleClaimAge))
	if err != nil {
		return fmt.Errorf("reconcile stale Mission schedule claims: %w", err)
	}
	if failedClaims > 0 {
		slog.Warn("stale unbound Mission schedule claims require manual reconciliation", "count", failedClaims)
	}
	all, err := st.ListMissionSchedules("")
	if err != nil {
		return err
	}
	for _, schedule := range all {
		if schedule.Status == store.SchedulePending && schedule.Mode == ScheduleAfterRun && schedule.AfterRunID != "" {
			dependency, depErr := n.Runner().GetRun(ctx, schedule.AfterRunID)
			if depErr == nil && runner.IsTerminalState(dependency.State) && dependency.State != runner.StateCompletedVerified {
				_ = st.FailMissionSchedule(schedule.ID, fmt.Sprintf("dependency mission %s ended in %s", dependency.ID, dependency.State))
				continue
			}
		}
		if schedule.Status != store.ScheduleRunning || schedule.RunID == "" {
			continue
		}
		run, getErr := n.Runner().GetRun(ctx, schedule.RunID)
		if getErr != nil {
			continue
		}
		if run.State == runner.StateCompletedVerified {
			_ = st.UpdateMissionScheduleStatus(schedule.ID, store.ScheduleCompleted)
		} else if runner.IsTerminalState(run.State) {
			reason := fmt.Sprintf("mission run %s ended in %s", run.ID, run.State)
			if strings.TrimSpace(run.PausedReason) != "" {
				reason += ": " + run.PausedReason
			}
			_ = st.FailMissionSchedule(schedule.ID, security.Redact(reason))
		}
	}

	ready, err := st.ListReadyMissionSchedules(now)
	if err != nil {
		return err
	}
	for _, schedule := range ready {
		if !AdvancedFeatureEnabled(FeatureMissions) {
			return nil
		}
		var payload missionSchedulePayload
		if err := json.Unmarshal([]byte(schedule.ContractJSON), &payload); err != nil {
			_ = st.FailMissionSchedule(schedule.ID, "invalid persisted schedule payload")
			continue
		}
		if schedule.Mode == ScheduleWhenResources && !n.hasAutonomousResource(payload.Contract) {
			continue
		}
		if !AdvancedFeatureEnabled(FeatureMissions) {
			return nil
		}
		claimed, claimErr := st.ClaimMissionSchedule(schedule.ID)
		if claimErr != nil {
			return claimErr
		}
		if !claimed {
			// Another scheduler worker won the atomic claim after the ready list
			// was read. It owns responsibility for creating this run.
			continue
		}
		run, held, startErr := startClaimedMissionSchedule(ctx, st, schedule, func() (*runner.MissionRun, error) {
			return n.startScheduledMissionRun(ctx, schedule.PlanID, payload.PlanRevision, payload.AgentID, payload.Contract, MissionAdmissionOptions{CostConfirmationToken: payload.CostConfirmationToken})
		})
		if held {
			return startErr
		}
		if startErr != nil {
			if run != nil {
				if bindErr := st.BindMissionScheduleRun(schedule.ID, run.ID); bindErr != nil {
					_, _ = n.CancelMissionRun(ctx, run.ID, "schedule binding failed")
					_ = st.FailMissionSchedule(schedule.ID, security.Redact("schedule binding failed: "+bindErr.Error()))
					continue
				}
				slog.Warn("scheduled Mission was persisted but worker admission failed", "schedule", schedule.ID, "run", run.ID, "error", security.Redact(startErr.Error()))
				continue
			}
			// WHEN_RESOURCES waits without claiming while no autonomous resource is
			// available. After a schedule is atomically claimed, admission failures
			// are durable failures: silently returning to PENDING can loop forever
			// on stale budget/policy/plan errors every scheduler tick.
			_ = st.FailMissionSchedule(schedule.ID, security.Redact(startErr.Error()))
			continue
		}
		if err := st.BindMissionScheduleRun(schedule.ID, run.ID); err != nil {
			_, _ = n.CancelMissionRun(ctx, run.ID, "schedule binding failed")
			_ = st.FailMissionSchedule(schedule.ID, security.Redact("schedule binding failed: "+err.Error()))
		}
	}
	return nil
}

// startClaimedMissionSchedule preserves the claimed durable item if Missions
// was switched off while preflight or admission was in progress.
func startClaimedMissionSchedule(
	ctx context.Context,
	st *store.Store,
	schedule store.MissionSchedule,
	start func() (*runner.MissionRun, error),
) (*runner.MissionRun, bool, error) {
	release := func() error {
		_, err := st.ReleaseMissionScheduleClaim(schedule.ID)
		return err
	}
	if !AdvancedFeatureEnabled(FeatureMissions) {
		return nil, true, release()
	}
	run, err := start()
	if run != nil && strings.TrimSpace(run.ID) != "" {
		// Once the run has been durably created, bind the claim even if worker
		// handoff or shutdown was interrupted. Releasing here could dispatch the
		// same schedule again after restart.
		return run, false, err
	}
	if ctx != nil && ctx.Err() != nil {
		return nil, true, release()
	}
	if errors.Is(err, ErrAdvancedFeatureDisabled) {
		return nil, true, release()
	}
	if errors.Is(err, ErrFeatureSettingsLock) || errors.Is(err, ErrFeatureSettingsUnavailable) ||
		errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return nil, true, release()
	}
	return run, false, err
}

func (n *Nexus) hasAutonomousResource(contract runner.AutonomyContract) bool {
	accounts, err := n.ListResources()
	if err != nil {
		return false
	}
	return hasAutonomousResourceForContract(accounts, contract)
}

func hasAutonomousResourceForContract(accounts []ProviderAccount, contract runner.AutonomyContract) bool {
	if len(accounts) == 0 {
		return false
	}
	eligible, _ := filterAccountsByAutonomyIsolation(accounts, contract, false)
	if len(eligible) == 0 {
		return false
	}
	rec := RecommendResources(eligible, TaskRequirements{
		TaskKind:             "coding",
		Role:                 "implementer",
		RequiredCapabilities: []string{"headless", "submit_prompt"},
	}, PolicyBalanced)
	return rec.Recommended != nil
}
