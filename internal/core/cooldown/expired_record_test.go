package cooldown

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

// expiredTracker returns a tracker that still holds an expired record in
// memory. The durable read is corrupted on purpose so refresh() cannot replace
// the in-memory set: that is the state in which an expired ResetAt used to leak
// to callers that project a non-nil record into the account's CooldownUntil.
func expiredTracker(t *testing.T, record Record) (*Tracker, string) {
	t.Helper()
	stateDir := t.TempDir()
	t.Setenv("AI_CLI_STATE_DIR", stateDir)
	if err := os.WriteFile(filepath.Join(stateDir, "cooldowns.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	tracker := NewTracker()
	tracker.records[recordKeyForRecord(record)] = record
	return tracker, stateDir
}

// TestExpiredScopedRecordReturnsNoRecord: an expired scoped cooldown must not
// expose its ResetAt. Callers project a non-nil record into CooldownUntil, and
// a past deadline there blocks the identity for every pointer-only consumer.
func TestExpiredScopedRecordReturnsNoRecord(t *testing.T) {
	scope := model.AccountScope{ProviderID: "codex", ProfileID: "work", AccountID: "synthetic", IdentityVersion: "1"}
	past := time.Now().Add(-time.Minute)
	tracker, _ := expiredTracker(t, Record{
		ProviderID:    scope.ProviderID,
		ProfileID:     scope.ProfileID,
		AccountScope:  scope,
		RateLimitedAt: past.Add(-time.Minute),
		RetryAfter:    time.Minute,
		ResetAt:       past,
		Reason:        "old",
	})

	limited, record := tracker.IsRateLimitedForScope(scope)
	if limited || record != nil {
		t.Fatalf("expired scoped record must be reported as absent: limited=%t record=%+v", limited, record)
	}
}

// TestExpiredLegacyRecordReturnsNoRecord mirrors the scoped contract for the
// provider/profile key: an expired timer is history, not a live block.
func TestExpiredLegacyRecordReturnsNoRecord(t *testing.T) {
	past := time.Now().Add(-time.Minute)
	tracker, _ := expiredTracker(t, Record{
		ProviderID:    "codex",
		ProfileID:     "work",
		RateLimitedAt: past.Add(-time.Minute),
		RetryAfter:    time.Minute,
		ResetAt:       past,
		Reason:        "old",
	})

	limited, record := tracker.IsRateLimited("codex", "work")
	if limited || record != nil {
		t.Fatalf("expired record must be reported as absent: limited=%t record=%+v", limited, record)
	}
}

// TestListActiveOmitsExpiredRecords: only active timers are blocks; expired
// records stay as history and must not appear in the active list.
func TestListActiveOmitsExpiredRecords(t *testing.T) {
	expired := model.AccountScope{ProviderID: "codex", ProfileID: "expired", AccountID: "synthetic-old", IdentityVersion: "1"}
	active := model.AccountScope{ProviderID: "codex", ProfileID: "active", AccountID: "synthetic-new", IdentityVersion: "1"}
	past := time.Now().Add(-time.Minute)
	tracker, _ := expiredTracker(t, Record{
		ProviderID:    expired.ProviderID,
		ProfileID:     expired.ProfileID,
		AccountScope:  expired,
		RateLimitedAt: past.Add(-time.Minute),
		RetryAfter:    time.Minute,
		ResetAt:       past,
		Reason:        "old",
	})
	tracker.records[recordKeyForRecord(Record{ProviderID: active.ProviderID, ProfileID: active.ProfileID, AccountScope: active})] = Record{
		ProviderID:    active.ProviderID,
		ProfileID:     active.ProfileID,
		AccountScope:  active,
		RateLimitedAt: time.Now(),
		RetryAfter:    time.Hour,
		ResetAt:       time.Now().Add(time.Hour),
		Reason:        "current",
	}

	records := tracker.ListActive()
	if len(records) != 1 {
		t.Fatalf("only the active record must be listed: %+v", records)
	}
	if records[0].ProfileID != "active" || !records[0].ResetAt.After(time.Now()) {
		t.Fatalf("unexpected active record: %+v", records[0])
	}
}
