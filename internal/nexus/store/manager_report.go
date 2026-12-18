package store

import (
	"context"
	"time"
)

// ManagerReportWindow aggregates sampled completed cycles, not full usage.
// Group and kind remain independent; aliases of the same verified account are
// collapsed by reset and observation bucket.
type ManagerReportWindow struct {
	Group     string  `json:"group"`
	Kind      string  `json:"kind"`
	MeanPeak  float64 `json:"mean_peak"`
	MaxPeak   float64 `json:"max_peak"`
	Cycles    int     `json:"cycles"`
	Exhausted int     `json:"exhausted"`
	Samples   int     `json:"samples"`
	First     string  `json:"first"`
	Last      string  `json:"last"`
}

func (s *Store) ManagerReportWindows(ctx context.Context, provider, scope string, since, now time.Time) ([]ManagerReportWindow, error) {
	out := make([]ManagerReportWindow, 0)
	if provider == "" || scope == "" || since.IsZero() || !since.Before(now) {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, `WITH buckets AS (
		SELECT quota_group, window_kind, reset_at, observed_at, MAX(used_percent) AS used
		FROM capacity_pace_samples
		WHERE provider=? AND account_scope=? AND window_kind<>''
		  AND observed_at>=? AND observed_at<? AND reset_at<=? AND reset_at>observed_at
		  AND used_percent BETWEEN 0 AND 100
		GROUP BY quota_group,window_kind,reset_at,observed_at
	), cycles AS (
		SELECT quota_group,window_kind,reset_at,MAX(used) AS peak,
		  COUNT(*) AS samples,MIN(observed_at) AS first_at,MAX(observed_at) AS last_at
		FROM buckets GROUP BY quota_group,window_kind,reset_at HAVING COUNT(*)>=2
	)
	SELECT quota_group,window_kind,AVG(peak),MAX(peak),COUNT(*),
	  SUM(CASE WHEN peak>=100 THEN 1 ELSE 0 END),SUM(samples),MIN(first_at),MAX(last_at)
	FROM cycles GROUP BY quota_group,window_kind ORDER BY quota_group,window_kind`,
		provider, scope, formatStoreTime(since), formatStoreTime(now), formatStoreTime(now))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var w ManagerReportWindow
		if err := rows.Scan(&w.Group, &w.Kind, &w.MeanPeak, &w.MaxPeak, &w.Cycles,
			&w.Exhausted, &w.Samples, &w.First, &w.Last); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
