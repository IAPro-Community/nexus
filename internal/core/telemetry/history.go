package telemetry

import (
	"bufio"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	_ "modernc.org/sqlite"
)

// Only the local Nexus history is imported. Provider histories belong to
// their respective CLIs. The original JSONL remains available for rollback.
func openHistory() (*sql.DB, error) {
	dir, err := config.StateDir()
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "telemetry.sqlite")
	if err = regularHistoryFile(path); err != nil {
		return nil, err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = file.Close(); err != nil {
		return nil, err
	}
	name := filepath.ToSlash(path)
	if name[0] != '/' {
		name = "/" + name
	}
	dsn := url.URL{Scheme: "file", Path: name, RawQuery: "_txlock=immediate&_pragma=busy_timeout(5000)"}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = initializeHistory(db, filepath.Join(dir, "history.jsonl")); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
func regularHistoryFile(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("telemetry history must be a regular file")
	}
	return nil
}

func initializeHistory(db *sql.DB, legacy string) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 1 {
		return nil
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Recheck under BEGIN IMMEDIATE so racing startup processes cannot both import.
	if err = tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 1 {
		return nil
	}
	if version != 0 {
		return fmt.Errorf("unsupported telemetry schema %d", version)
	}
	if _, err = tx.Exec("CREATE TABLE events (id INTEGER PRIMARY KEY, payload TEXT NOT NULL); CREATE TABLE legacy_import (imported INTEGER NOT NULL, skipped INTEGER NOT NULL)"); err != nil {
		return err
	}
	if err = regularHistoryFile(legacy); err != nil {
		return err
	}
	f, err := os.Open(legacy)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	imported, skipped := 0, 0
	if f != nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		scanner.Buffer(nil, 8<<20)
		for scanner.Scan() {
			var ev Event
			if json.Unmarshal(scanner.Bytes(), &ev) != nil {
				skipped++
				continue
			}
			if err = insertHistory(tx, ev); err != nil {
				return err
			}
			imported++
		}
		if err = scanner.Err(); err != nil {
			return err
		}
	}
	if _, err = tx.Exec("INSERT INTO legacy_import VALUES (?,?)", imported, skipped); err != nil {
		return err
	}
	if _, err = tx.Exec("PRAGMA user_version=1"); err != nil {
		return err
	}
	return tx.Commit()
}
func insertHistory(executor interface {
	Exec(string, ...any) (sql.Result, error)
}, ev Event) error {
	raw, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	_, err = executor.Exec("INSERT INTO events(payload) VALUES (?)", string(raw))
	return err
}

// LogEvent appends one local event in insertion order, independent of clock drift.
func LogEvent(ev Event) error {
	logMu.Lock()
	defer logMu.Unlock()
	db, err := openHistory()
	if err != nil {
		return err
	}
	defer db.Close()
	if ev.Timestamp.IsZero() {
		ev.Timestamp = time.Now()
	}
	return insertHistory(db, ev)
}

// ReadRecentEvents returns the newest entries first. Non-positive limits read all.
func ReadRecentEvents(limit int) ([]Event, error) {
	logMu.Lock()
	defer logMu.Unlock()
	db, err := openHistory()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if limit <= 0 {
		limit = -1
	}
	rows, err := db.Query("SELECT payload FROM events ORDER BY id DESC LIMIT ?", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var events []Event
	for rows.Next() {
		var raw []byte
		var ev Event
		if err = rows.Scan(&raw); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(raw, &ev); err != nil {
			return nil, err
		}
		events = append(events, ev)
	}
	return events, rows.Err()
}
