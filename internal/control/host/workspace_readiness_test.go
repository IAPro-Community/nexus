package host

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/agentwire"
)

func TestWorkspaceReadinessBindsExactProcessAndChallenge(t *testing.T) {
	c, err := newWorkspaceReadinessChallenge()
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	receipt := workspaceReadinessReceipt{
		SchemaVersion: 1, Plugin: "maestro.harness-coexistence", Provider: "opencode",
		Nonce: c.nonce, PID: 123, RoutingEnabled: true,
		Hooks: []string{"prompt", "context", "experimental.idle"},
	}
	raw, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(c.dir, "ready.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.verify(123); err != nil {
		t.Fatal(err)
	}
	if err := c.verify(456); err == nil {
		t.Fatal("foreign process accepted")
	}
	receipt.Nonce = strings.Repeat("a", 64)
	raw, _ = json.Marshal(receipt)
	if err := os.WriteFile(filepath.Join(c.dir, "ready.json"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := c.verify(123); err == nil {
		t.Fatal("foreign challenge accepted")
	}
}

func TestWorkspaceReadinessMissingAndStaleEnvironment(t *testing.T) {
	c, err := newWorkspaceReadinessChallenge()
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := c.wait(ctx, 123); err == nil {
		t.Fatal("missing receipt accepted")
	}
	env := workspaceReadinessEnv([]string{"PATH=bin", "NEXUS_MAESTRO_READY_DIR=stale", "nexus_maestro_ready_nonce=stale"}, c)
	if len(env) != 3 || strings.Contains(strings.Join(env, "\n"), "stale") {
		t.Fatal("stale challenge leaked")
	}
	if ordinary := workspaceReadinessEnv(env, nil); len(ordinary) != 1 || ordinary[0] != "PATH=bin" {
		t.Fatal("ordinary runtime inherited challenge")
	}
}

func TestWorkspaceChatTransportRejectsRawInputAndUnverifiedProcess(t *testing.T) {
	b := newStructuredBackend("acp", t.TempDir(), nil, nil)
	b.chatOnly = true
	b.started = true
	b.ctx = context.Background()
	if _, err := b.Write([]byte("bypass\r")); err == nil {
		t.Fatal("raw input accepted")
	}
	if err := b.promptWorkspaceChat(context.Background(), "native", "turn", "review", func(agentwire.ACPConversationEvent) {
		t.Fatal("unverified provider emitted event")
	}); err == nil {
		t.Fatal("unverified typed dispatch accepted")
	}
}
