package runner

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const defaultStallTimeout = 15 * time.Minute

var inFlightWatchStates = map[State]struct{}{
	StateAllocating:  {},
	StateExecuting:   {},
	StateCompiling:   {},
	StateTesting:     {},
	StateReviewing:   {},
	StateVerifying:   {},
	StateRemediating: {},
}

var errStallWatchdogDeadline = errors.New("mission stall watchdog deadline reached")

func StallTimeout(contract AutonomyContract) time.Duration {
	if contract.StallTimeoutSeconds < 0 {
		return 0
	}
	if contract.StallTimeoutSeconds == 0 {
		return defaultStallTimeout
	}
	return time.Duration(contract.StallTimeoutSeconds) * time.Second
}

func progressAnchor(run *MissionRun) time.Time {
	if run == nil {
		return time.Time{}
	}
	anchor := run.LastProgressAt
	if anchor.IsZero() {
		anchor = run.StartedAt
	}
	if run.NeedsHuman != nil && run.NeedsHuman.Resolved && run.NeedsHuman.ResolvedAt != nil && run.NeedsHuman.ResolvedAt.After(anchor) {
		anchor = *run.NeedsHuman.ResolvedAt
	}
	if run.ResumeRequest != nil {
		if run.ResumeRequest.StartedAt != nil && !run.ResumeRequest.StartedAt.IsZero() && run.ResumeRequest.StartedAt.After(anchor) {
			anchor = *run.ResumeRequest.StartedAt
		} else if !run.ResumeRequest.RequestedAt.IsZero() && run.ResumeRequest.RequestedAt.After(anchor) {
			anchor = run.ResumeRequest.RequestedAt
		}
	}
	return anchor
}

func runIsInFlight(run *MissionRun) bool {
	if run == nil {
		return false
	}
	if _, ok := inFlightWatchStates[run.State]; ok {
		return true
	}
	for i := range run.PackageRuns {
		if _, ok := inFlightWatchStates[run.PackageRuns[i].State]; ok {
			return true
		}
	}
	return false
}

// ApplyProgressWatchdog fails closed when an in-flight Mission has produced
// no durable progress within StallTimeout. Heartbeats and UpdatedAt are not
// progress. Uncertain external outcomes are reconciled before callers use this
// helper to mark a run FAILED_NO_PROGRESS.
func ApplyProgressWatchdog(run *MissionRun, now time.Time) bool {
	if run == nil || isTerminalRunState(run.State) || run.State == StatePaused || run.State == StateBlockedNeedsUser {
		return false
	}
	timeout := StallTimeout(run.Contract)
	if timeout <= 0 {
		return false
	}
	if !runIsInFlight(run) {
		return false
	}
	anchor := progressAnchor(run)
	if anchor.IsZero() {
		anchor = now
		run.LastProgressAt = now
		return false
	}
	if !progressWatchdogExpired(run, now) {
		return false
	}
	return failMissionForStall(run, now)
}

func progressWatchdogExpired(run *MissionRun, now time.Time) bool {
	if run == nil || isTerminalRunState(run.State) || run.State == StatePaused || run.State == StateBlockedNeedsUser || !runIsInFlight(run) {
		return false
	}
	timeout := StallTimeout(run.Contract)
	if timeout <= 0 {
		return false
	}
	anchor := progressAnchor(run)
	return !anchor.IsZero() && now.Sub(anchor) >= timeout
}

func failMissionForStall(run *MissionRun, now time.Time) bool {
	if run == nil || isTerminalRunState(run.State) || run.State == StatePaused || run.State == StateBlockedNeedsUser || !runIsInFlight(run) {
		return false
	}
	run.State = StateFailedNoProgress
	run.PausedReason = "watchdog: no durable progress within stall timeout"
	run.UpdatedAt = now
	for i := range run.PackageRuns {
		if _, ok := inFlightWatchStates[run.PackageRuns[i].State]; ok {
			run.PackageRuns[i].State = StateFailed
			run.PackageRuns[i].ErrorMessage = run.PausedReason
			run.PackageRuns[i].FinishedAt = &now
		}
	}
	return true
}

// armStallWatchdog cancels the in-flight operation context when the stall
// deadline elapses during a blocked provider/allocate/verify call — not only
// on the next ExecuteNextStep entry.
func armStallWatchdog(parent context.Context, run *MissionRun) (context.Context, context.CancelFunc) {
	timeout := StallTimeout(run.Contract)
	if timeout <= 0 || parent == nil {
		return parent, func() {}
	}
	anchor := progressAnchor(run)
	if anchor.IsZero() {
		anchor = time.Now().UTC()
	}
	deadline := anchor.Add(timeout)
	ctx, cancelCause := context.WithCancelCause(parent)
	cancel := func() { cancelCause(context.Canceled) }
	go func() {
		delay := time.Until(deadline)
		if delay < 0 {
			delay = 0
		}
		timer := time.NewTimer(delay)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			cancelCause(errStallWatchdogDeadline)
		}
	}()
	return ctx, cancel
}

func (r *MissionRunner) finalizeStallIfNeeded(ctx context.Context, run *MissionRun, err error) (bool, error) {
	if err == nil || run == nil {
		return false, nil
	}
	deadlineReached := errors.Is(err, errStallWatchdogDeadline)
	if !deadlineReached && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		return false, nil
	}
	now := time.Now().UTC()
	if deadlineReached && r.blockStalledUncertainDispatch(run, now) {
		if saveErr := r.persistStepTransition(ctx, run); saveErr != nil {
			return true, saveErr
		}
		return true, stallInterventionError(run)
	}
	stalled := false
	if deadlineReached {
		stalled = failMissionForStall(run, now)
	} else {
		stalled = ApplyProgressWatchdog(run, now)
	}
	if !stalled {
		// Context canceled for another reason (lease loss / package timeout).
		return false, nil
	}
	if saveErr := r.persistStepTransition(ctx, run); saveErr != nil {
		return true, saveErr
	}
	return true, fmt.Errorf("mission stalled: no durable progress within stall timeout")
}

func stallInterventionError(run *MissionRun) error {
	if run != nil && run.NeedsHuman != nil {
		switch run.NeedsHuman.ReasonCode {
		case "REVIEW_OUTCOME_UNKNOWN":
			return errors.Join(fmt.Errorf("mission stalled with an unresolved reviewer outcome; human reconciliation is required"), ErrReviewOutcomeUnknown)
		case "COMPLETED_DISPATCH_STALLED":
			return fmt.Errorf("mission stalled after a completed provider dispatch; verify the existing work without replay")
		}
	}
	return errors.Join(fmt.Errorf("mission stalled with an unresolved external outcome; human reconciliation is required"), ErrDispatchOutcomeUnknown)
}

func (r *MissionRunner) blockStalledUncertainDispatch(run *MissionRun, now time.Time) bool {
	for i := range run.PackageRuns {
		pkg := &run.PackageRuns[i]
		if _, inFlight := inFlightWatchStates[pkg.State]; !inFlight {
			continue
		}
		reasonCode := ""
		if pkg.ReviewDispatchState == DispatchIntent || pkg.ReviewDispatchState == DispatchUnknownExternalOutcome {
			if pkg.ReviewDispatchState == DispatchIntent {
				pkg.ReviewDispatchState = DispatchUnknownExternalOutcome
			}
			pkg.ReviewReplayProhibited = true
			reasonCode = "REVIEW_OUTCOME_UNKNOWN"
		} else {
			if pkg.DispatchState == DispatchIntent || (pkg.DispatchState == DispatchCompleted && (strings.TrimSpace(pkg.DispatchID) == "" || strings.TrimSpace(pkg.AssignedRuntime) == "")) {
				pkg.DispatchState = DispatchUnknownExternalOutcome
				pkg.ReplayProhibited = true
			}
			if pkg.ReplayProhibited && pkg.DispatchState != DispatchCompleted && pkg.DispatchState != DispatchFailed && pkg.DispatchState != DispatchIntent && pkg.DispatchState != DispatchUnknownExternalOutcome {
				pkg.DispatchState = DispatchUnknownExternalOutcome
			}
			if pkg.DispatchState == DispatchCompleted && pkg.ReplayProhibited {
				reasonCode = "COMPLETED_DISPATCH_STALLED"
			} else if pkg.ReplayProhibited || pkg.DispatchState == DispatchUnknownExternalOutcome || (pkg.DispatchState == DispatchFailed && pkg.ReplayProhibited) {
				reasonCode = "DISPATCH_OUTCOME_UNKNOWN"
			}
		}
		if reasonCode == "" {
			continue
		}
		message := fmt.Sprintf("watchdog stopped package %s while its external outcome was unresolved; automatic replay is prohibited", pkg.PackageID)
		if reasonCode == "COMPLETED_DISPATCH_STALLED" {
			message = fmt.Sprintf("watchdog stopped package %s after its provider dispatch completed; verify the existing work without replay", pkg.PackageID)
		}
		pkg.ErrorMessage = message
		r.blockNeedsHumanIfNone(run, pkg, reasonCode, message,
			"Inspect the provider runtime and workspace, then reconcile the result before continuing.",
			[]string{"Inspect provider runtime and workspace", "Confirm or verify the completed work without replay"})
		run.PausedReason = "watchdog: external outcome requires human reconciliation"
		if reasonCode == "COMPLETED_DISPATCH_STALLED" {
			run.PausedReason = "watchdog: completed provider work requires verification without replay"
		}
		run.UpdatedAt = now
		return true
	}
	return false
}

func watchdogOperationError(operationCtx context.Context, err error) error {
	if err == nil || !errors.Is(context.Cause(operationCtx), errStallWatchdogDeadline) {
		return err
	}
	return errors.Join(err, errStallWatchdogDeadline)
}

func progressFingerprint(run *MissionRun) string {
	if run == nil {
		return ""
	}
	buf := string(run.State)
	for i := range run.PackageRuns {
		pkg := &run.PackageRuns[i]
		buf += "|" + pkg.PackageID + ":" + string(pkg.State) + ":" + string(pkg.DispatchState)
		buf += ":" + pkg.StrategyVariant
		if pkg.WorkReceipt != nil {
			buf += ":receipt"
		}
		buf += ":" + strconv.Itoa(pkg.NoProgressCount) + ":" + strconv.Itoa(len(pkg.Verifications))
	}
	if run.NeedsHuman != nil {
		buf += ":h" + run.NeedsHuman.ID
	}
	return buf
}
