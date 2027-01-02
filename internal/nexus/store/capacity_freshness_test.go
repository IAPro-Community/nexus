package store

import (
	"testing"
	"time"
)

func TestCapacityObservationExpiry(t *testing.T) {
	now := time.Date(2026, 12, 17, 16, 0, 0, 0, time.UTC)
	reset := now.Add(2 * time.Minute)
	providerExpiry := now.Add(time.Hour)
	expiry := CapacityObservationExpiry(now, &providerExpiry, &reset)
	if !expiry.Equal(reset) {
		t.Fatalf("must expire at reset, got %v", expiry)
	}
	o := ObservationRecord{FetchedAt: now, ExpiresAt: expiry}
	if !o.FreshAt(now) || o.FreshAt(reset) || o.FreshAt(now.Add(-time.Second)) {
		t.Fatal("reset boundary or future observation incorrectly treated as fresh")
	}
	legacy := ObservationRecord{FetchedAt: now}
	if legacy.FreshAt(now.Add(10*time.Minute)) || !legacy.FreshAt(now.Add(9*time.Minute)) {
		t.Fatal("legacy observation must have a bounded lifetime")
	}
	if (ObservationRecord{}).FreshAt(now) {
		t.Fatal("missing timestamp must be unknown")
	}
}
