package runner

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPauseAndCancelHooksWaitForTheRunLease(t *testing.T) {
	for _, operation := range []string{"pause", "cancel"} {
		t.Run(operation, func(t *testing.T) {
			repo := NewMemoryRunRepository()
			r := NewMissionRunner(repo, nil)
			run := &MissionRun{ID: "run-transition-" + operation, State: StateExecuting}
			if err := repo.SaveRun(context.Background(), run); err != nil {
				t.Fatal(err)
			}
			if _, err := repo.AcquireLease(context.Background(), run.ID, "other-core", time.Minute); err != nil {
				t.Fatal(err)
			}

			called := false
			before := func(context.Context, *MissionRun) error {
				called = true
				return nil
			}
			var err error
			if operation == "pause" {
				_, err = r.PauseRunWithBeforeTransition(context.Background(), run.ID, "operator pause", before)
			} else {
				_, err = r.CancelRunWithBeforeTransition(context.Background(), run.ID, "operator cancel", before)
			}
			if !errors.Is(err, ErrLeaseHeld) {
				t.Fatalf("transition must refuse another Core's active lease, got %v", err)
			}
			if called {
				t.Fatal("provider stop hook ran before the lease was acquired")
			}
		})
	}
}

func TestResolveInterventionHookWaitsForTheRunLease(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, nil)
	now := time.Now().UTC()
	run := &MissionRun{
		ID: "run-transition-intervention", State: StateBlockedNeedsUser,
		Contract:    DefaultAutonomyContract(),
		PackageRuns: []PackageRun{{ID: "pkg-run", PackageID: "pkg", State: StateExecuting}},
		NeedsHuman: &HumanIntervention{
			ID: "intv", Version: 1, MissionID: "run-transition-intervention", TaskID: "pkg", Timestamp: now,
			Options: []InterventionOption{{ID: "confirm", Operation: InterventionConfirmExternalOutcome, PackageID: "pkg"}},
		},
	}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AcquireLease(context.Background(), run.ID, "other-core", time.Minute); err != nil {
		t.Fatal(err)
	}
	called := false
	_, _, err := r.ResolveInterventionWithOutcomeBeforeTransition(
		context.Background(), run.ID, "intv", 1, "confirm", "tester",
		func(context.Context, *MissionRun, InterventionOption) error {
			called = true
			return nil
		},
	)
	if !errors.Is(err, ErrLeaseHeld) {
		t.Fatalf("intervention resolution must refuse another Core's active lease, got %v", err)
	}
	if called {
		t.Fatal("provider stop hook ran before the lease was acquired")
	}
}

func TestPauseHookRunsUnderLeaseBeforePersistingTransition(t *testing.T) {
	repo := NewMemoryRunRepository()
	r := NewMissionRunner(repo, nil)
	run := &MissionRun{ID: "run-transition-hook", State: StateExecuting}
	if err := repo.SaveRun(context.Background(), run); err != nil {
		t.Fatal(err)
	}
	called := false
	paused, err := r.PauseRunWithBeforeTransition(context.Background(), run.ID, "operator pause", func(_ context.Context, leased *MissionRun) error {
		called = true
		if leased.LeaseToken == "" {
			t.Fatal("provider stop hook must run while the exclusive lease is held")
		}
		return nil
	})
	if err != nil || !called || paused == nil || paused.State != StatePaused {
		t.Fatalf("pause transition did not complete after its lease-protected hook: run=%+v called=%t err=%v", paused, called, err)
	}
}
