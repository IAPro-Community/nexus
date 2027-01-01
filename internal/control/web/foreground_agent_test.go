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
