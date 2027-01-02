package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

type fakeExecutor struct {
	mu           sync.Mutex
	allocated    int
	compiled     int
	executed     int
	reviewed     int
	reviewOK     bool
	identityKind string
}

func (f *fakeExecutor) Allocate(_ context.Context, run *MissionRun, _ *PackageRun) (AllocationResult, error) {
	f.mu.Lock()
	f.allocated++
	f.mu.Unlock()
	return AllocationResult{AgentID: "agt-real", Workspace: run.Workspace, Kind: f.identityKind}, nil
}
func (f *fakeExecutor) Compile(context.Context, *MissionRun, *PackageRun) (PromptArtifact, error) {
	f.mu.Lock()
	f.compiled++
	f.mu.Unlock()
	return PromptArtifact{VersionID: "prompt-v1", Content: "implement package"}, nil
}
func (f *fakeExecutor) Execute(context.Context, *MissionRun, *PackageRun, string) (ExecutionResult, error) {
	f.mu.Lock()
	f.executed++
	f.mu.Unlock()
	return ExecutionResult{RuntimeID: "rt-real"}, nil
}
func (f *fakeExecutor) Review(context.Context, *MissionRun, *PackageRun) (ReviewVerdict, error) {
	f.mu.Lock()
	f.reviewed++
	f.mu.Unlock()
	return ReviewVerdict{Approved: f.reviewOK, ReviewerAgentID: "agt-reviewer", Findings: []string{"review evidence"}}, nil
}

func (f *fakeExecutor) executedCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.executed
}

func durablePlan() PlanSpec {
	return PlanSpec{ID: "plan-1", ProjectID: "proj-1", Revision: 3, Packages: []PackageSpec{
		{ID: "pkg-a", PhaseID: "phase-1", Title: "A", Goal: "A", Priority: "HIGH", AcceptanceCriteria: []string{"A verified"}},
		{ID: "pkg-b", PhaseID: "phase-1", Title: "B", Goal: "B", Priority: "HIGH", Dependencies: []string{"pkg-a"}, AcceptanceCriteria: []string{"B verified"}},
	}}
}

func TestMissionRunnerRequiresRealExecutorAndRespectsDependencies(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: true, identityKind: string(ExecutionIdentityEphemeralWorker)}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}

	plan := durablePlan()
	plan.ExecutionSnapshotID = "snap_immutable"
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	if run.ExecutionSnapshotID != "snap_immutable" {
		t.Fatalf("execution snapshot binding lost: %q", run.ExecutionSnapshotID)
	}
	if run.PackageRuns[0].State != StateReady {
		t.Fatalf("root package should be ready: %s", run.PackageRuns[0].State)
	}
	if run.PackageRuns[1].State != StatePending {
		t.Fatalf("dependent package must remain pending: %s", run.PackageRuns[1].State)
	}

	for i := 0; i < 20; i++ {
		updated, done, stepErr := r.ExecuteNextStep(context.Background(), run.ID)
		if stepErr != nil {
			t.Fatalf("step %d: %v", i, stepErr)
		}
		run = updated
		if done {
			break
		}
	}
	if run.State != StateCompletedVerified {
		t.Fatalf("expected completed verified, got %s", run.State)
	}
	if exec.allocated != 2 || exec.compiled != 2 || exec.executed != 2 || exec.reviewed != 2 {
		t.Fatalf("expected real executor lifecycle for both packages, got a=%d c=%d e=%d r=%d", exec.allocated, exec.compiled, exec.executed, exec.reviewed)
	}
	if run.PackageRuns[0].AssignedRuntime != "rt-real" || run.PackageRuns[0].PromptVersionID != "prompt-v1" {
		t.Fatalf("execution evidence missing: %+v", run.PackageRuns[0])
	}
	for _, pkg := range run.PackageRuns {
		if pkg.AssignedAgentKind != string(ExecutionIdentityEphemeralWorker) {
			t.Fatalf("allocation identity kind was not preserved for %s: %+v", pkg.PackageID, pkg)
		}
	}
}

func TestMissionRunnerNeverAutoApprovesWithoutReviewerEvidence(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: false}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.MaxRetries = 1
	contract.VerificationCommands = []string{verificationSuccessCommand()}

	run, err := r.StartMissionRun(context.Background(), durablePlan(), t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 12; i++ {
		updated, _, stepErr := r.ExecuteNextStep(context.Background(), run.ID)
		if updated != nil {
			run = updated
		}
		if stepErr != nil {
			break
		}
	}
	if run.PackageRuns[0].State != StateFailed {
		t.Fatalf("review rejection must fail bounded package, got %s", run.PackageRuns[0].State)
	}
	if len(run.PackageRuns[0].Verdicts) == 0 || run.PackageRuns[0].Verdicts[0].ReviewerAgentID != "agt-reviewer" {
		t.Fatalf("expected concrete reviewer evidence, got %+v", run.PackageRuns[0].Verdicts)
	}
	for _, verdict := range run.PackageRuns[0].Verdicts {
		if verdict.ReviewerAgentID == "reviewer-auto" {
			t.Fatal("fabricated reviewer-auto is forbidden")
		}
	}
}

func TestMissionRunnerPersistsAcrossRunnerRecreation(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: true}
	r1 := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := r1.StartMissionRun(context.Background(), durablePlan(), t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r1.ExecuteNextStep(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}

	r2 := NewMissionRunner(repo, exec)
	restored, err := r2.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if restored.ID != run.ID {
		t.Fatalf("restored wrong run: %s", restored.ID)
	}
	if restored.PackageRuns[0].State == StateReady {
		t.Fatal("restored state did not persist progress")
	}
}

func TestMissionRunnerEnforcesTotalIterationBudget(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.MaxTotalIterations = 1
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := r.StartMissionRun(context.Background(), durablePlan(), t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err == nil {
		t.Fatal("expected iteration budget error")
	}
	if updated.State != StateFailedBudgetExceeded {
		t.Fatalf("expected budget failure, got %s (%v)", updated.State, err)
	}
	if got := fmt.Sprint(err); got == "" {
		t.Fatal("expected explicit error")
	}
}

func TestMissionRunnerPauseResumeAndCancelAreDurable(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := r.StartMissionRun(context.Background(), durablePlan(), t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}

	paused, err := r.PauseRun(context.Background(), run.ID, "manual takeover")
	if err != nil {
		t.Fatal(err)
	}
	if paused.State != StatePaused || paused.PausedReason != "manual takeover" {
		t.Fatalf("pause not persisted: %+v", paused)
	}
	if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err == nil {
		t.Fatal("paused run must not execute")
	}

	resumed, err := r.ResumeRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if resumed.State != StateExecuting || resumed.PausedReason != "" {
		t.Fatalf("resume not persisted: %+v", resumed)
	}

	canceled, err := r.CancelRun(context.Background(), run.ID, "user requested")
	if err != nil {
		t.Fatal(err)
	}
	if canceled.State != StateCanceledByUser || canceled.PausedReason != "user requested" {
		t.Fatalf("cancel not persisted: %+v", canceled)
	}
}

func TestMissionRunnerRunToTerminalExecutesAutonomously(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.MaxTotalIterations = 50
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := r.StartMissionRun(context.Background(), durablePlan(), t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}

	completed, err := r.RunToTerminal(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.State != StateCompletedVerified {
		t.Fatalf("expected autonomous completion, got %s", completed.State)
	}
}

func TestMissionAdmissionGateStopsSharedWorkerBeforeAnotherProviderOperation(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: true}
	worker := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := worker.StartMissionRun(context.Background(), durablePlan(), t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 10 && exec.executedCount() == 0; i++ {
		if _, _, err := worker.ExecuteNextStep(context.Background(), run.ID); err != nil {
			t.Fatalf("initial provider operation step %d: %v", i, err)
		}
	}
	if exec.executedCount() != 1 {
		t.Fatalf("expected first package to dispatch once, got %d", exec.executedCount())
	}

	// A separate process can see the shared durable run while the original
	// worker is still alive. Its feature setting must gate the next step.
	otherProcess := NewMissionRunner(repo, &fakeExecutor{reviewOK: true})
	otherProcess.SetAdmissionGate(func(context.Context) (bool, string, error) {
		return false, "missions were turned off in Settings", nil
	})
	paused, _, err := otherProcess.ExecuteNextStep(context.Background(), run.ID)
	if err == nil || paused == nil || paused.State != StatePaused {
		t.Fatalf("disabled feature must persist a pause before another step: run=%+v err=%v", paused, err)
	}
	if exec.executedCount() != 1 {
		t.Fatalf("the next provider operation ran after admission closed: dispatched=%d", exec.executedCount())
	}
	if paused.PausedReason != "missions were turned off in Settings" {
		t.Fatalf("pause reason was not persisted: %q", paused.PausedReason)
	}
}

func TestRunToTerminalReturnsAdmissionReadFailureWithoutSpinning(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, &fakeExecutor{reviewOK: true})
	run, err := r.StartMissionRun(context.Background(), durablePlan(), t.TempDir(), DefaultAutonomyContract(), "")
	if err != nil {
		t.Fatal(err)
	}
	gateCalls := 0
	r.SetAdmissionGate(func(context.Context) (bool, string, error) {
		gateCalls++
		if gateCalls == 1 {
			return false, "missions were turned off in Settings", errors.New("settings file unreadable")
		}
		return false, "missions were turned off in Settings", nil
	})
	got, err := r.RunToTerminal(context.Background(), run.ID)
	if !errors.Is(err, ErrAdmissionUnavailable) || got == nil {
		t.Fatalf("RunToTerminal should return the admission read failure: run=%+v err=%v", got, err)
	}
	if gateCalls != 1 {
		t.Fatalf("admission read failure should not be retried in a tight loop, calls=%d", gateCalls)
	}
	if got.State != StateReady && got.State != StateExecuting {
		t.Fatalf("admission read failure must leave the durable run resumable: state=%s reason=%q", got.State, got.PausedReason)
	}
}

func TestSafetyPausePreservesExistingUserPause(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, nil)
	run := &MissionRun{
		ID: "run-user-paused", State: StatePaused, PausedReason: "Paused from Missions by user",
		Contract: DefaultAutonomyContract(), StartedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}

	paused, err := r.PauseRunForSafety(context.Background(), run.ID, "missions were turned off in Settings")
	if err != nil {
		t.Fatal(err)
	}
	if paused.State != StatePaused || paused.PausedReason != run.PausedReason {
		t.Fatalf("safety pause replaced the user's existing pause: %+v", paused)
	}

	manual, err := r.PauseRun(context.Background(), run.ID, "Paused from Missions again by user")
	if err != nil {
		t.Fatal(err)
	}
	if manual.PausedReason != "Paused from Missions again by user" {
		t.Fatalf("a manual pause must still be allowed to replace a safety pause: %q", manual.PausedReason)
	}
}

type slowExecutor struct {
	fakeExecutor
	delay time.Duration
}

type uncertainDispatchExecutor struct {
	fakeExecutor
	cancel context.CancelFunc
	err    error
}

type uncertainReviewExecutor struct {
	fakeExecutor
	cancel context.CancelFunc
	err    error
}

type prelaunchReviewFailureExecutor struct {
	fakeExecutor
	err    error
	cancel context.CancelFunc
}

func (e *prelaunchReviewFailureExecutor) Review(context.Context, *MissionRun, *PackageRun) (ReviewVerdict, error) {
	if e.cancel != nil {
		e.cancel()
	}
	return ReviewVerdict{}, MarkDispatchNotSent(e.err)
}

type unsafeParallelExecutor struct{ fakeExecutor }

func (e *unsafeParallelExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	result, err := e.fakeExecutor.Execute(ctx, run, pkg, prompt)
	result.CoordinationUnsafeReason = "unsafe coordination followed workspace mutation"
	return result, err
}

type terminalParallelFailureExecutor struct{ fakeExecutor }

func (e *terminalParallelFailureExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	if pkg.PackageID == "parallel-b" {
		return ExecutionResult{RuntimeID: "rt-parallel-b"}, errors.New("provider outcome unknown")
	}
	return ExecutionResult{}, MarkDispatchNotSent(errors.New("repeatable local failure"))
}

type cancelUnsafeCoordinationExecutor struct {
	fakeExecutor
	cancel context.CancelFunc
}

func (e *cancelUnsafeCoordinationExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	result, err := e.fakeExecutor.Execute(ctx, run, pkg, prompt)
	result.CoordinationUnsafeReason = "unsafe coordination followed workspace mutation"
	e.cancel()
	return result, err
}

type cancelAfterSuccessfulOperationExecutor struct {
	fakeExecutor
	cancel context.CancelFunc
}

func (e *cancelAfterSuccessfulOperationExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	result, err := e.fakeExecutor.Execute(ctx, run, pkg, prompt)
	e.cancel()
	return result, err
}

func (e *cancelAfterSuccessfulOperationExecutor) Review(ctx context.Context, run *MissionRun, pkg *PackageRun) (ReviewVerdict, error) {
	verdict, err := e.fakeExecutor.Review(ctx, run, pkg)
	e.cancel()
	return verdict, err
}

type mixedParallelUnknownExecutor struct{ fakeExecutor }

func (e *mixedParallelUnknownExecutor) Execute(_ context.Context, _ *MissionRun, pkg *PackageRun, _ string) (ExecutionResult, error) {
	if pkg.PackageID == "parallel-b" {
		return ExecutionResult{
			RuntimeID: "rt-parallel-b",
			Failure:   model.Failure{Kind: model.FailureProvider, Message: "provider outcome unknown"},
		}, errors.New("parallel provider outcome unknown")
	}
	return ExecutionResult{RuntimeID: "rt-parallel-a"}, nil
}

func (e *uncertainReviewExecutor) Review(_ context.Context, _ *MissionRun, pkg *PackageRun) (ReviewVerdict, error) {
	pkg.ReviewRuntimeID = "rt-review-uncertain"
	if e.cancel != nil {
		e.cancel()
	}
	return ReviewVerdict{}, e.err
}

func (e *uncertainDispatchExecutor) Execute(context.Context, *MissionRun, *PackageRun, string) (ExecutionResult, error) {
	if e.cancel != nil {
		e.cancel()
	}
	return ExecutionResult{
		RuntimeID: "rt-uncertain",
		Failure:   model.Failure{Kind: model.FailureProvider, Message: "provider stopped responding"},
	}, e.err
}

func TestMissionRunnerPersistsRuntimeAfterCanceledUncertainDispatch(t *testing.T) {
	repo := NewMemoryRunRepository()
	parentCtx, cancel := context.WithCancel(context.Background())
	providerCause := errors.New("provider runtime did not stop")
	executor := &uncertainDispatchExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, cancel: cancel, err: providerCause}
	r := NewMissionRunner(repo, executor)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := r.StartMissionRun(context.Background(), PlanSpec{
		ID: "plan-uncertain", ProjectID: "proj", Revision: 1,
		Packages: []PackageSpec{{ID: "pkg", Title: "P", Goal: "G"}},
	}, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	for step := 0; step < 3; step++ {
		if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err != nil {
			t.Fatalf("prepare execution step %d: %v", step+1, err)
		}
	}
	updated, _, err := r.ExecuteNextStep(parentCtx, run.ID)
	if !errors.Is(err, ErrDispatchOutcomeUnknown) || !errors.Is(err, providerCause) {
		t.Fatalf("uncertain dispatch must preserve both identity and cause: %v", err)
	}
	if updated == nil || updated.State != StateBlockedNeedsUser {
		t.Fatalf("uncertain dispatch did not block the run: %+v", updated)
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.State != StateBlockedNeedsUser || persisted.PackageRuns[0].AssignedRuntime != "rt-uncertain" {
		t.Fatalf("canceled dispatch lost its durable runtime evidence: state=%s package=%+v", persisted.State, persisted.PackageRuns[0])
	}
}

func TestMissionRunnerPersistsUncertainReviewRuntimeAfterCancellation(t *testing.T) {
	repo := NewMemoryRunRepository()
	parentCtx, cancel := context.WithCancel(context.Background())
	reviewCause := errors.New("review runtime did not stop")
	executor := &uncertainReviewExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, cancel: cancel, err: reviewCause}
	r := NewMissionRunner(repo, executor)
	run := &MissionRun{
		ID: "run-review-uncertain", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		PackageRuns: []PackageRun{{
			ID: "pkgrun-review", PackageID: "review", State: StateReviewing,
			AssignedAgent: "review-agent", ReviewRequired: true, Workspace: t.TempDir(),
		}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(parentCtx, run.ID)
	if !errors.Is(err, ErrReviewOutcomeUnknown) || !errors.Is(err, reviewCause) {
		t.Fatalf("uncertain review must preserve identity and cause: %v", err)
	}
	if updated == nil || updated.State != StateBlockedNeedsUser {
		t.Fatalf("uncertain review did not block the run: %+v", updated)
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.PackageRuns[0].ReviewRuntimeID != "rt-review-uncertain" || !persisted.PackageRuns[0].ReviewReplayProhibited || persisted.PackageRuns[0].ReviewDispatchState != DispatchUnknownExternalOutcome {
		t.Fatalf("canceled review lost runtime evidence or replay protection: %+v", persisted.PackageRuns[0])
	}
}

func TestRetryReviewInterventionResumesReviewWithoutReplayingImplementation(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	legacyContract := DefaultAutonomyContract()
	legacyContract.AllowedHumanOperations = []InterventionOperation{
		InterventionRetrySafePackage,
		InterventionReplanPackage,
		InterventionConfirmExternalOutcome,
		InterventionVerifyCompletedWithoutReplay,
	}
	run := &MissionRun{
		ID: "run-retry-review", ProjectID: "proj", State: StateBlockedNeedsUser,
		Contract: legacyContract, StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{
			ID: "pkgrun-review", PackageID: "review", State: StateReviewing, ReviewRequired: true,
			DispatchState: DispatchCompleted, DispatchID: "implementation-dispatch", AssignedRuntime: "rt-implementation",
			ReviewDispatchState: DispatchUnknownExternalOutcome, ReviewRuntimeID: "rt-review-old", ReviewReplayProhibited: true,
		}},
		NeedsHuman: &HumanIntervention{
			ID: "intv-review", ReasonCode: "REVIEW_OUTCOME_UNKNOWN", Version: 1,
			MissionID: "run-retry-review", TaskID: "review", Timestamp: now,
			Options: []InterventionOption{{ID: "retry-review", Operation: InterventionRetryReview, PackageID: "review"}},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	resolved, err := r.ResolveIntervention(context.Background(), run.ID, "intv-review", 1, "retry-review", "tester")
	if err != nil {
		t.Fatal(err)
	}
	pkg := resolved.PackageRuns[0]
	if pkg.State != StateReviewing || pkg.ReviewDispatchState != DispatchNone || pkg.ReviewRuntimeID != "" || pkg.ReviewReplayProhibited {
		t.Fatalf("review retry did not reset only review state: %+v", pkg)
	}
	completed, done, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil || !done || completed.State != StateCompletedVerified {
		t.Fatalf("explicit review retry did not complete: run=%+v done=%v err=%v", completed, done, err)
	}
	if executor.executedCount() != 0 {
		t.Fatalf("review retry replayed implementation work: executions=%d", executor.executedCount())
	}
}

func TestNewReviewDoesNotReuseStaleRuntimeIdentity(t *testing.T) {
	repo := NewMemoryRunRepository()
	reviewErr := errors.New("reviewer failed before launch")
	ctx, cancel := context.WithCancel(context.Background())
	r := NewMissionRunner(repo, &prelaunchReviewFailureExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, err: reviewErr, cancel: cancel})
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-review-stale-runtime", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{
			ID: "pkgrun-review", PackageID: "review", State: StateReviewing,
			ReviewDispatchState: DispatchCompleted, ReviewRuntimeID: "rt-from-previous-review",
		}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	_, _, err := r.ExecuteNextStep(ctx, run.ID)
	if errors.Is(err, ErrReviewOutcomeUnknown) || !errors.Is(err, reviewErr) {
		t.Fatalf("pre-launch review failure must remain safely retryable: %v", err)
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	pkg := persisted.PackageRuns[0]
	if pkg.ReviewRuntimeID != "" || pkg.ReviewReplayProhibited || pkg.ReviewDispatchState != DispatchNone || pkg.State != StateReviewing || pkg.NoProgressCount != 0 {
		t.Fatalf("pre-launch cancellation did not preserve the review stage without consuming retry budget: %+v", pkg)
	}
}

func TestResumeRepairsLegacyPausedUnresolvedIntervention(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, &fakeExecutor{reviewOK: true})
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-legacy-paused-intervention", ProjectID: "proj", State: StatePaused,
		PausedReason: "missions disabled", Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{ID: "pkgrun", PackageID: "pkg", State: StateFailed, DispatchState: DispatchFailedBeforeDispatch}},
		NeedsHuman: &HumanIntervention{
			ID: "intv-legacy-paused", ReasonCode: "NO_PROGRESS", Version: 1,
			MissionID: "run-legacy-paused-intervention", TaskID: "pkg", Timestamp: now,
			Options: []InterventionOption{{ID: "retry", Operation: InterventionRetrySafePackage, PackageID: "pkg"}},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	repaired, err := r.ResumeRun(context.Background(), run.ID)
	if err == nil || repaired == nil || repaired.State != StateBlockedNeedsUser {
		t.Fatalf("resume did not restore blocked intervention: run=%+v err=%v", repaired, err)
	}
	resolved, err := r.ResolveIntervention(context.Background(), run.ID, "intv-legacy-paused", 1, "retry", "tester")
	if err != nil || resolved.State != StateExecuting || resolved.NeedsHuman.Resolved == false {
		t.Fatalf("restored intervention could not be resolved: run=%+v err=%v", resolved, err)
	}
}

func TestPersistReviewRuntimeWritesCheckpointUnderLease(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, &fakeExecutor{reviewOK: true})
	run := &MissionRun{
		ID: "run-review-runtime-checkpoint", State: StateExecuting,
		PackageRuns: []PackageRun{{ID: "pkgrun", PackageID: "pkg", State: StateReviewing, ReviewDispatchState: DispatchIntent}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	leased, err := repo.AcquireLease(context.Background(), run.ID, r.owner, r.leaseTTL)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.PersistReviewRuntime(context.Background(), leased, "pkg", "rt-review-checkpoint"); err != nil {
		t.Fatal(err)
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.PackageRuns[0].ReviewRuntimeID != "rt-review-checkpoint" {
		t.Fatalf("review runtime checkpoint was not durable: %+v", persisted.PackageRuns[0])
	}
}

func TestPersistPackageRuntimeWritesCheckpointUnderLease(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, &fakeExecutor{reviewOK: true})
	run := &MissionRun{
		ID: "run-package-runtime-checkpoint", State: StateExecuting,
		PackageRuns: []PackageRun{{
			ID: "pkgrun", PackageID: "pkg", State: StateExecuting,
			DispatchID: "dispatch-pkg", DispatchState: DispatchIntent,
		}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	leased, err := repo.AcquireLease(context.Background(), run.ID, r.owner, r.leaseTTL)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.PersistPackageRuntime(context.Background(), leased, "pkg", "rt-package-checkpoint"); err != nil {
		t.Fatal(err)
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.PackageRuns[0].AssignedRuntime != "rt-package-checkpoint" {
		t.Fatalf("implementer runtime checkpoint was not durable: %+v", persisted.PackageRuns[0])
	}
}

type packageCheckpointSignal struct {
	packageID string
	err       error
}

type parallelPackageCheckpointExecutor struct {
	runner              *MissionRunner
	ready               chan packageCheckpointSignal
	release             chan struct{}
	checkpointRuntimeID bool
	returnRuntimeID     bool
}

type transientMissionRunReadRepository struct {
	*MemoryRunRepository
	mu       sync.Mutex
	failNext bool
}

func (r *transientMissionRunReadRepository) GetRun(ctx context.Context, id string) (*MissionRun, error) {
	r.mu.Lock()
	if r.failNext {
		r.failNext = false
		r.mu.Unlock()
		return nil, errors.New("injected transient Mission run read failure")
	}
	r.mu.Unlock()
	return r.MemoryRunRepository.GetRun(ctx, id)
}

func (r *transientMissionRunReadRepository) failOneRead() {
	r.mu.Lock()
	r.failNext = true
	r.mu.Unlock()
}

func (e *parallelPackageCheckpointExecutor) Allocate(context.Context, *MissionRun, *PackageRun) (AllocationResult, error) {
	return AllocationResult{}, errors.New("unexpected allocation")
}

func (e *parallelPackageCheckpointExecutor) Compile(context.Context, *MissionRun, *PackageRun) (PromptArtifact, error) {
	return PromptArtifact{}, errors.New("unexpected compile")
}

func (e *parallelPackageCheckpointExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, _ string) (ExecutionResult, error) {
	runtimeID := "runtime-" + pkg.PackageID
	var err error
	if e.checkpointRuntimeID {
		err = e.runner.PersistPackageRuntime(ctx, run, pkg.PackageID, runtimeID)
	}
	e.ready <- packageCheckpointSignal{packageID: pkg.PackageID, err: err}
	if err != nil {
		return ExecutionResult{}, err
	}
	<-e.release
	if e.returnRuntimeID {
		return ExecutionResult{RuntimeID: runtimeID}, errors.New("provider response was lost after dispatch")
	}
	return ExecutionResult{}, errors.New("provider response was lost after dispatch")
}

func (e *parallelPackageCheckpointExecutor) Review(context.Context, *MissionRun, *PackageRun) (ReviewVerdict, error) {
	return ReviewVerdict{}, errors.New("unexpected review")
}

func TestParallelPackageRuntimeCheckpointsMergeWithoutLosingSiblings(t *testing.T) {
	runParallelPackageCheckpointScenario(t, false, true, false)
}

func TestParallelPackageRuntimeCheckpointsSurviveMergeReadFailure(t *testing.T) {
	runParallelPackageCheckpointScenario(t, true, true, false)
}

func TestParallelPackageRuntimeResultsSurviveMergeReadFailure(t *testing.T) {
	runParallelPackageCheckpointScenario(t, true, false, true)
}

func runParallelPackageCheckpointScenario(t *testing.T, failMergeRead, checkpointRuntimeID, returnRuntimeID bool) {
	t.Helper()
	repo := &transientMissionRunReadRepository{MemoryRunRepository: NewMemoryRunRepository()}
	executor := &parallelPackageCheckpointExecutor{
		ready: make(chan packageCheckpointSignal, 2), release: make(chan struct{}),
		checkpointRuntimeID: checkpointRuntimeID, returnRuntimeID: returnRuntimeID,
	}
	r := NewMissionRunner(repo, executor)
	executor.runner = r
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-runtime-checkpoints", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "parallel-a-id", PackageID: "parallel-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "a"},
			{ID: "parallel-b-id", PackageID: "parallel-b", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "b"},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	type stepResult struct {
		run *MissionRun
		err error
	}
	stepDone := make(chan stepResult, 1)
	go func() {
		updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
		stepDone <- stepResult{run: updated, err: err}
	}()
	for range run.PackageRuns {
		select {
		case signal := <-executor.ready:
			if signal.err != nil {
				t.Fatalf("persist runtime checkpoint for %s: %v", signal.packageID, signal.err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("parallel executors did not reach their durable runtime checkpoints")
		}
	}
	persistedDuringExecution, err := repo.MemoryRunRepository.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range persistedDuringExecution.PackageRuns {
		if checkpointRuntimeID && pkg.AssignedRuntime != "runtime-"+pkg.PackageID {
			t.Fatalf("parallel checkpoint lost before provider result returned: package=%s runtime=%q", pkg.PackageID, pkg.AssignedRuntime)
		}
		if !checkpointRuntimeID && pkg.AssignedRuntime != "" {
			t.Fatalf("unexpected runtime checkpoint for %s: %q", pkg.PackageID, pkg.AssignedRuntime)
		}
	}
	if failMergeRead {
		repo.failOneRead()
	}
	close(executor.release)
	select {
	case result := <-stepDone:
		if !errors.Is(result.err, ErrDispatchOutcomeUnknown) {
			t.Fatalf("lost provider responses should remain blocked for reconciliation, got %v", result.err)
		}
		if failMergeRead && !strings.Contains(result.err.Error(), "merge durable parallel package runtime checkpoints") {
			t.Fatalf("injected read failure must be consumed by the durable checkpoint merge, got %v", result.err)
		}
		if result.run == nil || result.run.NeedsHuman == nil {
			t.Fatalf("uncertain parallel results must remain human-reviewable: run=%+v", result.run)
		}
		for _, pkg := range result.run.PackageRuns {
			if pkg.AssignedRuntime != "runtime-"+pkg.PackageID {
				t.Fatalf("final run lost durable runtime checkpoint for %s: %+v", pkg.PackageID, pkg)
			}
		}
		persisted, err := repo.MemoryRunRepository.GetRun(context.Background(), run.ID)
		if err != nil {
			t.Fatalf("reload persisted uncertain run: %v", err)
		}
		for _, pkg := range persisted.PackageRuns {
			if pkg.AssignedRuntime != "runtime-"+pkg.PackageID {
				t.Fatalf("durable uncertain run lost runtime identity for %s: %+v", pkg.PackageID, pkg)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("parallel run did not finish after releasing checkpointed executors")
	}
}

func TestPausePreservesUnresolvedReplayIntervention(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-pause-replay-prohibited", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{
			ID: "pkgrun", PackageID: "pkg", State: StateExecuting, DispatchID: "dispatch-uncertain",
			DispatchState: DispatchFailed, AssignedRuntime: "rt-uncertain", ReplayProhibited: true,
		}},
	}
	r.blockNeedsHuman(run, &run.PackageRuns[0], "PROVIDER_FAILURE_REPLAY_UNPROVEN", "provider outcome is uncertain", "reconcile first", []string{"inspect runtime"})
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}

	paused, err := r.PauseRun(context.Background(), run.ID, "missions disabled")
	if err != nil {
		t.Fatal(err)
	}
	if paused.State != StateBlockedNeedsUser || paused.NeedsHuman == nil || paused.NeedsHuman.Resolved {
		t.Fatalf("pause overwrote an unresolved replay blocker: %+v", paused)
	}
	if _, err := r.ResumeRun(context.Background(), run.ID); err == nil {
		t.Fatal("unresolved replay blocker must not resume automatically")
	}
	if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err == nil {
		t.Fatal("manual Step must not execute a run with unresolved intervention")
	}
	if executor.executedCount() != 0 {
		t.Fatalf("provider execution was replayed: executions=%d", executor.executedCount())
	}
}

func TestParallelUnknownOutcomeKeepsInterventionOnFailingPackage(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, &mixedParallelUnknownExecutor{fakeExecutor: fakeExecutor{reviewOK: true}})
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-unknown", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "parallel-a-id", PackageID: "parallel-a", State: StateExecuting, ParallelGroup: "g", AssignedAgent: "agent-a", Workspace: t.TempDir(), CompiledPrompt: "a"},
			{ID: "parallel-b-id", PackageID: "parallel-b", State: StateExecuting, ParallelGroup: "g", AssignedAgent: "agent-b", Workspace: t.TempDir(), CompiledPrompt: "b"},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if !errors.Is(err, ErrDispatchOutcomeUnknown) {
		t.Fatalf("unknown parallel dispatch error = %v", err)
	}
	if updated.NeedsHuman == nil || updated.NeedsHuman.TaskID != "parallel-b" {
		t.Fatalf("parallel blocker was redirected to a different package: %+v", updated.NeedsHuman)
	}
}

func TestParallelGroupValidatesAllDispatchesBeforePersistingIntents(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-prevalidate", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "parallel-a-id", PackageID: "parallel-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "a"},
			{ID: "parallel-b-id", PackageID: "parallel-b", State: StateExecuting, ParallelGroup: "g", DispatchID: "dispatch-unknown", DispatchState: DispatchUnknownExternalOutcome, CompiledPrompt: "b"},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if !errors.Is(err, ErrDispatchOutcomeUnknown) {
		t.Fatalf("unknown sibling dispatch error = %v", err)
	}
	if updated.PackageRuns[0].DispatchState != DispatchNone || updated.PackageRuns[0].DispatchID != "" {
		t.Fatalf("never-launched sibling received a durable dispatch intent: %+v", updated.PackageRuns[0])
	}
	if executor.executedCount() != 0 {
		t.Fatalf("parallel group launched before all members were validated: executions=%d", executor.executedCount())
	}
}

func TestParallelGroupDoesNotStallBehindAdvancedSibling(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-advanced-sibling", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "parallel-a-id", PackageID: "parallel-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "a"},
			{ID: "parallel-b-id", PackageID: "parallel-b", State: StateTesting, ParallelGroup: "g", DispatchID: "dispatch-b", DispatchState: DispatchCompleted, AssignedRuntime: "rt-b"},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if executor.executedCount() != 1 || updated.PackageRuns[0].DispatchState != DispatchCompleted {
		t.Fatalf("remaining parallel member did not progress after sibling advanced: executions=%d run=%+v", executor.executedCount(), updated)
	}
}

func TestParallelUnsafeCoordinationKeepsEachPackageBehindHumanReview(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &unsafeParallelExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-unsafe-coordination", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "parallel-a-id", PackageID: "parallel-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "a"},
			{ID: "parallel-b-id", PackageID: "parallel-b", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "b"},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	blocked, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err == nil || blocked.State != StateBlockedNeedsUser || blocked.NeedsHuman == nil {
		t.Fatalf("unsafe parallel results were not held for review: run=%+v err=%v", blocked, err)
	}
	firstPackage := blocked.NeedsHuman.TaskID
	if blocked.PackageRuns[0].ReplayProhibited == false || blocked.PackageRuns[1].ReplayProhibited == false {
		t.Fatalf("each unsafe package must retain replay protection: %+v", blocked.PackageRuns)
	}
	firstOption := blocked.NeedsHuman.Options[0]
	resolved, err := r.ResolveIntervention(context.Background(), run.ID, blocked.NeedsHuman.ID, blocked.NeedsHuman.Version, firstOption.ID, "tester")
	if err != nil {
		t.Fatalf("resolve first package intervention: %v", err)
	}
	secondPackage := "parallel-a"
	if firstPackage == secondPackage {
		secondPackage = "parallel-b"
	}
	if packageByID(resolved, firstPackage) == nil {
		t.Fatalf("first intervention package %q disappeared", firstPackage)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.NeedsHuman.TaskID != secondPackage {
		t.Fatalf("sibling bypassed its own coordination review: run=%+v", updated)
	}
	if executor.executedCount() != 2 {
		t.Fatalf("provider implementation was replayed after unsafe coordination: executions=%d", executor.executedCount())
	}
}

func TestParallelUnknownDispatchKeepsInterventionWhenSiblingFailsTerminally(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &terminalParallelFailureExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	contract := DefaultAutonomyContract()
	contract.MaxNoProgress = 1
	run := &MissionRun{
		ID: "run-parallel-unknown-with-terminal-sibling", ProjectID: "proj", State: StateExecuting,
		Contract: contract, StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "parallel-a-id", PackageID: "parallel-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "a"},
			{ID: "parallel-b-id", PackageID: "parallel-b", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "b"},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err == nil {
		t.Fatal("parallel failures should be surfaced")
	}
	if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.NeedsHuman.TaskID != "parallel-b" {
		t.Fatalf("terminal sibling failure overwrote the unknown-dispatch intervention: run=%+v", updated)
	}
	if updated.PackageRuns[0].State != StateFailed || updated.PackageRuns[1].DispatchState != DispatchFailed || !updated.PackageRuns[1].ReplayProhibited {
		t.Fatalf("fixture did not retain both independent outcomes: %+v", updated.PackageRuns)
	}
}

func TestRejectedReviewCannotReplayReplayProhibitedDispatch(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: false}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	contract := DefaultAutonomyContract()
	contract.RequireVerification = false
	run := &MissionRun{
		ID: "run-review-reject-replay-prohibited", ProjectID: "proj", State: StateExecuting,
		Contract: contract, StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{
			ID: "pkgrun", PackageID: "pkg", State: StateReviewing, ReviewRequired: true,
			DispatchID: "dispatch-completed", DispatchState: DispatchCompleted, AssignedRuntime: "rt-completed", ReplayProhibited: true,
		}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.NeedsHuman.ReasonCode != "COMPLETED_DISPATCH_REVIEW_FAILED" {
		t.Fatalf("rejected review did not require human reconciliation: %+v", updated)
	}
	if len(updated.NeedsHuman.Options) != 1 || updated.NeedsHuman.Options[0].Operation != InterventionVerifyCompletedWithoutReplay {
		t.Fatalf("rejected review must offer a no-replay continuation: %+v", updated.NeedsHuman.Options)
	}
	option := updated.NeedsHuman.Options[0]
	resolved, err := r.ResolveIntervention(context.Background(), run.ID, updated.NeedsHuman.ID, updated.NeedsHuman.Version, option.ID, "tester")
	if err != nil {
		t.Fatalf("human could not choose the no-replay continuation after review rejection: %v", err)
	}
	if resolved.PackageRuns[0].State != StateTesting {
		t.Fatalf("no-replay continuation did not return to verification: %+v", resolved.PackageRuns[0])
	}
	verified, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil || verified.PackageRuns[0].State != StateReviewing {
		t.Fatalf("no-replay continuation did not reach review again: run=%+v err=%v", verified, err)
	}
	updated, _, err = r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil || updated.State != StateBlockedNeedsUser {
		t.Fatalf("review rejection did not remain safely blocked: run=%+v err=%v", updated, err)
	}
	if executor.executedCount() != 0 {
		t.Fatalf("review rejection replayed the provider implementation: executions=%d", executor.executedCount())
	}
}

func TestMissionRunnerPersistsUnsafeCoordinationAfterCallerCancellation(t *testing.T) {
	repo := NewMemoryRunRepository()
	ctx, cancel := context.WithCancel(context.Background())
	executor := &cancelUnsafeCoordinationExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, cancel: cancel}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-cancel-after-unsafe-coordination", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{ID: "pkgrun", PackageID: "pkg", State: StateExecuting, CompiledPrompt: "implement"}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.ExecuteNextStep(ctx, run.ID); err == nil {
		t.Fatal("unsafe coordination must be surfaced")
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	pkg := persisted.PackageRuns[0]
	if persisted.State != StateBlockedNeedsUser || persisted.NeedsHuman == nil || !pkg.ReplayProhibited || pkg.DispatchState != DispatchCompleted {
		t.Fatalf("cancel discarded the unsafe coordination boundary: run=%+v package=%+v", persisted, pkg)
	}
}

func TestMissionRunnerPersistsSuccessfulDispatchAfterCallerCancellation(t *testing.T) {
	repo := NewMemoryRunRepository()
	ctx, cancel := context.WithCancel(context.Background())
	executor := &cancelAfterSuccessfulOperationExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, cancel: cancel}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-cancel-after-dispatch-success", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{
			ID: "pkgrun", PackageID: "pkg", State: StateExecuting, AssignedAgent: "agent", Workspace: t.TempDir(), CompiledPrompt: "implement",
		}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.ExecuteNextStep(ctx, run.ID); err != nil {
		t.Fatalf("successful provider return should persist despite caller cancellation: %v", err)
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	pkg := persisted.PackageRuns[0]
	if pkg.DispatchState != DispatchCompleted || pkg.AssignedRuntime != "rt-real" || pkg.State != StateTesting {
		t.Fatalf("successful provider result was lost after cancellation: %+v", pkg)
	}
}

func TestMissionRunnerPersistsSuccessfulReviewAfterCallerCancellation(t *testing.T) {
	repo := NewMemoryRunRepository()
	ctx, cancel := context.WithCancel(context.Background())
	executor := &cancelAfterSuccessfulOperationExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, cancel: cancel}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-cancel-after-review-success", ProjectID: "proj", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "pkgrun-review", PackageID: "review", State: StateReviewing, ReviewRequired: true, DispatchID: "implementation-dispatch", DispatchState: DispatchCompleted, AssignedRuntime: "rt-implementation"},
			{ID: "pkgrun-pending", PackageID: "pending", State: StatePending, Dependencies: []string{"not-yet-verified"}},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.ExecuteNextStep(ctx, run.ID); err != nil {
		t.Fatalf("successful review return should persist despite caller cancellation: %v", err)
	}
	persisted, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	pkg := persisted.PackageRuns[0]
	if pkg.ReviewDispatchState != DispatchCompleted || pkg.State != StateVerified || len(pkg.Verdicts) != 1 {
		t.Fatalf("successful reviewer result was lost after cancellation: %+v", pkg)
	}
}

func (s *slowExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	s.executed++
	select {
	case <-ctx.Done():
		return ExecutionResult{}, ctx.Err()
	case <-time.After(s.delay):
		return ExecutionResult{RuntimeID: "rt-slow"}, nil
	}
}

type countingRepo struct {
	*MemoryRunRepository
	renewals int
}

func (c *countingRepo) RenewLease(ctx context.Context, id, owner, token string, ttl time.Duration) error {
	c.renewals++
	return c.MemoryRunRepository.RenewLease(ctx, id, owner, token, ttl)
}

func TestMissionRunnerRenewsLeaseDuringLongProviderOperation(t *testing.T) {
	repo := &countingRepo{MemoryRunRepository: NewMemoryRunRepository()}
	exec := &slowExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, delay: 80 * time.Millisecond}
	r := NewMissionRunner(repo, exec)
	r.leaseTTL = 30 * time.Millisecond
	contract := DefaultAutonomyContract()
	contract.MaxTotalIterations = 20
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "plan-heartbeat", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "P", Goal: "G"}}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	// READY -> ALLOCATING -> COMPILING -> EXECUTING
	for i := 0; i < 3; i++ {
		if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	}
	if repo.renewals < 2 {
		t.Fatalf("expected heartbeat renewals during slow execution, got %d", repo.renewals)
	}
}

func TestMemoryRepositoryRejectsStaleFencedSave(t *testing.T) {
	repo := NewMemoryRunRepository()
	run := &MissionRun{ID: "run-fence", PlanID: "p", ProjectID: "proj", State: StateExecuting, StartedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	first, err := repo.AcquireLease(context.Background(), run.ID, "worker-a", 10*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)
	second, err := repo.AcquireLease(context.Background(), run.ID, "worker-b", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	second.State = StatePaused
	if err := repo.SaveRun(context.Background(), second); err != nil {
		t.Fatal(err)
	}
	first.State = StateFailed
	if err := repo.SaveRun(context.Background(), first); !errors.Is(err, ErrLeaseHeld) {
		t.Fatalf("expected stale fenced save rejection, got %v", err)
	}
	got, err := repo.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != StatePaused {
		t.Fatalf("stale writer overwrote state: %s", got.State)
	}
}

type allocateFailExecutor struct{ fakeExecutor }

func (a *allocateFailExecutor) Allocate(context.Context, *MissionRun, *PackageRun) (AllocationResult, error) {
	a.allocated++
	if a.allocated == 1 {
		return AllocationResult{}, fmt.Errorf("no resource")
	}
	return AllocationResult{AgentID: "agt", Workspace: "."}, nil
}

func TestMissionRunnerRetriesFromFailedStage(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &allocateFailExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.MaxRetries = 3
	contract.MaxTotalIterations = 20
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "plan-retry-stage", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "P", Goal: "G"}}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	} // ready->allocating
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err == nil {
		t.Fatal("expected allocation failure")
	}
	if updated.PackageRuns[0].RetryFrom != StateAllocating {
		t.Fatalf("retry stage = %s", updated.PackageRuns[0].RetryFrom)
	}
	if _, _, err := r.ExecuteNextStep(context.Background(), run.ID); err != nil {
		t.Fatal(err)
	} // remediation->allocating
	updated, _, err = r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.PackageRuns[0].State != StateCompiling {
		t.Fatalf("expected allocation retry, got %s", updated.PackageRuns[0].State)
	}
}

func TestMissionRunnerStopsRepeatedIdenticalFailuresAsNoProgress(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: false}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.MaxRetries = 10
	contract.MaxNoProgress = 2
	contract.MaxTotalIterations = 50
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "plan-no-progress", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "P", Goal: "G"}}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 30; i++ {
		updated, _, stepErr := r.ExecuteNextStep(context.Background(), run.ID)
		if updated != nil {
			run = updated
		}
		if run.State == StateFailedNoProgress {
			break
		}
		_ = stepErr
	}
	if run.State != StateFailedNoProgress {
		t.Fatalf("expected repeated identical failure to stop as no progress, got %s", run.State)
	}
}

type remediationCompileExecutor struct {
	fakeExecutor
	compileVersion int
	reviews        int
}

func (e *remediationCompileExecutor) Compile(context.Context, *MissionRun, *PackageRun) (PromptArtifact, error) {
	e.compiled++
	e.compileVersion++
	return PromptArtifact{VersionID: fmt.Sprintf("prompt-v%d", e.compileVersion), Content: fmt.Sprintf("attempt-%d", e.compileVersion)}, nil
}
func (e *remediationCompileExecutor) Review(context.Context, *MissionRun, *PackageRun) (ReviewVerdict, error) {
	e.reviewed++
	e.reviews++
	return ReviewVerdict{Approved: e.reviews >= 2, ReviewerAgentID: "reviewer", Findings: []string{"same finding"}}, nil
}

func TestMissionRunnerRecompilesImmutablePromptForRemediationAttempt(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &remediationCompileExecutor{}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.MaxRetries = 4
	contract.MaxNoProgress = 3
	contract.MaxTotalIterations = 30
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "plan-remediation-prompt", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "P", Goal: "G"}}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	completed, err := r.RunToTerminal(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.State != StateCompletedVerified {
		t.Fatalf("state=%s", completed.State)
	}
	if exec.compiled < 2 {
		t.Fatalf("remediation must compile a new immutable prompt, compiled=%d", exec.compiled)
	}
	pkg := completed.PackageRuns[0]
	if pkg.PromptVersionID != "prompt-v2" {
		t.Fatalf("expected latest remediation prompt version, got %s", pkg.PromptVersionID)
	}
}

type verificationEscalationExecutor struct {
	fakeExecutor
	workspace   string
	allocations []int
}

func (e *verificationEscalationExecutor) Allocate(ctx context.Context, run *MissionRun, pkg *PackageRun) (AllocationResult, error) {
	e.allocations = append(e.allocations, pkg.Attempt)
	return e.fakeExecutor.Allocate(ctx, run, pkg)
}

func (e *verificationEscalationExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	if pkg.Attempt > 1 {
		if err := os.WriteFile(filepath.Join(run.Workspace, "verified.marker"), []byte("verified"), 0600); err != nil {
			return ExecutionResult{}, err
		}
	}
	return e.fakeExecutor.Execute(ctx, run, pkg, prompt)
}

func TestVerificationFailureReturnsToAllocationForRuntimeEscalation(t *testing.T) {
	workspace := t.TempDir()
	exec := &verificationEscalationExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, workspace: workspace}
	r := NewMissionRunner(NewMemoryRunRepository(), exec)
	contract := DefaultAutonomyContract()
	contract.MaxRetries = 2
	contract.VerificationCommands = []string{verificationFileExistsCommand("verified.marker")}
	run, err := r.StartMissionRun(context.Background(), PlanSpec{ID: "model-escalation", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "Model escalation"}}}, workspace, contract, "")
	if err != nil {
		t.Fatal(err)
	}
	completed, err := r.RunToTerminal(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.State != StateCompletedVerified || len(exec.allocations) != 2 || exec.allocations[1] != 2 {
		t.Fatalf("verification retry did not re-enter allocation: state=%s allocations=%v", completed.State, exec.allocations)
	}
}

func TestManualControlAgentPrefersCurrentRunnablePackage(t *testing.T) {
	run := &MissionRun{CurrentPkgIndex: 1, PackageRuns: []PackageRun{
		{PackageID: "a", AssignedAgent: "agent-a", State: StateVerified},
		{PackageID: "b", AssignedAgent: "agent-b", State: StateTesting},
	}}
	if got := ManualControlAgentID(run); got != "agent-b" {
		t.Fatalf("expected agent-b, got %q", got)
	}
}

func TestManualControlAgentFallsBackToActiveAssignedPackage(t *testing.T) {
	run := &MissionRun{CurrentPkgIndex: 0, PackageRuns: []PackageRun{
		{PackageID: "a", State: StatePending},
		{PackageID: "b", AssignedAgent: "agent-b", State: StateCompiling},
	}}
	if got := ManualControlAgentID(run); got != "agent-b" {
		t.Fatalf("expected agent-b, got %q", got)
	}
}

type concurrencyExecutor struct {
	fakeExecutor
	mu        sync.Mutex
	active    int
	maxActive int
	delay     time.Duration
}

func (c *concurrencyExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	c.mu.Lock()
	c.active++
	if c.active > c.maxActive {
		c.maxActive = c.active
	}
	c.mu.Unlock()
	select {
	case <-ctx.Done():
		c.mu.Lock()
		c.active--
		c.mu.Unlock()
		return ExecutionResult{}, ctx.Err()
	case <-time.After(c.delay):
	}
	c.mu.Lock()
	c.active--
	c.executed++
	c.mu.Unlock()
	return ExecutionResult{RuntimeID: "rt-" + pkg.PackageID}, nil
}

func TestRunToTerminalExecutesParallelGroupProviderTurnsConcurrently(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &concurrencyExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, delay: 40 * time.Millisecond}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.MaxTotalIterations = 100
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "parallel", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{
		{ID: "web", Title: "Web", ParallelGroup: "build"},
		{ID: "api", Title: "API", ParallelGroup: "build"},
	}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	completed, err := r.RunToTerminal(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.State != StateCompletedVerified {
		t.Fatalf("state=%s", completed.State)
	}
	if exec.maxActive < 2 {
		t.Fatalf("expected concurrent provider execution, maxActive=%d", exec.maxActive)
	}
}

func TestParallelPackagesDoNotShareDefaultAgentImplicitly(t *testing.T) {
	r := NewMissionRunner(NewMemoryRunRepository(), &fakeExecutor{reviewOK: true})
	contract := DefaultAutonomyContract()
	plan := PlanSpec{ID: "parallel", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{
		{ID: "web", ParallelGroup: "build"}, {ID: "api", ParallelGroup: "build"},
	}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "agent-default")
	if err != nil {
		t.Fatal(err)
	}
	if run.PackageRuns[0].AssignedAgent != "" || run.PackageRuns[1].AssignedAgent != "" {
		t.Fatalf("parallel packages must allocate isolated Agents, got %q / %q", run.PackageRuns[0].AssignedAgent, run.PackageRuns[1].AssignedAgent)
	}
}

type alwaysFailExecutor struct{ fakeExecutor }

func (f *alwaysFailExecutor) Execute(context.Context, *MissionRun, *PackageRun, string) (ExecutionResult, error) {
	f.executed++
	return ExecutionResult{}, MarkDispatchNotSent(errors.New("synthetic provider failure"))
}

func TestMissionRunnerHonorsAutoRemediateDisabled(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &alwaysFailExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.AutoRemediate = false
	contract.EscalateOnFailure = true
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "plan-no-remediation", ProjectID: "proj-1", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "pkg"}}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 10 && run.State != StateBlockedNeedsUser; i++ {
		updated, _, _ := r.ExecuteNextStep(context.Background(), run.ID)
		if updated != nil {
			run = updated
		}
	}
	if run.State != StateBlockedNeedsUser {
		t.Fatalf("AutoRemediate=false must block after first execution failure, got state=%s package=%s", run.State, run.PackageRuns[0].State)
	}
	if exec.executed != 1 {
		t.Fatalf("AutoRemediate=false must not retry provider execution, executions=%d", exec.executed)
	}
}

type overnightAcceptanceExecutor struct {
	globalRepairExecutor
	failedOnce bool
}

func (e *overnightAcceptanceExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	if !e.failedOnce {
		e.failedOnce = true
		return ExecutionResult{}, MarkDispatchNotSent(errors.New("injected overnight provider failure"))
	}
	return e.globalRepairExecutor.Execute(ctx, run, pkg, prompt)
}

// TestOvernightAcceptanceSandbox exercises the unattended control loop with a
// parallel plan, a dependency handoff, an injected provider failure, bounded
// remediation and a final global Definition-of-Done check. It intentionally
// uses the deterministic executor seam; provider/native acceptance remains a
// separate external gate.
func TestOvernightAcceptanceSandbox(t *testing.T) {
	workspace := t.TempDir()
	exec := &overnightAcceptanceExecutor{globalRepairExecutor: globalRepairExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}}
	r := NewMissionRunner(NewMemoryRunRepository(), exec)
	contract := DefaultAutonomyContract()
	contract.MaxRetries = 3
	contract.MaxNoProgress = 2
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	contract.GlobalVerificationCommands = []string{verificationFileExistsCommand("global-ready")}
	plan := PlanSpec{ID: "overnight-sandbox", ProjectID: "nexus", Revision: 1, Packages: []PackageSpec{
		{ID: "api", Title: "API contract", Goal: "Produce API contract", ParallelGroup: "foundation"},
		{ID: "web", Title: "Web integration", Goal: "Consume API contract", Dependencies: []string{"api"}},
	}}
	run, err := r.StartMissionRun(context.Background(), plan, workspace, contract, "")
	if err != nil {
		t.Fatal(err)
	}
	completed, err := r.RunToTerminal(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.State != StateCompletedVerified {
		t.Fatalf("overnight sandbox did not converge: %s", completed.State)
	}
	if completed.PackageRuns[0].Attempt == 0 || completed.PackageRuns[0].StrategyVariant == "" {
		t.Fatalf("injected failure did not produce bounded remediation evidence: %+v", completed.PackageRuns[0])
	}
	if len(completed.PackageRuns[1].ContextCapsule.DependencyReceipts) != 1 {
		t.Fatalf("dependency artifact handoff missing: %+v", completed.PackageRuns[1].ContextCapsule)
	}
	if len(completed.GlobalVerifications) == 0 || !completed.GlobalVerifications[len(completed.GlobalVerifications)-1].Passed {
		t.Fatalf("global verification evidence incomplete: %+v", completed.GlobalVerifications)
	}
}

type dispatchObservingExecutor struct {
	fakeExecutor
	repo              RunRepository
	mu                sync.Mutex
	intentPersisted   bool
	allGroupPersisted bool
}

func (e *dispatchObservingExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	persisted, err := e.repo.GetRun(ctx, run.ID)
	if err == nil {
		intentPersisted := false
		allGroupPersisted := false
		for i := range persisted.PackageRuns {
			candidate := &persisted.PackageRuns[i]
			if candidate.PackageID == pkg.PackageID && candidate.DispatchID != "" && candidate.DispatchState == DispatchIntent {
				intentPersisted = true
			}
		}
		all := true
		for i := range persisted.PackageRuns {
			candidate := &persisted.PackageRuns[i]
			if candidate.ParallelGroup == pkg.ParallelGroup && candidate.State == StateExecuting {
				if candidate.DispatchID == "" || candidate.DispatchState != DispatchIntent {
					all = false
				}
			}
		}
		if all {
			allGroupPersisted = true
		}
		e.mu.Lock()
		if intentPersisted {
			e.intentPersisted = true
		}
		if allGroupPersisted {
			e.allGroupPersisted = true
		}
		e.mu.Unlock()
	}
	return e.fakeExecutor.Execute(ctx, run, pkg, prompt)
}

func TestMissionRunnerPersistsDispatchIntentBeforeProviderExecution(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &dispatchObservingExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, repo: repo}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "dispatch-intent", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "P", Goal: "G"}}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 4; i++ {
		updated, _, stepErr := r.ExecuteNextStep(context.Background(), run.ID)
		if stepErr != nil {
			t.Fatal(stepErr)
		}
		run = updated
	}
	if !exec.intentPersisted {
		t.Fatal("dispatch intent must be durably persisted before provider Execute")
	}
	if run.PackageRuns[0].DispatchState != DispatchCompleted {
		t.Fatalf("successful provider turn must finish dispatch evidence, got %q", run.PackageRuns[0].DispatchState)
	}
}

func TestMissionRunnerRestartRefusesUnknownInFlightDispatch(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	plan := PlanSpec{ID: "dispatch-restart", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{{ID: "pkg", Title: "P", Goal: "G"}}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	run.PackageRuns[0].State = StateExecuting
	run.PackageRuns[0].DispatchID = "dispatch-crash-window"
	run.PackageRuns[0].DispatchState = DispatchIntent
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}

	restarted := NewMissionRunner(repo, exec)
	updated, _, err := restarted.ExecuteNextStep(context.Background(), run.ID)
	if err == nil {
		t.Fatal("unknown in-flight dispatch must fail closed instead of re-executing")
	}
	if exec.executed != 0 {
		t.Fatalf("provider was dispatched twice after restart: executions=%d", exec.executed)
	}
	if updated.State != StateBlockedNeedsUser {
		t.Fatalf("unknown dispatch outcome must block for user resolution, got %s", updated.State)
	}
}

func TestMissionRunnerParallelGroupPersistsAllDispatchIntentsBeforeLaunch(t *testing.T) {
	repo := NewMemoryRunRepository()
	exec := &dispatchObservingExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, repo: repo}
	r := NewMissionRunner(repo, exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	contract.MaxTotalIterations = 40
	plan := PlanSpec{ID: "dispatch-parallel", ProjectID: "proj", Revision: 1, Packages: []PackageSpec{
		{ID: "web", Title: "Web", ParallelGroup: "build"},
		{ID: "api", Title: "API", ParallelGroup: "build"},
	}}
	run, err := r.StartMissionRun(context.Background(), plan, t.TempDir(), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 7; i++ {
		updated, _, stepErr := r.ExecuteNextStep(context.Background(), run.ID)
		if stepErr != nil {
			t.Fatal(stepErr)
		}
		run = updated
		if exec.executedCount() > 0 {
			break
		}
	}
	if !exec.allGroupPersisted {
		t.Fatal("all parallel dispatch intents must be persisted before any provider goroutine launches")
	}
}
