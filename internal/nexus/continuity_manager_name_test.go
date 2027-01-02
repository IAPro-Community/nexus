package nexus

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestFormatAccountWithManagerName(t *testing.T) {
	if got := formatAccountWithManagerName("claude", "work", "Ana Silva"); got != "claude:work (Ana Silva)" {
		t.Fatalf("got %q, want claude:work (Ana Silva)", got)
	}
	if got := formatAccountWithManagerName("claude", "work", "   "); got != "claude:work" {
		t.Fatalf("got %q, want claude:work", got)
	}
}

func TestAuditContinuitySwitchIncludesManagerAccountNames(t *testing.T) {
	n := openTestNexus(t)
	st, err := n.OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	srcScope := model.AccountScope{ProviderID: "codex", ProfileID: "p1", AccountID: "acc-src", IdentityVersion: "v1"}
	dstScope := model.AccountScope{ProviderID: "codex", ProfileID: "p2", AccountID: "acc-dst", IdentityVersion: "v1"}
	if _, err := st.PutManagerAssignment(ctx, store.ManagerAssignment{
		ScopeKey: srcScope.Key(), Ownership: "company", AssignedTo: "Carlos",
	}, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if _, err := st.PutManagerAssignment(ctx, store.ManagerAssignment{
		ScopeKey: dstScope.Key(), Ownership: "company", AssignedTo: "Maria",
	}, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}

	ctrl := NewContinuityController(n)
	ctrl.auditContinuitySwitch(
		registry.RuntimeSession{RuntimeID: "rt-1", ProviderID: "codex", ProfileID: "p1", AccountScope: srcScope},
		registry.RuntimeSession{RuntimeID: "rt-2", ProviderID: "codex", ProfileID: "p2", AccountScope: dstScope},
		ContinuityDecision{Mode: "ACCOUNT_HANDOFF"},
		ContinuityQuotaExhausted,
	)

	entries, err := st.ListAuditEntries(10)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("expected audit entry")
	}
	reason := entries[len(entries)-1].Reason
	if !strings.Contains(reason, "from=codex:p1 (Carlos)") || !strings.Contains(reason, "to=codex:p2 (Maria)") {
		t.Fatalf("audit reason missing Manager names: %q", reason)
	}

	// Unnamed profiles keep plain provider:profile formatting.
	ctrl.auditContinuitySwitch(
		registry.RuntimeSession{RuntimeID: "rt-3", ProviderID: "codex", ProfileID: "unnamed1"},
		registry.RuntimeSession{RuntimeID: "rt-4", ProviderID: "codex", ProfileID: "unnamed2"},
		ContinuityDecision{Mode: "ACCOUNT_HANDOFF"},
		ContinuityQuotaExhausted,
	)
	entries, err = st.ListAuditEntries(10)
	if err != nil {
		t.Fatal(err)
	}
	latest := entries[len(entries)-1]
	if !strings.Contains(latest.Reason, "from=codex:unnamed1 to=codex:unnamed2") {
		t.Fatalf("unexpected unnamed audit reason: %q", latest.Reason)
	}
}
