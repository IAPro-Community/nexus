package codex

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// newerGoals selects the goals of the attached account that the store lacks or
// has in an older version.
const newerGoals = `SELECT s.thread_id FROM own.thread_goals s WHERE NOT EXISTS (
	SELECT 1 FROM main.thread_goals m WHERE m.thread_id = s.thread_id AND m.updated_at_ms >= s.updated_at_ms)`

// countGoals previews how many goals joining this account would bring.
func countGoals(home, store string) (int, error) {
	total := 0
	err := forEachOwnGoalsDB(home, store, func(own, stored string) error {
		query, main := `SELECT count(*) FROM thread_goals`, own
		if stored != "" {
			query, main = `SELECT count(*) FROM (`+newerGoals+`)`, stored
		}
		return withGoals(main, "ro", own, func(ctx context.Context, conn *sql.Conn) error {
			var n int
			err := conn.QueryRowContext(ctx, query).Scan(&n)
			total += n
			return err
		})
	})
	return total, err
}

// mergeGoals brings the account's /goal records to the store, keeping the most
// recent version of each. The account's database is left as it was, and the
// store's previous one is saved in backupDir before any change.
func mergeGoals(home, store, backupDir string) (merged int, backups []string, err error) {
	err = forEachOwnGoalsDB(home, store, func(own, stored string) error {
		if stored == "" {
			target := filepath.Join(store, filepath.Base(own))
			return withGoals(own, "ro", own, func(ctx context.Context, conn *sql.Conn) error {
				var n int
				if err := conn.QueryRowContext(ctx, `SELECT count(*) FROM thread_goals`).Scan(&n); err != nil {
					return err
				}
				merged += n
				_, err := conn.ExecContext(ctx, `VACUUM main INTO ?`, target)
				return err
			})
		}
		return withGoals(stored, "rw", own, func(ctx context.Context, conn *sql.Conn) error {
			ids, err := queryStrings(ctx, conn, newerGoals)
			if err != nil || len(ids) == 0 {
				return err
			}
			if err := os.MkdirAll(backupDir, 0700); err != nil {
				return err
			}
			backup := filepath.Join(backupDir, filepath.Base(stored))
			if _, err := conn.ExecContext(ctx, `VACUUM main INTO ?`, backup); err != nil {
				return err
			}
			backups = append(backups, backup)
			if err := copyGoals(ctx, conn, ids); err != nil {
				return err
			}
			merged += len(ids)
			return nil
		})
	})
	return merged, backups, err
}

func copyGoals(ctx context.Context, conn *sql.Conn, ids []string) error {
	// Codex versions may differ in columns: copy the ones both sides have.
	names, err := queryStrings(ctx, conn, `SELECT name FROM pragma_table_info('thread_goals', 'own')
		INTERSECT SELECT name FROM pragma_table_info('thread_goals', 'main')`)
	if err != nil {
		return err
	}
	for i, name := range names {
		names[i] = `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}
	columns := strings.Join(names, ", ")
	// #nosec G202 -- quoted column names read from the database itself.
	steps := []string{
		`DELETE FROM main.thread_goals WHERE thread_id = ?`,
		`INSERT INTO main.thread_goals (` + columns + `) SELECT ` + columns + ` FROM own.thread_goals WHERE thread_id = ?`,
	}
	// A deferral stops Codex from continuing the goal by itself.
	const deferrals = "thread_goal_continuation_deferrals"
	stored, err := hasTable(ctx, conn, "main", deferrals)
	if err != nil {
		return err
	}
	if stored {
		steps = append([]string{`DELETE FROM main.` + deferrals + ` WHERE thread_id = ?`}, steps...)
		own, err := hasTable(ctx, conn, "own", deferrals)
		if err != nil {
			return err
		}
		if own {
			steps = append(steps, `INSERT INTO main.`+deferrals+` (thread_id) SELECT thread_id FROM own.`+deferrals+` WHERE thread_id = ?`)
		}
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, id := range ids {
		for _, step := range steps {
			if _, err := tx.ExecContext(ctx, step, id); err != nil {
				return errors.Join(err, tx.Rollback())
			}
		}
	}
	return tx.Commit()
}

// forEachOwnGoalsDB visits the goal databases an account does not share yet.
// stored is empty when the store has none.
func forEachOwnGoalsDB(home, store string, visit func(own, stored string) error) error {
	paths, err := filepath.Glob(filepath.Join(home, "goals_*.sqlite"))
	if err != nil {
		return err
	}
	for _, own := range paths {
		info, err := os.Stat(own)
		if err != nil || !info.Mode().IsRegular() {
			continue // A dangling link holds nothing.
		}
		stored := filepath.Join(store, filepath.Base(own))
		target, err := os.Stat(stored)
		if os.IsNotExist(err) {
			stored = ""
		} else if err != nil {
			return err
		} else if os.SameFile(info, target) {
			continue
		}
		if err := visit(own, stored); err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(own), err)
		}
	}
	return nil
}

// withGoals opens a goals database as "main" with the account's one attached,
// read-only, as "own". It does nothing when either lacks the goals table.
func withGoals(path, mode, own string, use func(context.Context, *sql.Conn) error) (err error) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", sqliteURI(path, "mode="+mode+"&_pragma=busy_timeout(5000)"))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	// ATTACH belongs to a single connection.
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, conn.Close()) }()
	if _, err := conn.ExecContext(ctx, `ATTACH DATABASE ? AS own`, sqliteURI(own, "mode=ro")); err != nil {
		return err
	}
	for _, schema := range []string{"main", "own"} {
		if ok, err := hasTable(ctx, conn, schema, "thread_goals"); err != nil || !ok {
			return err
		}
	}
	return use(ctx, conn)
}

func sqliteURI(path, query string) string {
	return (&url.URL{Scheme: "file", Path: filepath.ToSlash(path), RawQuery: query}).String()
}

func hasTable(ctx context.Context, conn *sql.Conn, schema, table string) (bool, error) {
	var n int
	// #nosec G202 -- schema is always "main" or "own".
	err := conn.QueryRowContext(ctx, `SELECT count(*) FROM `+schema+`.sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&n)
	return n > 0, err
}

func queryStrings(ctx context.Context, conn *sql.Conn, query string) ([]string, error) {
	rows, err := conn.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, rows.Err()
}
