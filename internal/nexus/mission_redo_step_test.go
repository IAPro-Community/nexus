package nexus

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

// redoStepExecutor runs "dep" and then "main", whose first attempt is
// interrupted. A fixed workspace stands for an Agent the person chose.
type redoStepExecutor struct {
	t              *testing.T
	canonical      string
	depWorkspace   string
	fixedWorkspace string
	allocations    int
	attempts       int
	sawDependency  []bool
	attempt        func(number int, workspace string) error
}

func (e *redoStepExecutor) Allocate(ctx context.Context, run *runner.MissionRun, pkg *runner.PackageRun) (runner.AllocationResult, error) {
	if pkg.PackageID == "dep" {
		return runner.AllocationResult{AgentID: "dep-agent", Workspace: e.depWorkspace}, nil
	}
	e.allocations++
	workspace := e.fixedWorkspace
	if workspace == "" {
		workspace = integrationTestWorktree(e.t, e.canonical, fmt.Sprintf("redo-%d", e.allocations))
	}
	if run.Autonomous && stepWorkspaceIsNew(pkg, workspace) {
		if err := prepareAutonomousPackageWorkspace(ctx, run, pkg, e.canonical, workspace); err != nil {
			return runner.AllocationResult{}, err
		}
	}
	return runner.AllocationResult{AgentID: fmt.Sprintf("agent-%d", e.allocations), Workspace: workspace}, nil
}

func (*redoStepExecutor) Compile(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.PromptArtifact, error) {
	return runner.PromptArtifact{VersionID: "v", Content: "p"}, nil
}

func (e *redoStepExecutor) Execute(_ context.Context, _ *runner.MissionRun, pkg *runner.PackageRun, _ string) (runner.ExecutionResult, error) {
	if pkg.PackageID == "dep" {
		writeIntegrationFile(e.t, e.depWorkspace, "backend.txt", "from the previous step\n")
		return runner.ExecutionResult{RuntimeID: "runtime-dep"}, nil
	}
	e.attempts++
	_, err := os.Stat(filepath.Join(pkg.Workspace, "backend.txt"))
	e.sawDependency = append(e.sawDependency, err == nil)
	if err := e.attempt(e.attempts, pkg.Workspace); err != nil {
		return runner.ExecutionResult{}, err
	}
	return runner.ExecutionResult{RuntimeID: fmt.Sprintf("runtime-%d", e.attempts)}, nil
}

func (*redoStepExecutor) Review(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.ReviewVerdict, error) {
	return runner.ReviewVerdict{ReviewerAgentID: "reviewer", Approved: true}, nil
}

// redoneRun runs until the interruption, asks to redo the step and returns the
// finished run with what it delivers.
func redoneRun(t *testing.T, n *Nexus, e *redoStepExecutor, projectID string, main runner.PackageSpec) (*runner.MissionRun, runner.DeliveryIntegrationEvidence) {
	t.Helper()
	ctx := context.Background()
	missions := runner.NewMissionRunner(runner.NewMemoryRunRepository(), e)
	contract := runner.DefaultAutonomyContract()
	contract.VerificationCommands = []string{"true"}
	steps := []runner.PackageSpec{{ID: "dep", PhaseID: "p", Title: "dep", Goal: "g", Role: "implementer"}, main}
	run, err := missions.StartMissionRun(ctx, runner.PlanSpec{ID: "plan", ProjectID: projectID, Revision: 1, Packages: steps, Autonomous: true}, e.canonical, contract, "")
	if err != nil {
		t.Fatal(err)
	}
	run, _ = missions.RunToTerminal(ctx, run.ID)
	if run.State != runner.StateBlockedNeedsUser || run.NeedsHuman == nil {
		t.Fatalf("the interrupted step must wait for a decision: %s %q", run.State, run.PausedReason)
	}
	if _, err := missions.ResolveIntervention(ctx, run.ID, run.NeedsHuman.ID, run.NeedsHuman.Version, "redo-step", "person"); err != nil {
		t.Fatal(err)
	}
	run, _ = missions.RunToTerminal(ctx, run.ID)
	for _, pkg := range run.PackageRuns {
		if pkg.State != runner.StateVerified {
			t.Fatalf("step %s ended in %s: %s (run %s: %+v)", pkg.PackageID, pkg.State, pkg.ErrorMessage, run.State, run.NeedsHuman)
		}
	}
	delivery, err := (&nexusPackageExecutor{n: n}).IntegrateDelivery(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	return run, delivery
}

func TestRedoneStepReceivesThePreviousStepsAgain(t *testing.T) {
	n, _, project, _ := integrationTestProject(t)
	e := &redoStepExecutor{t: t, canonical: project.CanonicalPath, depWorkspace: integrationTestWorktree(t, project.CanonicalPath, "dep")}
	e.attempt = func(number int, workspace string) error {
		if number == 1 {
			return errors.New("interrupted")
		}
		writeIntegrationFile(t, workspace, "main.txt", "done\n")
		return nil
	}
	_, delivery := redoneRun(t, n, e, project.ID, runner.PackageSpec{ID: "main", PhaseID: "p", Title: "main", Goal: "g", Role: "implementer", AssignmentStrategy: "AUTO", Dependencies: []string{"dep"}})
	if !slices.Equal(e.sawDependency, []bool{true, true}) {
		t.Fatalf("the previous step's files were not in every attempt: %v", e.sawDependency)
	}
	if got := readIntegrationFile(t, delivery.Workspace, "backend.txt"); got != "from the previous step\n" {
		t.Fatalf("the delivery lost the previous step: %q", got)
	}
}

func TestRedoneStepDeliversWhatItWroteBeforeTheInterruption(t *testing.T) {
	for name, second := range map[string]string{"continues": "part2.txt", "had already finished": ""} {
		t.Run(name, func(t *testing.T) {
			n, _, project, _ := integrationTestProject(t)
			e := &redoStepExecutor{t: t, canonical: project.CanonicalPath, depWorkspace: integrationTestWorktree(t, project.CanonicalPath, "dep"), fixedWorkspace: integrationTestWorktree(t, project.CanonicalPath, "chosen")}
			e.attempt = func(number int, workspace string) error {
				if number == 1 {
					writeIntegrationFile(t, workspace, "part1.txt", "before the interruption\n")
					return errors.New("interrupted")
				}
				if second != "" {
					writeIntegrationFile(t, workspace, second, "after it\n")
				}
				return nil
			}
			run, delivery := redoneRun(t, n, e, project.ID, runner.PackageSpec{ID: "main", PhaseID: "p", Title: "main", Goal: "g", Role: "implementer", AssignmentStrategy: "EXISTING", AgentAllocation: "agent-1"})
			receipt := run.PackageRuns[1].WorkReceipt
			for _, file := range []string{"part1.txt", second} {
				if file != "" && (!slices.Contains(delivery.ChangedFiles, file) || !slices.Contains(receipt.ChangedFiles, file)) {
					t.Fatalf("%s is missing: delivery %v, receipt %v", file, delivery.ChangedFiles, receipt.ChangedFiles)
				}
			}
		})
	}
}

func TestDeliveryWithoutChangesIsValidOnlyWhenAccepted(t *testing.T) {
	n, _, project, base := integrationTestProject(t)
	run := &runner.MissionRun{ID: "run-empty", ProjectID: project.ID, PackageRuns: []runner.PackageRun{{
		PackageID: "one", State: runner.StateVerified, Workspace: integrationTestWorktree(t, project.CanonicalPath, "empty"),
		WorkReceipt: &runner.WorkReceipt{Status: "VERIFIED", BaseRevision: base},
	}}}
	executor := &nexusPackageExecutor{n: n}
	if _, err := executor.IntegrateDelivery(context.Background(), run); err == nil {
		t.Fatal("an unexplained empty delivery must be refused")
	}
	run.PackageRuns[0].NoChangesAccepted = true
	if delivery, err := executor.IntegrateDelivery(context.Background(), run); err != nil || len(delivery.ChangedFiles) != 0 {
		t.Fatalf("an accepted empty delivery must be valid: %+v %v", delivery, err)
	}
}
