package store

import (
	"errors"
	"strings"
	"testing"
)

func TestAuditChainAppendsAndVerifies(t *testing.T) {
	st := openTestStore(t)

	first, err := st.AppendAuditEntry(AuditAppendRequest{
		Actor:    "kiver",
		Action:   "routing.policy.shadow",
		Subject:  "alocacao/payments",
		Decision: "recommend",
		Reason:   "quota folga 94% na conta B",
	})
	if err != nil {
		t.Fatalf("append first: %v", err)
	}
	if first.Sequence != 1 || first.PreviousHash != "" {
		t.Fatalf("first entry must anchor the chain, got sequence=%d previous=%q", first.Sequence, first.PreviousHash)
	}

	second, err := st.AppendAuditEntry(AuditAppendRequest{
		Actor:    "kiver",
		Action:   "account.switch",
		Subject:  "conta/codex-b",
		Decision: "applied",
	})
	if err != nil {
		t.Fatalf("append second: %v", err)
	}
	if second.Sequence != 2 || second.PreviousHash != first.EntryHash {
		t.Fatalf("second entry must link to the first, got sequence=%d previous=%q want %q",
			second.Sequence, second.PreviousHash, first.EntryHash)
	}

	report, err := st.VerifyAuditChain()
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if report.Entries != 2 || report.HeadHash != second.EntryHash {
		t.Fatalf("unexpected report: %+v", report)
	}

	entries, err := st.ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(entries) != 2 || entries[0].Actor != "kiver" || entries[1].Decision != "applied" {
		t.Fatalf("unexpected entries: %+v", entries)
	}
}

func TestAuditChainDetectsForgedEntry(t *testing.T) {
	st := openTestStore(t)

	if _, err := st.AppendAuditEntry(AuditAppendRequest{Actor: "kiver", Action: "budget.set", Subject: "pessoa/ana", Decision: "approved"}); err != nil {
		t.Fatalf("append: %v", err)
	}
	// A writer with direct database access can still INSERT. The chain must
	// expose it instead of trusting the row.
	if _, err := st.db.Exec(`INSERT INTO audit_log(sequence, recorded_at, actor, action, subject, decision, reason, previous_hash, entry_hash)
		VALUES(2, '2026-12-21T00:00:00Z', 'kiver', 'budget.set', 'pessoa/ana', 'approved', '', '', ?)`,
		strings.Repeat("a", 64)); err != nil {
		t.Fatalf("forge entry: %v", err)
	}

	report, err := st.VerifyAuditChain()
	if !errors.Is(err, ErrAuditChainBroken) {
		t.Fatalf("forged entry must break the chain, got err=%v report=%+v", err, report)
	}
	if report.BrokenSequence != 2 {
		t.Fatalf("expected the break at sequence 2, got %+v", report)
	}
}

func TestAuditLogRefusesUpdateAndDelete(t *testing.T) {
	st := openTestStore(t)

	if _, err := st.AppendAuditEntry(AuditAppendRequest{Actor: "kiver", Action: "capability.grant", Subject: "alocacao/api", Decision: "approved"}); err != nil {
		t.Fatalf("append: %v", err)
	}
	if _, err := st.db.Exec(`UPDATE audit_log SET decision='denied' WHERE sequence=1`); err == nil {
		t.Fatal("updating an audit entry must be refused by the database")
	}
	if _, err := st.db.Exec(`DELETE FROM audit_log WHERE sequence=1`); err == nil {
		t.Fatal("deleting an audit entry must be refused by the database")
	}

	entries, err := st.ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(entries) != 1 || entries[0].Decision != "approved" {
		t.Fatalf("entry changed despite the append-only contract: %+v", entries)
	}
	if _, err := st.VerifyAuditChain(); err != nil {
		t.Fatalf("chain must stay valid: %v", err)
	}
}

func TestAppendAuditEntryRejectsIncompleteDecision(t *testing.T) {
	st := openTestStore(t)

	tests := []struct {
		name    string
		request AuditAppendRequest
	}{
		{name: "missing actor", request: AuditAppendRequest{Action: "budget.set", Subject: "pessoa/ana", Decision: "approved"}},
		{name: "missing action", request: AuditAppendRequest{Actor: "kiver", Subject: "pessoa/ana", Decision: "approved"}},
		{name: "missing subject", request: AuditAppendRequest{Actor: "kiver", Action: "budget.set", Decision: "approved"}},
		{name: "missing decision", request: AuditAppendRequest{Actor: "kiver", Action: "budget.set", Subject: "pessoa/ana"}},
		{name: "blank actor", request: AuditAppendRequest{Actor: "   ", Action: "budget.set", Subject: "pessoa/ana", Decision: "approved"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := st.AppendAuditEntry(test.request); !errors.Is(err, ErrAuditEntryInvalid) {
				t.Fatalf("expected ErrAuditEntryInvalid, got %v", err)
			}
		})
	}

	entries, err := st.ListAuditEntries(0)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("rejected entries must not be persisted, got %+v", entries)
	}
}
