package host

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

func TestChatRPCRejectsUnexpectedFieldsAndOversizedPrompt(t *testing.T) {
	valid := protocol.WorkspaceChatTurnPayload{ProjectID: "project", SessionID: "chat", TurnID: "turn", Prompt: "review"}
	raw, _ := json.Marshal(valid)
	if _, err := parseChatTurn(raw); err != nil {
		t.Fatal(err)
	}
	valid.Prompt = strings.Repeat("x", protocol.MaxWorkspaceChatPromptBytes+1)
	raw, _ = json.Marshal(valid)
	if _, err := parseChatTurn(raw); err == nil {
		t.Fatal("oversized turn accepted")
	}
	for _, raw := range []string{
		`{}`, `{"project_id":"p","session_id":"s","turn_id":"t","prompt":"x","account_id":"spoof"}`,
		`{"project_id":"p","session_id":"s","turn_id":"t","prompt":"x"}{}`,
	} {
		if _, err := parseChatTurn(json.RawMessage(raw)); err == nil {
			t.Fatal("invalid turn accepted")
		}
	}
}
