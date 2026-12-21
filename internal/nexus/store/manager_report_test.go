package store

import (
	"context"
	"testing"
	"time"
)

func TestManagerReportWindowsSeparatesDimensionsAndDeduplicatesAliases(t *testing.T) {
	s := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Hour)
	reset := now.Add(-time.Hour)
	add := func(profile, scope, kind string, observed time.Time, used float64) {
		t.Helper()
		if err := s.RecordCapacityPaceSample(CapacityPaceSample{
			Provider: "codex", Profile: profile, AccountScope: scope, QuotaGroup: "g",
			WindowKind: kind, ResetAt: reset, ObservedAt: observed, UsedPercent: used, Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{"a", "alias"} {
		add(p, "codex/id/1", "5h", reset.Add(-40*time.Minute), 30)
		add(p, "codex/id/1", "5h", reset.Add(-20*time.Minute), 100)
	}
	add("a", "codex/id/2", "5h", reset.Add(-30*time.Minute), 99)
	add("a", "codex/id/1", "weekly", reset.Add(-30*time.Minute), 99)
	got, err := s.ManagerReportWindows(context.Background(), "codex", "codex/id/1", now.Add(-24*time.Hour), now)
	if err != nil || len(got) != 1 || got[0].Cycles != 1 || got[0].Samples != 2 || got[0].Exhausted != 1 || got[0].MeanPeak != nil || got[0].Coverage.CoveredCycles != 0 || len(got[0].Coverage.Cycles) != 1 {
		t.Fatalf("unexpected report: %+v %v", got, err)
	}
	mean, cycles, err := s.ManagerObservedPeak(context.Background(), ObservationRecord{
		Provider: "codex", Profile: "alias", AccountScope: "codex/id/1", QuotaGroup: "g", WindowKind: "5h",
	}, now.Add(-24*time.Hour), now)
	if err != nil || mean == nil || *mean != 100 || cycles != got[0].Cycles {
		t.Fatalf("raw inventory peak changed: %v %d %v", mean, cycles, err)
	}
	got, err = s.ManagerReportWindows(context.Background(), "codex", "codex/id/1", reset.Add(-25*time.Minute), now)
	if err != nil || len(got) != 0 {
		t.Fatalf("assignment boundary: %+v %v", got, err)
	}
}

func TestManagerReportMeanUsesOnlyFullyCoveredCycles(t *testing.T) {
	s := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Hour)
	reset := now.Add(-7 * time.Hour)
	cycleStart := reset.Add(-5 * time.Hour)
	for quarter, used := range []float64{20, 35, 55, 70} {
		if err := s.RecordCapacityPaceSample(CapacityPaceSample{
			Provider: "codex", Profile: "synthetic", AccountScope: "codex/full/1",
			QuotaGroup: "primary", WindowKind: "5h", ResetAt: reset,
			ObservedAt:  cycleStart.Add(time.Duration(quarter)*75*time.Minute + 10*time.Minute),
			UsedPercent: used, Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.ManagerReportWindows(context.Background(), "codex", "codex/full/1", now.Add(-24*time.Hour), now)
	if err != nil || len(got) != 1 || got[0].Coverage.CoveredCycles != 1 || got[0].MeanPeak == nil || *got[0].MeanPeak != 70 {
		t.Fatalf("complete cycle must supply the report mean: %+v %v", got, err)
	}
}

func TestManagerCycleCoverage(t *testing.T) {
	s := openTestStore(t)
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	const window = 5 * time.Hour

	add := func(scope string, reset, observed time.Time, used float64) {
		t.Helper()
		if err := s.RecordCapacityPaceSample(CapacityPaceSample{
			Provider: "codex", Profile: "synthetic", AccountScope: scope,
			QuotaGroup: "primary", WindowKind: "5h", ResetAt: reset,
			ObservedAt: observed, UsedPercent: used, Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}
	addCycle := func(scope string, reset time.Time, peak float64, missingQuarter int) {
		t.Helper()
		cycleStart := reset.Add(-window)
		for quarter := 0; quarter < 4; quarter++ {
			if quarter == missingQuarter {
				continue
			}
			observed := cycleStart.Add(time.Duration(quarter)*window/4 + window/8)
			add(scope, reset, observed, peak)
		}
	}

	// Four complete, low-use cycles do not satisfy the five-cycle threshold.
	for cycle := 0; cycle < 4; cycle++ {
		reset := now.Add(-time.Duration(cycle+1) * 8 * time.Hour)
		addCycle("codex/four/1", reset, 29, -1)
	}
	four, err := s.ManagerCycleCoverage(context.Background(), "codex", "codex/four/1", "primary", "5h", now.Add(-7*24*time.Hour), now)
	if err != nil || four.CoveredCycles != 4 || four.IdleSignal {
		t.Fatalf("four cycles must not signal idleness: %+v %v", four, err)
	}

	// Five well-covered cycles at exactly 30% are at the boundary, not idle.
	for cycle := 0; cycle < 5; cycle++ {
		reset := now.Add(-time.Duration(cycle+1) * 8 * time.Hour)
		addCycle("codex/exact/1", reset, 30, -1)
	}
	exact, err := s.ManagerCycleCoverage(context.Background(), "codex", "codex/exact/1", "primary", "5h", now.Add(-7*24*time.Hour), now)
	if err != nil || exact.CoveredCycles != 5 || exact.IdleSignal {
		t.Fatalf("exactly 30%% must not signal idleness: %+v %v", exact, err)
	}

	// A partial fifth cycle and samples assigned to different reset instants
	// cannot be joined to manufacture quarterly coverage.
	for cycle := 0; cycle < 4; cycle++ {
		reset := now.Add(-time.Duration(cycle+1) * 8 * time.Hour)
		addCycle("codex/incomplete/1", reset, 29, -1)
	}
	reset := now.Add(-48 * time.Hour)
	addCycle("codex/incomplete/1", reset, 29, 3)
	cycleStart := reset.Add(-window)
	for quarter := 0; quarter < 4; quarter++ {
		shiftedReset := reset
		if quarter >= 2 {
			shiftedReset = reset.Add(time.Minute)
		}
		observed := cycleStart.Add(time.Duration(quarter)*window/4 + window/8)
		add("codex/split-reset/1", shiftedReset, observed, 29)
	}
	incomplete, err := s.ManagerCycleCoverage(context.Background(), "codex", "codex/incomplete/1", "primary", "5h", now.Add(-7*24*time.Hour), now)
	if err != nil || incomplete.CoveredCycles != 4 || incomplete.IdleSignal || incomplete.Cycles[4].Covered {
		t.Fatalf("incomplete fifth cycle must remain visible without coverage: %+v %v", incomplete, err)
	}
	split, err := s.ManagerCycleCoverage(context.Background(), "codex", "codex/split-reset/1", "primary", "5h", now.Add(-7*24*time.Hour), now)
	if err != nil || split.CoveredCycles != 0 || split.IdleSignal {
		t.Fatalf("samples from changed resets must not form one cycle: %+v %v", split, err)
	}

	// Five complete cycles below the strict 30% threshold signal idleness.
	for cycle := 0; cycle < 5; cycle++ {
		reset := now.Add(-time.Duration(cycle+1) * 8 * time.Hour)
		addCycle("codex/idle/1", reset, 29, -1)
	}
	idle, err := s.ManagerCycleCoverage(context.Background(), "codex", "codex/idle/1", "primary", "5h", now.Add(-7*24*time.Hour), now)
	if err != nil || idle.CoveredCycles != 5 || !idle.IdleSignal || idle.MeanPeak == nil || *idle.MeanPeak != 29 {
		t.Fatalf("five complete cycles below 30%% must signal idleness: %+v %v", idle, err)
	}

	// A measured zero remains a number; no observations remain absent.
	zeroReset := now.Add(-8 * time.Hour)
	addCycle("codex/zero/1", zeroReset, 0, -1)
	zero, err := s.ManagerCycleCoverage(context.Background(), "codex", "codex/zero/1", "primary", "5h", now.Add(-7*24*time.Hour), now)
	missing, missingErr := s.ManagerCycleCoverage(context.Background(), "codex", "codex/missing/1", "primary", "5h", now.Add(-7*24*time.Hour), now)
	if err != nil || missingErr != nil || zero.MeanPeak == nil || *zero.MeanPeak != 0 || missing.MeanPeak != nil || zero.Cycles[0].Quarters[0] == nil || *zero.Cycles[0].Quarters[0] != 0 {
		t.Fatalf("zero and missing evidence must differ: zero=%+v missing=%+v errors=%v/%v", zero, missing, err, missingErr)
	}
}
