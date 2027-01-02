package store

import "time"

// CapacityObservationExpiry bounds the validity of a measurement independently
// of the provider's reset timestamp. Reaching reset never implies replenishment.
func CapacityObservationExpiry(fetched time.Time, snapshotExpiry, reset *time.Time) time.Time {
	if fetched.IsZero() {
		return time.Time{}
	}
	expiry := fetched.Add(10 * time.Minute)
	for _, candidate := range []*time.Time{snapshotExpiry, reset} {
		if candidate != nil && !candidate.IsZero() && candidate.Before(expiry) {
			expiry = *candidate
		}
	}
	return expiry
}

// FreshAt also bounds legacy rows that did not persist an expiry.
func (o ObservationRecord) FreshAt(now time.Time) bool {
	if now.IsZero() || o.FetchedAt.IsZero() || o.FetchedAt.After(now) {
		return false
	}
	return now.Before(CapacityObservationExpiry(o.FetchedAt, &o.ExpiresAt, nil))
}
