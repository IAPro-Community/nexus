package store

import (
	"testing"
	"time"
)

func TestCapacityPaceSamplesScopedBoundedAndPrunable(t *testing.T) {
	s := openTestStore(t)
	now := time.Date(2026, 10, 14, 15, 2, 0, 0, time.UTC)
	reset := now.Add(2 * time.Hour)
	base := CapacityPaceSample{
		Provider: "codex", Profile: "main", AccountScope: "verified-1",
		WindowKind: "5h", ResetAt: reset, ObservedAt: now, UsedPercent: 30,
		Source: "OFFICIAL_API",
	}
	if err := s.RecordCapacityPaceSample(base); err != nil {
		t.Fatal(err)
	}
	base.ObservedAt = now.Add(time.Minute)
	base.UsedPercent = 33
	if err := s.RecordCapacityPaceSample(base); err != nil {
		t.Fatal(err)
	}
	base.AccountScope = "verified-2"
	if err := s.RecordCapacityPaceSample(base); err != nil {
		t.Fatal(err)
	}
	base.AccountScope = "verified-1"
	base.ResetAt = reset.Add(5 * time.Hour)
	if err := s.RecordCapacityPaceSample(base); err != nil {
		t.Fatal(err)
	}
	base.AccountScope = "" // never store anonymous data
	if err := s.RecordCapacityPaceSample(base); err != nil {
		t.Fatal(err)
	}
	records, err := s.ListCapacityPaceSamples(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 {
		t.Fatalf("want 3 isolated samples, got %d: %+v", len(records), records)
	}
	found := 0
	for _, record := range records {
		if record.AccountScope == "verified-1" && record.ResetAt.Equal(reset) {
			found++
			if record.UsedPercent != 33 {
				t.Fatalf("5-minute bucket not updated: %+v", record)
			}
		}
	}
	if found != 1 {
		t.Fatalf("want one current scope/cycle sample, got %d", found)
	}
	if _, err := s.PruneCapacityPaceSamples(now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	records, err = s.ListCapacityPaceSamples(now.Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("prune should delete historical samples, got %d", len(records))
	}
}

func TestCapacityPaceHistoryIsQueriedByVerifiedAccountAndWindow(t *testing.T) {
	s := openTestStore(t)
	now := time.Now().UTC().Truncate(time.Minute)
	reset := now.Add(4 * time.Hour)
	for _, account := range []string{"codex/account-a/v1", "codex/account-b/v1"} {
		for _, group := range []string{"default", "special"} {
			for i := 0; i < 3; i++ {
				record := CapacityPaceSample{
					Provider: "codex", Profile: "work", AccountScope: account,
					QuotaGroup: group, WindowKind: "5h", ResetAt: reset,
					ObservedAt:  now.Add(-time.Duration(20-i*5) * time.Minute),
					UsedPercent: float64(20 + i*10), Source: "OFFICIAL_API",
				}
				if err := s.RecordCapacityPaceSample(record); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	selected := ObservationRecord{
		Provider: "codex", Profile: "work", AccountScope: "codex/account-b/v1",
		QuotaGroup: "special", WindowKind: "5h",
	}
	results, err := s.ListCapacityPaceSamplesForResource(selected, now.Add(-24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 3 {
		t.Fatalf("want 3 exact-resource samples, got %d", len(results))
	}
	for _, result := range results {
		if result.AccountScope != selected.AccountScope || result.QuotaGroup != selected.QuotaGroup ||
			result.WindowKind != selected.WindowKind || result.Provider != selected.Provider ||
			result.Profile != selected.Profile {
			t.Fatalf("foreign account or window data leaked into projection: %+v", result)
		}
	}
	selected.AccountScope = ""
	empty, err := s.ListCapacityPaceSamplesForResource(selected, now.Add(-24*time.Hour))
	if err != nil || len(empty) != 0 {
		t.Fatalf("unverified identity must not fetch history: %+v %v", empty, err)
	}
}

func TestCapacityPaceRetentionKeepsNinetyDaysAndPrunesOlderSamples(t *testing.T) {
	s := openTestStore(t)
	now := time.Date(2026, 12, 22, 15, 0, 0, 0, time.UTC)
	scopes := []string{"codex/history/a", "codex/history/b", "codex/history/c"}
	for index, ageDays := range []int{91, 90, 89} {
		observed := now.Add(-time.Duration(ageDays) * 24 * time.Hour)
		if err := s.RecordCapacityPaceSample(CapacityPaceSample{
			Provider: "codex", Profile: "history", AccountScope: scopes[index],
			QuotaGroup: "primary", WindowKind: "5h", ResetAt: observed.Add(5 * time.Hour),
			ObservedAt: observed, UsedPercent: float64(40 + index), Source: "OFFICIAL_API",
		}); err != nil {
			t.Fatal(err)
		}
	}

	removed, err := s.PruneCapacityPaceSamples(now.Add(-90 * 24 * time.Hour))
	if err != nil || removed != 1 {
		t.Fatalf("pruned samples = %d, error = %v; want only the sample older than 90 days", removed, err)
	}
	retained, err := s.ListCapacityPaceSamples(now.Add(-90 * 24 * time.Hour))
	if err != nil || len(retained) != 2 {
		t.Fatalf("retained 90-day history = %d, error = %v; want 2 samples", len(retained), err)
	}
}
