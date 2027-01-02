package nexus

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func paceSample(profile string, at, reset time.Time, used float64) store.CapacityPaceSample {
	return store.CapacityPaceSample{Provider: "claude", Profile: profile, AccountScope: profile, WindowKind: "weekly",
		ObservedAt: at, ResetAt: reset, UsedPercent: used, Source: "OFFICIAL_API"}
}

func TestFleetUsageAddsAccountsAndForgetsFinishedCycles(t *testing.T) {
	start := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	samples := []store.CapacityPaceSample{
		paceSample("a", start, start.Add(2*day), 90),
		paceSample("b", start.Add(day), start.Add(5*day), 80),   // both cycles open: 1.7 accounts
		paceSample("b", start.Add(3*day), start.Add(5*day), 95), // the cycle of "a" ended
	}
	fleet := fleetUsage(usageSeries(samples))
	if len(fleet) != 1 || fleet[0].Accounts != 2 || fleet[0].ObservedDays != 3 {
		t.Fatalf("%+v", fleet)
	}
	if got := fleet[0].PeakAccounts; got < 1.699 || got > 1.701 || !fleet[0].PeakAt.Equal(start.Add(day)) {
		t.Fatalf("peak=%v at %v", got, fleet[0].PeakAt)
	}
	if fleet[0].Recommended != nil {
		t.Fatal("advice without a full week of history")
	}
	for i := range 7 {
		samples = append(samples, paceSample("b", start.Add(time.Duration(6+i)*day), start.Add(12*day), 10))
	}
	if fleet = fleetUsage(usageSeries(samples)); fleet[0].Recommended == nil || *fleet[0].Recommended != 2 {
		t.Fatalf("%+v", fleet[0])
	}
}

func TestReadManagerUsageKeepsPeaksAndHidesProjects(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	now := time.Now()
	empty, err := ReadManagerUsage(t.Context(), st, 30, true, now)
	if err != nil || empty.HistorySince != nil || empty.Series == nil || empty.Tokens == nil || empty.Fleet == nil || !empty.TokensOn {
		t.Fatalf("empty history: %+v %v", empty, err)
	}
	// 90 days in 400 points is one point every 5.4 h: many readings share one.
	for i := range 40 {
		used := 20.0
		if i == 17 {
			used = 88
		}
		s := paceSample("a", now.Add(-time.Duration(40-i)*10*time.Minute), now.Add(time.Hour), used)
		if err := st.RecordCapacityPaceSample(s); err != nil {
			t.Fatal(err)
		}
	}
	event := store.LocalUsageEvent{EventHash: "e", Model: "m", Project: "secret-project", InputTokens: 5, ObservedAt: now.Add(-time.Hour)}
	if err := st.SaveLocalUsage(t.Context(), "claude", "f", store.LocalUsageCursor{}, []store.LocalUsageEvent{event}); err != nil {
		t.Fatal(err)
	}
	usage, err := ReadManagerUsage(t.Context(), st, 90, false, now)
	if err != nil || len(usage.Series) != 1 || usage.HistorySince == nil {
		t.Fatalf("%+v %v", usage, err)
	}
	peak := 0.0
	for _, p := range usage.Series[0].Points {
		peak = max(peak, p.Used)
	}
	if n := len(usage.Series[0].Points); peak != 88 || n > 4 {
		t.Fatalf("peak=%v points=%d", peak, n)
	}
	if len(usage.Tokens) != 1 || usage.Tokens[0].Project != "" || usage.Tokens[0].InputTokens != 5 {
		t.Fatalf("tokens=%+v", usage.Tokens)
	}
}
