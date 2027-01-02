package nexus

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

type blockingManualStepExecutor struct {
	started chan struct{}
	once    sync.Once
}

func (e *blockingManualStepExecutor) Allocate(_ context.Context, run *runner.MissionRun, _ *runner.PackageRun) (runner.AllocationResult, error) {
	return runner.AllocationResult{
		AgentID: "manual-step-agent", Workspace: run.Workspace,
		Kind: string(runner.ExecutionIdentityEphemeralWorker),
	}, nil
}

func (e *blockingManualStepExecutor) Compile(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.PromptArtifact, error) {
	return runner.PromptArtifact{VersionID: "manual-step-prompt", Content: "run one step"}, nil
}

func (e *blockingManualStepExecutor) Execute(ctx context.Context, _ *runner.MissionRun, _ *runner.PackageRun, _ string) (runner.ExecutionResult, error) {
	e.once.Do(func() { close(e.started) })
	<-ctx.Done()
	return runner.ExecutionResult{}, ctx.Err()
}

func (e *blockingManualStepExecutor) Review(context.Context, *runner.MissionRun, *runner.PackageRun) (runner.ReviewVerdict, error) {
	return runner.ReviewVerdict{Approved: true, ReviewerAgentID: "manual-step-reviewer"}, nil
}

func TestPauseActiveMissionRunsCancelsAndJoinsManualStep(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	executor := &blockingManualStepExecutor{started: make(chan struct{})}
	repo := runner.NewMemoryRunRepository()
	missionRunner := runner.NewMissionRunner(repo, executor)
	run, err := missionRunner.StartMissionRun(context.Background(), runner.PlanSpec{
		ID: "manual-step-plan", ProjectID: "manual-step-project", Revision: 1,
		Packages: []runner.PackageSpec{{ID: "manual-step-package", Title: "Step", Goal: "Run one step"}},
	}, t.TempDir(), runner.DefaultAutonomyContract(), "")
	if err != nil {
		t.Fatal(err)
	}

	n := openTestNexus(t)
	n.runner = missionRunner
	service := NewRunApplicationService(n)
	stepDone := make(chan error, 1)
	go func() {
		for {
			_, stepErr := service.Step(context.Background(), run.ID)
			if stepErr != nil {
				stepDone <- stepErr
				return
			}
		}
	}()
	select {
	case <-executor.started:
	case <-time.After(2 * time.Second):
		t.Fatal("manual Mission step did not reach the provider executor")
	}
	if _, err := service.Step(context.Background(), run.ID); err == nil || !strings.Contains(err.Error(), "a manual Mission step is already active") {
		t.Fatalf("concurrent manual step error = %v, want active-step rejection", err)
	}
	blocked, err := missionRunner.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	blocked.State = runner.StateBlockedNeedsUser
	blocked.NeedsHuman = &runner.HumanIntervention{
		ID: "intv-manual-step", ReasonCode: "DISPATCH_OUTCOME_UNKNOWN", Summary: "Provider result is uncertain",
		MissionID: run.ID, TaskID: "manual-step-package", Source: "runner", Timestamp: time.Now().UTC(), Version: 1,
		Options: []runner.InterventionOption{{ID: "confirm-outcome", Operation: runner.InterventionConfirmExternalOutcome, PackageID: "manual-step-package"}},
	}
	if err := repo.SaveRun(context.Background(), blocked); err != nil {
		t.Fatalf("set blocked state for independent active step: %v", err)
	}

	pauseResults := make(chan error, 2)
	for range 2 {
		go func() { pauseResults <- n.PauseActiveMissionRuns(context.Background()) }()
	}
	for range 2 {
		if err := <-pauseResults; err != nil {
			t.Fatalf("pause active Missions: %v", err)
		}
	}
	select {
	case stepErr := <-stepDone:
		if !errors.Is(stepErr, errManualMissionStepInterrupted) {
			t.Fatalf("manual step error = %v, want a clear Mission-control interruption", stepErr)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("pause returned before the manual provider step stopped")
	}

	paused, err := missionRunner.GetRun(context.Background(), run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if paused.State != runner.StateBlockedNeedsUser || paused.NeedsHuman == nil || paused.NeedsHuman.Resolved {
		t.Fatalf("pause must preserve the unresolved provider intervention: state=%s intervention=%+v", paused.State, paused.NeedsHuman)
	}
}

func TestManualMissionStepRejectsWhileAutonomousWorkerIsRegistered(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	n := &Nexus{workers: map[string]*missionWorker{
		"run-manual-reject": {done: make(chan struct{})},
	}}
	if _, _, err := n.beginManualMissionStep(context.Background(), "run-manual-reject"); err == nil || !strings.Contains(err.Error(), "autonomous worker is active") {
		t.Fatalf("manual step error = %v, want active-worker rejection", err)
	}
}

func TestRunApplicationServiceRejectsCanceledContext(t *testing.T) {
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	service := NewRunApplicationService(nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	wantCanceled := func(t *testing.T, err error) {
		t.Helper()
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context canceled", err)
		}
	}

	_, err := service.List(ctx)
	wantCanceled(t, err)
	_, err = service.Get(ctx, "run-1")
	wantCanceled(t, err)
	_, err = service.Start(ctx, RunStartRequest{PlanID: "plan-1", Revision: 1})
	wantCanceled(t, err)
	_, err = service.Step(ctx, "run-1")
	wantCanceled(t, err)
	_, err = service.Pause(ctx, "run-1", "test")
	wantCanceled(t, err)
	_, err = service.TakeControl(ctx, "run-1", "test")
	wantCanceled(t, err)
	_, err = service.Resume(ctx, "run-1")
	wantCanceled(t, err)
	_, err = service.ReturnToMission(ctx, "run-1")
	wantCanceled(t, err)
	_, err = service.Cancel(ctx, "run-1", "test")
	wantCanceled(t, err)
	_, err = service.SubmitCoordination(ctx, "run-1", runner.CoordinationRequest{}, false)
	wantCanceled(t, err)
	_, err = service.MaterializeCoordination(ctx, "run-1", "coord-1")
	wantCanceled(t, err)
	_, err = service.ResolveCoordination(ctx, "run-1", "coord-1", runner.CoordinationResolved, "", "")
	wantCanceled(t, err)
}

func TestRunApplicationServicePublishesCorrelatedMissionTimeline(t *testing.T) {
	bus := events.NewBus(10)
	service := NewRunApplicationServiceWithBus(nil, bus)
	run := &runner.MissionRun{ID: "run-123", ProjectID: "project-1", CurrentPkgIndex: 0, PackageRuns: []runner.PackageRun{{AssignedRuntime: "runtime-1", AssignedAgent: "agent-1", Provider: "codex", Profile: "work"}}}

	service.publishRunEvent(run, events.EventMissionStepStarted, "step started", map[string]any{"step": "A"})
	history := bus.GetHistory("runtime-1", 1)
	if len(history) != 1 || history[0].CorrelationID != "run-123" || history[0].Type != events.EventMissionStepStarted {
		t.Fatalf("unexpected correlated mission timeline: %+v", history)
	}
	if history[0].Data["project_id"] != "project-1" || history[0].Data["agent_id"] != "agent-1" {
		t.Fatalf("mission event lacks durable ownership identity: %+v", history[0].Data)
	}
}

func TestRunApplicationServiceDoesNotPublishPauseForBlockedIntervention(t *testing.T) {
	repo := runner.NewMemoryRunRepository()
	run := &runner.MissionRun{
		ID: "run-blocked-no-pause-event", ProjectID: "project", State: runner.StateBlockedNeedsUser,
		Contract:    runner.DefaultAutonomyContract(),
		PackageRuns: []runner.PackageRun{{ID: "pkg-run", PackageID: "pkg", State: runner.StateReviewing}},
		NeedsHuman: &runner.HumanIntervention{
			ID: "intv-blocked", ReasonCode: "REVIEW_OUTCOME_UNKNOWN", Version: 1,
			MissionID: "run-blocked-no-pause-event", TaskID: "pkg", Timestamp: time.Now().UTC(),
			Options: []runner.InterventionOption{{ID: "retry-review", Operation: runner.InterventionRetryReview, PackageID: "pkg"}},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus(10)
	service := NewRunApplicationServiceWithBus(&Nexus{runner: runner.NewMissionRunner(repo, nil)}, bus)
	paused, err := service.Pause(context.Background(), run.ID, "user requested pause")
	if err != nil {
		t.Fatal(err)
	}
	if paused.State != runner.StateBlockedNeedsUser {
		t.Fatalf("pause changed unresolved intervention state: %s", paused.State)
	}
	if got := bus.GetHistory("", 10); len(got) != 0 {
		t.Fatalf("blocked intervention emitted a false pause event: %+v", got)
	}
}

func TestResolvePublishesCommittedInterventionWhenWorkerHandoffFails(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	repo := runner.NewMemoryRunRepository()
	now := time.Now().UTC()
	const runID = "run-resolve-worker-handoff-failure"
	if err := repo.SaveRun(context.Background(), &runner.MissionRun{
		ID: runID, ExecutionOwner: runner.ExecutionOwnerNexus, State: runner.StateBlockedNeedsUser,
		Contract: runner.DefaultAutonomyContract(), StartedAt: now, UpdatedAt: now,
		PackageRuns: []runner.PackageRun{{
			ID: "pkg-run-1", PackageID: "pkg-1", State: runner.StateFailed,
			DispatchState: runner.DispatchFailedBeforeDispatch,
		}},
		NeedsHuman: &runner.HumanIntervention{
			ID: "intervention-handoff-failure", Version: 1, MissionID: runID, TaskID: "pkg-1", Timestamp: now,
			Options: []runner.InterventionOption{{
				ID: "replan-package", Operation: runner.InterventionReplanPackage, PackageID: "pkg-1",
			}},
		},
	}); err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus(20)
	service := NewRunApplicationServiceWithBus(&Nexus{runner: runner.NewMissionRunner(repo, nil), workersStopped: true}, bus)
	resolved, err := service.ResolveIntervention(context.Background(), runID, "intervention-handoff-failure", 1, "replan-package", "user")
	if err == nil || resolved == nil {
		t.Fatalf("committed resolution should return its run and the worker error: run=%+v err=%v", resolved, err)
	}
	seenResolved := false
	seenResume := false
	for _, event := range bus.GetHistory("", 20) {
		if event.CorrelationID != runID {
			continue
		}
		seenResolved = seenResolved || event.Type == events.EventHumanInterventionResolved
		seenResume = seenResume || event.Type == events.EventMissionResumeRequested
	}
	if !seenResolved || !seenResume {
		t.Fatalf("committed intervention lost lifecycle events: resolved=%v resume=%v", seenResolved, seenResume)
	}
}

func TestRunApplicationServicePublishesCoordinationTransition(t *testing.T) {
	bus := events.NewBus(10)
	service := NewRunApplicationServiceWithBus(nil, bus)
	before := &runner.MissionRun{
		ID:              "run-coord",
		ProjectID:       "project-1",
		CurrentPkgIndex: 0,
		PackageRuns:     []runner.PackageRun{{AssignedRuntime: "runtime-1", AssignedAgent: "agent-1"}},
		CoordinationRequests: []runner.CoordinationRequest{{
			ID:     "coord-1",
			Status: runner.CoordinationPending,
		}},
	}
	after := &runner.MissionRun{
		ID:              "run-coord",
		ProjectID:       "project-1",
		CurrentPkgIndex: 0,
		PackageRuns:     []runner.PackageRun{{AssignedRuntime: "runtime-1", AssignedAgent: "agent-1"}},
		CoordinationRequests: []runner.CoordinationRequest{{
			ID:              "coord-1",
			Status:          runner.CoordinationResolved,
			ChildPackageID:  "coord-child",
			ResultReceiptID: "receipt-1",
		}},
	}

	service.publishCoordinationTransitions(before, after)
	history := bus.GetHistory("runtime-1", 5)
	if len(history) != 1 {
		t.Fatalf("expected one coordination transition event, got %d", len(history))
	}
	if history[0].CorrelationID != "run-coord" || history[0].Data["request_id"] != "coord-1" {
		t.Fatalf("unexpected coordination transition event: %+v", history[0])
	}
	if history[0].Data["coordination_phase"] != "RESOLVED" || history[0].Data["receipt_id"] != "receipt-1" {
		t.Fatalf("coordination transition event lacks durable lineage: %+v", history[0].Data)
	}
}

func TestRunApplicationServiceResolvesArtifactCoordinationFromReceipt(t *testing.T) {
	ctx := context.Background()
	repo := runner.NewMemoryRunRepository()
	missionRunner := runner.NewMissionRunner(repo, nil)
	n := &Nexus{runner: missionRunner}
	service := NewRunApplicationService(n)
	now := time.Now().UTC()
	run := &runner.MissionRun{
		ID:           "run-artifact",
		PlanID:       "plan-artifact",
		PlanRevision: 1,
		ProjectID:    "project-artifact",
		Workspace:    "/tmp/project",
		State:        runner.StateExecuting,
		Contract:     runner.DefaultAutonomyContract(),
		PackageRuns: []runner.PackageRun{{
			ID:        "pkgrun-source",
			PackageID: "source",
			State:     runner.StateVerified,
			StartedAt: now,
			WorkReceipt: &runner.WorkReceipt{
				ID:          "receipt-source",
				RunID:       "run-artifact",
				StepID:      "source",
				Status:      "VERIFIED",
				Summary:     "schema artifact produced",
				Artifacts:   []string{"artifacts/schema.json"},
				StartedAt:   now,
				CompletedAt: now,
			},
		}},
		CoordinationRequests: []runner.CoordinationRequest{{
			ID:              "coord-artifact",
			RunID:           "run-artifact",
			SourcePackageID: "source",
			Operation:       runner.CoordinationArtifactRequest,
			Subject:         "schema",
			ArtifactRefs:    []string{"artifacts/schema.json"},
			Status:          runner.CoordinationPending,
			CreatedAt:       now,
		}},
		StartedAt: now,
		UpdatedAt: now,
	}
	if err := repo.SaveRun(ctx, run); err != nil {
		t.Fatal(err)
	}

	resolved, source, ok := service.resolveCoordinationFromDurableContext(
		ctx,
		run,
		&run.CoordinationRequests[0],
	)
	if !ok || source != "WORK_RECEIPT" {
		t.Fatalf("expected WorkReceipt resolution, ok=%v source=%q", ok, source)
	}
	if resolved.Status != runner.CoordinationResolved || resolved.ResultReceiptID != "receipt-source" {
		t.Fatalf("unexpected durable resolution: %+v", resolved)
	}
	loaded, err := repo.GetRun(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.CoordinationRequests[0].Status != runner.CoordinationResolved {
		t.Fatalf("resolution was not persisted: %+v", loaded.CoordinationRequests[0])
	}
}
