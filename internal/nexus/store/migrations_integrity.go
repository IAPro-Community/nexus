package store

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
)

// Versions 0060–0064 are reserved gaps. 0068–0071 belong to independent
// upgrades. Check every file, even when the maximum recorded version is higher.
func (s *Store) applyMigrations(files fs.FS) error {
	names, err := fs.Glob(files, "migrations/*.sql")
	if err != nil {
		return err
	}
	seen := map[int]string{}
	versions := make([]int, len(names))
	for i, name := range names {
		prefix, _, ok := strings.Cut(path.Base(name), "_")
		v, err := strconv.Atoi(prefix)
		if err != nil || !ok || len(prefix) != 4 || v < 1 || v >= 60 && v <= 64 {
			return fmt.Errorf("invalid or reserved migration %s", name)
		}
		if other := seen[v]; other != "" {
			return fmt.Errorf("duplicate migration %d: %s and %s", v, other, name)
		}
		seen[v], versions[i] = name, v
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := prepareMigrationHistory(tx); err != nil {
		return fmt.Errorf("prepare migration history: %w", err)
	}
	for i, name := range names {
		body, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		// Windows preview builds could embed SQL from an autocrlf checkout.
		// Apply the same canonical bytes that are recorded in the ledger.
		script := strings.ReplaceAll(string(body), "\r\n", "\n")
		sum := migrationChecksum(script)
		version := versions[i]
		var old sql.NullString
		err = tx.QueryRow("SELECT checksum FROM schema_migrations WHERE version=?", version).Scan(&old)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			// The pinned modernc SQLite driver prepares the entire script, including
			// quoted semicolons and trigger bodies. The ledger shares this transaction.
			if _, err := tx.Exec(script); err != nil {
				return fmt.Errorf("apply migration %s: %w", name, err)
			}
			if _, err := tx.Exec("INSERT INTO schema_migrations(version,checksum) VALUES(?,?)", version, sum); err != nil {
				return err
			}
		case err != nil:
			return err
		case old.Valid && old.String == sum:
			continue
		case !old.Valid || old.String == migrationChecksum(strings.ReplaceAll(script, "\n", "\r\n")):
			// Establish the original baseline or upgrade the exact CRLF variant.
			if _, err := tx.Exec("UPDATE schema_migrations SET checksum=? WHERE version=?", sum, version); err != nil {
				return err
			}
		default:
			return fmt.Errorf("migration checksum mismatch: %s", name)
		}
	}
	return tx.Commit()
}

func migrationChecksum(script string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(script)))
}

func prepareMigrationHistory(tx *sql.Tx) error {
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
 version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL DEFAULT (datetime('now')), checksum TEXT)`); err != nil {
		return err
	}
	cols, _, err := tableColumns(tx, "schema_migrations")
	if err != nil {
		return err
	}
	if !cols["checksum"] {
		if _, err := tx.Exec("ALTER TABLE schema_migrations ADD COLUMN checksum TEXT"); err != nil {
			return err
		}
		// Retire the pre-checksum 0069 preview only when both fencing columns
		// exist and there is no evidence of the real thread migration.
		if _, err := tx.Exec(`DELETE FROM schema_migrations WHERE version=69
 AND NOT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name IN ('nex_threads','nex_turn_references'))
 AND (SELECT count(*) FROM pragma_table_info('mission_runs') WHERE name IN ('lease_fence','lease_expires_at_unix_ns'))=2`); err != nil {
			return err
		}
	}
	// The second preview used a no-op marker. Lease columns are already
	// maintained by repairMissionLeaseSchema. Never claim a version for it.
	const preview = "1174e8fc2dbddbebbe2bbe44506a40210dacb2714dc83cef4f128a430d5d9a75"
	const previewCRLF = "70aef5f57b3e45ee6bc4b7a34be8b7d7a8b9d1f41cec437679eb2f7b85c3d880"
	_, err = tx.Exec("DELETE FROM schema_migrations WHERE version=71 AND checksum IN (?,?)", preview, previewCRLF)
	return err
}
