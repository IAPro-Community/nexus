package host

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/workspacechat"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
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

func TestWorkspaceChatAdmissionDistinguishesDuplicateFromCompetingTurn(t *testing.T) {
	var sh SessionHost
	if err := sh.claimWorkspaceChatTurn("first"); err != nil {
		t.Fatal(err)
	}
	if err := sh.claimWorkspaceChatTurn("first"); !errors.Is(err, workspacechat.ErrUnverified) {
		t.Fatalf("duplicate must reconcile its original turn: %v", err)
	}
	if err := sh.claimWorkspaceChatTurn("second"); !errors.Is(err, store.ErrWorkspaceChatConflict) {
		t.Fatalf("competing turn must be rejected: %v", err)
	}
	sh.releaseWorkspaceChatTurn("second")
	if err := sh.claimWorkspaceChatTurn("first"); !errors.Is(err, workspacechat.ErrUnverified) {
		t.Fatalf("foreign release cleared the active turn: %v", err)
	}
	sh.releaseWorkspaceChatTurn("first")
	if err := sh.claimWorkspaceChatTurn("second"); err != nil {
		t.Fatal(err)
	}
	sh.releaseWorkspaceChatTurn("second")
}

func TestWorkspaceChatCancelRejectsInjectedAuthority(t *testing.T) {
	for _, raw := range []string{
		`{}`,
		`{"project_id":"p","session_id":"s","turn_id":"t","native_session_id":"foreign"}`,
		`{"project_id":"p","session_id":"s","turn_id":"t"}{}`,
	} {
		if _, err := parseChatCancel(json.RawMessage(raw)); err == nil {
			t.Fatal("invalid cancel accepted")
		}
	}
	if _, err := parseChatCancel(json.RawMessage(`{"project_id":"p","session_id":"s","turn_id":"t"}`)); err != nil {
		t.Fatal(err)
	}
}
