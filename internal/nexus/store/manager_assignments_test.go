package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestManagerAssignmentCASAndIdentityIsolation(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	a := ManagerAssignment{ScopeKey: "codex/opaque/1", Ownership: "company", AssignedTo: " Dev A ", Team: "Engineering"}
	first, err := s.PutManagerAssignment(ctx, a, time.Now())
	if err != nil || first.Revision != 1 || first.AssignedTo != "Dev A" {
		t.Fatalf("insert: %+v %v", first, err)
	}
	if _, err := s.PutManagerAssignment(ctx, a, time.Now()); !errors.Is(err, ErrManagerAssignmentConflict) {
		t.Fatalf("stale insert: %v", err)
	}
	first.AssignedTo = ""
	next, err := s.PutManagerAssignment(ctx, first, time.Now())
	if err != nil || next.Revision != 2 || next.AssignedTo != "" {
		t.Fatalf("unassign: %+v %v", next, err)
	}
	a.ScopeKey = "codex/opaque/2"
	a.Ownership = "personal"
	if _, err := s.PutManagerAssignment(ctx, a, time.Now()); err != nil {
		t.Fatal(err)
	}
	rows, err := s.ListManagerAssignments(ctx)
	if err != nil || len(rows) != 2 || rows[0].AssignedTo != "" || rows[1].AssignedTo != "Dev A" {
		t.Fatalf("identity separation: %+v %v", rows, err)
	}
	a.ScopeKey = "codex/invalid/1"
	a.Ownership = "invalid"
	if _, err := s.PutManagerAssignment(ctx, a, time.Now()); !errors.Is(err, ErrInvalidManagerAssignment) {
		t.Fatalf("invalid ownership: %v", err)
	}
}

func TestManagerTargetPreservesAssignmentBoundary(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	target := 80
	a, err := s.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey: "codex/opaque/1", Ownership: "company", AssignedTo: "Dev", TargetPercent: &target,
	}, now)
	if err != nil || a.AssignedAt != formatStoreTime(now) {
		t.Fatalf("initial assignment: %+v %v", a, err)
	}
	target = 90
	a.TargetPercent = &target
	a, err = s.PutManagerAssignment(ctx, a, now.Add(time.Hour))
	if err != nil || a.AssignedAt != formatStoreTime(now) {
		t.Fatalf("target edit reset allocation: %+v %v", a, err)
	}
	a.AssignedTo = "Other"
	a, err = s.PutManagerAssignment(ctx, a, now.Add(2*time.Hour))
	if err != nil || a.AssignedAt != formatStoreTime(now.Add(2*time.Hour)) {
		t.Fatalf("reallocation did not reset boundary: %+v %v", a, err)
	}
	target = 101
	if _, err := s.PutManagerAssignment(ctx, a, now); !errors.Is(err, ErrInvalidManagerAssignment) {
		t.Fatalf("invalid target accepted: %v", err)
	}
}

func TestManagerSubscriptionPreserveClearAndCurrency(t *testing.T) {
	s := openTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC()
	amount := int64(11000)
	a, err := s.PutManagerAssignment(ctx, ManagerAssignment{
		ScopeKey: "claude/opaque/1", Ownership: "company",
		Subscription: &ManagerSubscription{MonthlyCostMinor: &amount, Currency: "BRL", RenewalDate: "2027-01-17"},
	}, now)
	if err != nil || a.Subscription == nil || a.Subscription.MonthlyCostMinor == nil || *a.Subscription.MonthlyCostMinor != amount {
		t.Fatalf("save: %+v %v", a, err)
	}
	a.Subscription = nil
	a.AssignedTo = "Dev"
	a, err = s.PutManagerAssignment(ctx, a, now.Add(time.Hour))
	if err != nil || a.Subscription == nil || a.Subscription.Currency != "BRL" {
		t.Fatalf("preserve: %+v %v", a, err)
	}
	a.Subscription = &ManagerSubscription{MonthlyCostMinor: &amount, Currency: "JPY"}
	if _, err := s.PutManagerAssignment(ctx, a, now); !errors.Is(err, ErrInvalidManagerAssignment) {
		t.Fatalf("invalid currency: %v", err)
	}
	a.Subscription = &ManagerSubscription{}
	a, err = s.PutManagerAssignment(ctx, a, now.Add(2*time.Hour))
	if err != nil || a.Subscription.MonthlyCostMinor != nil || a.Subscription.Currency != "" || a.Subscription.RenewalDate != "" {
		t.Fatalf("clear: %+v %v", a, err)
	}
}
