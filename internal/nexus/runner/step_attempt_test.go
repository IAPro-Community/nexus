package runner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/executil"
)

func operationsOf(options []InterventionOption) string {
	names := make([]string, 0, len(options))
	for _, option := range options {
		names = append(names, string(option.Operation))
	}
	return strings.Join(names, " ")
}

func stepGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.txt"), []byte("before"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "base"}} {
		if out, err := executil.GitCommandContext(context.Background(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return dir
}

// writingExecutor changes a file only from the given execution on.
type writingExecutor struct {
	fakeExecutor
	writesFrom int
}

func (e *writingExecutor) Execute(ctx context.Context, run *MissionRun, pkg *PackageRun, prompt string) (ExecutionResult, error) {
	result, err := e.fakeExecutor.Execute(ctx, run, pkg, prompt)
	if err == nil && e.writesFrom > 0 && e.executedCount() >= e.writesFrom {
		err = os.WriteFile(filepath.Join(run.Workspace, "main.txt"), []byte("after"), 0o600)
	}
	return result, err
}

func startImplementation(t *testing.T, exec PackageExecutor) (*MissionRunner, *MissionRun) {
	t.Helper()
	r := NewMissionRunner(NewMemoryRunRepository(), exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := r.StartMissionRun(context.Background(), PlanSpec{ID: "plan", ProjectID: "project", Revision: 1, Packages: []PackageSpec{
		{ID: "code", PhaseID: "p", Title: "Code", Goal: "Change", RequiredEvidence: []string{implementedEvidence}},
	}}, stepGitRepo(t), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	return r, run
}

func runUntilStop(t *testing.T, r *MissionRunner, id string) *MissionRun {
	t.Helper()
	run, _ := r.RunToTerminal(context.Background(), id)
	if run == nil {
		t.Fatal("no run")
	}
	return run
}

func TestImplementationWithoutChangesAsksInsteadOfBeingVerified(t *testing.T) {
	exec := &writingExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, writesFrom: 2}
	r, run := startImplementation(t, exec)
	run = runUntilStop(t, r, run.ID)
	if run.State != StateBlockedNeedsUser || run.NeedsHuman.ReasonCode != ReasonNoChangesProduced {
		t.Fatalf("run = %s %+v", run.State, run.NeedsHuman)
	}
	if got := operationsOf(run.NeedsHuman.Options); got != "REDO_STEP ACCEPT_NO_CHANGES" {
		t.Fatalf("options = %s", got)
	}
	if _, err := r.ResolveIntervention(context.Background(), run.ID, run.NeedsHuman.ID, 1, "redo-step", "me"); err != nil {
		t.Fatal(err)
	}
	run = runUntilStop(t, r, run.ID)
	if run.State != StateCompletedVerified || exec.executedCount() != 2 {
		t.Fatalf("after redo: %s, executions = %d, %+v", run.State, exec.executedCount(), run.NeedsHuman)
	}
	if got := run.PackageRuns[0].WorkReceipt.ChangedFiles; len(got) != 1 || got[0] != "main.txt" {
		t.Fatalf("changed files = %v", got)
	}
}

func TestImplementationWithoutChangesCanBeAcceptedOnce(t *testing.T) {
	exec := &writingExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r, run := startImplementation(t, exec)
	run = runUntilStop(t, r, run.ID)
	if _, err := r.ResolveIntervention(context.Background(), run.ID, run.NeedsHuman.ID, 1, "accept-no-changes", "me"); err != nil {
		t.Fatal(err)
	}
	run = runUntilStop(t, r, run.ID)
	if run.State != StateCompletedVerified || exec.executedCount() != 1 {
		t.Fatalf("after accepting: %s, executions = %d", run.State, exec.executedCount())
	}
}

func TestConfirmedInterruptedStepStillNeedsChanges(t *testing.T) {
	exec := &writingExecutor{fakeExecutor: fakeExecutor{reviewOK: true}}
	r, run := startImplementation(t, exec)
	for range 3 { // ready, allocating and compiling
		var err error
		if run, _, err = r.ExecuteNextStep(context.Background(), run.ID); err != nil {
			t.Fatal(err)
		}
	}
	run.PackageRuns[0].DispatchID, run.PackageRuns[0].DispatchState = "dispatch", DispatchIntent
	if err := r.repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	run = runUntilStop(t, r, run.ID)
	if _, err := r.ResolveIntervention(context.Background(), run.ID, run.NeedsHuman.ID, 1, "confirm-external-completion", "me"); err != nil {
		t.Fatal(err)
	}
	run = runUntilStop(t, r, run.ID)
	if run.State != StateBlockedNeedsUser || run.NeedsHuman.ReasonCode != ReasonNoChangesProduced {
		t.Fatalf("confirmation alone verified the step: %s %+v", run.State, run.NeedsHuman)
	}
}

func TestPausedStepIsExplainedAndCanBeRedone(t *testing.T) {
	run := &MissionRun{State: StateBlockedNeedsUser, Contract: DefaultAutonomyContract(),
		PackageRuns: []PackageRun{{PackageID: "a", State: StateExecuting, AssignmentStrategy: "AUTO", Attempt: 1, ReplayProhibited: true, DispatchState: DispatchFailed, ErrorMessage: "provider failed"}},
		NeedsHuman:  &HumanIntervention{ID: "i", Version: 1, TaskID: "a", ReasonCode: "PROVIDER_FAILURE_REPLAY_UNPROVEN", Timestamp: time.Now(), Options: uncertainAttemptOptions("a")},
	}
	ExplainPausedStep(run, "paused by me")
	if run.NeedsHuman.ReasonCode != ReasonPausedDuringStep || strings.Contains(run.PackageRuns[0].ErrorMessage, "provider") || run.PausedReason != "paused by me" {
		t.Fatalf("pause was not explained: %+v", run)
	}
	pkg := &run.PackageRuns[0]
	if err := applyInterventionOption(pkg, run.NeedsHuman.Options[0]); err != nil {
		t.Fatal(err)
	}
	if pkg.State != StateAllocating || pkg.DispatchState != DispatchNone || pkg.ReplayProhibited || pkg.AssignmentStrategy != "CREATE" || pkg.Attempt != 2 {
		t.Fatalf("step was not prepared to run again: %+v", pkg)
	}
	pkg.State = StateVerified
	if err := applyInterventionOption(pkg, run.NeedsHuman.Options[0]); err == nil {
		t.Fatal("a verified step must not run again")
	}
}

func TestStoredDefaultContractsAllowRedo(t *testing.T) {
	stored := AutonomyContract{AllowedHumanOperations: []InterventionOperation{InterventionRetrySafePackage, InterventionReplanPackage, InterventionConfirmExternalOutcome, InterventionVerifyCompletedWithoutReplay, InterventionRetryReview}}
	if !stored.AllowsHumanOperation(InterventionRedoStep) {
		t.Fatal("a run started by the previous version cannot be redone")
	}
	restricted := AutonomyContract{AllowedHumanOperations: []InterventionOperation{InterventionRetryReview}}
	if restricted.AllowsHumanOperation(InterventionRedoStep) {
		t.Fatal("a restricted contract was widened")
	}
}

func TestOnlyStepsThatMustChangeFilesAreAskedAboutIt(t *testing.T) {
	for name, tc := range map[string]struct {
		pkg  PackageRun
		want bool
	}{
		"composer step":  {PackageRun{Role: "implementer"}, true},
		"typed step":     {PackageRun{Role: "developer", PhaseType: "implementation"}, true},
		"team evidence":  {PackageRun{RequiredEvidence: []string{implementedEvidence}}, true},
		"documentation":  {PackageRun{Role: "writer"}, false},
		"review":         {PackageRun{Role: "implementer", PhaseType: phaseReview}, false},
		"no description": {PackageRun{}, false},
	} {
		if got := mustImplement(&tc.pkg); got != tc.want {
			t.Errorf("%s = %t", name, got)
		}
	}
}

// A question left open by the previous version only knew how to continue.
func TestAnOpenQuestionOfAnEarlierVersionCanRedoTheStep(t *testing.T) {
	question := func(state DispatchState, operation InterventionOperation) *MissionRun {
		return &MissionRun{State: StateBlockedNeedsUser,
			PackageRuns: []PackageRun{{PackageID: "a", DispatchState: state}},
			NeedsHuman:  &HumanIntervention{ID: "i", TaskID: "a", Options: []InterventionOption{{ID: "old", Operation: operation, PackageID: "a"}}},
		}
	}
	for _, test := range []struct {
		run  *MissionRun
		want string
	}{
		{question(DispatchFailed, InterventionConfirmExternalOutcome), "REDO_STEP CONFIRM_EXTERNAL_COMPLETION"},
		{question(DispatchUnknownExternalOutcome, InterventionConfirmExternalOutcome), "REDO_STEP CONFIRM_EXTERNAL_COMPLETION"},
		{question(DispatchCompleted, InterventionConfirmExternalOutcome), "CONFIRM_EXTERNAL_COMPLETION"},
		{question(DispatchFailed, InterventionRetryReview), "RETRY_REVIEW"},
	} {
		UpgradeIntervention(test.run)
		if got := operationsOf(test.run.NeedsHuman.Options); got != test.want {
			t.Errorf("%s: options = %s, want %s", test.run.PackageRuns[0].DispatchState, got, test.want)
		}
	}
}

func startTwoSteps(t *testing.T, exec PackageExecutor, firstEvidence []string) (*MissionRunner, *MissionRun) {
	t.Helper()
	r := NewMissionRunner(NewMemoryRunRepository(), exec)
	contract := DefaultAutonomyContract()
	contract.VerificationCommands = []string{verificationSuccessCommand()}
	run, err := r.StartMissionRun(context.Background(), PlanSpec{ID: "plan", ProjectID: "project", Revision: 1, Packages: []PackageSpec{
		{ID: "design", PhaseID: "p", Title: "Design", Goal: "Change", RequiredEvidence: firstEvidence},
		{ID: "code", PhaseID: "p", Title: "Code", Goal: "Change", Dependencies: []string{"design"}, RequiredEvidence: []string{implementedEvidence}},
	}}, stepGitRepo(t), contract, "")
	if err != nil {
		t.Fatal(err)
	}
	return r, run
}

// A planning step that already did the work leaves the implementation with nothing to change.
func TestImplementationDoneByAnEarlierPlanningStepIsNotAsked(t *testing.T) {
	exec := &writingExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, writesFrom: 1}
	r, run := startTwoSteps(t, exec, nil)
	run = runUntilStop(t, r, run.ID)
	if run.State != StateCompletedVerified {
		t.Fatalf("run = %s %+v", run.State, run.NeedsHuman)
	}
}

// Another implementation step's changes say nothing about this one.
func TestSecondImplementationStepStillNeedsItsOwnChanges(t *testing.T) {
	exec := &writingExecutor{fakeExecutor: fakeExecutor{reviewOK: true}, writesFrom: 1}
	r, run := startTwoSteps(t, exec, []string{implementedEvidence})
	run = runUntilStop(t, r, run.ID)
	if run.State != StateBlockedNeedsUser || run.NeedsHuman.ReasonCode != ReasonNoChangesProduced || run.NeedsHuman.TaskID != "code" {
		t.Fatalf("run = %s %+v", run.State, run.NeedsHuman)
	}
}
