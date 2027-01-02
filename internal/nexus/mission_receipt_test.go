package nexus

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

// receiptExecutor works in one folder; work is what each attempt does there.
type receiptExecutor struct {
	workspace string
	attempts  int
	work      func(attempt int, workspace string)
}

func (e *receiptExecutor) Allocate(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.AllocationResult, error) {
	return runner.AllocationResult{AgentID: "agent", Workspace: e.workspace}, nil
}

func (*receiptExecutor) Compile(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.PromptArtifact, error) {
	return runner.PromptArtifact{VersionID: "v", Content: "p"}, nil
}

func (e *receiptExecutor) Execute(context.Context, *runner.MissionRun, *runner.PackageRun, string) (runner.ExecutionResult, error) {
	e.attempts++
	e.work(e.attempts, e.workspace)
	return runner.ExecutionResult{RuntimeID: "runtime"}, nil
}

func (*receiptExecutor) Review(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.ReviewVerdict, error) {
	return runner.ReviewVerdict{ReviewerAgentID: "reviewer", Approved: true}, nil
}

// The person brings to the project only the files of the receipt, so one that is
// missing there is verified work left behind.
func TestReceiptListsEverythingTheStepChanged(t *testing.T) {
	for name, scenario := range map[string]struct {
		finalCheck string
		work       func(attempt int, workspace string)
		want       []string
	}{
		"redone after the final check failed": {
			finalCheck: "test -f second.txt",
			work: func(attempt int, workspace string) {
				writeIntegrationFile(t, workspace, []string{"first.txt", "second.txt"}[attempt-1], "x")
			},
			want: []string{"first.txt", "second.txt"},
		},
		"part committed and part not": {
			finalCheck: "true",
			work: func(_ int, workspace string) {
				writeIntegrationFile(t, workspace, "committed.txt", "x")
				runIntegrationGit(t, workspace, "add", ".")
				runIntegrationGit(t, workspace, "commit", "-m", "part")
				writeIntegrationFile(t, workspace, "loose.txt", "x")
			},
			want: []string{"committed.txt", "loose.txt"},
		},
		"renamed": {
			finalCheck: "true",
			work:       func(_ int, workspace string) { runIntegrationGit(t, workspace, "mv", "shared.txt", "renamed.txt") },
			want:       []string{"renamed.txt", "shared.txt"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, project, _ := integrationTestProject(t)
			missions := runner.NewMissionRunner(runner.NewMemoryRunRepository(), &receiptExecutor{workspace: integrationTestWorktree(t, project.CanonicalPath, "one"), work: scenario.work})
			contract := runner.DefaultAutonomyContract()
			contract.VerificationCommands = []string{"true"}
			contract.GlobalVerificationCommands = []string{scenario.finalCheck}
			step := runner.PackageSpec{ID: "one", PhaseID: "p", Title: "one", Goal: "g", Role: "implementer"}
			run, err := missions.StartMissionRun(context.Background(), runner.PlanSpec{ID: "plan", ProjectID: project.ID, Revision: 1, Packages: []runner.PackageSpec{step}}, project.CanonicalPath, contract, "")
			if err != nil {
				t.Fatal(err)
			}
			run, _ = missions.RunToTerminal(context.Background(), run.ID)
			if run.State != runner.StateCompletedVerified {
				t.Fatalf("run ended in %s: %s", run.State, run.PausedReason)
			}
			if got := run.PackageRuns[0].WorkReceipt.ChangedFiles; !slices.Equal(got, scenario.want) {
				t.Fatalf("receipt lists %v, want %v", got, scenario.want)
			}
		})
	}
}

func TestDeliveryRemovesTheOldNameOfARenamedFile(t *testing.T) {
	n, _, project, base := integrationTestProject(t)
	renamed := integrationTestWorktree(t, project.CanonicalPath, "renamed")
	other := integrationTestWorktree(t, project.CanonicalPath, "other")
	runIntegrationGit(t, renamed, "mv", "shared.txt", "renamed.txt")
	writeIntegrationFile(t, other, "other.txt", "x")
	run := &runner.MissionRun{ID: "run-renamed", ProjectID: project.ID, PackageRuns: []runner.PackageRun{
		integrationVerifiedPackage("a", renamed, base, nil, nil), integrationVerifiedPackage("b", other, base, nil, nil),
	}}
	delivery, err := (&nexusPackageExecutor{n: n}).IntegrateDelivery(context.Background(), run)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(delivery.Workspace, "shared.txt")); !os.IsNotExist(err) {
		t.Fatalf("the old name is still in the delivery: %v", err)
	}
}
