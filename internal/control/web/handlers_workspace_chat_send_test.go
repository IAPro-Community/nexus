package web

import (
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
