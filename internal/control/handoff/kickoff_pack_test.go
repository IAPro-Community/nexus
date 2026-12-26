package handoff

import (
	"strings"
	"testing"
)

func TestKickoffPromptCarriesTypedPack(t *testing.T) {
	cp := CaptureWorkCheckpoint(t.TempDir(), "rt-p", "codex", "work", "sess-p", "", "objetivo do handoff")
	cp.Pack.Must = []string{"rodar a suíte do store"}
	cp.Pack.MustNot = []string{"fazer push"}
	prompt := FormatKickoffPrompt(cp)
	if !strings.Contains(prompt, "Objective: objetivo do handoff") {
		t.Fatalf("kickoff prompt lost the typed pack objective:\n%s", prompt)
	}
	if !strings.Contains(prompt, "fazer push") {
		t.Fatalf("kickoff prompt lost the must-not constraint:\n%s", prompt)
	}
}
