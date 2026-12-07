package web

import (
	"strings"
	"testing"
)

func TestWorkspaceChatPrepareBody(t *testing.T) {
	const valid = `{"turn_id":"turn-1","session_id":"chat-1","provider":"codex","prompt":"git status"}`
	if _, err := parseWorkspaceChatPrepare(strings.NewReader(valid)); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{
		`{}`, valid + `{}`,
		`{"turn_id":"turn-1","session_id":"chat-1","provider":"codex","prompt":"git status","cwd":"/other"}`,
		`{"turn_id":"turn-1","session_id":"chat-1","provider":"unknown","prompt":"git status"}`,
		`{"turn_id":"turn-1","session_id":"chat-1","provider":"codex","prompt":" "}`,
	} {
		if _, err := parseWorkspaceChatPrepare(strings.NewReader(body)); err == nil {
			t.Fatalf("invalid request accepted: %s", body)
		}
	}
}
