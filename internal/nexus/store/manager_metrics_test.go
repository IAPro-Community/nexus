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

// Two alias profiles of one verified account record the same quota samples:
// every (reset, bucket) pair must stay a single sample, never two charges.
func TestManagerObservedPeakCollapsesAliasSamplesPerBucket(t *testing.T) {
	s := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Hour)
	since := now.Add(-6 * time.Hour)
	o := ObservationRecord{Provider: "codex", Profile: "p", AccountScope: "codex/a/1", QuotaGroup: "g", WindowKind: "5h"}
	add := func(profile string, reset, observed time.Time, used float64) {
		t.Helper()
		if err := s.RecordCapacityPaceSample(CapacityPaceSample{
			Provider: o.Provider, Profile: profile, AccountScope: o.AccountScope, QuotaGroup: o.QuotaGroup,
			WindowKind: o.WindowKind, ResetAt: reset, ObservedAt: observed, UsedPercent: used, Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}
	reset := now.Add(-time.Hour)
	// One bucket duplicated across two aliases is still one sample: a cycle
	// with a single distinct bucket never qualifies.
	add("p", reset, reset.Add(-45*time.Minute), 50)
	add("alias", reset, reset.Add(-44*time.Minute), 55)
	mean, count, err := s.ManagerObservedPeak(context.Background(), o, since, now)
	if err != nil || count != 0 || mean != nil {
		t.Fatalf("single duplicated bucket: mean=%v count=%d err=%v", mean, count, err)
	}
	// A second distinct bucket in the same cycle counts once, keeping the
	// conservative maximum per bucket instead of summing aliases.
	add("alias", reset, reset.Add(-20*time.Minute), 80)
	mean, count, err = s.ManagerObservedPeak(context.Background(), o, since, now)
	if err != nil || count != 1 || mean == nil || *mean != 80 {
		t.Fatalf("alias merge: mean=%v count=%d err=%v", mean, count, err)
	}
}

// Complementary windows of the same dimension and cycle read from aliases
// keep one heatmap cell per bucket with the conservative maximum.
func TestManagerCycleCoverageMergesAliasBuckets(t *testing.T) {
	s := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Hour)
	since := now.Add(-6 * time.Hour)
	reset := now
	cycleStart := reset.Add(-5 * time.Hour)
	add := func(profile string, offset time.Duration, used float64) {
		t.Helper()
		if err := s.RecordCapacityPaceSample(CapacityPaceSample{
			Provider: "codex", Profile: profile, AccountScope: "codex/a/1", QuotaGroup: "g",
			WindowKind: "5h", ResetAt: reset, ObservedAt: cycleStart.Add(offset),
			UsedPercent: used, Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, quarter := range []struct {
		offset time.Duration
		p, a   float64
	}{
		{30 * time.Minute, 20, 25},
		{90 * time.Minute, 40, 45},
		{150 * time.Minute, 60, 65},
		{240 * time.Minute, 75, 85},
	} {
		add("p", quarter.offset, quarter.p)
		add("alias", quarter.offset, quarter.a)
	}
	summary, err := s.ManagerCycleCoverage(context.Background(), "codex", "codex/a/1", "g", "5h", since, now)
	if err != nil {
		t.Fatal(err)
	}
	if summary.CoveredCycles != 1 || len(summary.Cycles) != 1 || !summary.Cycles[0].Covered {
		t.Fatalf("coverage: %+v", summary)
	}
	if summary.MeanPeak == nil || *summary.MeanPeak != 85 || summary.Cycles[0].Peak == nil || *summary.Cycles[0].Peak != 85 {
		t.Fatalf("peak: %+v", summary)
	}
	for i, want := range []float64{25, 45, 65, 85} {
		if summary.Cycles[0].Quarters[i] == nil || *summary.Cycles[0].Quarters[i] != want {
			t.Fatalf("quarter %d: %+v", i, summary.Cycles[0].Quarters[i])
		}
	}
}
