package store

import (
	"context"
	"time"
)

// ManagerObservedPeak is a sampled lower bound on quota consumption, not actual
// final use or individual activity. Only completed cycles with two or more
// sampled buckets since the assignment boundary participate.
func (s *Store) ManagerObservedPeak(ctx context.Context, o ObservationRecord, since, now time.Time) (*float64, int, error) {
	if o.AccountScope == "" || o.WindowKind == "" || since.IsZero() || !since.Before(now) {
		return nil, 0, nil
	}
	var mean *float64
	var count int
	err := s.db.QueryRowContext(ctx, `SELECT AVG(peak), COUNT(*) FROM (
		SELECT MAX(used_percent) AS peak FROM capacity_pace_samples
		WHERE provider=? AND profile=? AND account_scope=? AND quota_group=? AND window_kind=?
		  AND observed_at>=? AND observed_at<? AND reset_at<=? AND reset_at>observed_at
		  AND used_percent BETWEEN 0 AND 100
		GROUP BY reset_at HAVING COUNT(*)>=2
	)`, o.Provider, o.Profile, o.AccountScope, o.QuotaGroup, o.WindowKind,
		formatStoreTime(since), formatStoreTime(now), formatStoreTime(now)).Scan(&mean, &count)
	return mean, count, err
}
