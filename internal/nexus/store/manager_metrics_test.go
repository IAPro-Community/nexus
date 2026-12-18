package store

import (
	"context"
	"math"
	"testing"
	"time"
)

func TestManagerObservedPeakSeparatesCyclesAndAssignments(t *testing.T) {
	s := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Hour)
	since := now.Add(-5 * time.Hour)
	o := ObservationRecord{Provider: "codex", Profile: "p", AccountScope: "codex/a/1", QuotaGroup: "g", WindowKind: "5h"}
	add := func(scope string, reset, observed time.Time, used float64) {
		t.Helper()
		if err := s.RecordCapacityPaceSample(CapacityPaceSample{
			Provider: o.Provider, Profile: o.Profile, AccountScope: scope, QuotaGroup: o.QuotaGroup,
			WindowKind: o.WindowKind, ResetAt: reset, ObservedAt: observed, UsedPercent: used, Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, v := range []struct {
		reset time.Time
		peak  float64
	}{{now.Add(-3 * time.Hour), 40}, {now.Add(-time.Hour), 80}, {now.Add(time.Hour), 100}} {
		add(o.AccountScope, v.reset, v.reset.Add(-40*time.Minute), v.peak/2)
		add(o.AccountScope, v.reset, v.reset.Add(-20*time.Minute), v.peak)
	}
	add("codex/b/1", now.Add(-time.Hour), now.Add(-2*time.Hour), 100)
	add("codex/b/1", now.Add(-time.Hour), now.Add(-90*time.Minute), 100)
	mean, count, err := s.ManagerObservedPeak(context.Background(), o, since, now)
	if err != nil || count != 2 || mean == nil || math.Abs(*mean-60) > 0.01 {
		t.Fatalf("mean=%v count=%d error=%v", mean, count, err)
	}
	mean, count, err = s.ManagerObservedPeak(context.Background(), o, now.Add(-2*time.Hour), now)
	if err != nil || count != 1 || mean == nil || *mean != 80 {
		t.Fatalf("assignment boundary: mean=%v count=%d error=%v", mean, count, err)
	}
}
