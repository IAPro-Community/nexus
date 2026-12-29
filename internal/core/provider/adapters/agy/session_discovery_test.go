package agy

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func createTestAGYSummaryDB(t *testing.T, home string, rows [][4]string) {
	t.Helper()
	base := filepath.Join(home, ".gemini", "antigravity-cli")
	convDir := filepath.Join(base, "conversations")
	if err := os.MkdirAll(convDir, 0o700); err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(base, "conversation_summaries.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE conversation_summaries (conversation_id TEXT, title TEXT, last_modified_time TEXT, workspace_uris TEXT)`); err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if _, err := db.Exec(`INSERT INTO conversation_summaries VALUES (?, ?, ?, ?)`, row[0], row[1], row[2], row[3]); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(convDir, row[0]+".db"), []byte("ok"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFindActiveSessionID_AdoptsNewestMatchingWorkspaceAfterSince(t *testing.T) {
	home := t.TempDir()
	now := time.Now().UTC()
	ws := "/projetos/nexus"
	createTestAGYSummaryDB(t, home, [][4]string{
		{"old-session", "Old", now.Add(-2 * time.Hour).Format(time.RFC3339Nano), `["file:///projetos/nexus"]`},
		{"other-ws", "Other", now.Add(time.Minute).Format(time.RFC3339Nano), `["file:///projetos/other"]`},
		{"older-match", "Older", now.Add(10 * time.Second).Format(time.RFC3339Nano), `["file:///projetos/nexus"]`},
		{"newest-match", "Newest", now.Add(30 * time.Second).Format(time.RFC3339Nano), `["file:///projetos/nexus/"]`},
	})

	id, err := FindActiveSessionID(context.Background(), home, now, ws)
	if err != nil {
		t.Fatalf("FindActiveSessionID: %v", err)
	}
	if id != "newest-match" {
		t.Fatalf("got %q, want %q", id, "newest-match")
	}
}

func TestFindActiveSessionID_IgnoresOldSessions(t *testing.T) {
	home := t.TempDir()
	now := time.Now().UTC()
	createTestAGYSummaryDB(t, home, [][4]string{
		{"old-session", "Old", now.Add(-10 * time.Minute).Format(time.RFC3339Nano), `["file:///projetos/nexus"]`},
	})

	id, err := FindActiveSessionID(context.Background(), home, now, "/projetos/nexus")
	if err != nil {
		t.Fatalf("FindActiveSessionID: %v", err)
	}
	if id != "" {
		t.Fatalf("expected empty id for old session, got %q", id)
	}
}

func TestFindActiveSessionID_EmptyHomeErrors(t *testing.T) {
	if _, err := FindActiveSessionID(context.Background(), "", time.Now(), ""); err == nil {
		t.Fatal("expected error for empty home")
	}
}

func TestFindActiveSessionID_MissingDBReturnsEmpty(t *testing.T) {
	id, err := FindActiveSessionID(context.Background(), t.TempDir(), time.Now(), "/projetos/nexus")
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if id != "" {
		t.Fatalf("expected empty id, got %q", id)
	}
}
