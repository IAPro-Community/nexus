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
	if err != nil || len(got) != 1 || got[0].Cycles != 1 || got[0].Samples != 2 || got[0].Exhausted != 1 || got[0].MeanPeak != 100 {
		t.Fatalf("unexpected report: %+v %v", got, err)
	}
	got, err = s.ManagerReportWindows(context.Background(), "codex", "codex/id/1", reset.Add(-25*time.Minute), now)
	if err != nil || len(got) != 0 {
		t.Fatalf("assignment boundary: %+v %v", got, err)
	}
}
