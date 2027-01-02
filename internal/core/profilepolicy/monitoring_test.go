package profilepolicy

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

func TestMonitoringPolicyLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	if err := os.MkdirAll(filepath.Join(dir, "profiles", "codex", "work"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := CheckExecution("codex", "work"); err != nil {
		t.Fatal(err)
	}
	if err := SetMonitoringOnly("codex", "work", true); err != nil {
		t.Fatal(err)
	}
	if err := CheckExecution("codex", "work"); !errors.Is(err, ErrMonitoringOnly) {
		t.Fatalf("execution should be rejected, got %v", err)
	}
	if err := CheckExecution("codex", "other"); err != nil {
		t.Fatalf("other profile should remain usable: %v", err)
	}
	if err := SetMonitoringOnly("codex", "work", false); err != nil {
		t.Fatal(err)
	}
	if err := CheckExecution("codex", "work"); err != nil {
		t.Fatal(err)
	}
}

func TestMonitoringPolicyRejectsInvalidIdentity(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	for _, name := range []string{"", "../other", "a/b"} {
		if err := CheckExecution("codex", name); err == nil {
			t.Errorf("expected invalid profile %q to fail closed", name)
		}
	}
}

func TestMonitoringPolicyTreatsDanglingMarkerAsReserved(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	root := filepath.Join(dir, "profiles", "codex", "work")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "missing"), filepath.Join(root, "monitoring-only")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := CheckExecution("codex", "work"); !errors.Is(err, ErrMonitoringOnly) {
		t.Fatalf("dangling marker should reserve the profile, got %v", err)
	}
}

func TestMonitoringPolicyRevisionHistoryAndConflict(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	root := filepath.Join(dir, "profiles", "codex", "work")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}

	initial, err := GetMonitoringPolicy("codex", "work")
	if err != nil {
		t.Fatalf("read initial policy: %v", err)
	}
	if initial.Enabled || initial.Revision != 0 {
		t.Fatalf("initial policy = %+v, want disabled revision zero", initial)
	}

	changedAt := time.Date(2026, time.December, 20, 18, 0, 0, 0, time.UTC)
	active, changed, err := UpdateMonitoringPolicy("codex", "work", true, 0, "local-controller", changedAt)
	if err != nil || !changed {
		t.Fatalf("enable policy: changed=%v state=%+v err=%v", changed, active, err)
	}
	if !active.Enabled || active.Revision != 1 || active.UpdatedBy != "local-controller" || !active.UpdatedAt.Equal(changedAt) {
		t.Fatalf("enabled policy lost its actor, revision, or time: %+v", active)
	}
	if len(active.History) != 1 || active.History[0].Actor != "local-controller" || active.History[0].Revision != 1 {
		t.Fatalf("enable history = %+v", active.History)
	}

	current, changed, err := UpdateMonitoringPolicy("codex", "work", false, 0, "stale-controller", changedAt.Add(time.Minute))
	if !errors.Is(err, ErrMonitoringPolicyConflict) || changed || !current.Enabled || current.Revision != 1 {
		t.Fatalf("stale revision result = state:%+v changed:%v err:%v", current, changed, err)
	}

	disabled, changed, err := UpdateMonitoringPolicy("codex", "work", false, 1, "local-controller", changedAt.Add(time.Minute))
	if err != nil || !changed || disabled.Enabled || disabled.Revision != 2 {
		t.Fatalf("disable policy: changed=%v state=%+v err=%v", changed, disabled, err)
	}
	if len(disabled.History) != 2 || disabled.History[1].Enabled || disabled.History[1].Revision != 2 {
		t.Fatalf("disable history = %+v", disabled.History)
	}
	if err := CheckExecution("codex", "work"); err != nil {
		t.Fatalf("disabled policy must allow execution: %v", err)
	}
}

func TestMonitoringPolicyRevisionAllowsOneConcurrentWriter(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	if err := os.MkdirAll(filepath.Join(dir, "profiles", "codex", "work"), 0700); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	results := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := UpdateMonitoringPolicy("codex", "work", true, 0, "local-controller", time.Now().UTC())
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	wins, conflicts := 0, 0
	for err := range results {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, ErrMonitoringPolicyConflict):
			conflicts++
		default:
			t.Fatalf("unexpected concurrent update error: %v", err)
		}
	}
	if wins != 1 || conflicts != 1 {
		t.Fatalf("concurrent updates: winners=%d conflicts=%d, want one each", wins, conflicts)
	}
	state, err := GetMonitoringPolicy("codex", "work")
	if err != nil || !state.Enabled || state.Revision != 1 || len(state.History) != 1 {
		t.Fatalf("concurrent update state = %+v err=%v", state, err)
	}
}

func TestMonitoringPolicyRepeatedDisableRepairsLegacyMarker(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dir)
	root := filepath.Join(dir, "profiles", "codex", "work")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := SetMonitoringOnly("codex", "work", true); err != nil {
		t.Fatal(err)
	}
	if err := SetMonitoringOnly("codex", "work", false); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(root, "monitoring-only")
	if err := os.Symlink(filepath.Join(root, "missing"), marker); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	if err := SetMonitoringOnly("codex", "work", false); err != nil {
		t.Fatalf("repeated disable must repair a stale legacy marker: %v", err)
	}
	if _, err := os.Lstat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale legacy marker remains after repeated disable: %v", err)
	}
	if err := CheckExecution("codex", "work"); err != nil {
		t.Fatalf("repaired disabled profile must allow execution: %v", err)
	}
}

// TestMonitoringExecutionMatrix is the canonical regression for the
// monitoring-only execution policy. Every other package in the task-15 matrix
// reaches this function through its own entrypoint test.
func TestMonitoringExecutionMatrix(t *testing.T) {
	t.Run("marker states", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("NEXUS_DATA_DIR", dir)
		root := filepath.Join(dir, "profiles", "codex", "work")
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		if err := CheckExecution("codex", "work"); err != nil {
			t.Fatalf("absent marker must allow execution: %v", err)
		}
		if err := os.WriteFile(filepath.Join(root, "monitoring-only"), nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := CheckExecution("codex", "work"); !errors.Is(err, ErrMonitoringOnly) {
			t.Fatalf("active marker must reject execution, got %v", err)
		}
		if err := os.Remove(filepath.Join(root, "monitoring-only")); err != nil {
			t.Fatal(err)
		}
		if err := CheckExecution("codex", "work"); err != nil {
			t.Fatalf("cleared marker must restore execution: %v", err)
		}
	})

	t.Run("per profile isolation", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("NEXUS_DATA_DIR", dir)
		for _, name := range []string{"work", "work-alias", "other"} {
			if err := os.MkdirAll(filepath.Join(dir, "profiles", "codex", name), 0700); err != nil {
				t.Fatal(err)
			}
		}
		if err := SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatal(err)
		}
		if err := CheckExecution("codex", "work"); !errors.Is(err, ErrMonitoringOnly) {
			t.Fatalf("marked profile must be rejected, got %v", err)
		}
		// An alias is a separate profile directory and must be reported
		// separately instead of inheriting its source profile policy.
		for _, name := range []string{"work-alias", "other"} {
			if err := CheckExecution("codex", name); err != nil {
				t.Fatalf("profile %q must keep its own policy: %v", name, err)
			}
		}
	})

	t.Run("unreadable marker fails closed", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("NEXUS_DATA_DIR", dir)
		root := filepath.Join(dir, "profiles", "codex", "work")
		if err := os.MkdirAll(filepath.Join(root, "monitoring-only"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := CheckExecution("codex", "work"); err == nil {
			t.Fatal("non-regular marker must not grant execution")
		}
	})

	t.Run("read only policy queries never require execution rights", func(t *testing.T) {
		dir := t.TempDir()
		t.Setenv("NEXUS_DATA_DIR", dir)
		root := filepath.Join(dir, "profiles", "codex", "work")
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		if err := SetMonitoringOnly("codex", "work", true); err != nil {
			t.Fatal(err)
		}
		active, err := MonitoringOnly("codex", "work")
		if err != nil {
			t.Fatalf("policy query must stay available: %v", err)
		}
		if !active {
			t.Fatal("policy query must report the active marker")
		}
	})
}
