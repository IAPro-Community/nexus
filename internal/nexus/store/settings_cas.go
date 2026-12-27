package store

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// CompareAndSwapSetting writes value only when the stored entry still equals
// expected. SQLite serializes writers, so exactly one caller can win a given
// (key, expected) pair even across separate store handles on the same
// database file — the primitive product surfaces use to move a durable record
// between states without losing a concurrent transition.
//
// A missing or different current value is not an error: it reports false so
// the caller can re-read and re-evaluate the transition.
func (s *Store) CompareAndSwapSetting(key, expected, value string) (bool, error) {
	return compareAndSwapSetting(s.db.Exec, key, expected, value)
}

// CompleteChatPromotion commits the claimed result and the corresponding
// conversation entry together. A lost claim must never emit a late reply.
func (s *Store) CompleteChatPromotion(key, expected, value string, turn WorkspaceChatTurn) (bool, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	won, err := compareAndSwapSetting(tx.Exec, key, expected, value)
	if err != nil || !won {
		return false, err
	}
	if _, err := appendWorkspaceChatTurnTx(tx, turn); err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return true, nil
}

func compareAndSwapSetting(exec func(string, ...any) (sql.Result, error), key, expected, value string) (bool, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return false, errors.New("setting key is required")
	}
	if value == "" {
		return false, errors.New("setting value is required")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := exec(`UPDATE nexus_settings SET value=?, updated_at=? WHERE key=? AND value=?`,
		value, now, key, expected)
	if err != nil {
		return false, fmt.Errorf("compare-and-swap setting %s: %w", key, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("compare-and-swap setting %s: %w", key, err)
	}
	return changed > 0, nil
}

// InsertSettingIfAbsent creates an entry only when the key does not exist yet.
// A concurrent creator wins and this call reports false, so a caller cannot
// overwrite durable state that another writer already owns.
func (s *Store) InsertSettingIfAbsent(key, value string) (bool, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return false, errors.New("setting key is required")
	}
	if value == "" {
		return false, errors.New("setting value is required")
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.db.Exec(`INSERT INTO nexus_settings(key, value, updated_at) VALUES(?,?,?)
		ON CONFLICT(key) DO NOTHING`, key, value, now)
	if err != nil {
		return false, fmt.Errorf("insert setting %s: %w", key, err)
	}
	inserted, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("insert setting %s: %w", key, err)
	}
	return inserted > 0, nil
}

// ListSettingsByPrefix returns the values of every setting whose key starts
// with prefix.
func (s *Store) ListSettingsByPrefix(prefix string) ([]string, error) {
	if prefix == "" {
		return nil, errors.New("setting prefix is required")
	}
	rows, err := s.db.Query(`SELECT value FROM nexus_settings WHERE substr(key,1,length(?))=? ORDER BY key`, prefix, prefix)
	if err != nil {
		return nil, fmt.Errorf("list settings %s: %w", prefix, err)
	}
	defer rows.Close()
	var values []string
	for rows.Next() {
		var value string
		if err := rows.Scan(&value); err != nil {
			return nil, fmt.Errorf("scan setting %s: %w", prefix, err)
		}
		values = append(values, value)
	}
	return values, rows.Err()
}
