package host

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/agentwire"
)

// Test helper is launched as an actual child with stdin/stdout JSONL.
// It never uses network credentials or a real provider account.
func TestMockWireAgentProcess(t *testing.T) {
	if os.Getenv("NEXUS_WIRE_TEST_CHILD") != "1" {
		return
	}
	// The fake child only simulates the plugin receipt; this is not a real
	// OpenCode or Maestro integration test.
	if dir := os.Getenv("NEXUS_MAESTRO_READY_DIR"); dir != "" {
		receipt := workspaceReadinessReceipt{
			SchemaVersion: 1, Plugin: "maestro.harness-coexistence", Provider: "opencode",
			Nonce: os.Getenv("NEXUS_MAESTRO_READY_NONCE"), PID: os.Getpid(),
			Hooks: []string{"prompt", "context", "experimental.idle"}, RoutingEnabled: true,
		}
		if os.Getenv("NEXUS_WIRE_TEST_INVALID_RECEIPT") == "1" {
			receipt.PID++
		}
		raw, err := json.Marshal(receipt)
		if err != nil || os.WriteFile(filepath.Join(dir, "ready.json"), raw, 0600) != nil {
			os.Exit(5)
		}
	}
	input := bufio.NewScanner(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	for input.Scan() {
		var req struct {
			ID     string `json:"id"`
			Method string `json:"method"`
		}
		if json.Unmarshal(input.Bytes(), &req) != nil {
			os.Exit(3)
		}
		switch req.Method {
		case "initialize":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"protocolVersion": 1}})
		case "session/new":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"sessionId": "owned-sess-1"}})
		case "session/prompt":
			_ = json.NewEncoder(w).Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"stopReason": "end_turn"}})
		}
		if err := w.Flush(); err != nil {
			os.Exit(4)
		}
	}
	os.Exit(0)
}

func TestMockPiRPCAgentProcess(t *testing.T) {
	if os.Getenv("NEXUS_PI_TEST_CHILD") != "1" {
		return
	}
	input := bufio.NewScanner(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	for input.Scan() {
		var req struct {
			ID   string `json:"id"`
			Type string `json:"type"`
		}
		if json.Unmarshal(input.Bytes(), &req) != nil {
			os.Exit(3)
		}
		switch req.Type {
		case "get_state":
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "response", "id": req.ID, "command": "get_state", "success": true, "data": map[string]string{"sessionId": "pi-sess-100"}})
		case "prompt":
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "response", "id": req.ID, "command": "prompt", "success": true})
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "agent_start"})
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "agent_settled"})
		case "abort":
			_ = json.NewEncoder(w).Encode(map[string]any{"type": "response", "id": req.ID, "command": "abort", "success": true})
		}
		if err := w.Flush(); err != nil {
			os.Exit(4)
		}
	}
	os.Exit(0)
}
func TestStructuredBackendSupervisesRealPipeProcess(t *testing.T) {
	status := make(chan agentwire.WireSignal, 10)
	sessions := make(chan string, 1)
	backend := newStructuredBackend("acp", t.TempDir(), func(e agentwire.WireSignal) { status <- e }, func(id string) { sessions <- id })
	cmd := exec.Command(os.Args[0], "-test.run=^TestMockWireAgentProcess$")
	cmd.Env = append(os.Environ(), "NEXUS_WIRE_TEST_CHILD=1")
	cmd.Dir = t.TempDir()
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = backend.Kill(); _ = backend.Close(); _ = backend.Wait() }()
	select {
	case id := <-sessions:
		if id != "owned-sess-1" {
			t.Fatalf("session id=%s", id)
		}
	case <-time.After(time.Second * 2):
		t.Fatal("provider session not bound")
	}
	if _, err := backend.Write([]byte("review the code\r")); err != nil {
		t.Fatal(err)
	}
	// An ACP prompt must complete without echoing raw JSON-RPC to UI.
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	done := make(chan struct{})
	go func() {
		for {
			select {
			case e := <-status:
				if e.State == "done" {
					close(done)
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("provider turn never completed")
	}
	if !strings.Contains(backend.Mechanism(), "acp") {
		t.Fatal("transport incorrectly identified")
	}
}

func TestStructuredBackendEmitSanitization(t *testing.T) {
	backend := newStructuredBackend("acp", t.TempDir(), nil, nil)

	// ANSI escape injection + BEL character
	malicious := "\x1b[31;1mDanger\x1b[0m\x07 Message\r\n"
	backend.emit(malicious)

	select {
	case line := <-backend.lines:
		if strings.Contains(line, "\x1b") || strings.Contains(line, "\x07") {
			t.Fatalf("ANSI escape code or BEL was not stripped: %q", line)
		}
		if !strings.Contains(line, "Danger") || !strings.Contains(line, "Message") {
			t.Fatalf("legitimate text corrupted: %q", line)
		}
	default:
		t.Fatal("expected emitted line")
	}

	// Secret token redaction
	secretMsg := "Connecting with ghp_ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890 to GitHub\n"
	backend.emit(secretMsg)

	select {
	case line := <-backend.lines:
		if strings.Contains(line, "ghp_ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890") {
			t.Fatalf("secret token was not redacted: %q", line)
		}
		if !strings.Contains(line, "[REDACTED") {
			t.Fatalf("redaction marker missing: %q", line)
		}
	default:
		t.Fatal("expected emitted line")
	}

	// Length bounding (> 4096 runes)
	huge := strings.Repeat("A", 5000)
	backend.emit(huge)

	select {
	case line := <-backend.lines:
		if len([]rune(line)) > 4096 {
			t.Fatalf("emitted line exceeds 4096 runes: %d", len([]rune(line)))
		}
	default:
		t.Fatal("expected emitted line")
	}
}

func TestDedicatedWorkspaceChatUsesVerifiedPipeAndRejectsOtherInputs(t *testing.T) {
	backend := newStructuredBackend("acp", t.TempDir(), nil, nil)
	backend.chatOnly = true
	cmd := exec.Command(os.Args[0], "-test.run=^TestMockWireAgentProcess$")
	cmd.Env = append(os.Environ(), "NEXUS_WIRE_TEST_CHILD=1")
	cmd.Dir = t.TempDir()
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = backend.Kill(); _ = backend.Close(); _ = backend.Wait() }()
	if !backend.maestroReady {
		t.Fatal("dedicated transport did not verify the fixture receipt")
	}
	if _, err := backend.Write([]byte("direct prompt\r")); err == nil {
		t.Fatal("direct prompt bypassed the chat path")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := backend.promptWorkspaceChat(ctx, "other-session", "turn-1", "review", func(agentwire.ACPConversationEvent) {
		t.Error("foreign session emitted event")
	}); err == nil {
		t.Fatal("foreign native session accepted")
	}
	var events []agentwire.ACPConversationEvent
	if err := backend.promptWorkspaceChat(ctx, "owned-sess-1", "turn-1", "review", func(e agentwire.ACPConversationEvent) {
		events = append(events, e)
	}); err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Kind != "start" || events[1].Outcome != "completed" {
		t.Fatalf("unexpected native events: %+v", events)
	}
}

func TestDedicatedWorkspaceChatRejectsForeignProcessReceipt(t *testing.T) {
	backend := newStructuredBackend("acp", t.TempDir(), nil, nil)
	backend.chatOnly = true
	cmd := exec.Command(os.Args[0], "-test.run=^TestMockWireAgentProcess$")
	cmd.Env = append(os.Environ(), "NEXUS_WIRE_TEST_CHILD=1", "NEXUS_WIRE_TEST_INVALID_RECEIPT=1")
	cmd.Dir = t.TempDir()
	if err := backend.Start(cmd, 24, 80); err == nil {
		_ = backend.Kill()
		_ = backend.Close()
		_ = backend.Wait()
		t.Fatal("foreign readiness receipt accepted")
	}
	if backend.maestroReady {
		t.Fatal("failed startup published readiness")
	}
}
