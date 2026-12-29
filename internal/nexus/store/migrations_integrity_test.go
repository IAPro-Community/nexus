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
	for _, threads := range []bool{false, true} {
		s := openTestStore(t)
		_, err := s.db.Exec(`ALTER TABLE schema_migrations DROP COLUMN checksum;
 DELETE FROM schema_migrations WHERE version IN (69,71);
 INSERT INTO schema_migrations(version) VALUES(69);`)
		if err != nil {
			t.Fatal(err)
		}
		if threads {
			if _, err := s.db.Exec("CREATE TABLE IF NOT EXISTS nex_threads(id TEXT PRIMARY KEY)"); err != nil {
				t.Fatal(err)
			}
		} else {
			if _, err := s.db.Exec("DROP TABLE IF EXISTS nex_threads"); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.migrate(); err != nil {
			t.Fatal(err)
		}
		var old int
		if err := s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=69)").Scan(&old); err != nil {
			t.Fatal(err)
		}
		if (old == 1) != (threads || hasThreadMigration()) {
			t.Fatalf("threads=%v old=%d", threads, old)
		}
	}
}

func hasThreadMigration() bool {
	_, err := migrationsFS.ReadFile("migrations/0069_nex_threads.sql")
	return err == nil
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
