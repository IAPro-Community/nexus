package web

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The model field suggests what the CLI itself lists, without limiting it.
func TestChatModelSuggestionsComeFromTheCLI(t *testing.T) {
	home := t.TempDir()
	body := `{"models":[{"slug":"gpt-a","visibility":"list"},{"slug":"internal","visibility":"hide"},{"slug":"gpt-b","visibility":"list"},{"slug":""}]}`
	if err := os.WriteFile(filepath.Join(home, "models_cache.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := chatModelSuggestions("codex", home); !slices.Equal(got, []string{"gpt-a", "gpt-b"}) {
		t.Fatalf("codex models = %q", got)
	}
	if got := chatModelSuggestions("claude", home); !slices.Contains(got, "sonnet") {
		t.Fatalf("claude aliases = %q", got)
	}
	if got := chatModelSuggestions("codex", t.TempDir()); len(got) != 0 {
		t.Fatalf("no list, no guess: %q", got)
	}
	if got := chatModelSuggestions("agy", home); len(got) != 0 {
		t.Fatalf("unknown catalog: %q", got)
	}
}
