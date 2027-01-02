package store

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// ManagerCycleHeatmap is one provider window reset cycle. A nil quarter means
// there was no representative observation in that quarter; zero is preserved
// as an observed value.
type ManagerCycleHeatmap struct {
	ResetAt  time.Time   `json:"reset_at"`
	Quarters [4]*float64 `json:"quarters"`
	Peak     *float64    `json:"peak,omitempty"`
	Covered  bool        `json:"covered"`
}

// ManagerCycleCoverageSummary contains only cycles whose duration is known
// and whose reset has completed. IdleSignal is deliberately stricter than
// ordinary report statistics: at least five fully sampled cycles and a mean
// observed peak strictly below 30 percent are required.
type ManagerCycleCoverageSummary struct {
	Cycles        []ManagerCycleHeatmap `json:"cycles"`
	CoveredCycles int                   `json:"covered_cycles"`
	MeanPeak      *float64              `json:"mean_peak,omitempty"`
	IdleSignal    bool                  `json:"idle_signal"`
}

func managerWindowDuration(kind string) (time.Duration, bool) {
	kind = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(kind)), "claude_")
	switch kind {
	case "5h":
		return 5 * time.Hour, true
	case "daily":
		return 24 * time.Hour, true
	case "weekly":
		return 7 * 24 * time.Hour, true
	}
	if strings.HasPrefix(kind, "window_") && strings.HasSuffix(kind, "m") {
		minutes, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(kind, "window_"), "m"))
		if err == nil && minutes > 0 && minutes <= 60*24*31 {
			return time.Duration(minutes) * time.Minute, true
		}
	}
	if strings.HasPrefix(kind, "window_") && strings.HasSuffix(kind, "h") {
		hours, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(kind, "window_"), "h"))
		if err == nil && hours > 0 && hours <= 24*31 {
			return time.Duration(hours) * time.Hour, true
		}
	}
	return 0, false
}

// ManagerCycleCoverage builds a four-quarter heatmap for completed cycles.
// Rows from aliases are collapsed by reset and five-minute observation bucket,
// keeping the highest observed usage in each bucket as a conservative sample.
func (s *Store) ManagerCycleCoverage(
	ctx context.Context, provider, scope, group, kind string, since, now time.Time,
) (ManagerCycleCoverageSummary, error) {
	result := ManagerCycleCoverageSummary{Cycles: []ManagerCycleHeatmap{}}
	duration, known := managerWindowDuration(kind)
	if !known || provider == "" || scope == "" || since.IsZero() || !since.Before(now) {
		return result, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT reset_at, observed_at, MAX(used_percent)
		FROM capacity_pace_samples
		WHERE provider=? AND account_scope=? AND quota_group=? AND window_kind=?
		  AND observed_at>=? AND observed_at<? AND reset_at<=? AND reset_at>observed_at
		  AND used_percent BETWEEN 0 AND 100
		GROUP BY reset_at, observed_at ORDER BY reset_at DESC, observed_at`,
		provider, scope, group, kind, formatStoreTime(since), formatStoreTime(now), formatStoreTime(now))
	if err != nil {
		return result, err
	}
	defer rows.Close()
	byReset := make(map[string]*ManagerCycleHeatmap)
	resetOrder := make([]string, 0)
	for rows.Next() {
		var resetRaw, observedRaw string
		var used float64
		if err := rows.Scan(&resetRaw, &observedRaw, &used); err != nil {
			return result, err
		}
		reset, err := parseStoreTime(resetRaw)
		if err != nil {
			return result, err
		}
		cycleStart := reset.Add(-duration)
		// A cycle that began before the allocation existed is not attributable
		// to this person/team and cannot count as a complete cycle.
		if cycleStart.Before(since) {
			continue
		}
		observed, err := parseStoreTime(observedRaw)
		if err != nil {
			return result, err
		}
		if observed.Before(cycleStart) || !observed.Before(reset) {
			continue
		}
		key := resetRaw
		cycle, ok := byReset[key]
		if !ok {
			cycle = &ManagerCycleHeatmap{ResetAt: reset}
			byReset[key] = cycle
			resetOrder = append(resetOrder, key)
		}
		quarter := int(observed.Sub(cycleStart) * 4 / duration)
		if quarter < 0 || quarter >= len(cycle.Quarters) {
			continue
		}
		if cycle.Quarters[quarter] == nil || used > *cycle.Quarters[quarter] {
			value := used
			cycle.Quarters[quarter] = &value
		}
	}
	if err := rows.Err(); err != nil {
		return result, err
	}

	var coveredPeaks []float64
	for _, key := range resetOrder {
		cycle := *byReset[key]
		cycle.Covered = true
		var peak float64
		for _, sample := range cycle.Quarters {
			if sample == nil {
				cycle.Covered = false
				continue
			}
			if cycle.Peak == nil || *sample > peak {
				peak = *sample
				cycle.Peak = &peak
			}
		}
		if cycle.Covered && cycle.Peak != nil {
			result.CoveredCycles++
			coveredPeaks = append(coveredPeaks, *cycle.Peak)
		}
		result.Cycles = append(result.Cycles, cycle)
	}
	if result.CoveredCycles > 0 {
		var sum float64
		for _, peak := range coveredPeaks {
			sum += peak
		}
		mean := sum / float64(result.CoveredCycles)
		result.MeanPeak = &mean
		result.IdleSignal = result.CoveredCycles >= 5 && mean < 30
	}
	return result, nil
}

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
		SELECT MAX(used) AS peak FROM (
		SELECT reset_at, observed_at, MAX(used_percent) AS used FROM capacity_pace_samples
		WHERE provider=? AND account_scope=? AND quota_group=? AND window_kind=?
		  AND observed_at>=? AND observed_at<? AND reset_at<=? AND reset_at>observed_at
		  AND used_percent BETWEEN 0 AND 100
		GROUP BY reset_at, observed_at
		)
		GROUP BY reset_at HAVING COUNT(*)>=2
	)`, o.Provider, o.AccountScope, o.QuotaGroup, o.WindowKind,
		formatStoreTime(since), formatStoreTime(now), formatStoreTime(now)).Scan(&mean, &count)
	return mean, count, err
}
