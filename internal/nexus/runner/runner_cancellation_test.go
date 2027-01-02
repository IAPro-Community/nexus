package runner

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

type cancelStageExecutor struct {
	fakeExecutor
	stage  string
	cancel context.CancelFunc
}

func (e *cancelStageExecutor) cancelAt(stage string) bool {
	if e.stage != stage {
		return false
	}
	e.cancel()
	return true
}

func (e *cancelStageExecutor) Allocate(ctx context.Context, run *MissionRun, pkg *PackageRun) (AllocationResult, error) {
	if e.cancelAt("allocate") {
		return AllocationResult{}, ctx.Err()
	}
	return e.fakeExecutor.Allocate(ctx, run, pkg)
}

func (e *cancelStageExecutor) Compile(ctx context.Context, run *MissionRun, pkg *PackageRun) (PromptArtifact, error) {
	if e.cancelAt("compile") {
		return PromptArtifact{}, ctx.Err()
	}
	return e.fakeExecutor.Compile(ctx, run, pkg)
}

func (e *cancelStageExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	if e.cancelAt("execute") {
		return ExecutionResult{}, MarkDispatchNotSent(ctx.Err())
	}
	return e.fakeExecutor.Execute(ctx, run, pkg, prompt)
}

func (e *cancelStageExecutor) Review(ctx context.Context, run *MissionRun, pkg *PackageRun) (ReviewVerdict, error) {
	if e.cancelAt("review") {
		return ReviewVerdict{}, MarkDispatchNotSent(ctx.Err())
	}
	return e.fakeExecutor.Review(ctx, run, pkg)
}

func (e *cancelStageExecutor) RecordValidationEvidence(ctx context.Context, _ *MissionRun, _ *PackageRun, _ []VerificationResult) error {
	if e.cancelAt("evidence") {
		return ctx.Err()
	}
	return nil
}

func (e *cancelStageExecutor) RecordGlobalValidationEvidence(ctx context.Context, _ *MissionRun, _ []VerificationResult) error {
	if e.cancelAt("global-evidence") {
		return ctx.Err()
	}
	return nil
}

func TestMissionCancellationDoesNotConsumeRetryBudgetOrFailPackage(t *testing.T) {
	for _, stage := range []string{"allocate", "compile", "execute", "review", "evidence"} {
		t.Run(stage, func(t *testing.T) {
			repo := NewMemoryRunRepository()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			executor := &cancelStageExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, stage: stage, cancel: cancel}
			r := NewMissionRunner(repo, executor)
			contract := DefaultAutonomyContract()
			contract.RequireVerification = stage == "evidence"
			contract.VerificationCommands = nil
			if stage == "evidence" {
				contract.VerificationCommands = []string{verificationSuccessCommand()}
			}
			pkg := PackageRun{ID: "pkg-run", PackageID: "pkg", State: StateAllocating}
			switch stage {
			case "compile":
				pkg.State, pkg.AssignedAgent, pkg.Workspace = StateCompiling, "agent", t.TempDir()
			case "execute":
				pkg.State, pkg.AssignedAgent, pkg.Workspace, pkg.CompiledPrompt = StateExecuting, "agent", t.TempDir(), "implement"
			case "review":
				pkg.State, pkg.ReviewRequired = StateReviewing, true
				pkg.DispatchID, pkg.DispatchState, pkg.AssignedRuntime = "implementation-dispatch", DispatchCompleted, "runtime-implementation"
			case "evidence":
				pkg.State, pkg.Workspace = StateTesting, t.TempDir()
				pkg.DispatchID, pkg.DispatchState, pkg.AssignedRuntime = "implementation-dispatch", DispatchCompleted, "runtime-implementation"
			}
			run := &MissionRun{
				ID: "run-cancel-" + stage, ProjectID: "project", State: StateExecuting,
				Contract: contract, StartedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
				PackageRuns: []PackageRun{pkg},
			}
			if err := repo.SaveRun(context.Background(), run); err != nil {
				t.Fatal(err)
			}

			_, _, err := r.ExecuteNextStep(ctx, run.ID)
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("canceled %s step returned %v", stage, err)
			}
			persisted, getErr := repo.GetRun(context.Background(), run.ID)
			if getErr != nil {
				t.Fatal(getErr)
			}
			got := persisted.PackageRuns[0]
			if got.NoProgressCount != 0 || got.State == StateFailed || got.State == StateRemediating || persisted.State == StateFailed || persisted.State == StateFailedNoProgress {
				t.Fatalf("cancellation was treated as package failure: run=%+v package=%+v", persisted, got)
			}
			wantState := map[string]State{
				"allocate": StateAllocating,
				"compile":  StateCompiling,
				"execute":  StateExecuting,
				"review":   StateReviewing,
				"evidence": StateTesting,
			}[stage]
			if got.State != wantState {
				t.Fatalf("cancellation advanced %s to %s, want %s", stage, got.State, wantState)
			}
			if stage == "execute" && got.DispatchState != DispatchNone {
				t.Fatalf("unsent implementation dispatch was not cleared after pause: %+v", got)
			}
			if stage == "review" && (got.ReviewDispatchState != DispatchNone || got.ReviewRuntimeID != "") {
				t.Fatalf("unsent review dispatch was not cleared after pause: %+v", got)
			}
			if stage == "evidence" && len(got.Verifications) != 0 {
				t.Fatalf("canceled verification result was persisted without its evidence record: %+v", got.Verifications)
			}
		})
	}
}

type cancelParallelIntentRepository struct {
	*MemoryRunRepository
	cancel context.CancelFunc
}

type failDispatchIntentRepository struct {
	*MemoryRunRepository
	failure error
	cancel  context.CancelFunc
}

func (r *failDispatchIntentRepository) SaveRun(ctx context.Context, run *MissionRun) error {
	for _, pkg := range run.PackageRuns {
		if pkg.DispatchState == DispatchIntent {
			if r.cancel != nil {
				r.cancel()
			}
			if r.failure != nil {
				return r.failure
			}
			return ctx.Err()
		}
	}
	return r.MemoryRunRepository.SaveRun(ctx, run)
}

func (r *cancelParallelIntentRepository) SaveRun(ctx context.Context, run *MissionRun) error {
	for _, pkg := range run.PackageRuns {
		if pkg.DispatchState == DispatchIntent {
			r.cancel()
			return ctx.Err()
		}
	}
	return r.MemoryRunRepository.SaveRun(ctx, run)
}

func TestParallelIntentSaveCancellationDoesNotCreateFalseUnknownDispatch(t *testing.T) {
	base := NewMemoryRunRepository()
	ctx, cancel := context.WithCancel(context.Background())
	repo := &cancelParallelIntentRepository{MemoryRunRepository: base, cancel: cancel}
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-cancel-before-launch", ProjectID: "project", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "pkg-a-run", PackageID: "pkg-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "a"},
			{ID: "pkg-b-run", PackageID: "pkg-b", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "b"},
		},
	}
	if err := base.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	_, _, err := r.ExecuteNextStep(ctx, run.ID)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("parallel intent persistence cancellation returned %v", err)
	}
	persisted, getErr := base.GetRun(context.Background(), run.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	for _, pkg := range persisted.PackageRuns {
		if pkg.DispatchState != DispatchNone || pkg.DispatchID != "" {
			t.Fatalf("never-launched parallel intent became uncertain: %+v", pkg)
		}
	}
	if executor.executedCount() != 0 {
		t.Fatalf("provider ran after the intent checkpoint failed: %d", executor.executedCount())
	}
}

func TestSingleDispatchIntentSaveFailureDoesNotBlockOrRemediate(t *testing.T) {
	for _, tc := range []struct {
		name     string
		failure  error
		canceled bool
	}{
		{name: "canceled", canceled: true},
		{name: "transient repository error", failure: errors.New("temporary database failure")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := NewMemoryRunRepository()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			repo := &failDispatchIntentRepository{MemoryRunRepository: base, failure: tc.failure}
			if tc.canceled {
				repo.cancel = cancel
			}
			executor := &fakeExecutor{reviewOK: true}
			r := NewMissionRunner(repo, executor)
			now := time.Now().UTC()
			run := &MissionRun{
				ID: "run-single-intent-failed", ProjectID: "project", State: StateExecuting,
				Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
				PackageRuns: []PackageRun{{ID: "pkg-run", PackageID: "pkg", State: StateExecuting, CompiledPrompt: "implement", Workspace: t.TempDir(), AssignedAgent: "agent"}},
			}
			if err := base.SaveRun(context.Background(), run); err != nil {
				t.Fatal(err)
			}
			updated, _, err := r.ExecuteNextStep(ctx, run.ID)
			if !errors.Is(err, ErrDispatchIntentNotPersisted) {
				t.Fatalf("intent save failure was not surfaced: %v", err)
			}
			if tc.canceled && !errors.Is(err, context.Canceled) {
				t.Fatalf("intent cancellation cause was lost: %v", err)
			}
			persisted, getErr := base.GetRun(context.Background(), run.ID)
			if getErr != nil {
				t.Fatal(getErr)
			}
			pkg := persisted.PackageRuns[0]
			if updated.State != StateExecuting || persisted.State != StateExecuting || updated.NeedsHuman != nil || persisted.NeedsHuman != nil || pkg.DispatchState != DispatchNone || pkg.DispatchID != "" || pkg.NoProgressCount != 0 || pkg.State != StateExecuting {
				t.Fatalf("unsent single intent became blocked or remediated: updated=%+v persisted=%+v", updated, persisted)
			}
			if executor.executedCount() != 0 {
				t.Fatalf("provider launched without a durable intent: %d", executor.executedCount())
			}
		})
	}
}

func TestParallelGroupResumesCompletedSiblingWithoutReplay(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-completed-sibling", ProjectID: "project", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "pkg-a-run", PackageID: "pkg-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "replanned A"},
			{ID: "pkg-b-run", PackageID: "pkg-b", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "completed B", DispatchID: "dispatch-b", DispatchState: DispatchCompleted, AssignedRuntime: "runtime-b"},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if executor.executedCount() != 1 {
		t.Fatalf("parallel group replayed a completed sibling: execute count=%d", executor.executedCount())
	}
	if updated.PackageRuns[0].DispatchState != DispatchCompleted || updated.PackageRuns[1].State != StateTesting {
		t.Fatalf("completed sibling did not resume at testing: %+v", updated.PackageRuns)
	}
}

func TestParallelGroupKeepsReplayProhibitedSiblingBehindHumanReview(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-replay-prohibited-sibling", ProjectID: "project", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "pkg-a-run", PackageID: "pkg-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "replanned A"},
			{ID: "pkg-c-run", PackageID: "pkg-c", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "unsafe C", DispatchID: "dispatch-c", DispatchState: DispatchCompleted, AssignedRuntime: "runtime-c", ReplayProhibited: true},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if !errors.Is(err, ErrDispatchOutcomeUnknown) {
		t.Fatalf("replay-prohibited sibling was not held for review: %v", err)
	}
	if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.NeedsHuman.TaskID != "pkg-c" {
		t.Fatalf("human intervention did not target the unsafe sibling: %+v", updated.NeedsHuman)
	}
	if len(updated.NeedsHuman.Options) != 1 || updated.NeedsHuman.Options[0].Operation != InterventionVerifyCompletedWithoutReplay {
		t.Fatalf("unsafe completed sibling did not offer no-replay verification: %+v", updated.NeedsHuman.Options)
	}
	if executor.executedCount() != 0 || updated.PackageRuns[1].State != StateExecuting {
		t.Fatalf("unsafe sibling bypassed review or another package launched: executions=%d packages=%+v", executor.executedCount(), updated.PackageRuns)
	}
}

func TestParallelGroupDowngradesReplayProhibitedCompletionWithoutIdentity(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, &fakeExecutor{reviewOK: true})
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-parallel-replay-prohibited-missing-identity", ProjectID: "project", State: StateExecuting,
		Contract: DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{
			{ID: "pkg-a-run", PackageID: "pkg-a", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "a"},
			{ID: "pkg-c-run", PackageID: "pkg-c", State: StateExecuting, ParallelGroup: "g", CompiledPrompt: "c", DispatchState: DispatchCompleted, ReplayProhibited: true},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if !errors.Is(err, ErrDispatchOutcomeUnknown) {
		t.Fatalf("completed dispatch without identity did not require reconciliation: %v", err)
	}
	if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.NeedsHuman.TaskID != "pkg-c" {
		t.Fatalf("missing identity did not block the affected package: %+v", updated)
	}
	if got := updated.PackageRuns[1].DispatchState; got != DispatchUnknownExternalOutcome {
		t.Fatalf("completed dispatch without identity retained unsafe state %q", got)
	}
	if got := operationsOf(updated.NeedsHuman.Options); got != "REDO_STEP CONFIRM_EXTERNAL_COMPLETION" {
		t.Fatalf("missing identity offered an invalid completed-work option: %+v", updated.NeedsHuman.Options)
	}
}

type waitForCancellationExecutor struct{ fakeExecutor }

func (e *waitForCancellationExecutor) Allocate(ctx context.Context, _ *MissionRun, _ *PackageRun) (AllocationResult, error) {
	<-ctx.Done()
	return AllocationResult{}, ctx.Err()
}

type waitForDispatchStallExecutor struct {
	fakeExecutor
	unknown bool
}

func (e *waitForDispatchStallExecutor) Execute(ctx context.Context, _ *MissionRun, _ *PackageRun, _ string) (ExecutionResult, error) {
	<-ctx.Done()
	if e.unknown {
		return ExecutionResult{RuntimeID: "runtime-stalled", Failure: model.Failure{Kind: model.FailureNone}}, errors.New("provider outcome was interrupted")
	}
	return ExecutionResult{}, MarkDispatchNotSent(ctx.Err())
}

func TestMissionStallDuringProviderDispatchIsNotTreatedAsPause(t *testing.T) {
	for _, tc := range []struct {
		name     string
		parallel bool
		unknown  bool
	}{
		{name: "single dispatch not sent"},
		{name: "parallel dispatch not sent", parallel: true},
		{name: "single dispatch outcome unknown", unknown: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewMemoryRunRepository()
			executor := &waitForDispatchStallExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, unknown: tc.unknown}
			r := NewMissionRunner(repo, executor)
			now := time.Now().UTC()
			contract := DefaultAutonomyContract()
			contract.StallTimeoutSeconds = 1
			contract.MaxTotalIterations = 20
			packages := []PackageRun{{
				ID: "pkg-a-run", PackageID: "pkg-a", State: StateExecuting,
				AssignedAgent: "agent-a", Workspace: t.TempDir(), CompiledPrompt: "a",
			}}
			if tc.parallel {
				packages[0].ParallelGroup = "g"
				packages = append(packages, PackageRun{
					ID: "pkg-b-run", PackageID: "pkg-b", State: StateExecuting, ParallelGroup: "g",
					AssignedAgent: "agent-b", Workspace: t.TempDir(), CompiledPrompt: "b",
				})
			}
			run := &MissionRun{
				ID: "run-stall-dispatch-" + strings.ReplaceAll(tc.name, " ", "-"), ProjectID: "project",
				State: StateExecuting, Contract: contract, StartedAt: now, LastProgressAt: now, UpdatedAt: now,
				PackageRuns: packages,
			}
			if err := repo.SaveRun(context.Background(), run); err != nil {
				t.Fatal(err)
			}
			updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
			if err == nil {
				t.Fatal("stall deadline was returned as success")
			}
			if tc.unknown {
				if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.PackageRuns[0].DispatchState != DispatchUnknownExternalOutcome {
					t.Fatalf("stalled provider outcome lost human reconciliation: run=%+v err=%v", updated, err)
				}
				return
			}
			if !strings.Contains(err.Error(), "mission stalled") || updated.State != StateFailedNoProgress {
				t.Fatalf("provider stall was reported as a pause instead of a stall: run=%+v err=%v", updated, err)
			}
			for _, pkg := range updated.PackageRuns {
				if pkg.State != StateFailed {
					t.Fatalf("stalled in-flight package did not stop: %+v", pkg)
				}
			}
		})
	}
}

func TestMissionStallCancellationIsFinalizedAsStall(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &waitForCancellationExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-stall-cancel", ProjectID: "project", State: StateExecuting,
		Contract:  AutonomyContract{MaxTotalIterations: 10, StallTimeoutSeconds: 1},
		StartedAt: now.Add(-time.Minute), LastProgressAt: now.Add(-2 * time.Second), UpdatedAt: now.Add(-2 * time.Second),
		PackageRuns: []PackageRun{{ID: "pkg-run", PackageID: "pkg", State: StateAllocating}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err == nil || !strings.Contains(err.Error(), "mission stalled") {
		t.Fatalf("watchdog cancellation was reported as a user pause: %v", err)
	}
	if updated.State != StateFailedNoProgress || updated.PackageRuns[0].State != StateFailed {
		t.Fatalf("stalled mission was not finalized: %+v", updated)
	}
}

type waitForReviewNotSentExecutor struct{ fakeExecutor }

func (e *waitForReviewNotSentExecutor) Review(ctx context.Context, _ *MissionRun, _ *PackageRun) (ReviewVerdict, error) {
	<-ctx.Done()
	return ReviewVerdict{}, MarkDispatchNotSent(ctx.Err())
}

func TestReviewNotSentAtWatchdogDeadlineDoesNotBecomeUnknown(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &waitForReviewNotSentExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	contract := DefaultAutonomyContract()
	contract.StallTimeoutSeconds = 1
	run := &MissionRun{
		ID: "run-review-stall-not-sent", ProjectID: "project", State: StateExecuting,
		Contract: contract, StartedAt: now, LastProgressAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{
			ID: "pkg-run", PackageID: "pkg", State: StateReviewing, ReviewRequired: true,
			DispatchID: "implementation-dispatch", DispatchState: DispatchCompleted, AssignedRuntime: "runtime-implementation",
		}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err == nil || !strings.Contains(err.Error(), "mission stalled") {
		t.Fatalf("review watchdog stop was not finalized as a stall: %v", err)
	}
	pkg := updated.PackageRuns[0]
	if updated.State != StateFailedNoProgress || updated.NeedsHuman != nil {
		t.Fatalf("unsent review was misclassified as uncertain external work: run=%+v", updated)
	}
	if pkg.ReviewDispatchState != DispatchNone || pkg.ReviewReplayProhibited {
		t.Fatalf("unsent review left a false durable intent: %+v", pkg)
	}
}

func TestReviewNotSentDuringProtectedDispatchStallRequestsVerification(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &waitForReviewNotSentExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	contract := DefaultAutonomyContract()
	contract.StallTimeoutSeconds = 1
	run := &MissionRun{
		ID: "run-protected-review-stall-not-sent", ProjectID: "project", State: StateExecuting,
		Contract: contract, StartedAt: now, LastProgressAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{
			ID: "pkg-run", PackageID: "pkg", State: StateReviewing, ReviewRequired: true,
			DispatchID: "completed-implementation", DispatchState: DispatchCompleted,
			AssignedRuntime: "runtime-implementation", ReplayProhibited: true,
		}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err == nil || errors.Is(err, ErrDispatchOutcomeUnknown) || errors.Is(err, ErrReviewOutcomeUnknown) {
		t.Fatalf("known completed implementation was mislabeled as an uncertain external outcome: %v", err)
	}
	if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.NeedsHuman.ReasonCode != "COMPLETED_DISPATCH_STALLED" {
		t.Fatalf("completed work did not pause for verification without replay: %+v", updated)
	}
	if len(updated.NeedsHuman.Options) != 1 || updated.NeedsHuman.Options[0].Operation != InterventionVerifyCompletedWithoutReplay {
		t.Fatalf("completed work offered the wrong recovery: %+v", updated.NeedsHuman.Options)
	}
	pkg := updated.PackageRuns[0]
	if pkg.ReviewDispatchState != DispatchNone || pkg.ReviewReplayProhibited || pkg.DispatchID != "completed-implementation" || pkg.AssignedRuntime != "runtime-implementation" {
		t.Fatalf("stall lost or mislabeled review/implementation evidence: %+v", pkg)
	}
}

func TestStaleDispatchIntentAtEntryWatchdogBlocksForReconciliation(t *testing.T) {
	for _, tc := range []struct {
		name          string
		packageState  State
		reviewIntent  bool
		wantOperation InterventionOperation
		wantError     error
	}{
		{name: "implementation dispatch", packageState: StateExecuting, wantOperation: InterventionConfirmExternalOutcome, wantError: ErrDispatchOutcomeUnknown},
		{name: "independent review", packageState: StateReviewing, reviewIntent: true, wantOperation: InterventionRetryReview, wantError: ErrReviewOutcomeUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewMemoryRunRepository()
			executor := &fakeExecutor{reviewOK: true}
			r := NewMissionRunner(repo, executor)
			now := time.Now().UTC()
			contract := DefaultAutonomyContract()
			contract.StallTimeoutSeconds = 1
			pkg := PackageRun{
				ID: "pkg-run", PackageID: "pkg", State: tc.packageState,
				DispatchID: "dispatch-before-restart", DispatchState: DispatchIntent,
				AssignedAgent: "agent", CompiledPrompt: "resume safely", ReviewRequired: tc.reviewIntent,
			}
			if tc.reviewIntent {
				pkg.DispatchID = "completed-implementation"
				pkg.DispatchState = DispatchCompleted
				pkg.AssignedRuntime = "runtime-implementation"
				pkg.ReviewDispatchState = DispatchIntent
			}
			run := &MissionRun{
				ID: "run-stale-intent-" + strings.ReplaceAll(tc.name, " ", "-"), ProjectID: "project", State: StateExecuting,
				Contract: contract, StartedAt: now.Add(-time.Minute), LastProgressAt: now.Add(-2 * time.Second), UpdatedAt: now.Add(-2 * time.Second),
				PackageRuns: []PackageRun{pkg},
			}
			if err := repo.SaveRun(context.Background(), run); err != nil {
				t.Fatal(err)
			}
			updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("stale intent was failed without the matching reconciliation error: %v", err)
			}
			got := updated.PackageRuns[0]
			if updated.State != StateBlockedNeedsUser || updated.NeedsHuman == nil || updated.NeedsHuman.TaskID != "pkg" {
				t.Fatalf("stale intent did not retain a human reconciliation boundary: run=%+v package=%+v", updated, got)
			}
			want := string(tc.wantOperation)
			if tc.wantOperation == InterventionConfirmExternalOutcome {
				want = "REDO_STEP " + want
			}
			if operationsOf(updated.NeedsHuman.Options) != want {
				t.Fatalf("stale intent offered the wrong recovery: %+v", updated.NeedsHuman.Options)
			}
			if tc.reviewIntent {
				if got.ReviewDispatchState != DispatchUnknownExternalOutcome || !got.ReviewReplayProhibited {
					t.Fatalf("stale review intent did not preserve a review reconciliation boundary: %+v", got)
				}
			} else if got.DispatchState != DispatchUnknownExternalOutcome || !got.ReplayProhibited {
				t.Fatalf("stale implementation intent did not preserve a dispatch reconciliation boundary: %+v", got)
			}
			if executor.executedCount() != 0 || executor.reviewed != 0 {
				t.Fatalf("stale intent replayed provider work: execute=%d review=%d", executor.executedCount(), executor.reviewed)
			}
		})
	}
}

func TestRemediationPreservesCompletedDispatchIdentity(t *testing.T) {
	for _, tc := range []struct {
		name             string
		retryFrom        State
		replayProhibited bool
	}{
		{name: "completed replay-prohibited implementation", retryFrom: StateReviewing, replayProhibited: true},
		{name: "review-only retry", retryFrom: StateReviewing},
		{name: "replay-prohibited remediation", retryFrom: StateCompiling, replayProhibited: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := NewMemoryRunRepository()
			r := NewMissionRunner(repo, &fakeExecutor{reviewOK: true})
			now := time.Now().UTC()
			run := &MissionRun{
				ID: "run-preserve-dispatch-" + strings.ReplaceAll(tc.name, " ", "-"), ProjectID: "project", State: StateExecuting,
				Contract: DefaultAutonomyContract(), StartedAt: now, LastProgressAt: now, UpdatedAt: now,
				PackageRuns: []PackageRun{{
					ID: "pkg-run", PackageID: "pkg", State: StateRemediating, RetryFrom: tc.retryFrom,
					DispatchID: "completed-implementation", DispatchState: DispatchCompleted,
					AssignedRuntime: "runtime-implementation", ReplayProhibited: tc.replayProhibited,
					ReviewRuntimeID: "review-runtime-preserved",
				}},
			}
			if err := repo.SaveRun(context.Background(), run); err != nil {
				t.Fatal(err)
			}
			updated, _, err := r.ExecuteNextStep(context.Background(), run.ID)
			if err != nil {
				t.Fatal(err)
			}
			pkg := updated.PackageRuns[0]
			if pkg.State != tc.retryFrom || pkg.DispatchState != DispatchCompleted || pkg.DispatchID != "completed-implementation" || pkg.AssignedRuntime != "runtime-implementation" {
				t.Fatalf("remediation erased completed implementation evidence: %+v", pkg)
			}
			if pkg.ReplayProhibited != tc.replayProhibited {
				t.Fatalf("remediation changed replay protection: %+v", pkg)
			}
			if pkg.ReviewRuntimeID != "review-runtime-preserved" {
				t.Fatalf("remediation erased reviewer runtime evidence: %+v", pkg)
			}
		})
	}
}

func TestMissingCompletedDispatchIdentityOffersReconciliation(t *testing.T) {
	pkg := &PackageRun{PackageID: "pkg", State: StateTesting, DispatchState: DispatchCompleted, ReplayProhibited: true}
	options := interventionOptions("REPLAY_PROHIBITED", pkg)
	if len(options) != 1 || options[0].Operation != InterventionConfirmExternalOutcome {
		t.Fatalf("completed dispatch without identity offered an unusable option: %+v", options)
	}
	if err := applyInterventionOption(pkg, options[0]); err != nil {
		t.Fatalf("external completion reconciliation rejected a missing-identity checkpoint: %v", err)
	}
	if pkg.State != StateTesting || pkg.DispatchState != DispatchCompleted || !pkg.ReplayProhibited {
		t.Fatalf("manual reconciliation weakened no-replay state: %+v", pkg)
	}
}

func TestVerifyCompletedWithoutReplayRecoversFromPreExecutionStates(t *testing.T) {
	for _, state := range []State{StateAllocating, StateCompiling, StateRemediating} {
		t.Run(string(state), func(t *testing.T) {
			pkg := &PackageRun{
				PackageID: "pkg", State: state, DispatchState: DispatchCompleted,
				DispatchID: "completed-dispatch", AssignedRuntime: "completed-runtime", ReplayProhibited: true,
			}
			options := interventionOptions("COMPLETED_DISPATCH_STALLED", pkg)
			if len(options) != 1 || options[0].Operation != InterventionVerifyCompletedWithoutReplay {
				t.Fatalf("completed work did not offer no-replay verification from %s: %+v", state, options)
			}
			if err := applyInterventionOption(pkg, options[0]); err != nil {
				t.Fatalf("no-replay verification was rejected from %s: %v", state, err)
			}
			if pkg.State != StateTesting || pkg.DispatchState != DispatchCompleted || pkg.DispatchID != "completed-dispatch" || pkg.AssignedRuntime != "completed-runtime" || !pkg.ReplayProhibited {
				t.Fatalf("recovery weakened completed dispatch evidence: %+v", pkg)
			}
		})
	}
}

func TestResolveNoReplayInterventionFromCompilingResumesAtVerification(t *testing.T) {
	repo := NewMemoryRunRepository()
	executor := &fakeExecutor{reviewOK: true}
	r := NewMissionRunner(repo, executor)
	now := time.Now().UTC()
	contract := DefaultAutonomyContract()
	contract.RequireVerification = false
	pkg := PackageRun{
		ID: "pkg-run", PackageID: "pkg", State: StateCompiling,
		DispatchID: "completed-dispatch", DispatchState: DispatchCompleted,
		AssignedRuntime: "completed-runtime", ReplayProhibited: true,
	}
	option := interventionOptions("COMPLETED_DISPATCH_STALLED", &pkg)[0]
	run := &MissionRun{
		ID: "run-resolve-no-replay-from-compiling", ProjectID: "project", State: StateBlockedNeedsUser,
		Workspace: t.TempDir(), Contract: contract, StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{pkg},
		NeedsHuman: &HumanIntervention{
			ID: "intervention-completed-dispatch", ReasonCode: "COMPLETED_DISPATCH_STALLED", Version: 1,
			MissionID: "run-resolve-no-replay-from-compiling", TaskID: "pkg", Timestamp: now,
			Options: []InterventionOption{option},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	resolved, err := r.ResolveIntervention(context.Background(), run.ID, run.NeedsHuman.ID, run.NeedsHuman.Version, option.ID, "tester")
	if err != nil {
		t.Fatalf("no-replay intervention was rejected from COMPILING: %v", err)
	}
	if resolved.PackageRuns[0].State != StateTesting {
		t.Fatalf("no-replay intervention did not skip back to verification: %+v", resolved.PackageRuns[0])
	}
	completed, done, err := r.ExecuteNextStep(context.Background(), run.ID)
	if err != nil || !done || completed.State != StateCompletedVerified {
		t.Fatalf("verification after no-replay intervention did not complete: run=%+v done=%v err=%v", completed, done, err)
	}
	if executor.executedCount() != 0 {
		t.Fatalf("no-replay intervention dispatched implementation again: %d executions", executor.executedCount())
	}
	finalPackage := completed.PackageRuns[0]
	if finalPackage.DispatchID != "completed-dispatch" || finalPackage.AssignedRuntime != "completed-runtime" || !finalPackage.ReplayProhibited {
		t.Fatalf("verification discarded completed dispatch identity or replay protection: %+v", finalPackage)
	}
}

func TestMissionCancellationDuringGlobalEvidenceDoesNotFailRun(t *testing.T) {
	repo := NewMemoryRunRepository()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	executor := &cancelStageExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, stage: "global-evidence", cancel: cancel}
	r := NewMissionRunner(repo, executor)
	contract := DefaultAutonomyContract()
	contract.GlobalVerificationCommands = []string{verificationSuccessCommand()}
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-global-evidence-cancel", ProjectID: "project", Workspace: t.TempDir(),
		State: StateExecuting, Autonomous: true, Contract: contract, StartedAt: now, UpdatedAt: now,
		PackageRuns: []PackageRun{{ID: "pkg-run", PackageID: "pkg", State: StateVerified, Workspace: t.TempDir()}},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	_, _, err := r.ExecuteNextStep(ctx, run.ID)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("global evidence cancellation returned %v", err)
	}
	persisted, getErr := repo.GetRun(context.Background(), run.ID)
	if getErr != nil {
		t.Fatal(getErr)
	}
	if persisted.State == StateFailed || persisted.State == StateFailedVerification || persisted.State == StateFailedNoProgress {
		t.Fatalf("global verification pause became terminal failure: %+v", persisted)
	}
}
