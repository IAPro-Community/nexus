package web

import (
	"net/http"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

func TestWorkspaceChatSendRejectsInjectedRuntimeAuthority(t *testing.T) {
	const valid = `{"turn_id":"turn","profile":"default","prompt":"review"}`
	if _, err := parseWorkspaceChatSend(strings.NewReader(valid)); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{
		`{}`, valid + `{}`,
		`{"turn_id":"turn","profile":"../other","prompt":"review"}`,
		`{"turn_id":"turn","profile":"default","prompt":"review","runtime_id":"other"}`,
		`{"turn_id":"turn","profile":"default","prompt":"review","cwd":"/tmp"}`,
		`{"turn_id":"turn","profile":"default","prompt":"` + strings.Repeat("x", protocol.MaxWorkspaceChatPromptBytes+1) + `"}`,
	} {
		if _, err := parseWorkspaceChatSend(strings.NewReader(raw)); err == nil {
			t.Fatal("invalid send accepted")
		}
	}
}

func TestWorkspaceChatAdmissionRemediationOnlyForKnownRejections(t *testing.T) {
	for code, expected := range map[string]int{
		"WORKSPACE_CHAT_MAESTRO_PREPARATION": http.StatusServiceUnavailable,
		"WORKSPACE_CHAT_MAESTRO_BUDGET": http.StatusUnprocessableEntity,
		"WORKSPACE_CHAT_ADMISSION_REJECTED": http.StatusConflict,
	} {
		status, message, ok := workspaceChatAdmissionRemediation(code)
		if !ok || status != expected || message == "" {
			t.Fatalf("missing remediation for %s", code)
		}
	}
	for _, code := range []string{"", "WORKSPACE_CHAT_ADMISSION_UNCERTAIN", "unknown"} {
		if _, _, ok := workspaceChatAdmissionRemediation(code); ok {
			t.Fatal("unknown or uncertain admission reported as safe rejection")
		}
	}
}
