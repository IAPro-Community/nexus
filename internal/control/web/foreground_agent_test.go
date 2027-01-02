package web

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestSanitizedSessionShowsTheTypedAgent(t *testing.T) {
	reg := registry.NewRegistry("")
	_ = reg.Register(registry.RuntimeSession{RuntimeID: "s", ProviderID: "shell", State: registry.StateRunning})
	if err := reg.SetForegroundAgent("s", &registry.ForegroundAgent{ProviderID: "codex", StartedAt: time.Unix(5, 0).UTC(), Login: registry.LoginComputer}); err != nil {
		t.Fatal(err)
	}
	row, _ := reg.Get("s")
	raw, err := json.Marshal(sanitizeSession(row))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"foreground_agent":{"provider_id":"codex","started_at":"1970-01-01T00:00:05Z","login":"computer"}`) {
		t.Fatalf("missing agent: %s", raw)
	}
}

func TestTypedAgentNoticeUsesItsName(t *testing.T) {
	reg := registry.NewRegistry("")
	_ = reg.Register(registry.RuntimeSession{RuntimeID: "s", ProviderID: "shell", ProjectID: "p", ProjectName: "Loja", State: registry.StateWaiting,
		AttentionKind: "needs_user", AttentionReason: "APPROVAL", PromptKind: "native_status", AttentionContext: "Posso apagar?"})
	_ = reg.SetForegroundAgent("s", &registry.ForegroundAgent{ProviderID: "claude", StartedAt: time.Unix(5, 0), Login: registry.LoginComputer})
	pending := namedPendingAgents(reg.List())
	if len(pending) != 1 || pending[0].Title != "Claude" {
		t.Fatalf("pending=%+v", pending)
	}
}
