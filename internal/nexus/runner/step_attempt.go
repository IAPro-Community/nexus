package runner

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

const (
	// ReasonPausedDuringStep is a pause that interrupted a working Agent.
	ReasonPausedDuringStep = "PAUSED_DURING_STEP"
	// ReasonNoChangesProduced is an implementation step that changed no file.
	ReasonNoChangesProduced = "NO_CHANGES_PRODUCED"

	implementedEvidence       = "WORKUNIT_IMPLEMENTED"
	interruptedAttemptContext = "The previous attempt at this step was interrupted. Inspect what is already in the workspace before continuing and do not repeat external actions that were already done."
)

// uncertainAttemptOptions are the two honest answers about an attempt whose end
// was not observed: it does not count, or the person knows it finished.
func uncertainAttemptOptions(packageID string) []InterventionOption {
	return []InterventionOption{
		{ID: "redo-step", Operation: InterventionRedoStep, Label: "Redo this step", PackageID: packageID},
		{ID: "confirm-external-completion", Operation: InterventionConfirmExternalOutcome, Label: "Confirm external completion", PackageID: packageID},
	}
}

// UpgradeIntervention gives a question left open by an earlier version, which only
// knew how to continue, the answer that redoes the step.
func UpgradeIntervention(run *MissionRun) {
	if run == nil || run.State != StateBlockedNeedsUser || run.NeedsHuman == nil || run.NeedsHuman.Resolved {
		return
	}
	options := run.NeedsHuman.Options
	if len(options) != 1 || options[0].Operation != InterventionConfirmExternalOutcome {
		return
	}
	pkg := packageForIntervention(run, options[0])
	if pkg == nil || pkg.ReviewReplayProhibited || (pkg.DispatchState != DispatchFailed && pkg.DispatchState != DispatchUnknownExternalOutcome) {
		return
	}
	run.NeedsHuman.Options = uncertainAttemptOptions(pkg.PackageID)
}

func noChangesOptions(packageID string) []InterventionOption {
	return []InterventionOption{
		{ID: "redo-step", Operation: InterventionRedoStep, Label: "Redo this step", PackageID: packageID},
		{ID: "accept-no-changes", Operation: InterventionAcceptNoChanges, Label: "Accept without changes", PackageID: packageID},
	}
}

// implementedNothing reports an implementation step that left its workspace as
// it found it. Passing checks prove nothing then: they already passed before.
// Without an observed starting point, or when Git cannot be read, it answers
// false, as nothing is known.
func implementedNothing(ctx context.Context, run *MissionRun, pkg *PackageRun) bool {
	if pkg.NoChangesAccepted || pkg.ContextCapsule == nil || strings.TrimSpace(pkg.ContextCapsule.Head) == "" {
		return false
	}
	if !mustImplement(pkg) || doneAhead(run, pkg) {
		return false
	}
	head := gitText(ctx, pkg.Workspace, "rev-parse", "HEAD")
	if head == "" || head != pkg.ContextCapsule.Head {
		return false
	}
	if _, err := readMutationPaths(ctx, pkg.Workspace); err != nil {
		return false
	}
	after := workspaceMutationSnapshot(ctx, pkg.Workspace)
	if ctx.Err() != nil {
		return false
	}
	return len(changedSinceSnapshot(pkg.ContextCapsule.BaselineWorkspaceSnapshot, after)) == 0
}

// doneAhead reports that the step found its work already in place: a step of this
// run that was not meant to implement, such as the architecture one, delivered it.
func doneAhead(run *MissionRun, pkg *PackageRun) bool {
	return slices.ContainsFunc(run.PackageRuns, func(other PackageRun) bool {
		if other.PackageID == pkg.PackageID || other.State != StateVerified || mustImplement(&other) || other.WorkReceipt == nil {
			return false
		}
		return slices.ContainsFunc(other.WorkReceipt.ChangedFiles, func(file string) bool {
			_, here := pkg.ContextCapsule.BaselineWorkspaceSnapshot[file]
			return here
		})
	})
}

// mustImplement is true for steps whose purpose is to change files. Plans made by
// hand or by Composer carry only the role.
func mustImplement(pkg *PackageRun) bool {
	if slices.Contains(pkg.RequiredEvidence, implementedEvidence) {
		return true
	}
	kind := strings.TrimSpace(pkg.PhaseType)
	return strings.EqualFold(kind, phaseImplementation) || (kind == "" && strings.EqualFold(strings.TrimSpace(pkg.Role), "implementer"))
}

// redoStep discards the record of the attempt, never the files: an Agent made
// for the run is replaced by a new one with a clean workspace, and a chosen
// Agent continues in its own.
func redoStep(pkg *PackageRun) error {
	unresolved := pkg.DispatchState == DispatchUnknownExternalOutcome || pkg.DispatchState == DispatchIntent || (pkg.DispatchState == DispatchFailed && pkg.ReplayProhibited)
	empty := pkg.State == StateTesting && pkg.DispatchState == DispatchCompleted
	if pkg.State == StateVerified || (!unresolved && !empty) {
		return fmt.Errorf("%w: package %s has no attempt to redo", ErrInterventionPolicyDenied, pkg.PackageID)
	}
	resetDispatch(pkg)
	pkg.ReplayProhibited = false
	pkg.NoChangesAccepted = false
	pkg.PromptVersionID = ""
	pkg.CompiledPrompt = ""
	pkg.ContextRefreshRequired = true
	dropReceipt(pkg)
	pkg.FinishedAt = nil
	pkg.ErrorMessage = ""
	pkg.FailureKind = model.FailureNone
	pkg.ResultSummary = ""
	pkg.Attempt++
	pkg.State = StateAllocating
	if strings.EqualFold(strings.TrimSpace(pkg.AssignmentStrategy), "EXISTING") {
		pkg.RemediationContext = interruptedAttemptContext
		return nil
	}
	if strings.EqualFold(strings.TrimSpace(pkg.AssignmentStrategy), "AUTO") {
		pkg.AssignmentStrategy = "CREATE"
	}
	return nil
}

// ExplainPausedStep replaces the technical reason of a stop that the person
// asked for. The step still needs an answer, because it may have acted outside
// the workspace before it was interrupted.
func ExplainPausedStep(run *MissionRun, reason string) {
	if run == nil || run.State != StateBlockedNeedsUser || run.NeedsHuman == nil || run.NeedsHuman.Resolved {
		return
	}
	pkg := packageForIntervention(run, InterventionOption{})
	if pkg == nil || (pkg.DispatchState != DispatchUnknownExternalOutcome && pkg.DispatchState != DispatchFailed && pkg.DispatchState != DispatchIntent) {
		return
	}
	run.PausedReason = reason
	run.NeedsHuman.ReasonCode = ReasonPausedDuringStep
	run.NeedsHuman.Summary = "The run was paused while this step was working."
	run.NeedsHuman.Question = "Redo the interrupted step, or continue because it had already finished?"
	run.NeedsHuman.RecommendedActions = nil
	pkg.ErrorMessage = run.NeedsHuman.Summary
	pkg.FailureKind = model.FailureNone
}

func interventionReason(run *MissionRun) string {
	if run.NeedsHuman == nil {
		return ""
	}
	return run.NeedsHuman.ReasonCode
}
