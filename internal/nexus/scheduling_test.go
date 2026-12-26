package nexus

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestClaimedMissionScheduleReturnsToPendingWhenFeatureCloses(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedule.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := st.CreateMissionSchedule(store.MissionSchedule{
		PlanID: plan.ID, ProjectID: project.ID, Mode: ScheduleAt, ContractJSON: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(schedule.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	started := false
	_, held, err := startClaimedMissionSchedule(context.Background(), st, *schedule, func() (*runner.MissionRun, error) {
		started = true
		t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
		return nil, ErrAdvancedFeatureDisabled
	})
	if err != nil || !held || !started {
		t.Fatalf("schedule was not safely released after admission closed: held=%v started=%v err=%v", held, started, err)
	}
	got, err := st.GetMissionSchedule(schedule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != store.SchedulePending || got.AttemptCount != 0 || got.LastError != "" {
		t.Fatalf("feature toggle must preserve the schedule for later confirmation: %+v", got)
	}
}

func TestClaimedMissionScheduleReleasesWithoutStartingWhenFeatureIsAlreadyOff(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "false")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedule.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := st.CreateMissionSchedule(store.MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: ScheduleAt, ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(schedule.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	started := false
	_, held, err := startClaimedMissionSchedule(context.Background(), st, *schedule, func() (*runner.MissionRun, error) {
		started = true
		return nil, nil
	})
	if err != nil || !held || started {
		t.Fatalf("closed feature should preserve the claim without running it: held=%v started=%v err=%v", held, started, err)
	}
	got, err := st.GetMissionSchedule(schedule.ID)
	if err != nil || got.Status != store.SchedulePending {
		t.Fatalf("schedule should remain pending: schedule=%+v err=%v", got, err)
	}
}

func TestClaimedMissionScheduleReturnsToPendingWhenAdmissionLockFails(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedule-lock-error.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := st.CreateMissionSchedule(store.MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: ScheduleAt, ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(schedule.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	_, held, err := startClaimedMissionSchedule(context.Background(), st, *schedule, func() (*runner.MissionRun, error) {
		return nil, ErrFeatureSettingsLock
	})
	if err != nil || !held {
		t.Fatalf("transient admission lock error should release the schedule: held=%v err=%v", held, err)
	}
	got, err := st.GetMissionSchedule(schedule.ID)
	if err != nil || got.Status != store.SchedulePending {
		t.Fatalf("schedule should remain pending after lock failure: schedule=%+v err=%v", got, err)
	}
}

func TestClaimedMissionScheduleReturnsToPendingWhenShutdownCancelsStart(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedule-shutdown.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := st.CreateMissionSchedule(store.MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: ScheduleAt, ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(schedule.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	_, held, err := startClaimedMissionSchedule(ctx, st, *schedule, func() (*runner.MissionRun, error) {
		cancel()
		return nil, ctx.Err()
	})
	if err != nil || !held {
		t.Fatalf("canceled start should release its claim: held=%v err=%v", held, err)
	}
	got, err := st.GetMissionSchedule(schedule.ID)
	if err != nil || got.Status != store.SchedulePending {
		t.Fatalf("schedule should remain pending after shutdown cancellation: schedule=%+v err=%v", got, err)
	}
}

func TestClaimedMissionScheduleReleasesWhenCancellationIsNotWrapped(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedule-unwrapped-cancellation.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := st.CreateMissionSchedule(store.MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: ScheduleAt, ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(schedule.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	_, held, err := startClaimedMissionSchedule(ctx, st, *schedule, func() (*runner.MissionRun, error) {
		cancel()
		return nil, errors.New("strict preflight blocked after shutdown canceled git validation")
	})
	if err != nil || !held {
		t.Fatalf("canceled start must release even an unwrapped validation error: held=%v err=%v", held, err)
	}
	got, err := st.GetMissionSchedule(schedule.ID)
	if err != nil || got.Status != store.SchedulePending {
		t.Fatalf("schedule should remain pending after shutdown cancellation: schedule=%+v err=%v", got, err)
	}
}

func TestClaimedMissionScheduleKeepsPersistedRunWhenShutdownCancelsHandoff(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedule-persisted-run.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := st.CreateMissionSchedule(store.MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: ScheduleAt, ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(schedule.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	persisted := &runner.MissionRun{ID: "run-persisted-before-shutdown"}
	got, held, err := startClaimedMissionSchedule(context.Background(), st, *schedule, func() (*runner.MissionRun, error) {
		return persisted, context.Canceled
	})
	if !errors.Is(err, context.Canceled) || held || got == nil || got.ID != persisted.ID {
		t.Fatalf("persisted run must remain bindable after canceled handoff: run=%+v held=%v err=%v", got, held, err)
	}
	if err := st.BindMissionScheduleRun(schedule.ID, got.ID); err != nil {
		t.Fatalf("persisted run must bind to the original schedule: %v", err)
	}
	stored, err := st.GetMissionSchedule(schedule.ID)
	if err != nil || stored.Status != store.ScheduleRunning || stored.RunID != persisted.ID {
		t.Fatalf("schedule lost its durable run binding: schedule=%+v err=%v", stored, err)
	}
}

func TestProcessMissionSchedulesFailsStaleUnboundClaim(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_FEATURES_ENABLED", "true")
	t.Setenv("NEXUS_FEATURE_MISSIONS", "true")
	st, err := store.Open(filepath.Join(t.TempDir(), "schedule-expired-claim.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	schedule, err := st.CreateMissionSchedule(store.MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: ScheduleAt, ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(schedule.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	n := &Nexus{st: st}
	if err := n.processMissionSchedulesAt(context.Background(), time.Now().UTC().Add(staleMissionScheduleClaimAge+time.Minute)); err != nil {
		t.Fatalf("scheduler pass: %v", err)
	}
	got, err := st.GetMissionSchedule(schedule.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != store.ScheduleFailed || !strings.Contains(got.LastError, "inspect Mission runs") {
		t.Fatalf("stale claim must become an explained failure requiring reconciliation: %+v", got)
	}
}

func TestStopMissionScheduleLoopWaitsForActivePass(t *testing.T) {
	n := &Nexus{}
	entered := make(chan struct{})
	exited := make(chan struct{})
	n.startMissionScheduleLoop(func(ctx context.Context) error {
		close(entered)
		<-ctx.Done()
		close(exited)
		return ctx.Err()
	})
	<-entered
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := n.stopMissionScheduleLoop(ctx); err != nil {
		t.Fatalf("scheduler did not join its active pass: %v", err)
	}
	select {
	case <-exited:
	default:
		t.Fatal("scheduler returned before its active pass exited")
	}
}
