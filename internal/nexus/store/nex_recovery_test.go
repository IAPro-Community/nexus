package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
)

func TestNexRecoveryOptInRotationAndErasure(t *testing.T) {
	s := openTestStore(t)
	thread := s.initialThread("")
	save := func(n, limit int) {
		t.Helper()
		id := fmt.Sprintf("request-%d", n)
		if _, err := thread.SaveExchange(id, id, "reply", "nexus_snapshot",
			NexExchangeOptions{HistoryExchanges: limit, EvidenceIDs: []string{id}}); err != nil {
			t.Fatal(err)
		}
	}
	countCopies := func(want int) {
		t.Helper()
		var got int
		if err := s.db.QueryRow("SELECT COUNT(*) FROM nex_recovery_turns").Scan(&got); err != nil || got != want {
			t.Fatalf("recovery copies = %d, want %d: %v", got, want, err)
		}
	}
	save(1, 0)
	countCopies(0)
	if err := thread.SetRecovery(true, 80); err != nil {
		t.Fatal(err)
	}
	countCopies(2)
	for i := 2; i <= 4; i++ {
		save(i, 0)
	}
	state, err := thread.RecoveryState(80)
	if err != nil || !state.Enabled || len(state.Points) != 3 || state.Points[2].Exchanges != 2 {
		t.Fatal(state, err)
	}
	countCopies(8)
	first := state.Points[2].Sequence
	if _, err := thread.RestoreRecoveryPoint(first, "expired", 1); !errors.Is(err, ErrInvalidNexBackup) {
		t.Fatalf("lowered retention exposed a hidden pair: %v", err)
	}
	if reduced, err := thread.RecoveryState(1); err != nil || len(reduced.Points) != 1 || reduced.Points[0].Exchanges != 1 {
		t.Fatal(reduced, err)
	}
	// Simulate damage to the original content without deleting the source row.
	if _, err := s.db.Exec("UPDATE nex_conversation_turns SET content='damaged' WHERE seq=?", first); err != nil {
		t.Fatal(err)
	}
	restoredID, err := thread.RestoreRecoveryPoint(first, "review", 80)
	if err != nil {
		t.Fatal(err)
	}
	restored, err := s.OpenNexThread("", restoredID, true)
	if err != nil {
		t.Fatal(err)
	}
	turns, err := restored.ListNexConversation(160)
	if err != nil || len(turns) != 4 || turns[3].Content != "reply" || len(turns[3].EvidenceIDs) != 1 || turns[3].EvidenceIDs[0] != "request-2" {
		t.Fatal(turns, err)
	}
	if _, err := restored.RestoreRecoveryPoint(first, "wrong thread", 80); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if copyState, err := restored.RecoveryState(80); err != nil || copyState.Enabled {
		t.Fatal(copyState, err)
	}
	save(5, 2)
	countCopies(4)
	if _, err := thread.RestoreRecoveryPoint(first, "expired", 80); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err := thread.DeleteNexConversation(); err != nil {
		t.Fatal(err)
	}
	countCopies(0)
	save(6, 2)
	countCopies(2)
	if err := thread.SetRecovery(false, 80); err != nil {
		t.Fatal(err)
	}
	countCopies(0)
	save(7, 2)
	countCopies(0)
}

func TestNexBackupScopedAtomicImport(t *testing.T) {
	s := openTestStore(t)
	p, err := s.CreateProject(Project{Name: "test", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	thread := s.initialThread(p.ID)
	for _, id := range []string{"request-a", "request-b"} {
		if _, err := thread.SaveExchange(id, id, "reply", "configured_model", NexExchangeOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	backup, err := thread.ConversationSnapshot(80)
	if err != nil || backup.Checksum == "" {
		t.Fatal(err)
	}
	raw, err := json.Marshal(backup)
	if err != nil {
		t.Fatal(err)
	}
	var file NexConversationBackup
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportNexBackup("", "cross-project", file, 80); !errors.Is(err, ErrInvalidNexBackup) {
		t.Fatal(err)
	}
	if _, err := s.ImportNexBackup(p.ID, "reduced limit", file, 1); !errors.Is(err, ErrInvalidNexBackup) {
		t.Fatal(err)
	}
	file.Turns[3].Role = "user"
	if _, err := s.ImportNexBackup(p.ID, "invalid checksum", file, 80); !errors.Is(err, ErrInvalidNexBackup) {
		t.Fatal(err)
	}
	file.Checksum, err = file.checksum()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ImportNexBackup(p.ID, "invalid role", file, 80); !errors.Is(err, ErrInvalidNexBackup) {
		t.Fatal(err)
	}
	if items, err := s.ListNexThreads(p.ID, ""); err != nil || len(items) != 1 {
		t.Fatalf("failed import left a partial copy: %+v, %v", items, err)
	}
	if err := thread.DeleteNexConversation(); err != nil {
		t.Fatal(err)
	}
	id, err := s.ImportNexBackup(p.ID, "restored", backup, 80)
	if err != nil {
		t.Fatal(err)
	}
	copyThread, err := s.OpenNexThread(p.ID, id, true)
	if err != nil {
		t.Fatal(err)
	}
	turns, err := copyThread.ListNexConversation(160)
	if err != nil || len(turns) != 4 || turns[0].Sequence == backup.Turns[0].Sequence ||
		!turns[3].CreatedAt.Equal(backup.Turns[3].CreatedAt) || turns[3].Source != "configured_model" {
		t.Fatal(turns, err)
	}
	if _, _, err := copyThread.NexCompletedReply("request-a"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("import reused original request identity: %v", err)
	}
}
