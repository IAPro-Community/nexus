package store

import (
	"testing"
	"time"
)

func TestMissionLeaseMonotonicFenceAndSubSecondOrdering(t *testing.T) {
	st := openTestStore(t)
	project, err := st.CreateProject(Project{Name: "lease-fence", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(WorkPlan{ProjectID: project.ID, Title: "lease fence test"})
	if err != nil {
		t.Fatal(err)
	}

	run := MissionRunRecord{
		ID:             "run_lease_fence",
		PlanID:         plan.ID,
		ProjectID:      project.ID,
		State:          "RUNNING",
		PayloadJSON:    "{}",
		ExecutionOwner: "NEXUS",
	}
	if err := st.UpsertMissionRun(run); err != nil {
		t.Fatal(err)
	}

	// Acquire #1 -> fence = 1
	rec1, err := st.AcquireMissionLease(run.ID, "worker-a", 30*time.Second)
	if err != nil {
		t.Fatalf("Acquire #1: %v", err)
	}
	if rec1.LeaseFence != 1 {
		t.Fatalf("LeaseFence = %d, want 1", rec1.LeaseFence)
	}

	// Simulate an RFC3339Nano timestamp where lexicographical ordering would fail
	// (".1Z" > ".09Z" in ASCII, even though 100ms > 90ms).
	future := time.Now().UTC().Add(5 * time.Second).Truncate(time.Second).Add(100 * time.Millisecond)
	if _, err := st.db.Exec(`UPDATE mission_runs SET lease_expires_at=?, lease_expires_at_unix_ns=? WHERE id=?`,
		future.Format(time.RFC3339Nano), future.UnixNano(), run.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AcquireMissionLease(run.ID, "worker-b", 30*time.Second); err == nil {
		t.Fatal("expected live lease to block competing acquire")
	}

	// Release preserves fence counter.
	if err := st.ReleaseMissionLease(run.ID, "worker-a", rec1.LeaseToken); err != nil {
		t.Fatalf("Release: %v", err)
	}
	afterRelease, err := st.GetMissionRun(run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterRelease.LeaseFence != 1 {
		t.Fatalf("Release must preserve LeaseFence=1, got %d", afterRelease.LeaseFence)
	}

	// Acquire #2 -> fence = 2
	rec2, err := st.AcquireMissionLease(run.ID, "worker-b", 30*time.Second)
	if err != nil {
		t.Fatalf("Acquire #2: %v", err)
	}
	if rec2.LeaseFence != 2 {
		t.Fatalf("LeaseFence = %d, want 2", rec2.LeaseFence)
	}
}
