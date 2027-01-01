package store

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// keptMigrationBackups is how many copies made before a migration are kept.
const keptMigrationBackups = 2

const repeatedBackupInterval = time.Hour

// pendingBackup ends the name of a copy until the migration it protects finishes.
// It may be the only one from before the update, so it is never removed.
const pendingBackup = ".pending.bak"

// DatabaseHealth describes the database file without changing it.
type DatabaseHealth struct {
	Exists bool
	// Version is the newest migration applied; Supported is the newest this
	// program knows.
	Version, Supported int
	// Problem is why the file cannot be used, empty when it can.
	Problem string
}

// NewerThanProgram reports a database already changed by a later version.
func (h DatabaseHealth) NewerThanProgram() bool { return h.Version > h.Supported }

// uriPath keeps these characters of a folder name from ending the path.
var uriPath = strings.NewReplacer("%", "%25", "?", "%3f", "#", "%23")

// InspectDatabase checks the file read-only: it never creates or migrates it.
func InspectDatabase(file string) DatabaseHealth {
	health := DatabaseHealth{Supported: newestMigration(migrationsFS)}
	if _, err := os.Stat(file); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			health.Exists, health.Problem = true, err.Error()
		}
		return health
	}
	health.Exists = true
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(file)+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		health.Problem = err.Error()
		return health
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	var result string
	if err := db.QueryRow("PRAGMA quick_check(1)").Scan(&result); err != nil {
		health.Problem = err.Error()
		return health
	}
	if result != "ok" {
		health.Problem = result
		return health
	}
	health.Version, err = appliedVersion(db)
	if err != nil {
		health.Problem = err.Error()
	}
	return health
}

// secureDatabaseFile keeps the history private even in a shared data directory.
// SQLite gives the -wal and -shm files the same mode as the database.
func secureDatabaseFile(file string) {
	for _, name := range []string{file, file + "-wal", file + "-shm"} {
		if err := os.Chmod(name, 0o600); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.Warn("Nexus could not restrict the database file", "file", name, "error", err)
		}
	}
}

// backupBeforeMigration copies a database that is about to be migrated, because
// migrations only go forward. A failed copy is reported and does not stop the
// program: refusing to start would be worse than the missing copy.
func (s *Store) backupBeforeMigration(file string, files fs.FS) {
	applied, err := appliedVersion(s.db)
	if err != nil || applied == 0 {
		return
	}
	newest := newestMigration(files)
	if applied > newest {
		slog.Warn("The Nexus database was changed by a newer version; some data may not appear", "database_version", applied, "supported_version", newest)
		return
	}
	if applied == newest {
		return
	}
	// A start that keeps failing does not make a copy each time.
	pending := pendingMigrationBackup(file)
	if pending != "" && slices.ContainsFunc(migrationBackups(file), func(earlier string) bool {
		return time.Since(modified(earlier)) < repeatedBackupInterval
	}) {
		return
	}
	// The date tells apart the copies of a version that was undone and applied
	// again.
	backup := fmt.Sprintf("%s%s%04d-%s%s", file, backupName, newest, time.Now().UTC().Format("20060102T150405"), pendingBackup)
	partial := fmt.Sprintf("%s.%d.partial", backup, os.Getpid())
	_ = os.Remove(partial)
	defer os.Remove(partial)
	if _, err := s.db.Exec("VACUUM INTO ?", partial); err != nil {
		slog.Warn("Nexus could not back up the database before updating it", "error", err)
		return
	}
	if err := os.Chmod(partial, 0o600); err != nil {
		slog.Warn("Nexus could not restrict the database backup", "error", err)
		return
	}
	if err := os.Rename(partial, backup); err != nil {
		slog.Warn("Nexus could not save the database backup", "error", err)
		return
	}
	slog.Info("Nexus backed up the database before updating it", "file", backup)
	// The failed update did not get to change the database, or it was undone, and
	// the database may have been in use since: the new copy replaces the earlier
	// one, and also one that cannot be read.
	earlierVersion := databaseVersion(pending)
	if pending != "" && databaseVersion(backup) == applied && (earlierVersion == 0 || earlierVersion >= applied) {
		for _, earlier := range migrationBackups(file) {
			if earlier != backup && strings.HasSuffix(earlier, pendingBackup) {
				releaseBackup(earlier)
			}
		}
	}
	pruneMigrationBackups(file)
}

// confirmMigration releases the copies once the database is ready to be used. An
// earlier program that opens a database changed by a later one proves nothing.
func (s *Store) confirmMigration(file string, files fs.FS) {
	if applied, err := appliedVersion(s.db); err != nil || applied > newestMigration(files) {
		return
	}
	for _, backup := range migrationBackups(file) {
		if strings.HasSuffix(backup, pendingBackup) {
			releaseBackup(backup)
		}
	}
	pruneMigrationBackups(file)
}

func releaseBackup(pending string) {
	if err := os.Rename(pending, strings.TrimSuffix(pending, pendingBackup)+".bak"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("Nexus could not rename the database backup", "file", pending, "error", err)
	}
}

// databaseVersion is zero when the file cannot be read.
func databaseVersion(file string) int {
	db, err := sql.Open("sqlite", "file:"+uriPath.Replace(file)+"?mode=ro")
	if err != nil {
		return 0
	}
	defer db.Close()
	version, _ := appliedVersion(db)
	return version
}

const backupName = ".before-v"

// migrationBackups are the copies made before a migration, oldest first.
func migrationBackups(file string) []string {
	entries, _ := os.ReadDir(filepath.Dir(file))
	var backups []string
	for _, entry := range entries {
		if name := entry.Name(); strings.HasPrefix(name, filepath.Base(file)+backupName) && strings.HasSuffix(name, ".bak") {
			backups = append(backups, file+strings.TrimPrefix(name, filepath.Base(file)))
		}
	}
	slices.SortStableFunc(backups, func(a, b string) int { return modified(a).Compare(modified(b)) })
	return backups
}

// pendingMigrationBackup is the oldest copy of an update that did not finish.
func pendingMigrationBackup(file string) string {
	backups := migrationBackups(file)
	if i := slices.IndexFunc(backups, func(name string) bool { return strings.HasSuffix(name, pendingBackup) }); i >= 0 {
		return backups[i]
	}
	return ""
}

// NewestMigrationBackup is the copy to restore, or empty: the one from before an
// update that did not finish, or the last one.
func NewestMigrationBackup(file string) string {
	if pending := pendingMigrationBackup(file); pending != "" {
		return pending
	}
	if backups := migrationBackups(file); len(backups) > 0 {
		return backups[len(backups)-1]
	}
	return ""
}

func modified(file string) time.Time {
	info, err := os.Stat(file)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

func pruneMigrationBackups(file string) {
	backups, pending := migrationBackups(file), pendingMigrationBackup(file)
	excess := len(backups) - keptMigrationBackups
	for _, backup := range backups {
		if excess <= 0 {
			return
		}
		if backup == pending {
			continue
		}
		if err := os.Remove(backup); err != nil {
			slog.Warn("Nexus could not remove an old database backup", "file", backup, "error", err)
		}
		excess--
	}
}

func appliedVersion(db *sql.DB) (int, error) {
	var tables int
	if err := db.QueryRow("SELECT count(*) FROM sqlite_master WHERE type='table' AND name='schema_migrations'").Scan(&tables); err != nil || tables == 0 {
		return 0, err
	}
	var version sql.NullInt64
	err := db.QueryRow("SELECT max(version) FROM schema_migrations").Scan(&version)
	return int(version.Int64), err
}

func newestMigration(files fs.FS) int {
	names, _ := fs.Glob(files, "migrations/*.sql")
	newest := 0
	for _, name := range names {
		prefix, _, _ := strings.Cut(path.Base(name), "_")
		if version, err := strconv.Atoi(prefix); err == nil && version > newest {
			newest = version
		}
	}
	return newest
}
