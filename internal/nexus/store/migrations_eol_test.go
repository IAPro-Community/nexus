package store

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestMigrationLineEndings(t *testing.T) {
	s := openTestStore(t)
	const script = "CREATE TABLE line_endings(id INTEGER);\nINSERT INTO line_endings VALUES(1);\n"
	windows := strings.ReplaceAll(script, "\n", "\r\n")
	apply := func(body string) error {
		return s.applyMigrations(fstest.MapFS{"migrations/9001_line_endings.sql": {Data: []byte(body)}})
	}
	if err := apply(windows); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("UPDATE schema_migrations SET checksum=? WHERE version=9001", migrationChecksum(windows)); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{script, windows} {
		if err := apply(body); err != nil {
			t.Fatal(err)
		}
		var checksum string
		if err := s.db.QueryRow("SELECT checksum FROM schema_migrations WHERE version=9001").Scan(&checksum); err != nil || checksum != migrationChecksum(script) {
			t.Fatalf("canonical checksum %q, error %v", checksum, err)
		}
	}
	if err := apply(script + "SELECT 2;"); err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("modified SQL accepted: %v", err)
	}
}

func TestMigrationRecoveryAfterWindowsPreview(t *testing.T) {
	s := openTestStore(t)
	if _, err := s.db.Exec("UPDATE schema_migrations SET checksum=? WHERE version=71", "70aef5f57b3e45ee6bc4b7a34be8b7d7a8b9d1f41cec437679eb2f7b85c3d880"); err != nil {
		t.Fatal(err)
	}
	if err := s.migrate(); err != nil {
		t.Fatal(err)
	}
	body, err := migrationsFS.ReadFile("migrations/0071_nex_recovery_points.sql")
	if err != nil {
		t.Fatal(err)
	}
	var checksum string
	if err := s.db.QueryRow("SELECT checksum FROM schema_migrations WHERE version=71").Scan(&checksum); err != nil || checksum != migrationChecksum(string(body)) {
		t.Fatalf("recovery checksum %q, error %v", checksum, err)
	}
}
