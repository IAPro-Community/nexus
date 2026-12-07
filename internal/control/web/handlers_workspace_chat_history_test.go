package web

import (
	"strings"
	"testing"
)

func TestWorkspaceChatTitleParsing(t *testing.T) {
	if title, err := parseWorkspaceChatTitle(strings.NewReader(`{"title":" Development "}`)); err != nil || title != "Development" {
		t.Fatalf("title=%q err=%v", title, err)
	}
	for _, raw := range []string{
		`{}`, `{"title":" "}`, `{"title":"valid","project_id":"other"}`,
		`{"title":"valid"}{}`, `{"title":"` + strings.Repeat("x", 257) + `"}`,
	} {
		if _, err := parseWorkspaceChatTitle(strings.NewReader(raw)); err == nil {
			t.Fatalf("invalid title request accepted: %s", raw)
		}
	}
}
