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
