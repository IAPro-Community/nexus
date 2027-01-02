package store

import (
	"path/filepath"
	"testing"
)

func TestNexThreadIsolationArchiveAndRemoval(t *testing.T) {
	s := openTestStore(t)
	p, err := s.CreateProject(Project{Name: "p", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	_, err = s.StoreNexConversationExchange(p.ID, "request-1", "original", "original", "nexus_snapshot")
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.ChangeNexThread(p.ID, "create", "", "work")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.OpenNexThread("", id, false); err != ErrNotFound {
		t.Fatal(err)
	}
	thread, err := s.OpenNexThread(p.ID, id, true)
	if err != nil {
		t.Fatal(err)
	}
	save := func() error {
		_, err := thread.SaveNexConversationExchange("request-1", "second", "second", "nexus_snapshot", 0)
		return err
	}
	if err = save(); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ChangeNexThread(p.ID, "rename", id, "review"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.ListNexThreads(p.ID, "second"); err != nil || len(got) != 1 || got[0].ID != id || got[0].Title != "review" {
		t.Fatal(got, err)
	}
	if _, err = s.ChangeNexThread(p.ID, "archive", id, ""); err != nil {
		t.Fatal(err)
	}
	if err = save(); err != ErrNexConversationConflict {
		t.Fatal(err)
	}
	if _, err = s.ChangeNexThread(p.ID, "restore", id, ""); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ChangeNexThread("", "delete", id, ""); err != ErrNotFound {
		t.Fatal(err)
	}
	if _, err = s.ChangeNexThread(p.ID, "delete", id, ""); err != nil {
		t.Fatal(err)
	}
	if err = save(); err != ErrNexConversationConflict {
		t.Fatal(err)
	}
	if turns, err := thread.ListNexConversation(160); err != nil || len(turns) != 0 {
		t.Fatal(turns, err)
	}
	if turns, err := s.ListNexConversation(p.ID); err != nil || len(turns) != 2 || turns[0].Content != "original" {
		t.Fatal(turns, err)
	}
}

func TestNexEvidenceFollowsConversationLifetime(t *testing.T) {
	s := openTestStore(t)
	thread := s.initialThread("")
	if _, err := thread.SaveExchange("evidence-1", "question", "answer", "nexus_snapshot", NexExchangeOptions{EvidenceIDs: []string{"a", "b"}}); err != nil {
		t.Fatal(err)
	}
	turns, err := thread.ListNexConversation(2)
	if err != nil || len(turns) != 2 || len(turns[1].EvidenceIDs) != 2 || turns[1].EvidenceIDs[1] != "b" {
		t.Fatal(turns, err)
	}
	if err := thread.DeleteNexConversation(); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM nex_turn_references").Scan(&count); err != nil || count != 0 {
		t.Fatal(count, err)
	}
}

func TestNexThreadUpgradeBackupRestore(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "legacy.db")
	backup := filepath.Join(dir, "backup.db")
	s, err := Open(original)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.StoreNexConversationExchange("", "legacy-01", "question", "answer", "nexus_snapshot"); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{"DROP TABLE nex_turn_references", "DROP TABLE nex_threads", "DELETE FROM schema_migrations WHERE version=69"} {
		if _, err = s.db.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	managerConsistentBackup(t, s, backup)
	if err = s.Close(); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{original, backup} {
		restored, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		turns, err := restored.ListNexConversation("")
		if err != nil || len(turns) != 2 || turns[1].Content != "answer" || turns[0].Sequence != 1 {
			t.Fatal(turns, err)
		}
		if _, err = restored.ChangeNexThread("", "create", "", "new thread"); err != nil {
			t.Fatal(err)
		}
		if err = restored.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestNexRetentionPrunesCompletePairsAndReferencesOnlyOnCommit(t *testing.T) {
	s := openTestStore(t)
	thread := s.initialThread("")
	save := func(id string, limit int) error {
		_, err := thread.SaveExchange(id, id, "answer", "nexus_snapshot", NexExchangeOptions{
			EvidenceIDs: []string{id}, HistoryExchanges: limit,
		})
		return err
	}
	for _, id := range []string{"retained-1", "retained-2"} {
		if err := save(id, 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, invalid := range []int{-1, MaxNexHistoryExchanges + 1} {
		if err := save("retained-3", invalid); err == nil {
			t.Fatal("invalid retention must leave history intact")
		}
	}
	if err := save("retained-2", 1); err != nil {
		t.Fatal(err)
	}
	if turns, err := thread.ListNexConversation(10); err != nil || len(turns) != 4 {
		t.Fatal("replaying a request must not prune history", turns, err)
	}
	if err := save("retained-3", 2); err != nil {
		t.Fatal(err)
	}
	turns, err := thread.ListNexConversation(10)
	if err != nil || len(turns) != 4 || turns[0].Content != "retained-2" || turns[2].Content != "retained-3" ||
		len(turns[3].EvidenceIDs) != 1 || turns[3].EvidenceIDs[0] != "retained-3" {
		t.Fatal(turns, err)
	}
	var count int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM nex_turn_references").Scan(&count); err != nil || count != 2 {
		t.Fatal("orphaned evidence", count, err)
	}
}
