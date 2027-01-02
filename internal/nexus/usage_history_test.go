package nexus

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func historyReading(status model.UsageStatus, at, reset time.Time, used float64) model.UsageSnapshot {
	remaining := 100 - used
	return model.UsageSnapshot{
		ProviderID: "claude", ProfileID: "ia8", Status: status, Source: model.SourceOfficialAPI, FetchedAt: at,
		AccountScope: model.AccountScope{ProviderID: "claude", ProfileID: "ia8", AccountID: "a1", IdentityVersion: "v1"},
		Windows:      []model.UsageWindow{{Kind: "5h", UsedPercent: &used, RemainingPercent: &remaining, ResetTime: &reset}},
	}
}

func TestUsageHistoryRecordsReadingsAndForecasts(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	history := NewUsageHistory(st)
	now := time.Now().UTC()
	reset := now.Add(3 * time.Hour)
	var last model.UsageSnapshot
	for i, used := range []float64{20, 35, 50, 65} {
		at := now.Add(time.Duration(i-3) * 10 * time.Minute)
		// Reset countdowns drift by a minute between readings of one cycle.
		status := model.UsageLive
		if i%2 == 1 {
			status = model.UsageCached
		}
		last = historyReading(status, at, reset.Add(time.Duration(i%2)*time.Minute), used)
		if err := history.record(last, at); err != nil {
			t.Fatal(err)
		}
	}
	samples, err := st.ListCapacityPaceSamples(now.Add(-time.Hour))
	if err != nil || len(samples) != 4 {
		t.Fatalf("samples=%d err=%v", len(samples), err)
	}
	for _, sample := range samples {
		if !sample.ResetAt.Equal(samples[0].ResetAt) {
			t.Fatalf("one cycle was split: %s and %s", samples[0].ResetAt, sample.ResetAt)
		}
	}
	forecast := history.Forecasts(last, now)[quota.ForecastKey("", "5h")]
	if forecast.Status != quota.ForecastExhausts || forecast.ExhaustsAt == nil {
		t.Fatalf("forecast=%+v", forecast)
	}
}

func TestUsageHistoryIgnoresUntrustedReadings(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	history := NewUsageHistory(st)
	now := time.Now().UTC()
	reset := now.Add(time.Hour)
	unknown := historyReading(model.UsageLive, now, reset, 10)
	unknown.AccountScope = model.AccountScope{}
	for _, snap := range []model.UsageSnapshot{
		historyReading(model.UsageEstimated, now, reset, 10),
		historyReading(model.UsageRateLimited, now, reset, 10),
		historyReading(model.UsageCached, now.Add(-time.Hour), reset, 10),
		unknown,
	} {
		if err := history.record(snap, now); err != nil {
			t.Fatal(err)
		}
	}
	if samples, err := st.ListCapacityPaceSamples(now.Add(-24 * time.Hour)); err != nil || len(samples) != 0 {
		t.Fatalf("untrusted readings were stored: %d %v", len(samples), err)
	}
}
