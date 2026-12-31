package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// ErrLocalUsageDisabled is returned when the operator turned the reading of
// local transcripts off, including while a pass was already running.
var ErrLocalUsageDisabled = errors.New("local token usage is disabled")

var errLocalUsageStore = errors.New("local usage store unavailable")

// LocalUsageEvent holds the token counters of one model response. It never
// enters the cost ledger.
type LocalUsageEvent struct {
	EventHash        string
	Model            string
	Project          string
	SessionHash      string
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
	ObservedAt       time.Time
}

// LocalUsageCursor is how far a transcript was read, plus the context that
// later lines of the same file depend on.
type LocalUsageCursor struct {
	Offset      int64
	Model       string
	Project     string
	SessionHash string
}

// LocalUsageRun links a provider session to the account that ran it in Nexus.
type LocalUsageRun struct {
	RuntimeID   string
	Provider    string
	SessionHash string
	Profile     string
	StartedAt   time.Time
	EndedAt     time.Time // zero while running
}

// LocalUsageBucket sums a quarter of an hour, small enough to be regrouped by
// calendar day in any time zone. Profile is empty when unattributed.
type LocalUsageBucket struct {
	Start            time.Time
	Provider         string
	Model            string
	Project          string
	Profile          string
	Messages         int64
	InputTokens      int64
	OutputTokens     int64
	CacheReadTokens  int64
	CacheWriteTokens int64
}

const localUsageBucketSeconds = 900

func (s *Store) LocalUsageEnabled(ctx context.Context) (bool, error) {
	if s == nil || s.db == nil {
		return false, errLocalUsageStore
	}
	var enabled bool
	err := s.db.QueryRowContext(ctx, "SELECT enabled FROM local_usage_preferences WHERE id=1").Scan(&enabled)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return enabled, err
}

func (s *Store) SetLocalUsageEnabled(ctx context.Context, enabled bool) error {
	if s == nil || s.db == nil {
		return errLocalUsageStore
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO local_usage_preferences(id,enabled) VALUES(1,?)
		ON CONFLICT(id) DO UPDATE SET enabled=excluded.enabled`, enabled)
	return err
}

func (s *Store) LocalUsageCursor(ctx context.Context, provider, fileHash string) (LocalUsageCursor, error) {
	var c LocalUsageCursor
	if s == nil || s.db == nil {
		return c, errLocalUsageStore
	}
	err := s.db.QueryRowContext(ctx, `SELECT offset_bytes,model,project,session_hash
		FROM local_usage_files WHERE provider=? AND file_hash=?`, provider, fileHash).
		Scan(&c.Offset, &c.Model, &c.Project, &c.SessionHash)
	if errors.Is(err, sql.ErrNoRows) {
		return LocalUsageCursor{}, nil
	}
	return c, err
}

// SaveLocalUsage stores the events and the cursor in one transaction, so a
// failure can never skip data. A Claude response is written several times while
// it streams and its last copy is complete; Codex repeats a finished one.
func (s *Store) SaveLocalUsage(ctx context.Context, provider, fileHash string, cursor LocalUsageCursor, events []LocalUsageEvent) error {
	if s == nil || s.db == nil {
		return errLocalUsageStore
	}
	if provider == "" || fileHash == "" || cursor.Offset < 0 {
		return errors.New("invalid local usage source")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The cursor goes first: it takes the write lock before the preference is
	// read, so a concurrent "disable and delete" cannot be repopulated.
	if _, err := tx.ExecContext(ctx, `INSERT INTO local_usage_files(
		provider,file_hash,offset_bytes,model,project,session_hash,updated_at
	) VALUES(?,?,?,?,?,?,?) ON CONFLICT(provider,file_hash) DO UPDATE SET
		offset_bytes=excluded.offset_bytes,model=excluded.model,project=excluded.project,
		session_hash=excluded.session_hash,updated_at=excluded.updated_at`,
		provider, fileHash, cursor.Offset, cursor.Model, cursor.Project, cursor.SessionHash, time.Now().Unix()); err != nil {
		return err
	}
	var enabled bool
	if err := tx.QueryRowContext(ctx, "SELECT enabled FROM local_usage_preferences WHERE id=1").Scan(&enabled); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	} else if err == nil && !enabled {
		return ErrLocalUsageDisabled
	}
	for _, e := range events {
		if e.EventHash == "" || e.ObservedAt.IsZero() || e.InputTokens < 0 || e.OutputTokens < 0 || e.CacheReadTokens < 0 || e.CacheWriteTokens < 0 {
			return errors.New("invalid local usage event")
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO local_usage_events(
			provider,event_hash,model,project,session_hash,input_tokens,output_tokens,
			cache_read_tokens,cache_write_tokens,observed_at
		) VALUES(?,?,?,?,?,?,?,?,?,?) ON CONFLICT(provider,event_hash) DO UPDATE SET
			model=excluded.model,project=excluded.project,session_hash=excluded.session_hash,
			input_tokens=excluded.input_tokens,output_tokens=excluded.output_tokens,
			cache_read_tokens=excluded.cache_read_tokens,cache_write_tokens=excluded.cache_write_tokens,
			observed_at=excluded.observed_at
		WHERE excluded.provider='claude' AND excluded.observed_at>=local_usage_events.observed_at`,
			provider, e.EventHash, e.Model, e.Project, e.SessionHash, e.InputTokens, e.OutputTokens,
			e.CacheReadTokens, e.CacheWriteTokens, e.ObservedAt.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SaveLocalUsageRuns records which account ran each session.
func (s *Store) SaveLocalUsageRuns(ctx context.Context, runs []LocalUsageRun) error {
	if s == nil || s.db == nil {
		return errLocalUsageStore
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, r := range runs {
		var ended int64
		if !r.EndedAt.IsZero() {
			ended = r.EndedAt.Unix()
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO local_usage_runs(
			runtime_id,provider,session_hash,profile,started_at,ended_at
		) VALUES(?,?,?,?,?,?) ON CONFLICT(runtime_id) DO UPDATE SET
			session_hash=excluded.session_hash,profile=excluded.profile,ended_at=excluded.ended_at`,
			r.RuntimeID, r.Provider, r.SessionHash, r.Profile, r.StartedAt.Unix(), ended); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListLocalUsage sums the events since the given instant.
func (s *Store) ListLocalUsage(ctx context.Context, since time.Time) ([]LocalUsageBucket, error) {
	if s == nil || s.db == nil {
		return nil, errLocalUsageStore
	}
	rows, err := s.db.QueryContext(ctx, `SELECT observed_at/?,provider,model,project,profile,COUNT(*),
		SUM(input_tokens),SUM(output_tokens),SUM(cache_read_tokens),SUM(cache_write_tokens)
		FROM (SELECT e.*,COALESCE((SELECT r.profile FROM local_usage_runs r
			WHERE r.provider=e.provider AND r.session_hash=e.session_hash AND r.started_at<=e.observed_at
			AND (r.ended_at=0 OR r.ended_at>=e.observed_at)
			ORDER BY julianday(r.started_at) DESC, r.rowid DESC LIMIT 1),'') AS profile
			FROM local_usage_events e WHERE e.observed_at>=?)
		GROUP BY 1,2,3,4,5 ORDER BY 1`, localUsageBucketSeconds, since.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LocalUsageBucket{}
	for rows.Next() {
		var b LocalUsageBucket
		var bucket int64
		if err := rows.Scan(&bucket, &b.Provider, &b.Model, &b.Project, &b.Profile, &b.Messages,
			&b.InputTokens, &b.OutputTokens, &b.CacheReadTokens, &b.CacheWriteTokens); err != nil {
			return nil, err
		}
		b.Start = time.Unix(bucket*localUsageBucketSeconds, 0).UTC()
		out = append(out, b)
	}
	return out, rows.Err()
}

// ClearLocalUsage turns the reading off and deletes everything it collected,
// cursors included, so enabling it again starts from the files.
func (s *Store) ClearLocalUsage(ctx context.Context) error {
	if s == nil || s.db == nil {
		return errLocalUsageStore
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, statement := range []string{
		"UPDATE local_usage_preferences SET enabled=0 WHERE id=1",
		"DELETE FROM local_usage_events", "DELETE FROM local_usage_files", "DELETE FROM local_usage_runs",
	} {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PruneLocalUsage drops events and links older than the retention limit.
func (s *Store) PruneLocalUsage(ctx context.Context, before time.Time) error {
	if s == nil || s.db == nil {
		return errLocalUsageStore
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM local_usage_events WHERE observed_at<?", before.Unix()); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, "DELETE FROM local_usage_files WHERE updated_at<?", before.Unix()); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, "DELETE FROM local_usage_runs WHERE ended_at>0 AND ended_at<?", before.Unix())
	return err
}
