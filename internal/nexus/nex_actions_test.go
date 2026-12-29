package nexus

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestNexActionServiceAllowlistConfirmationAndReceipts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "receipts.json")
	svc := NewNexActionService(path)
	now := time.Date(2026, 11, 25, 15, 0, 0, 0, time.UTC)

	if len(svc.Catalog()) != 6 {
		t.Fatalf("expected 6 allowlisted actions, got %d", len(svc.Catalog()))
	}
	for _, bad := range []string{"shell", "exec", "push", "deploy", "delete_repo", "paid_fallback"} {
		if _, err := svc.Propose(bad, nil, now); !errors.Is(err, ErrNexActionForbidden) {
			t.Fatalf("%s must be forbidden, got %v", bad, err)
		}
	}
	if _, err := svc.Propose("unknown_thing", nil, now); !errors.Is(err, ErrNexActionUnknown) {
		t.Fatalf("expected unknown, got %v", err)
	}

	calls := 0
	exec := func(spec NexActionSpec, params map[string]string) (string, string) {
		calls++
		return NexActionStatusExecuted, "ok token=sk-proj-1234567890abcdefghijklmnopqrstuvwxyz"
	}
	r, err := svc.Propose("read_hud_summary", map[string]string{"k": "v"}, now)
	if err != nil || r.Status != NexActionStatusProposed {
		t.Fatalf("propose failed: %+v %v", r, err)
	}
	done, err := svc.Confirm(r.ReceiptID, true, exec, now)
	if err != nil || done.Status != NexActionStatusExecuted || calls != 1 {
		t.Fatalf("confirm failed: %+v %v calls=%d", done, err, calls)
	}
	if got := done.Summary; got == "" || nexActionContains(got, "sk-proj-") {
		t.Fatalf("summary must be redacted: %q", got)
	}
	again, _ := svc.Confirm(r.ReceiptID, true, exec, now)
	if calls != 1 || again.Status != NexActionStatusExecuted {
		t.Fatalf("double confirm must not re-execute (calls=%d)", calls)
	}

	d, _ := svc.Propose("ack_capacity_alert", nil, now)
	den, _ := svc.Confirm(d.ReceiptID, false, exec, now)
	if den.Status != NexActionStatusDenied || calls != 1 {
		t.Fatalf("deny must not execute: %+v", den)
	}

	u, _ := svc.Propose("delegate_agent_task", nil, now)
	un, _ := svc.Confirm(u.ReceiptID, true, func(NexActionSpec, map[string]string) (string, string) {
		return NexActionStatusUnavailable, "no Maestro/agent target"
	}, now)
	if un.Status != NexActionStatusUnavailable {
		t.Fatalf("expected UNAVAILABLE, got %+v", un)
	}

	if _, err := svc.Confirm("rcpt-missing", true, exec, now); !errors.Is(err, ErrNexReceiptUnknown) {
		t.Fatalf("expected unknown receipt, got %v", err)
	}

	reloaded := NewNexActionService(path)
	if len(reloaded.Receipts()) != 3 {
		t.Fatalf("expected 3 persisted receipts, got %d", len(reloaded.Receipts()))
	}
}

func nexActionContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestNexActionExpiryAndImmutableTarget(t *testing.T) {
	now := time.Now()
	svc := NewNexActionService(filepath.Join(t.TempDir(), "receipts.json"))
	for _, age := range []time.Duration{time.Minute, 5 * time.Minute} {
		proposal, err := svc.Propose("open_nexus_surface", map[string]string{"target": "agents"}, now)
		if err != nil {
			t.Fatal(err)
		}
		proposal.Params["target"] = "changed"
		svc.Receipts()[0].Params["target"] = "changed"
		called := false
		receipt, err := svc.Confirm(proposal.ReceiptID, true, func(_ NexActionSpec, params map[string]string) (string, string) {
			called = true
			if params["target"] != "agents" {
				t.Fatal(params)
			}
			return NexActionStatusApproved, "accepted"
		}, now.Add(age))
		if err != nil || called != (age < 5*time.Minute) || receipt.Status == NexActionStatusExecuted {
			t.Fatal(receipt, err)
		}
	}
}

func TestNexActionReceiptWriteFailuresPreserveLastRecordedState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "receipts.json")
	svc := NewNexActionService(path)
	now := time.Now().UTC()
	proposal, err := svc.Propose("open_nexus_surface", map[string]string{"target": "agents"}, now)
	if err != nil {
		t.Fatal(err)
	}
	// A regular file cannot be the directory of another receipt file.
	blocked := filepath.Join(path, "blocked")
	svc.filePath = blocked
	if _, err := svc.Propose("read_model_catalog", nil, now); err == nil || len(svc.Receipts()) != 1 {
		t.Fatal("failed proposal leaked into the ledger")
	}
	calls := 0
	exec := func(NexActionSpec, map[string]string) (string, string) {
		calls++
		// Only the post-dispatch write fails.
		svc.filePath = blocked
		return NexActionStatusApproved, "accepted"
	}
	for _, approve := range []bool{false, true} {
		receipt, err := svc.Confirm(proposal.ReceiptID, approve, exec, now)
		if err == nil || receipt.Status != NexActionStatusProposed || calls != 0 {
			t.Fatalf("decision escaped before durable record: %+v, err=%v calls=%d", receipt, err, calls)
		}
		receipt.Params["target"] = "changed"
		if got := svc.Receipts()[0]; got.Status != NexActionStatusProposed || got.Params["target"] != "agents" {
			t.Fatalf("failed decision changed the stored proposal: %+v", got)
		}
	}
	svc.filePath = path
	receipt, err := svc.Confirm(proposal.ReceiptID, true, exec, now)
	if err == nil || receipt.Status != NexActionStatusUnavailable || receipt.CompletedAt != nil || calls != 1 {
		t.Fatalf("failed final write reported completion: %+v, err=%v calls=%d", receipt, err, calls)
	}
	for _, current := range []*NexActionService{svc, NewNexActionService(path)} {
		again, err := current.Confirm(proposal.ReceiptID, true, exec, now)
		if err != nil || again.Status != NexActionStatusUnavailable || again.Summary != "execution outcome unknown" || calls != 1 {
			t.Fatalf("ambiguous dispatch was retried or lost: %+v, err=%v calls=%d", again, err, calls)
		}
	}
}

func TestNexActionCompletionTimeIsImmutable(t *testing.T) {
	svc := NewNexActionService(filepath.Join(t.TempDir(), "receipts.json"))
	now := time.Now().UTC()
	proposal, err := svc.Propose("delegate_agent_task", nil, now)
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := svc.Confirm(proposal.ReceiptID, false, nil, now)
	if err != nil || receipt.CompletedAt == nil {
		t.Fatal(receipt, err)
	}
	*receipt.CompletedAt = time.Time{}
	*svc.Receipts()[0].CompletedAt = time.Time{}
	replay, err := svc.Confirm(proposal.ReceiptID, true, nil, now)
	if err != nil || replay.Status != NexActionStatusDenied || !replay.CompletedAt.Equal(now) {
		t.Fatal(replay, err)
	}
}
