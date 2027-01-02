package nexus

import (
	"slices"
	"testing"
)

// A delegated write runs in a terminal, whose whole log (the prompt, color
// codes, every command) used to become the answer shown in the chat. Codex can
// write just its last message aside, as it already does for questions.
func TestDelegatedCodexWriteAsksForItsLastMessage(t *testing.T) {
	args := []string{"--sandbox", "workspace-write", "exec", "do it"}
	got := withAnswerFile("codex", args, "/tmp/answer")
	want := []string{"--sandbox", "workspace-write", "exec", "--output-last-message", "/tmp/answer", "do it"}
	if !slices.Equal(got, want) {
		t.Fatalf("args = %q", got)
	}
	if !slices.Equal(args, []string{"--sandbox", "workspace-write", "exec", "do it"}) {
		t.Fatalf("the given args changed: %q", args)
	}
	for _, same := range [][]string{
		withAnswerFile("codex", args, ""),
		withAnswerFile("opencode", args, "/tmp/answer"),
		withAnswerFile("codex", []string{"do it"}, "/tmp/answer"),
	} {
		if slices.Contains(same, "--output-last-message") {
			t.Fatalf("unexpected answer file: %q", same)
		}
	}
}
