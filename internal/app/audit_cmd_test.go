package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func auditTestStore(t *testing.T) *store.Store {
	t.Helper()
	nexus.ResetDefaultForTest()
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	t.Cleanup(nexus.ResetDefaultForTest)

	st := nexus.Default().Store()
	if st == nil {
		t.Fatal("missing audit ledger store")
	}
	return st
}

func TestAuditVerifyCmdReportsIntactChain(t *testing.T) {
	st := auditTestStore(t)
	for i := 0; i < 2; i++ {
		if _, err := st.AppendAuditEntry(store.AuditAppendRequest{
			Actor: "kiver", Action: "routing.policy.shadow", Subject: "alocacao/api", Decision: "recommend",
		}); err != nil {
			t.Fatalf("append: %v", err)
		}
	}

	out, err := captureStdout(func() error { return auditVerifyCmd(nil) })
	if err != nil {
		t.Fatalf("verify must pass on an intact chain: %v", err)
	}
	if !strings.Contains(out, "audit chain OK: 2 entries") {
		t.Fatalf("unexpected output: %q", out)
	}
}

func TestAuditVerifyCmdFailsOnBrokenChain(t *testing.T) {
	st := auditTestStore(t)
	if _, err := st.AppendAuditEntry(store.AuditAppendRequest{
		Actor: "kiver", Action: "budget.set", Subject: "pessoa/ana", Decision: "approved",
	}); err != nil {
		t.Fatalf("append: %v", err)
	}
	// Bypass the append API the way a tampering writer would.
	if _, err := st.DB().Exec(`INSERT INTO audit_log(
		sequence, recorded_at, actor, action, subject, decision, reason, previous_hash, entry_hash)
		VALUES(2, '2026-12-21T00:00:00Z', 'atacante', 'budget.set', 'pessoa/ana', 'approved', '', '', ?)`,
		strings.Repeat("a", 64)); err != nil {
		t.Fatalf("forge: %v", err)
	}

	out, err := captureStdout(func() error { return auditVerifyCmd(nil) })
	if !errors.Is(err, store.ErrAuditChainBroken) {
		t.Fatalf("expected ErrAuditChainBroken, got %v", err)
	}
	if !strings.Contains(out, "BROKEN at sequence 2") {
		t.Fatalf("output must name the broken sequence: %q", out)
	}

	jsonOut, jsonErr := captureStdout(func() error { return auditVerifyCmd([]string{"--json"}) })
	if !errors.Is(jsonErr, store.ErrAuditChainBroken) {
		t.Fatalf("json mode must fail too, got %v", jsonErr)
	}
	if !strings.Contains(jsonOut, `"ok": false`) || !strings.Contains(jsonOut, `"broken_sequence": 2`) {
		t.Fatalf("unexpected json output: %q", jsonOut)
	}
}

func TestAuditCmdRejectsUnknownInput(t *testing.T) {
	if err := auditCmd([]string{"append"}); err == nil || !strings.Contains(err.Error(), "unknown audit subcommand") {
		t.Fatalf("expected unknown subcommand error, got %v", err)
	}
	if err := auditVerifyCmd([]string{"--fix"}); err == nil || !strings.Contains(err.Error(), "unknown flag") {
		t.Fatalf("expected unknown flag error, got %v", err)
	}
	if err := auditListCmd([]string{"--limit", "0"}); err == nil || !strings.Contains(err.Error(), "positive integer") {
		t.Fatalf("expected limit validation error, got %v", err)
	}
}
