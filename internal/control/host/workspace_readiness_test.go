package host

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/maestro"
	"github.com/IAPro-Community/nexus/internal/control/agentwire"
)

func chatRouteFixture(t *testing.T) (maestro.TurnRequest, maestro.PreparedTurn) {
	t.Helper()
	r := maestro.TurnRequest{SchemaVersion: 1, TurnID: "turn-1", SessionID: "chat", Provider: "opencode", CWD: t.TempDir(), Prompt: "review"}
	digest := sha256.Sum256([]byte(r.Prompt))
	p := maestro.PreparedTurn{SchemaVersion: 1, TurnID: r.TurnID, SessionID: r.SessionID, Provider: r.Provider, PromptDigest: hex.EncodeToString(digest[:]), RoutingVersion: 3, Complexity: "STANDARD", ContextBudget: 1200, Skills: []string{"review"}, ContinuationOwner: "native-provider"}
	return r, p
}

func TestWorkspaceChatEnvironmentDoesNotRequireModifiedPlugin(t *testing.T) {
	env := []string{"PATH=bin", "NEXUS_MAESTRO_READY_DIR=stale", "nexus_maestro_ready_nonce=stale", "MAESTRO_HARNESS_ROUTING=on"}
	if got := strings.Join(workspaceChatEnv(env, true), "\n"); got != "PATH=bin\nMAESTRO_HARNESS_ROUTING=off" {
		t.Fatalf("dedicated environment: %q", got)
	}
	if got := strings.Join(workspaceChatEnv(env, false), "\n"); got != "PATH=bin\nMAESTRO_HARNESS_ROUTING=on" {
		t.Fatalf("ordinary environment changed: %q", got)
	}
}

func TestWorkspaceChatGovernedPromptRejectsMissingOrForeignRoute(t *testing.T) {
	r, p := chatRouteFixture(t)
	prompt, err := governedWorkspacePrompt(r, p)
	if err != nil || !strings.Contains(prompt, "selected skills=review") || !strings.HasSuffix(prompt, r.Prompt) {
		t.Fatalf("route not applied: %q %v", prompt, err)
	}
	for _, bad := range []maestro.PreparedTurn{{}, func() maestro.PreparedTurn { x := p; x.TurnID = "other"; return x }(), func() maestro.PreparedTurn { x := p; x.EstimatedContextOverBudget = true; return x }()} {
		if _, err := governedWorkspacePrompt(r, bad); err == nil {
			t.Fatal("invalid preparation admitted")
		}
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
	r, p := chatRouteFixture(t)
	if err := b.promptWorkspaceChat(context.Background(), "native", r, p, func(agentwire.ACPConversationEvent) {
		t.Fatal("unverified provider emitted event")
	}); err == nil {
		t.Fatal("unverified typed dispatch accepted")
	}
}
