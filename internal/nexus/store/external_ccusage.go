package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ExternalCCUsageDaily is one agent-day aggregate from a user-supplied ccusage
// JSON report. Counters are pointers so an omitted metric stays NULL while an
// explicit zero remains a measured zero. Rows never enter the canonical cost
// ledger and carry no provider account identity.
type ExternalCCUsageDaily struct {
	Agent            string
	Day              string
	InputTokens      *int64
	OutputTokens     *int64
	CacheReadTokens  *int64
	CacheWriteTokens *int64
	ReasoningTokens  *int64
	TotalTokens      *int64
}

// ExternalCCUsageSummary aggregates imported ccusage rows. It is intentionally
// reported as unattributed external usage: a local tool report cannot prove
// which Nexus account or managed invocation produced those tokens.
type ExternalCCUsageSummary struct {
	Source          string `json:"source"`
	Unattributed    bool   `json:"unattributed"`
	Days            int    `json:"days"`
	Rows            int64  `json:"rows"`
	Agents          int64  `json:"agents"`
	InputTokens     int64  `json:"input_tokens"`
	OutputTokens    int64  `json:"output_tokens"`
	CacheReadTokens int64  `json:"cache_read_tokens"`
	// CacheWriteTokens is ccusage's cacheCreationTokens counter. The JSON name
	// matches the existing external usage summary so both share presentation.
	CacheWriteTokens int64      `json:"cache_write_tokens"`
	ReasoningTokens  int64      `json:"reasoning_tokens"`
	TotalTokens      int64      `json:"total_tokens"`
	LastImportedAt   *time.Time `json:"last_imported_at,omitempty"`
}

const externalCCUsageScope = "LOCAL_DEFAULT_UNVERIFIED"

// SaveExternalCCUsage atomically upserts daily aggregates keyed by
// (source_scope, agent, day). Importing the same report twice updates the same
// rows instead of appending duplicates, so the summary is idempotent.
func (s *Store) SaveExternalCCUsage(ctx context.Context, rows []ExternalCCUsageDaily) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("external usage store unavailable")
	}
	if len(rows) == 0 {
		return 0, errors.New("no external usage rows to import")
	}
	if len(rows) > 3660 {
		return 0, errors.New("too many external usage rows")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	importedAt := formatStoreTime(time.Now().UTC())
	var applied int64
	for _, row := range rows {
		if row.Agent == "" {
			return 0, errors.New("external usage row has no agent")
		}
		if _, err := time.Parse("2006-01-02", row.Day); err != nil {
			return 0, errors.New("external usage row has an invalid day")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO external_ccusage_daily (
			source_scope,agent,day,input_tokens,output_tokens,cache_read_tokens,
			cache_creation_tokens,reasoning_tokens,total_tokens,imported_at
		) VALUES (?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(source_scope,agent,day) DO UPDATE SET
			input_tokens=excluded.input_tokens,
			output_tokens=excluded.output_tokens,
			cache_read_tokens=excluded.cache_read_tokens,
			cache_creation_tokens=excluded.cache_creation_tokens,
			reasoning_tokens=excluded.reasoning_tokens,
			total_tokens=excluded.total_tokens,
			imported_at=excluded.imported_at`,
			externalCCUsageScope, row.Agent, row.Day,
			nullableInt64(row.InputTokens), nullableInt64(row.OutputTokens),
			nullableInt64(row.CacheReadTokens), nullableInt64(row.CacheWriteTokens),
			nullableInt64(row.ReasoningTokens), nullableInt64(row.TotalTokens),
			importedAt); err != nil {
			return 0, err
		}
		applied++
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return applied, nil
}

// SummarizeExternalCCUsage returns totals for the last `days` calendar days.
func (s *Store) SummarizeExternalCCUsage(ctx context.Context, days int) (ExternalCCUsageSummary, error) {
	out := ExternalCCUsageSummary{Source: externalCCUsageScope, Unattributed: true, Days: days}
	if s == nil || s.db == nil {
		return out, errors.New("external usage store unavailable")
	}
	if days < 1 || days > 365 {
		return out, errors.New("days must be between 1 and 365")
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -(days - 1)).Format("2006-01-02")
	var last sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*),COUNT(DISTINCT agent),
		COALESCE(SUM(input_tokens),0),COALESCE(SUM(output_tokens),0),
		COALESCE(SUM(cache_read_tokens),0),COALESCE(SUM(cache_creation_tokens),0),
		COALESCE(SUM(reasoning_tokens),0),COALESCE(SUM(total_tokens),0),MAX(imported_at)
		FROM external_ccusage_daily WHERE source_scope=? AND day>=?`,
		externalCCUsageScope, cutoff,
	).Scan(&out.Rows, &out.Agents, &out.InputTokens, &out.OutputTokens,
		&out.CacheReadTokens, &out.CacheWriteTokens, &out.ReasoningTokens,
		&out.TotalTokens, &last)
	if err != nil {
		return out, err
	}
	if last.Valid {
		parsed, parseErr := parseStoreTime(last.String)
		if parseErr != nil {
			return out, parseErr
		}
		out.LastImportedAt = &parsed
	}
	return out, nil
}

// ClearExternalCCUsage removes every imported row so consent can be revoked.
func (s *Store) ClearExternalCCUsage(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errors.New("external usage store unavailable")
	}
	_, err := s.db.ExecContext(ctx,
		"DELETE FROM external_ccusage_daily WHERE source_scope=?", externalCCUsageScope)
	return err
}

func nullableInt64(value *int64) any {
	if value == nil {
		return nil
	}
	return *value
}
