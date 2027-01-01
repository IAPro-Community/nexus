package store

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func backupsOf(t *testing.T, file string) []string {
	t.Helper()
	found, err := filepath.Glob(file + ".before-v*")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestOpenBacksUpBeforeMigratingAndKeepsTheData(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nexus.db")
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := backupsOf(t, file); len(got) != 0 {
		t.Fatalf("a new database needs no backup: %v", got)
	}
	if _, err := s.db.Exec("CREATE TABLE kept(value TEXT); INSERT INTO kept VALUES('meu projeto')"); err != nil {
		t.Fatal(err)
	}
	// A later version arrives with one more migration.
	later := fstest.MapFS{}
	later["migrations/9000_later.sql"] = &fstest.MapFile{Data: []byte("SELECT 1;")}
	s.backupBeforeMigration(file, later)
	s.backupBeforeMigration(file, later)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	backups := backupsOf(t, file)
	if len(backups) != 1 || !strings.Contains(backups[0], ".before-v9000-") {
		t.Fatalf("backups = %v", backups)
	}
	if health := InspectDatabase(backups[0]); health.Problem != "" || health.Version != newestMigration(migrationsFS) {
		t.Fatalf("backup = %+v", health)
	}
	restored, err := Open(backups[0])
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	var value string
	if err := restored.db.QueryRow("SELECT value FROM kept").Scan(&value); err != nil || value != "meu projeto" {
		t.Fatalf("restored value = %q, %v", value, err)
	}
}

func TestMigrationBackupsDoNotAccumulate(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nexus.db")
	for i, version := range []string{"0101", "0102", "0103"} {
		name := file + ".before-v" + version + ".bak"
		if err := os.WriteFile(name, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		when := time.Now().Add(time.Duration(i-5) * time.Hour)
		if err := os.Chtimes(name, when, when); err != nil {
			t.Fatal(err)
		}
	}
	pruneMigrationBackups(file)
	got := backupsOf(t, file)
	if len(got) != 2 || !strings.Contains(got[0], "0102") || !strings.Contains(got[1], "0103") {
		t.Fatalf("backups = %v", got)
	}
}

func TestInspectDatabaseNeverCreatesOrRepairs(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nexus.db")
	if health := InspectDatabase(file); health.Exists || health.Problem != "" {
		t.Fatalf("missing database = %+v", health)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("inspection created the database")
	}
	damaged := []byte(strings.Repeat("not a database ", 200))
	if err := os.WriteFile(file, damaged, 0o600); err != nil {
		t.Fatal(err)
	}
	if health := InspectDatabase(file); !health.Exists || health.Problem == "" {
		t.Fatalf("damaged database = %+v", health)
	}
	if got, _ := os.ReadFile(file); string(got) != string(damaged) {
		t.Fatal("inspection changed the file")
	}
}

func TestInspectDatabaseReportsNewerVersion(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nexus.db")
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("INSERT INTO schema_migrations(version) VALUES(9999)"); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if health := InspectDatabase(file); !health.NewerThanProgram() || health.Problem != "" {
		t.Fatalf("health = %+v", health)
	}
	// A rollback still opens: refusing would leave no way back.
	s, err = Open(file)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
}

func TestOpenKeepsTheDatabasePrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes do not apply")
	}
	file := filepath.Join(t.TempDir(), "nexus.db")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, name := range []string{file, file + "-wal", file + "-shm"} {
		info, err := os.Stat(name)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || info.Mode().Perm() != 0o600 {
			t.Fatalf("%s: mode %v, %v", name, info.Mode(), err)
		}
	}
}

// Someone who undid an update, kept working and updates again needs a copy of
// the work done since.
func TestUpdatingAgainBacksUpTheCurrentData(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nexus.db")
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	later := fstest.MapFS{"migrations/9000_later.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}}
	s.backupBeforeMigration(file, later)
	weeksAgo := time.Now().Add(-500 * time.Hour)
	first := backupsOf(t, file)[0]
	if err := os.Rename(first, file+".before-v9000.bak"); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file+".before-v9000.bak", weeksAgo, weeksAgo); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec("CREATE TABLE weeks(v TEXT)"); err != nil {
		t.Fatal(err)
	}
	s.backupBeforeMigration(file, later)
	newest := NewestMigrationBackup(file)
	copied, err := Open(newest)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	if _, err := copied.db.Exec("SELECT * FROM weeks"); err != nil {
		t.Fatalf("the newest copy %s does not have the recent work: %v", newest, err)
	}
}

func TestInspectDatabaseInAFolderWithURLCharacters(t *testing.T) {
	file := filepath.Join(t.TempDir(), "proj#1 50%", "nexus.db")
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	_ = s.Close()
	if health := InspectDatabase(file); health.Problem != "" || health.Version != newestMigration(migrationsFS) {
		t.Fatalf("health = %+v", health)
	}
}

// An update that keeps failing may change the database halfway, so the copy from
// before it is the one that the earlier version can open.
func TestAFailingUpdateKeepsTheCopyFromBeforeIt(t *testing.T) {
	// A folder name with the characters of a search pattern.
	dir := filepath.Join(t.TempDir(), "dados [1]")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "nexus.db")
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	later := fstest.MapFS{"migrations/9000_later.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}}
	s.backupBeforeMigration(file, later)
	original := NewestMigrationBackup(file)
	if original == "" {
		t.Fatal("no copy was made")
	}
	// One of its migrations was applied before the failure.
	if _, err := s.db.Exec("INSERT INTO schema_migrations(version) VALUES(8999)"); err != nil {
		t.Fatal(err)
	}
	for hour := 1; hour <= 4; hour++ {
		laterCopy(t, s, file, later)
	}
	if got := NewestMigrationBackup(file); got != original || len(migrationBackups(file)) != keptMigrationBackups {
		t.Fatalf("to restore: %s, want %s; kept %v", got, original, migrationBackups(file))
	}
	// The earlier version opens the database without finishing the update.
	s.confirmMigration(file, migrationsFS)
	if got := NewestMigrationBackup(file); got != original {
		t.Fatalf("an earlier version released the copy: %s", got)
	}
	s.confirmMigration(file, later)
	if pending := pendingMigrationBackup(file); pending != "" {
		t.Fatalf("the finished update left %s pending", pending)
	}
	// Right after a finished update, undoing it and updating again makes a copy.
	time.Sleep(1100 * time.Millisecond)
	s.backupBeforeMigration(file, later)
	if pendingMigrationBackup(file) == "" {
		t.Fatalf("the next update made no copy: %v", migrationBackups(file))
	}
}

// laterCopy is another start of the update, hours after the last one.
func laterCopy(t *testing.T, s *Store, file string, later fstest.MapFS) {
	t.Helper()
	for _, name := range migrationBackups(file) {
		when := modified(name).Add(-2 * repeatedBackupInterval)
		if err := os.Chtimes(name, when, when); err != nil {
			t.Fatal(err)
		}
	}
	// The names carry the second of the copy.
	time.Sleep(1100 * time.Millisecond)
	s.backupBeforeMigration(file, later)
}

// An update failed without changing the database, which stayed in use until
// another one: the copy to restore is the recent one, not the first.
func TestAFailedUpdateDoesNotKeepAnOldCopyInFrontOfTheRecentOne(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nexus.db")
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	s.backupBeforeMigration(file, fstest.MapFS{"migrations/9000_a.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}})
	if _, err := s.db.Exec("CREATE TABLE weeks(v TEXT)"); err != nil {
		t.Fatal(err)
	}
	later := fstest.MapFS{"migrations/9001_b.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}}
	laterCopy(t, s, file, later)
	recent := NewestMigrationBackup(file)
	if _, err := s.db.Exec("INSERT INTO schema_migrations(version) VALUES(9000)"); err != nil {
		t.Fatal(err)
	}
	laterCopy(t, s, file, later)
	laterCopy(t, s, file, later)
	if got := NewestMigrationBackup(file); got != recent {
		t.Fatalf("to restore: %s, want %s", got, recent)
	}
	copied, err := Open(recent)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	if _, err := copied.db.Exec("SELECT * FROM weeks"); err != nil {
		t.Fatalf("the copy to restore does not have the recent work: %v", err)
	}
}

// An update that failed and one that worked soon after it: the first copy is
// history. So is one that cannot be read.
func TestACopyThatNoLongerHelpsIsNotTheOneToRestore(t *testing.T) {
	file := filepath.Join(t.TempDir(), "nexus.db")
	s, err := Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	version := func(number string) fstest.MapFS {
		return fstest.MapFS{"migrations/" + number + "_x.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}}
	}
	s.backupBeforeMigration(file, version("9005"))
	if _, err := s.db.Exec("INSERT INTO schema_migrations(version) VALUES(9000)"); err != nil {
		t.Fatal(err)
	}
	s.confirmMigration(file, version("9000"))
	if pending := pendingMigrationBackup(file); pending != "" {
		t.Fatalf("a database in use left %s pending", pending)
	}
	laterCopy(t, s, file, version("9009"))
	if err := os.WriteFile(NewestMigrationBackup(file), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	laterCopy(t, s, file, version("9009"))
	if got := databaseVersion(NewestMigrationBackup(file)); got != 9000 {
		t.Fatalf("the copy to restore has version %d", got)
	}
}
