package registry

import (
	"path/filepath"
	"sync"
	"testing"
)

func TestContinuityClaimSerializesAcrossRegistries(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	a, b := NewRegistry(path), NewRegistry(path)
	if err := a.Register(RuntimeSession{RuntimeID: "runtime", ProviderID: "codex", ProfileID: "a", State: StateRunning}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	wins := make(chan string, 2)
	for i, reg := range []*Registry{a, b} {
		wg.Add(1)
		go func(i int, r *Registry) {
			defer wg.Done()
			token := []string{"one", "two"}[i]
			if _, err := r.ClaimContinuity("runtime", token, "QUOTA_EXHAUSTED"); err == nil {
				wins <- token
			}
		}(i, reg)
	}
	wg.Wait()
	close(wins)
	var winner string
	count := 0
	for token := range wins {
		winner = token
		count++
	}
	if count != 1 {
		t.Fatalf("expected one claim, got %d", count)
	}
	if err := b.ReleaseContinuity("runtime", "wrong"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.ClaimContinuity("runtime", "third", "QUOTA_EXHAUSTED"); err == nil {
		t.Fatal("wrong token released the claim")
	}
	if err := a.ReleaseContinuity("runtime", winner); err != nil {
		t.Fatal(err)
	}
	if _, err := b.ClaimContinuity("runtime", "third", "QUOTA_EXHAUSTED"); err != nil {
		t.Fatalf("release did not permit retry: %v", err)
	}
}

// TestContinuityReleaseRequiresOwnerToken pins the token-owner contract of the
// continuity reservation: only the token that acquired it may clear it, and
// claim/release bookkeeping must never mutate the origin runtime identity.
func TestContinuityReleaseRequiresOwnerToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "registry.json")
	a, b := NewRegistry(path), NewRegistry(path)
	if err := a.Register(RuntimeSession{
		RuntimeID:  "runtime",
		ProviderID: "codex",
		ProfileID:  "a",
		State:      StateRunning,
		Labels: map[string]string{
			"role":                  "reviewer",
			"nexus.continuity_hops": "1",
		},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ClaimContinuity("runtime", "owner", "QUOTA_EXHAUSTED"); err != nil {
		t.Fatal(err)
	}
	// A foreign token must not release (or alter) the reservation.
	if err := b.ReleaseContinuity("runtime", "intruder"); err != nil {
		t.Fatal(err)
	}
	session, ok := b.Get("runtime")
	if !ok {
		t.Fatal("runtime disappeared from the registry")
	}
	if session.Labels["nexus.continuity_pending"] != "true" ||
		session.Labels["nexus.continuity_claim"] != "owner" ||
		session.Labels["nexus.continuity_reason"] != "QUOTA_EXHAUSTED" {
		t.Fatalf("foreign token released or altered the reservation: %+v", session.Labels)
	}
	if session.State != StateRunning || session.Labels["role"] != "reviewer" || session.Labels["nexus.continuity_hops"] != "1" {
		t.Fatalf("claim bookkeeping mutated unrelated origin fields: %+v", session)
	}
	if _, err := b.ClaimContinuity("runtime", "second", "QUOTA_EXHAUSTED"); err == nil {
		t.Fatal("a held reservation must block a second actor")
	}
	if err := a.ReleaseContinuity("runtime", "owner"); err != nil {
		t.Fatal(err)
	}
	session, _ = b.Get("runtime")
	if session.Labels["nexus.continuity_pending"] == "true" || session.Labels["nexus.continuity_claim"] != "" {
		t.Fatalf("owner release did not clear the reservation: %+v", session.Labels)
	}
	if session.State != StateRunning || session.Labels["role"] != "reviewer" {
		t.Fatalf("release mutated the origin runtime: %+v", session)
	}
	if _, err := a.ClaimContinuity("runtime", "second", "QUOTA_EXHAUSTED"); err != nil {
		t.Fatalf("owner release must permit a new reservation: %v", err)
	}
}

// TestContinuityClaimRefusalPreservesOrigin: a refused reservation must leave
// the runtime exactly as it was, and a stale pending flag without an owner
// token must fail closed instead of being silently adopted.
func TestContinuityClaimRefusalPreservesOrigin(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	if err := reg.Register(RuntimeSession{
		RuntimeID:  "idle",
		ProviderID: "codex",
		ProfileID:  "a",
		State:      StateStopped,
		Labels:     map[string]string{"role": "watcher"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity("idle", "token", "QUOTA_EXHAUSTED"); err == nil {
		t.Fatal("an inactive runtime must not be reservable")
	}
	session, ok := reg.Get("idle")
	if !ok {
		t.Fatal("runtime disappeared from the registry")
	}
	if len(session.Labels) != 1 || session.Labels["role"] != "watcher" {
		t.Fatalf("refused claim mutated the runtime labels: %+v", session.Labels)
	}
	if _, err := reg.ClaimContinuity("missing", "token", "QUOTA_EXHAUSTED"); err == nil {
		t.Fatal("an unknown runtime must not be reservable")
	}
	// A pending flag without an owner token (written by an older version or a
	// lost full-session write) must fail closed until task 12 recovery exists.
	if err := reg.Register(RuntimeSession{
		RuntimeID:  "stale",
		ProviderID: "codex",
		ProfileID:  "a",
		State:      StateRunning,
		Labels:     map[string]string{"nexus.continuity_pending": "true"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := reg.ClaimContinuity("stale", "token", "QUOTA_EXHAUSTED"); err == nil {
		t.Fatal("a stale pending flag without an owner token must fail closed")
	}
}
