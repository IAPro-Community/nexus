package store

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestMigrationChecksums(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.db.Exec("UPDATE schema_migrations SET checksum='tampered' WHERE version=1"); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(); err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("expected checksum mismatch, got %v", err)
	}
}

func TestMigrationLegacyLeaseAndThreads(t *testing.T) {
	for _, tc := range []struct {
		name       string
		hasThreads bool
	}{
		{"lease preview before threads", false},
		{"existing threads without checksums", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := openTestStore(t)
			createThread := func() string {
				t.Helper()
				id, err := s.ChangeNexThread("", "create", "", "saved thread")
				if err != nil {
					t.Fatal(err)
				}
				thread, err := s.OpenNexThread("", id, true)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := thread.SaveExchange("request-1", "question", "answer", "nexus_snapshot", NexExchangeOptions{EvidenceIDs: []string{"agent-1"}}); err != nil {
					t.Fatal(err)
				}
				return id
			}
			var id string
			if tc.hasThreads {
				id = createThread()
			}

			// Both historical schemas had an entry for 69 and no checksums.
			// Remove later migrations in foreign-key order before rewinding 69.
			const original = "2001-01-01 00:00:00"
			if _, err := s.db.Exec(`DROP TABLE nex_recovery_points;
				DROP TABLE nex_recovery_turns;
				DROP TABLE nex_recovery_settings;
				DROP TABLE nex_model_requests;
				DELETE FROM schema_migrations WHERE version IN (70,71);
				ALTER TABLE schema_migrations DROP COLUMN checksum;
				UPDATE schema_migrations SET applied_at=? WHERE version=69`, original); err != nil {
				t.Fatal(err)
			}
			if !tc.hasThreads {
				if _, err := s.db.Exec("DROP TABLE nex_turn_references; DROP TABLE nex_threads"); err != nil {
					t.Fatal(err)
				}
			}
			if err := s.migrate(); err != nil {
				t.Fatal(err)
			}
			var applied, checksum string
			if err := s.db.QueryRow("SELECT applied_at, checksum FROM schema_migrations WHERE version=69").Scan(&applied, &checksum); err != nil {
				t.Fatal(err)
			}
			if (applied == original) != tc.hasThreads || len(checksum) != 64 {
				t.Fatalf("unexpected migration 69 history: applied=%q checksum=%q", applied, checksum)
			}
			if !tc.hasThreads {
				id = createThread()
			}
			thread, err := s.OpenNexThread("", id, false)
			if err != nil {
				t.Fatal(err)
			}
			turns, err := thread.ListNexConversation(2)
			if err != nil || len(turns) != 2 || turns[0].Content != "question" || turns[1].Content != "answer" ||
				len(turns[1].EvidenceIDs) != 1 || turns[1].EvidenceIDs[0] != "agent-1" {
				t.Fatalf("thread content and evidence after upgrade: %+v, %v", turns, err)
			}
		})
	}
}

func TestMigrationScriptAndDuplicateVersion(t *testing.T) {
	s := openTestStore(t)
	scripts := fstest.MapFS{
		"migrations/9000_a.sql": {Data: []byte("CREATE TABLE probe(a TEXT); INSERT INTO probe VALUES('a;b');")},
		"migrations/9000_b.sql": {Data: []byte("SELECT 1;")},
	}
	if err := s.applyMigrations(scripts); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate accepted: %v", err)
	}
	delete(scripts, "migrations/9000_b.sql")
	if err := s.applyMigrations(scripts); err != nil {
		t.Fatal(err)
	}
	var a string
	if err := s.db.QueryRow("SELECT a FROM probe").Scan(&a); err != nil || a != "a;b" {
		t.Fatalf("multi-statement execution: %q %v", a, err)
	}
	scripts["migrations/9001_bad.sql"] = &fstest.MapFile{Data: []byte("INSERT INTO probe VALUES('partial'); INVALID SQL;")}
	if err := s.applyMigrations(scripts); err == nil {
		t.Fatal("invalid script accepted")
	}
	var n int
	if err := s.db.QueryRow("SELECT count(*) FROM probe").Scan(&n); err != nil || n != 1 {
		t.Fatalf("partial commit: %d %v", n, err)
	}
}

// The preview wrote a checksum for a SELECT 1 marker. A real migration may
// later occupy that version. Only the known preview checksum can be retired.
func TestMigrationLeasePreviewDoesNotMaskRecovery(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.db.Exec(`INSERT OR REPLACE INTO schema_migrations(version,checksum)
        VALUES(71,'1174e8fc2dbddbebbe2bbe44506a40210dacb2714dc83cef4f128a430d5d9a75')`); err != nil {
		t.Fatal(err)
	}
	scripts := fstest.MapFS{"migrations/0071_recovery.sql": {Data: []byte("CREATE TABLE recovery_probe(id INTEGER);")}}
	if err := s.applyMigrations(scripts); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO recovery_probe VALUES(1)"); err != nil {
		t.Fatal(err)
	}
	if err := s.applyMigrations(scripts); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE schema_migrations SET checksum='unexpected' WHERE version=71"); err != nil {
		t.Fatal(err)
	}
	if err := s.applyMigrations(scripts); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("unexpected checksum accepted: %v", err)
	}
}
