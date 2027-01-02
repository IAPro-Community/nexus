package driver

import (
	"errors"
	"strings"
	"testing"
)

const conversation = "0199aaaa-1111-7222-8333-444455556666"

func TestResumeKeepsModelAndModeOnly(t *testing.T) {
	cases := []struct {
		provider, line string
		kept, dropped  string
		command        string
	}{
		{"claude", "--model opus[1m] --permission-mode plan corrige", "--model opus[1m] --permission-mode plan", "",
			"nexus claude:ia7 --resume " + conversation + " --model 'opus[1m]' --permission-mode plan"},
		{"claude", "--model=sonnet -r " + conversation + " --dangerously-skip-permissions", "--model sonnet --dangerously-skip-permissions", "",
			"nexus claude:ia7 --resume " + conversation + " --model sonnet --dangerously-skip-permissions"},
		{"claude", "-c --disallowed-tools Bash --add-dir /segredo", "", "--disallowed-tools --add-dir",
			"nexus claude:ia7 --resume " + conversation},
		{"codex", "resume " + conversation + " -m gpt-5.2 -s read-only -a never -c a=b", "-m gpt-5.2 -s read-only -a never", "-c",
			"nexus codex:ia7 resume " + conversation + " -m gpt-5.2 -s read-only -a never"},
		{"codex", "--yolo -- --model x", "--yolo", "", "nexus codex:ia7 resume " + conversation + " --yolo"},
	}
	for _, c := range cases {
		kept, dropped, err := TypedAgent{ProviderID: c.provider, args: strings.Fields(c.line)}.ResumeOptions()
		if err != nil || strings.Join(kept, " ") != c.kept || strings.Join(dropped, " ") != c.dropped {
			t.Fatalf("%s: kept=%q dropped=%q err=%v", c.line, kept, dropped, err)
		}
		if got, err := ResumeCommand(c.provider, "ia7", conversation, kept); err != nil || got != c.command {
			t.Fatalf("%s: %q err=%v", c.line, got, err)
		}
	}
	if got, _ := ResumeCommand("codex", "", conversation, nil); got != "codex resume "+conversation {
		t.Fatalf("way back: %q", got)
	}
}

func TestResumeRefusesWhatCouldRunSomethingElse(t *testing.T) {
	for _, value := range []string{"x;rm", "$(id)", "a'b", "a b", "`id`", "x\ny", "", "-x", "a!b"} {
		if _, _, err := (TypedAgent{ProviderID: "claude", args: []string{"--model", value}}).ResumeOptions(); !errors.Is(err, ErrUnsafeOption) {
			t.Errorf("model %q accepted", value)
		}
		if value != "-x" { // a plain flag is harmless as a word of its own
			if _, err := ResumeCommand("claude", "ia7", conversation, []string{"--model", value}); err == nil {
				t.Errorf("option %q accepted", value)
			}
		}
		if value != "" {
			if _, err := ResumeCommand("claude", value, conversation, nil); err == nil {
				t.Errorf("account %q accepted", value)
			}
		}
		if _, err := ResumeCommand("claude", "ia7", value, nil); err == nil {
			t.Errorf("conversation %q accepted", value)
		}
	}
	if _, err := ResumeCommand("shell", "ia7", conversation, nil); err == nil {
		t.Error("unknown agent accepted")
	}
}

// Without its background service the conversation can change account again.
func TestCodexKeepsRunningWithoutItsService(t *testing.T) {
	kept, dropped, err := TypedAgent{ProviderID: "codex", args: []string{"--no-daemon", "--search"}}.ResumeOptions()
	if err != nil || strings.Join(kept, " ") != "--no-daemon" || strings.Join(dropped, " ") != "--search" {
		t.Fatalf("kept=%v dropped=%v err=%v", kept, dropped, err)
	}
}
