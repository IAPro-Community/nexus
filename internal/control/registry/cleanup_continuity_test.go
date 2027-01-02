package registry

import (
	"errors"
	"path/filepath"
	"testing"
)

// purgeDeadPID is no live process; with no SessionHost the row is a purge
// candidate unless the continuity journal protects it.
const purgeDeadPID = 99999999

func registerPurgeRow(t *testing.T, reg *Registry, runtimeID string, labels map[string]string) {
	t.Helper()
	if err := reg.Register(RuntimeSession{
		RuntimeID:  runtimeID,
		ProviderID: "codex",
		ProfileID:  "source",
		PID:        purgeDeadPID,
		HostPID:    purgeDeadPID,
		State:      StateStopped,
		Labels:     labels,
	}); err != nil {
		t.Fatal(err)
	}
}

// TestPurgeInactiveKeepsUnresolvedJournalAcrossReconciliationPasses covers the
// durable half of the cleanup contract: ReconcileContinuity leaves the journal
// on the source row on purpose, so a row with a non-terminal operation or an
// unsettled claim must survive both the purge and every later reconciliation
// pass. Losing the row would erase the only record that blocks a second writer,
// and the next pass would have nothing left to refuse.
func TestPurgeInactiveKeepsUnresolvedJournalAcrossReconciliationPasses(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))

	pendingID := "rt-continuity-pending"
	operation := ContinuityOperation{
		ID:                 "continuity-pending",
		Token:              "token-pending",
		Stage:              ContinuityTargetStarting,
		Kind:               "account",
		SourceRuntimeID:    pendingID,
		SourceProvider:     "codex",
		SourceProfile:      "source",
		SourcePID:          purgeDeadPID,
		SourceHostPID:      purgeDeadPID,
		SourceState:        StateRunning,
		TargetProvider:     "codex",
		TargetProfile:      "target",
		PlannedSuccessorID: "rt-continuity-successor",
	}
	encoded, err := encodeContinuityOperation(operation)
	if err != nil {
		t.Fatal(err)
	}
	registerPurgeRow(t, reg, pendingID, map[string]string{
		continuityOperationLabel: encoded,
		continuityPendingLabel:   "true",
		continuityClaimLabel:     "token-pending",
	})

	plainID := "rt-continuity-plain"
	registerPurgeRow(t, reg, plainID, nil)

	purged, err := reg.PurgeInactive()
	if err != nil {
		t.Fatalf("purge failed: %v", err)
	}
	if purged != 1 {
		t.Fatalf("only the row without continuity state may be purged, got %d", purged)
	}
	if _, ok := reg.Get(plainID); ok {
		t.Fatal("row without continuity state was not purged")
	}
	if _, ok := reg.Get(pendingID); !ok {
		t.Fatal("purge removed the row carrying an unresolved continuity journal")
	}

	for pass := 1; pass <= 2; pass++ {
		if _, err := reg.ReconcilePendingContinuities(); !errors.Is(err, ErrContinuityRecoveryRequired) {
			t.Fatalf("pass %d: unresolved journal must require explicit recovery, got %v", pass, err)
		}
		source, ok := reg.Get(pendingID)
		if !ok {
			t.Fatalf("pass %d: reconciliation lost the pending row", pass)
		}
		if source.Labels[continuityOperationLabel] == "" || source.Labels[continuityClaimLabel] != "token-pending" {
			t.Fatalf("pass %d: journal or claim was disturbed: %+v", pass, source.Labels)
		}
		if _, ok := reg.Get("rt-continuity-successor"); ok {
			t.Fatalf("pass %d: reconciliation must not create a successor for an unresolved journal", pass)
		}
	}

	purged, err = reg.PurgeInactive()
	if err != nil {
		t.Fatalf("second purge failed: %v", err)
	}
	if purged != 0 {
		t.Fatalf("second purge reopened the blocked row, purged %d", purged)
	}
}
