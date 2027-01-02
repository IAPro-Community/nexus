//go:build linux

package codex

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func smokeExec(t *testing.T, db *sql.DB, statements ...string) {
	t.Helper()
	for _, stmt := range statements {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("exec %q: %v", stmt, err)
		}
	}
}

func smokeOpenDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestSharedSQLiteMergePreservesRowsAndTurns(t *testing.T) {
	homes := newAccounts(t, "a")
	noCodexRunning(t)
	host := homes["host"]
	profile := homes["a"]

	hostSessions := filepath.Join(host, "sessions")
	writeFile(t, filepath.Join(hostSessions, "2026", "01", "02", "rollout-2026-01-02T03-04-05-aaaaaaaa-1111-4111-8111-111111111111.jsonl"), "host\n", time.Now())
	writeFile(t, filepath.Join(profile, "sessions", "2026", "01", "02", "rollout-2026-01-02T03-04-05-bbbbbbbb-2222-4222-8222-222222222222.jsonl"), "profile\n", time.Now())

	hostDB := smokeOpenDB(t, filepath.Join(host, "state_5.sqlite"))
	smokeExec(t, hostDB,
		`CREATE TABLE threads (id TEXT PRIMARY KEY, title TEXT NOT NULL, updated_at_ms INTEGER NOT NULL)`,
		`INSERT INTO threads VALUES ('t-host', 'host thread', 100)`,
		`INSERT INTO threads VALUES ('t-shared', 'host older', 100)`,
	)
	profileDB := smokeOpenDB(t, filepath.Join(profile, "state_5.sqlite"))
	smokeExec(t, profileDB,
		`CREATE TABLE threads (id TEXT PRIMARY KEY, title TEXT NOT NULL, updated_at_ms INTEGER NOT NULL)`,
		`INSERT INTO threads VALUES ('t-profile', 'profile thread', 200)`,
		`INSERT INTO threads VALUES ('t-shared', 'profile newer', 200)`,
	)
	_ = profileDB.Close()

	hostTurnDB := smokeOpenDB(t, filepath.Join(host, "turn_metadata_1.sqlite"))
	smokeExec(t, hostTurnDB,
		`CREATE TABLE turns (id INTEGER PRIMARY KEY, rollout TEXT NOT NULL, turn_id TEXT NOT NULL, position INTEGER NOT NULL, UNIQUE(rollout, turn_id))`,
		`CREATE TABLE facts (turn INTEGER NOT NULL, ordinal INTEGER NOT NULL, fact_index INTEGER NOT NULL, item_id TEXT, payload BLOB, PRIMARY KEY(turn, ordinal, fact_index))`,
		`INSERT INTO turns(id, rollout, turn_id, position) VALUES (1, 'host-rollout', 'turn-1', 0)`,
		`INSERT INTO facts VALUES (1, 0, 0, 'host-item', x'01')`,
	)
	profileTurnDB := smokeOpenDB(t, filepath.Join(profile, "turn_metadata_1.sqlite"))
	smokeExec(t, profileTurnDB,
		`CREATE TABLE turns (id INTEGER PRIMARY KEY, rollout TEXT NOT NULL, turn_id TEXT NOT NULL, position INTEGER NOT NULL, UNIQUE(rollout, turn_id))`,
		`CREATE TABLE facts (turn INTEGER NOT NULL, ordinal INTEGER NOT NULL, fact_index INTEGER NOT NULL, item_id TEXT, payload BLOB, PRIMARY KEY(turn, ordinal, fact_index))`,
		`INSERT INTO turns(id, rollout, turn_id, position) VALUES (1, 'profile-rollout', 'turn-1', -1)`,
		`INSERT INTO facts VALUES (1, 0, 0, 'profile-item', x'02')`,
	)
	_ = profileTurnDB.Close()

	writeFile(t, filepath.Join(host, "history.jsonl"), `{"ts":200,"text":"host"}`+"\n", time.Now())
	writeFile(t, filepath.Join(profile, "history.jsonl"), `{"ts":100,"text":"profile"}`+"\n"+`{"ts":200,"text":"host"}`+"\n", time.Now())
	writeFile(t, filepath.Join(profile, "plugins", "demo", "plugin.json"), `{"name":"demo"}`, time.Now())

	report, err := ApplyUnify()
	if err != nil {
		t.Fatalf("ApplyUnify: %v", err)
	}
	if len(report.Accounts) != 1 || len(report.Backups) == 0 {
		t.Fatalf("unexpected report: %+v", report)
	}
	for _, item := range sharedItems {
		path := filepath.Join(profile, item)
		fi, err := os.Lstat(path)
		if err != nil {
			t.Fatalf("missing shared item %s: %v", item, err)
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("shared item %s is not a symlink", item)
		}
		if got, err := os.Readlink(path); err != nil || filepath.Clean(got) != filepath.Join(host, item) {
			t.Fatalf("shared item %s target=%q err=%v", item, got, err)
		}
	}
	for _, suffix := range sharedSidecars {
		if _, err := os.Lstat(filepath.Join(profile, "state_5.sqlite"+suffix)); !os.IsNotExist(err) {
			t.Fatalf("profile sidecar %s exists: %v", suffix, err)
		}
	}

	checkDB, err := sql.Open("sqlite", filepath.Join(host, "state_5.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer checkDB.Close()
	var count int
	if err := checkDB.QueryRow(`SELECT count(*) FROM threads`).Scan(&count); err != nil || count != 3 {
		t.Fatalf("threads count=%d err=%v, want 3", count, err)
	}
	var title string
	if err := checkDB.QueryRow(`SELECT title FROM threads WHERE id='t-shared'`).Scan(&title); err != nil || title != "profile newer" {
		t.Fatalf("newer row not reconciled: title=%q err=%v", title, err)
	}

	turnCheck, err := sql.Open("sqlite", filepath.Join(host, "turn_metadata_1.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer turnCheck.Close()
	var turns, facts int
	if err := turnCheck.QueryRow(`SELECT count(*) FROM turns`).Scan(&turns); err != nil || turns != 2 {
		t.Fatalf("turns=%d err=%v, want 2", turns, err)
	}
	if err := turnCheck.QueryRow(`SELECT count(*) FROM facts`).Scan(&facts); err != nil || facts != 2 {
		t.Fatalf("facts=%d err=%v, want 2", facts, err)
	}
	var joinCount int
	if err := turnCheck.QueryRow(`SELECT count(*) FROM facts f JOIN turns t ON t.id=f.turn WHERE t.rollout='profile-rollout'`).Scan(&joinCount); err != nil || joinCount != 1 {
		t.Fatalf("profile fact not linked to its renumbered turn: count=%d err=%v", joinCount, err)
	}

	historyRaw, err := os.ReadFile(filepath.Join(host, "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	wantHistory := `{"ts":100,"text":"profile"}` + "\n" + `{"ts":200,"text":"host"}` + "\n"
	if string(historyRaw) != wantHistory {
		t.Fatalf("history=%q want %q", historyRaw, wantHistory)
	}
	_ = time.Now
}
