package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestRemoteResumeGrantsLifecycle(t *testing.T) {
	st, err := Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()

	const now = int64(1_800_000_000)
	err = st.CreateRemoteResumeGrant(ctx, RemoteResumeGrant{
		GrantID:     "rg-1",
		TokenHash:   "hash-old",
		Host:        "nexus.example.com",
		Role:        "controller",
		DeviceID:    "dev-1",
		DeviceLabel: "Phone",
		DeviceKind:  "mobile",
		CreatedAt:   now,
		LastUsedAt:  now,
		ExpiresAt:   now + 3600,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Wrong host must fail.
	if _, err := st.ConsumeAndRotateRemoteResumeGrant(ctx, "hash-old", "hash-new", "evil.example.com", now+10, now+7200); !errors.Is(err, ErrRemoteResumeGrantInvalid) {
		t.Fatalf("expected invalid for wrong host, got %v", err)
	}

	// Valid rotate succeeds and returns original role/device.
	got, err := st.ConsumeAndRotateRemoteResumeGrant(ctx, "hash-old", "hash-new", "nexus.example.com", now+10, now+7200)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if got.DeviceID != "dev-1" || got.Role != "controller" || got.TokenHash != "hash-new" {
		t.Fatalf("unexpected rotated grant: %+v", got)
	}

	// Replay of old hash must fail.
	if _, err := st.ConsumeAndRotateRemoteResumeGrant(ctx, "hash-old", "hash-new2", "nexus.example.com", now+20, now+7200); !errors.Is(err, ErrRemoteResumeGrantInvalid) {
		t.Fatalf("expected invalid on replay, got %v", err)
	}

	// Revoke invalidates current hash.
	if err := st.RevokeRemoteResumeGrantsByDevice(ctx, "dev-1", now+30); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := st.ConsumeAndRotateRemoteResumeGrant(ctx, "hash-new", "hash-after", "nexus.example.com", now+40, now+7200); !errors.Is(err, ErrRemoteResumeGrantInvalid) {
		t.Fatalf("expected invalid after revoke, got %v", err)
	}
}
