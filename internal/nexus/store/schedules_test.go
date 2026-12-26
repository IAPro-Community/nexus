package store

import (
	"path/filepath"
	"testing"
	"time"
)

func TestFailStaleUnboundMissionScheduleClaims(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "schedule.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	stale, err := st.CreateMissionSchedule(MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: "AT", ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	bound, err := st.CreateMissionSchedule(MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: "AT", ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(stale.ID); err != nil || !claimed {
		t.Fatalf("claim stale schedule: claimed=%v err=%v", claimed, err)
	}
	if claimed, err := st.ClaimMissionSchedule(bound.ID); err != nil || !claimed {
		t.Fatalf("claim bound schedule: claimed=%v err=%v", claimed, err)
	}
	if err := st.BindMissionScheduleRun(bound.ID, "run-still-running"); err != nil {
		t.Fatal(err)
	}
	old := time.Now().UTC().Add(-31 * time.Minute).Format(time.RFC3339Nano)
	if _, err := st.db.Exec(`UPDATE mission_schedules SET last_attempt_at=?,updated_at=? WHERE id=?`, old, old, stale.ID); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Now().UTC().Add(-30 * time.Minute)
	failed, err := st.FailStaleUnboundMissionScheduleClaims(cutoff)
	if err != nil || failed != 1 {
		t.Fatalf("stale claims failed=%d err=%v, want one", failed, err)
	}
	got, err := st.GetMissionSchedule(stale.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != ScheduleFailed || got.LastError == "" || got.RunID != "" {
		t.Fatalf("stale claim must fail with a recovery explanation: %+v", got)
	}
	got, err = st.GetMissionSchedule(bound.ID)
	if err != nil || got.Status != ScheduleRunning || got.RunID != "run-still-running" {
		t.Fatalf("bound schedule must remain untouched: schedule=%+v err=%v", got, err)
	}
}

func TestMissionScheduleClaimCanReturnToPendingWhenAdmissionCloses(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "schedule.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	item, err := st.CreateMissionSchedule(MissionSchedule{PlanID: plan.ID, ProjectID: project.ID, Mode: "AT", ContractJSON: "{}"})
	if err != nil {
		t.Fatal(err)
	}
	if claimed, err := st.ClaimMissionSchedule(item.ID); err != nil || !claimed {
		t.Fatalf("claim: claimed=%v err=%v", claimed, err)
	}
	if released, err := st.ReleaseMissionScheduleClaim(item.ID); err != nil || !released {
		t.Fatalf("release: released=%v err=%v", released, err)
	}
	got, err := st.GetMissionSchedule(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != SchedulePending || got.AttemptCount != 0 || got.LastAttemptAt != nil || got.LastError != "" {
		t.Fatalf("released claim should be ready to retry without a failure: %+v", got)
	}
	if claimed, err := st.ClaimMissionSchedule(item.ID); err != nil || !claimed {
		t.Fatalf("second claim: claimed=%v err=%v", claimed, err)
	}
	if err := st.UpdateMissionScheduleStatus(item.ID, ScheduleCanceled); err != nil {
		t.Fatal(err)
	}
	if released, err := st.ReleaseMissionScheduleClaim(item.ID); err != nil || released {
		t.Fatalf("release must not overwrite a concurrent cancellation: released=%v err=%v", released, err)
	}
	got, err = st.GetMissionSchedule(item.ID)
	if err != nil || got.Status != ScheduleCanceled {
		t.Fatalf("concurrent cancellation must win: schedule=%+v err=%v", got, err)
	}
}

func TestMissionScheduleAttemptDiagnosticsPersist(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "schedule.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	project, err := st.CreateProject(Project{Name: "P", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(WorkPlan{ProjectID: project.ID, Title: "Plan"})
	if err != nil {
		t.Fatal(err)
	}
	when := time.Now().UTC()
	item, err := st.CreateMissionSchedule(MissionSchedule{
		PlanID: plan.ID, ProjectID: project.ID, Mode: "AT", ScheduledFor: &when, ContractJSON: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	claimed, err := st.ClaimMissionSchedule(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("expected first schedule claim to succeed")
	}
	if err := st.FailMissionSchedule(item.ID, "budget confirmation expired"); err != nil {
		t.Fatal(err)
	}
	got, err := st.GetMissionSchedule(item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != ScheduleFailed || got.AttemptCount != 1 || got.LastAttemptAt == nil {
		t.Fatalf("attempt diagnostics not persisted: %+v", got)
	}
	if got.LastError != "budget confirmation expired" {
		t.Fatalf("last_error=%q", got.LastError)
	}
}
