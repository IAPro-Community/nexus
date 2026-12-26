package nexus

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type restartProbeExecutor struct {
	executed atomic.Int32
}

type blockingInterventionExecutor struct {
	entered chan struct{}
	release chan struct{}
	once    sync.Once
}

func (*blockingInterventionExecutor) Allocate(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.AllocationResult, error) {
	return runner.AllocationResult{AgentID: "agent-blocking", Workspace: "."}, nil
}

func (*blockingInterventionExecutor) Compile(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.PromptArtifact, error) {
	return runner.PromptArtifact{VersionID: "prompt-blocking", Content: "continue"}, nil
}

func (e *blockingInterventionExecutor) Execute(context.Context, *runner.MissionRun, *runner.PackageRun, string) (runner.ExecutionResult, error) {
	e.once.Do(func() { close(e.entered) })
	<-e.release
	return runner.ExecutionResult{RuntimeID: "runtime-blocking"}, nil
}

func (*blockingInterventionExecutor) Review(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.ReviewVerdict, error) {
	return runner.ReviewVerdict{Approved: true, ReviewerAgentID: "reviewer-blocking", ReviewedAt: time.Now().UTC()}, nil
}

func TestDuplicateInterventionResolutionCannotReplaceActiveWorkerLease(t *testing.T) {
	ctx := context.Background()
	st, err := store.Open(filepath.Join(t.TempDir(), "duplicate-resolution-live-worker.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "Live worker", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Live worker plan"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	interventionID, optionID, version := "intervention-live", "replan-package", 3
	key := runner.InterventionIdempotencyKey("run-live", interventionID, version, optionID)
	run := &runner.MissionRun{
		ID: "run-live", PlanID: plan.ID, PlanRevision: plan.CurrentRevision, ProjectID: project.ID,
		State: runner.StateExecuting, Contract: runner.DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []runner.PackageRun{{
			ID: "pkg-run-live", PackageID: "pkg", State: runner.StateExecuting,
			AssignedAgent: "agent-live", Workspace: t.TempDir(), CompiledPrompt: "continue",
		}},
		NeedsHuman: &runner.HumanIntervention{
			ID: interventionID, Version: version, MissionID: "run-live", TaskID: "pkg", Timestamp: now,
			Resolved: true, ResolutionDecision: optionID, ResolutionChosen: string(runner.InterventionReplanPackage),
			Resolution: &runner.InterventionResolution{
				InterventionID: interventionID, Version: version, OptionID: optionID,
				IdempotencyKey: key, ResolvedAt: now, ResolvedBy: "user",
			},
		},
	}
	repo := newStoreRunRepository(st)
	if err := repo.SaveRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	executor := &blockingInterventionExecutor{entered: make(chan struct{}), release: make(chan struct{})}
	missionRunner := runner.NewMissionRunner(repo, executor)
	workerResult := make(chan error, 1)
	go func() {
		_, _, stepErr := missionRunner.ExecuteNextStep(ctx, run.ID)
		workerResult <- stepErr
	}()
	select {
	case <-executor.entered:
	case <-time.After(5 * time.Second):
		close(executor.release)
		t.Fatal("worker did not enter its provider operation")
	}

	duplicate, created, err := missionRunner.ResolveInterventionWithOutcome(ctx, run.ID, interventionID, version, optionID, "retrying-client")
	if err != nil || created || duplicate == nil {
		close(executor.release)
		t.Fatalf("duplicate resolution should be idempotent while worker is active: run=%+v created=%v err=%v", duplicate, created, err)
	}
	close(executor.release)
	select {
	case err := <-workerResult:
		if err != nil {
			t.Fatalf("duplicate resolution invalidated active worker fencing: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("active worker did not finish after duplicate resolution")
	}
	persisted, err := repo.GetRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if persisted.PackageRuns[0].DispatchState != runner.DispatchCompleted || persisted.PackageRuns[0].AssignedRuntime != "runtime-blocking" {
		t.Fatalf("active worker lost its completed provider result: %+v", persisted.PackageRuns[0])
	}
}

func (e *restartProbeExecutor) Allocate(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.AllocationResult, error) {
	return runner.AllocationResult{AgentID: "agent-restart", Workspace: "."}, nil
}

func (e *restartProbeExecutor) Compile(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.PromptArtifact, error) {
	return runner.PromptArtifact{VersionID: "prompt-restart", Content: "resume"}, nil
}

func (e *restartProbeExecutor) Execute(context.Context, *runner.MissionRun, *runner.PackageRun, string) (runner.ExecutionResult, error) {
	e.executed.Add(1)
	return runner.ExecutionResult{RuntimeID: "runtime-restart"}, nil
}

func (e *restartProbeExecutor) Review(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.ReviewVerdict, error) {
	return runner.ReviewVerdict{Approved: true, ReviewerAgentID: "reviewer-restart", ReviewedAt: time.Now().UTC()}, nil
}

func TestInterventionResolutionSurvivesStoreReopen(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "nexus.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	project, err := st.CreateProject(store.Project{Name: "Resume", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Resume plan"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	contract := runner.DefaultAutonomyContract()
	contract.RequireVerification = false
	run := &runner.MissionRun{
		ID: "run-restart", PlanID: plan.ID, PlanRevision: plan.CurrentRevision, ProjectID: project.ID,
		State: runner.StateBlockedNeedsUser, Contract: contract, StartedAt: now, UpdatedAt: now,
		PackageRuns: []runner.PackageRun{{
			ID: "pkg", PackageID: "pkg", State: runner.StateFailed, DispatchState: runner.DispatchFailedBeforeDispatch,
			RoutingDecisionJSON: `{"task_id":"pkg","selected_provider":"agy","selected_profile":"frontend","selected_model":"medium","reason":"task-aware fallback"}`,
		}},
		NeedsHuman: &runner.HumanIntervention{
			ID: "intervention-restart", Version: 7, MissionID: "run-restart", TaskID: "pkg", Timestamp: now,
			Options: []runner.InterventionOption{{ID: "replan-package", Operation: runner.InterventionReplanPackage, PackageID: "pkg"}},
		},
	}
	repo := newStoreRunRepository(st)
	if err := repo.SaveRun(ctx, run); err != nil {
		t.Fatal(err)
	}
	first, created, err := runner.NewMissionRunner(repo, nil).ResolveInterventionWithOutcome(ctx, run.ID, "intervention-restart", 7, "replan-package", "user-1")
	if err != nil || !created {
		t.Fatalf("first resolution failed: created=%v err=%v", created, err)
	}
	if first.ResumeRequest == nil || first.ResumeRequest.Status != "PENDING" {
		t.Fatalf("resume request was not durably pending: %+v", first.ResumeRequest)
	}
	events, err := st.ListMissionRunEvents(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].EventType != "human_intervention.resolved" || events[1].EventType != "mission.resume_requested" {
		t.Fatalf("expected atomic resolution outbox, got %+v", events)
	}
	// Explicit close before reopen to simulate process restart.
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	reopenedRepo := newStoreRunRepository(reopened)
	loaded, err := reopenedRepo.GetRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.NeedsHuman == nil || loaded.NeedsHuman.Resolution == nil || loaded.NeedsHuman.Resolution.OptionID != "replan-package" {
		t.Fatalf("canonical resolution did not survive restart: %+v", loaded.NeedsHuman)
	}
	if loaded.ResumeRequest == nil || loaded.ResumeRequest.IdempotencyKey == "" || loaded.ResumeRequest.Status != "PENDING" {
		t.Fatalf("durable resume request did not survive restart: %+v", loaded.ResumeRequest)
	}
	if loaded.PackageRuns[0].RoutingDecisionJSON == "" {
		t.Fatal("persisted routing decision was lost across restart")
	}
	report, err := BuildRoutingDecisionReport(loaded)
	if err != nil {
		t.Fatalf("reloaded routing decision was not explainable: %v", err)
	}
	if len(report.Decisions) != 1 || report.Decisions[0].Decision.SelectedModel != "medium" {
		t.Fatalf("unexpected reloaded routing report: %+v", report)
	}
	duplicate, created, err := runner.NewMissionRunner(reopenedRepo, nil).ResolveInterventionWithOutcome(ctx, run.ID, "intervention-restart", 7, "replan-package", "another-retry")
	if err != nil || created {
		t.Fatalf("duplicate resolution was not semantic idempotent: created=%v err=%v", created, err)
	}
	if duplicate.NeedsHuman.Resolution.IdempotencyKey != loaded.NeedsHuman.Resolution.IdempotencyKey {
		t.Fatal("duplicate resolution changed its semantic identity")
	}
	events, err = reopened.ListMissionRunEvents(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("duplicate resolution emitted additional durable events: %d", len(events))
	}

	probe := &restartProbeExecutor{}
	recovered := &Nexus{st: reopened, runner: runner.NewMissionRunner(reopenedRepo, probe)}
	workers, err := recovered.recoverMissionRuns(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(workers) != 1 {
		t.Fatalf("expected one recovered worker, got %d", len(workers))
	}
	if err := waitMissionWorker(t.Context(), workers[0]); err != nil {
		t.Fatalf("recovered mission worker failed: %v", err)
	}
	final, err := reopenedRepo.GetRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.State != runner.StateCompletedVerified || final.ResumeRequest == nil || final.ResumeRequest.Status != "COMPLETED" {
		t.Fatalf("recovered mission did not complete its pending resume: %+v", final)
	}
	if probe.executed.Load() != 1 {
		t.Fatalf("restart performed %d external continuations, want exactly one", probe.executed.Load())
	}
}

func TestReplayProhibitedSurvivesStoreReopen(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "nexus.db")
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	project, err := st.CreateProject(store.Project{Name: "Replay safety", CanonicalPath: t.TempDir()})
	if err != nil {
		_ = st.Close()
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Replay safety plan"})
	if err != nil {
		_ = st.Close()
		t.Fatal(err)
	}
	now := time.Now().UTC()
	run := &runner.MissionRun{
		ID: "run-replay-safety", PlanID: plan.ID, PlanRevision: plan.CurrentRevision, ProjectID: project.ID,
		State: runner.StateBlockedNeedsUser, Contract: runner.DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []runner.PackageRun{{
			ID: "pkg", PackageID: "pkg", State: runner.StateExecuting, DispatchState: runner.DispatchCompleted,
			DispatchID: "dispatch-completed", AssignedRuntime: "runtime-completed", ReplayProhibited: true,
		}},
		NeedsHuman: &runner.HumanIntervention{
			ID: "intervention-replay-safety", Version: 1, ReasonCode: "UNSAFE_COORDINATION_AFTER_SIDE_EFFECT",
			MissionID: "run-replay-safety", TaskID: "pkg", Timestamp: now,
			Options: []runner.InterventionOption{{ID: "verify-completed-without-replay", Operation: runner.InterventionVerifyCompletedWithoutReplay, PackageID: "pkg"}},
		},
	}
	repo := newStoreRunRepository(st)
	if err := repo.SaveRun(ctx, run); err != nil {
		_ = st.Close()
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	reopenedRepo := newStoreRunRepository(reopened)
	loaded, err := reopenedRepo.GetRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.PackageRuns[0].ReplayProhibited || loaded.PackageRuns[0].DispatchID != "dispatch-completed" {
		t.Fatalf("restart lost the no-replay boundary: %+v", loaded.PackageRuns[0])
	}
	missionRunner := runner.NewMissionRunner(reopenedRepo, nil)
	if _, err := missionRunner.ResolveIntervention(ctx, run.ID, "intervention-replay-safety", 1, "replan-package", "user"); !errors.Is(err, runner.ErrInvalidInterventionOption) {
		t.Fatalf("restart exposed an unsafe replay option: %v", err)
	}
	resolved, err := missionRunner.ResolveIntervention(ctx, run.ID, "intervention-replay-safety", 1, "verify-completed-without-replay", "user")
	if err != nil {
		t.Fatal(err)
	}
	if !resolved.PackageRuns[0].ReplayProhibited || resolved.PackageRuns[0].State != runner.StateTesting || resolved.PackageRuns[0].DispatchID != "dispatch-completed" {
		t.Fatalf("safe verification changed completed dispatch identity: %+v", resolved.PackageRuns[0])
	}
}
