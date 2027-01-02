package nexus

import (
	"context"
	"errors"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
)

// After the move to Maestro, what stayed on this computer is a backup and not a
// second memory: nothing reads it to decide. Undoing the move brings it back.
func TestMigratedMemoryIsNotReadUntilTheMoveIsUndone(t *testing.T) {
	n, projectID := migrationTestNexus(t)
	addMigrationMemories(t, n.st, projectID)
	resetMigrationSeams(t, func(context.Context, string, handoff.MaestroMemoryWriteRequest) (handoff.MaestroMemoryWriteResult, error) {
		return recordedResult(), nil
	})
	maestroMemoryReader = func(_ context.Context, _, _, search string, _ int) (handoff.MaestroMemoryReadResult, error) {
		return handoff.MaestroMemoryReadResult{Items: []handoff.MaestroMemoryObservation{{ID: "obs_0123456789abcdef", Summary: search}}}, nil
	}
	ctx := context.Background()
	usable := func() (int, int, int) {
		t.Helper()
		facts, err := n.MemoryFactsMap(ctx, projectID)
		if err != nil {
			t.Fatal(err)
		}
		recall, err := n.RecallIntelligenceMemories(ctx, MemoryRecallRequest{ProjectID: projectID})
		if err != nil {
			t.Fatal(err)
		}
		kept, err := n.ListIntelligenceMemories(ctx, projectID)
		if err != nil {
			t.Fatal(err)
		}
		return len(facts), len(recall.Items), len(kept)
	}
	facts, recalled, kept := usable()
	if facts == 0 || recalled == 0 || kept == 0 {
		t.Fatalf("before the move memory is used: %d %d %d", facts, recalled, kept)
	}
	if _, err := n.RollbackMemoryMigration(true, "nothing to undo yet"); !errors.Is(err, ErrMemoryNotMigrated) {
		t.Fatalf("rollback without a migration: %v", err)
	}
	if _, err := n.MigrateIntelligenceMemoryToMaestro(ctx, "/workspace", true, "Move habits to Maestro"); err != nil {
		t.Fatal(err)
	}
	if facts, recalled, after := usable(); facts != 0 || recalled != 0 || after != kept {
		t.Fatalf("after the move local rows are only kept: %d %d %d", facts, recalled, after)
	}
	if _, err := n.RollbackMemoryMigration(false, "Without confirmation"); err == nil {
		t.Fatal("rollback needs the person's confirmation")
	}
	if _, err := n.RollbackMemoryMigration(true, "Back to local memory"); err != nil {
		t.Fatal(err)
	}
	if facts, recalled, _ := usable(); facts == 0 || recalled == 0 {
		t.Fatalf("after undoing the move memory is used again: %d %d", facts, recalled)
	}
}
