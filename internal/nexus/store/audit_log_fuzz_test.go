package store

import (
	"strings"
	"testing"
	"time"
)

// auditEntryHash is the tamper-evidence primitive. The same logical entry must
// always hash the same, and any field change must change the hash. Newlines are
// the canonical field separator, so a value carrying one must not collide with
// two separate fields.
func FuzzAuditEntryHashStability(f *testing.F) {
	base := AuditEntry{
		Sequence:   1,
		RecordedAt: time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC),
		Actor:      "kiver",
		Action:     "budget.set",
		Subject:    "pessoa/ana",
		Decision:   "approved",
		Reason:     "synthetic",
	}
	f.Add("kiver", "budget.set", "pessoa/ana", "approved", "synthetic")
	f.Add("", "", "", "", "")
	f.Add("a\nb", "c\nd", "e\nf", "g\nh", "i\nj")
	f.Add(strings.Repeat("x", 200), "y", "z", "d", "r")

	f.Fuzz(func(t *testing.T, actor, action, subject, decision, reason string) {
		entry := base
		entry.Actor, entry.Action, entry.Subject = actor, action, subject
		entry.Decision, entry.Reason = decision, reason

		first := auditEntryHash(entry)
		if len(first) != 64 {
			t.Fatalf("hash length %d, want 64", len(first))
		}
		if second := auditEntryHash(entry); second != first {
			t.Fatalf("hash is not deterministic: %s vs %s", first, second)
		}
		swapped := base
		swapped.Actor = actor + "\n" + action
		swapped.Action = subject
		swapped.Subject = decision
		swapped.Decision = reason
		swapped.Reason = ""
		if swapped.Actor != entry.Actor || swapped.Action != entry.Action ||
			swapped.Subject != entry.Subject || swapped.Decision != entry.Decision {
			if auditEntryHash(swapped) == first {
				t.Fatalf("different entries share a hash: %+v vs %+v", entry, swapped)
			}
		}
	})
}
