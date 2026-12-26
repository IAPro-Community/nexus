package store

import (
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"
)

// CapacityPaceSample is read-only quota telemetry, never billing or authoritative
// capacity. The account scope and absolute reset separate identities/cycles.
type CapacityPaceSample struct {
	Provider     string    `json:"provider"`
	Profile      string    `json:"profile"`
	AccountScope string    `json:"-"`
	QuotaGroup   string    `json:"quota_group"`
	WindowKind   string    `json:"window_kind"`
	ResetAt      time.Time `json:"reset_at"`
	ObservedAt   time.Time `json:"observed_at"`
	UsedPercent  float64   `json:"used_percent"`
	Source       string    `json:"source"`
}

// CapacityCycleTolerance absorbs providers that report the reset as a rounded
// countdown: two readings of one cycle can differ by a few minutes.
const CapacityCycleTolerance = 10 * time.Minute

// SameCapacityCycle reports whether two reset times identify the same cycle.
func SameCapacityCycle(a, b time.Time) bool {
	return a.Sub(b).Abs() <= CapacityCycleTolerance
}

// RecordCapacityPaceSample stores an observation some reader already made; it
// never starts a probe. Unknown identities, stale measurements and invalid reset times do not
// become forecast evidence. A 5-minute bucket bounds writes and history size.
func (s *Store) RecordCapacityPaceSample(v CapacityPaceSample) error {
	if s == nil || s.db == nil {
		return errors.New("capacity pace: store unavailable")
	}
	if strings.TrimSpace(v.Provider) == "" || strings.TrimSpace(v.Profile) == "" ||
		strings.TrimSpace(v.AccountScope) == "" || strings.TrimSpace(v.WindowKind) == "" ||
		v.ObservedAt.IsZero() || v.ResetAt.IsZero() || !v.ResetAt.After(v.ObservedAt) ||
		math.IsNaN(v.UsedPercent) || math.IsInf(v.UsedPercent, 0) ||
		v.UsedPercent < 0 || v.UsedPercent > 100 {
		return nil // no trustworthy observation; absence is intentional
	}
	bucket := v.ObservedAt.UTC().Truncate(5 * time.Minute)
	_, err := s.db.Exec(`INSERT INTO capacity_pace_samples (
		provider, profile, account_scope, quota_group, window_kind, reset_at,
		observed_at, used_percent, source
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(provider, profile, account_scope, quota_group, window_kind, reset_at, observed_at)
	DO UPDATE SET used_percent=excluded.used_percent, source=excluded.source`,
		v.Provider, v.Profile, v.AccountScope, v.QuotaGroup, v.WindowKind,
		formatStoreTime(v.ResetAt), formatStoreTime(bucket), v.UsedPercent, v.Source)
	return err
}

// LatestCapacityReset returns the reset time of the newest sample of the same
// resource, or the zero time when there is none.
func (s *Store) LatestCapacityReset(v CapacityPaceSample) (time.Time, error) {
	if s == nil || s.db == nil {
		return time.Time{}, errors.New("capacity pace: store unavailable")
	}
	var reset string
	err := s.db.QueryRow(`SELECT reset_at FROM capacity_pace_samples
		WHERE provider = ? AND profile = ? AND account_scope = ? AND quota_group = ? AND window_kind = ?
		ORDER BY observed_at DESC LIMIT 1`,
		v.Provider, v.Profile, v.AccountScope, v.QuotaGroup, v.WindowKind).Scan(&reset)
	if errors.Is(err, sql.ErrNoRows) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	return parseStoreTime(reset)
}

// ListCapacityPaceSamples reads at most a bounded amount of the retained history.
// Callers must match provider/profile/scope/group/window/reset before forecasting.
func (s *Store) ListCapacityPaceSamples(since time.Time) ([]CapacityPaceSample, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("capacity pace: store unavailable")
	}
	rows, err := s.db.Query(`SELECT provider, profile, account_scope, quota_group, window_kind,
		reset_at, observed_at, used_percent, source FROM capacity_pace_samples
		WHERE observed_at >= ? ORDER BY observed_at DESC LIMIT 5000`, formatStoreTime(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCapacityPaceRows(rows)
}

// ListCapacityPaceSamplesForResource reads only the verified identity and
// resource window being projected, avoiding starvation under the 5,000-row
// global history/export limit when many accounts have observations.
func (s *Store) ListCapacityPaceSamplesForResource(o ObservationRecord, since time.Time) ([]CapacityPaceSample, error) {
	if s == nil || s.db == nil {
		return nil, errors.New("capacity pace: store unavailable")
	}
	if strings.TrimSpace(o.AccountScope) == "" || strings.TrimSpace(o.Provider) == "" ||
		strings.TrimSpace(o.Profile) == "" || strings.TrimSpace(o.WindowKind) == "" {
		return []CapacityPaceSample{}, nil
	}
	rows, err := s.db.Query(`SELECT provider, profile, account_scope, quota_group, window_kind,
		reset_at, observed_at, used_percent, source FROM capacity_pace_samples
		WHERE provider = ? AND profile = ? AND account_scope = ? AND quota_group = ?
		  AND window_kind = ? AND observed_at >= ?
		ORDER BY observed_at DESC LIMIT 512`,
		o.Provider, o.Profile, o.AccountScope, o.QuotaGroup, o.WindowKind, formatStoreTime(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCapacityPaceRows(rows)
}

func scanCapacityPaceRows(rows *sql.Rows) ([]CapacityPaceSample, error) {
	result := []CapacityPaceSample{}
	for rows.Next() {
		var v CapacityPaceSample
		var reset, observed string
		if err := rows.Scan(&v.Provider, &v.Profile, &v.AccountScope, &v.QuotaGroup,
			&v.WindowKind, &reset, &observed, &v.UsedPercent, &v.Source); err != nil {
			return nil, err
		}
		parsedReset, err := parseStoreTime(reset)
		if err != nil {
			return nil, err
		}
		parsedObserved, err := parseStoreTime(observed)
		if err != nil {
			return nil, err
		}
		v.ResetAt = parsedReset
		v.ObservedAt = parsedObserved
		result = append(result, v)
	}
	return result, rows.Err()
}

// PruneCapacityPaceSamples bounds disk usage without touching current quota.
func (s *Store) PruneCapacityPaceSamples(before time.Time) (int64, error) {
	if s == nil || s.db == nil {
		return 0, errors.New("capacity pace: store unavailable")
	}
	result, err := s.db.Exec(`DELETE FROM capacity_pace_samples WHERE observed_at < ?`,
		formatStoreTime(before))
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ListCapacityPacePeaks reduces the history of every window to at most one
// point per step, keeping the highest use of each so no peak is lost.
func (s *Store) ListCapacityPacePeaks(since time.Time, step time.Duration) ([]CapacityPaceSample, error) {
	if s == nil || s.db == nil || step < time.Second {
		return nil, errors.New("capacity pace: store unavailable")
	}
	// SQLite takes the other columns from the row that holds the maximum.
	rows, err := s.db.Query(`SELECT provider, profile, account_scope, quota_group, window_kind,
		reset_at, observed_at, used_percent, source FROM (
			SELECT *, MAX(used_percent) FROM capacity_pace_samples WHERE observed_at >= ?
			GROUP BY provider, profile, account_scope, quota_group, window_kind,
				CAST(strftime('%s', observed_at) AS INTEGER) / ?
		) ORDER BY observed_at`, formatStoreTime(since), int64(step/time.Second))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanCapacityPaceRows(rows)
}

// FirstCapacityPaceSample returns when the retained history begins, or zero.
func (s *Store) FirstCapacityPaceSample() (time.Time, error) {
	if s == nil || s.db == nil {
		return time.Time{}, errors.New("capacity pace: store unavailable")
	}
	var first sql.NullString
	if err := s.db.QueryRow("SELECT MIN(observed_at) FROM capacity_pace_samples").Scan(&first); err != nil || !first.Valid {
		return time.Time{}, err
	}
	return parseStoreTime(first.String)
}
