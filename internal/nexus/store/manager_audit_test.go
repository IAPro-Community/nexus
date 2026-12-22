package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// A manager write and its audit entry must commit together. This test drives
// the real store API and then reads the chain back through the public API.
func TestManagerAssignmentWritesProduceAuditEntries(t *testing.T) {
	st := openTestStore(t)
	ctx := WithAuditActor(context.Background(), "session:abc123 role=manager")
	now := time.Now().UTC()

	saved, err := st.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey:   "codex/acc_synthetic/1",
		Ownership:  "company",
		AssignedTo: "Ana",
		Team:       "Plataforma",
		PlanLabel:  "Pro",
	}, now)
	if err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	if saved.Revision != 1 {
		t.Fatalf("revision = %d, want 1", saved.Revision)
	}

	update := saved
	update.Revision = saved.Revision
	update.AssignedTo = "Bia"
	if _, err := st.PutManagerAssignment(ctx, update, now.Add(time.Minute)); err != nil {
		t.Fatalf("update assignment: %v", err)
	}

	entries, err := st.ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected one audit entry per assignment write, got %d", len(entries))
	}
	if entries[0].Actor != "session:abc123 role=manager" {
		t.Fatalf("actor = %q, want the authenticated session", entries[0].Actor)
	}
	if entries[0].Action != "manager.assignment.created" || entries[1].Action != "manager.assignment.updated" {
		t.Fatalf("unexpected actions: %q %q", entries[0].Action, entries[1].Action)
	}
	if entries[0].Subject != "codex/acc_synthetic/1" {
		t.Fatalf("subject = %q, want the allocation scope", entries[0].Subject)
	}
	if report, err := st.VerifyAuditChain(); err != nil || report.Entries != 2 {
		t.Fatalf("chain must verify after manager writes: %+v %v", report, err)
	}
}

// A failed manager write must not leave an audit entry claiming it happened.
func TestRejectedManagerAssignmentLeavesNoAuditEntry(t *testing.T) {
	st := openTestStore(t)
	ctx := WithAuditActor(context.Background(), "session:abc123")

	_, err := st.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey:  "codex/acc_synthetic/1",
		Ownership: "invalid-ownership",
	}, time.Now().UTC())
	if !errors.Is(err, ErrInvalidManagerAssignment) {
		t.Fatalf("expected ErrInvalidManagerAssignment, got %v", err)
	}
	// A CAS conflict must also not append.
	created, err := st.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey:   "codex/acc_synthetic/2",
		Ownership:  "company",
		AssignedTo: "Ana",
	}, time.Now().UTC())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	stale := created
	stale.Revision = created.Revision + 5
	if _, err := st.PutManagerAssignment(ctx, stale, time.Now().UTC()); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}

	entries, err := st.ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("only the successful create may be audited, got %d entries", len(entries))
	}
}

// Manual subscription declaration and linking are manager writes too.
func TestManualSubscriptionWritesProduceAuditEntries(t *testing.T) {
	st := openTestStore(t)
	ctx := WithAuditActor(context.Background(), "session:def456 role=manager")
	now := time.Now().UTC()

	manual, err := st.PutManualSubscription(ctx, ManualSubscription{
		Name:       "Plano time",
		Provider:   "codex",
		Ownership:  "company",
		AssignedTo: "Ana",
		Team:       "Plataforma",
		PlanLabel:  "Pro",
	}, now)
	if err != nil {
		t.Fatalf("create manual subscription: %v", err)
	}
	if _, err := st.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey:  "codex/acc_synthetic/9",
		Ownership: "company",
	}, now); err != nil {
		t.Fatalf("seed assignment: %v", err)
	}
	if err := st.LinkManualSubscription(ctx, manual.ID, manual.Revision, "codex/acc_synthetic/9", 1, now.Add(time.Minute)); err != nil {
		t.Fatalf("link: %v", err)
	}

	actions := []string{}
	entries, err := st.ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	for _, entry := range entries {
		actions = append(actions, entry.Action)
		if entry.Actor != "session:def456 role=manager" {
			t.Fatalf("actor = %q", entry.Actor)
		}
	}
	want := []string{"manager.subscription.created", "manager.assignment.created", "manager.assignment.updated", "manager.subscription.link"}
	if len(actions) != len(want) {
		t.Fatalf("actions = %v, want %v", actions, want)
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("actions = %v, want %v", actions, want)
		}
	}
	if report, err := st.VerifyAuditChain(); err != nil || report.Entries != int64(len(want)) {
		t.Fatalf("chain must verify: %+v %v", report, err)
	}
}
