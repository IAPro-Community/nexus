package host

import (
	"strings"
	"sync"
	"testing"
	"time"

	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

// Answering at the terminal echoes after the prompt; that line is the same
// question, already answered, and must not reach the phone again.
func TestEchoOfATypedAnswerIsNotANewQuestion(t *testing.T) {
	for name, prompt := range map[string]string{
		"are you sure": "Are you sure? ",
		"menu":         "Select an option (1-3): ",
		"portuguese":   "Deseja continuar com a limpeza? ",
	} {
		t.Run(name, func(t *testing.T) {
			d := NewAttentionDetector("rt_echo_"+name, "codex", "p", "proj", nil)
			d.ProcessChunk([]byte(prompt))
			if d.lastKind != AttentionNeedsUser {
				t.Fatalf("the prompt was not seen: kind=%q", d.lastKind)
			}
			d.ObserveTerminalInput([]byte("2"))
			d.ProcessChunk([]byte("2"))
			d.ObserveTerminalInput([]byte("\r"))
			d.ProcessChunk([]byte("\r\nInstalling dependencies\r\n"))
			typed, _ := d.AnswerState()
			if d.lastKind == AttentionNeedsUser && !typed {
				t.Fatalf("offered again: context=%q", d.askedLine)
			}
		})
	}
}

func TestTypedInputSeesWhatAPersonPressed(t *testing.T) {
	for name, tc := range map[string]struct {
		chunks []string
		want   bool
	}{
		"arrow":               {[]string{"\x1b[B"}, false},
		"arrow byte by byte":  {[]string{"\x1b", "[", "B"}, false},
		"color reply":         {[]string{"\x1b]11;rgb:0000/0000/0000\x07"}, false},
		"device reply":        {[]string{"\x1bP1$r0m\x1b\\"}, false},
		"version reply":       {[]string{"\x1bP>|xterm(1)\x1b\\"}, false},
		"legacy mouse":        {[]string{"\x1b[M !!"}, false},
		"alt p then yes":      {[]string{"\x1bP", "y"}, true},
		"alt bracket then ok": {[]string{"\x1b]", "ok\r"}, true},
		"escape then a key":   {[]string{"\x1b", "y"}, true},
	} {
		var typing typedInput
		got := false
		for _, chunk := range tc.chunks {
			got = typing.holdsText([]byte(chunk)) || got
		}
		if got != tc.want {
			t.Errorf("%s: typed=%v, want %v", name, got, tc.want)
		}
	}
}

// Escape alone dismisses a dialog: once nothing follows it, it was typed.
func TestALoneEscapeCountsAsTyping(t *testing.T) {
	d := NewAttentionDetector("rt_escape", "codex", "p", "proj", nil)
	d.ProcessChunk([]byte("Delete the branch? [y/N] "))
	d.ObserveTerminalInput([]byte("\x1b"))
	if typed, _ := d.AnswerState(); typed {
		t.Fatal("too early to tell an Escape from the start of a sequence")
	}
	time.Sleep(loneEscapeAfter + 50*time.Millisecond)
	if typed, _ := d.AnswerState(); !typed {
		t.Fatal("a lone Escape was not seen")
	}
}

// A key can answer a dialog at once and open another: the Enter that follows
// must not approve the second one.
func TestEnterIsHeldWhenAnotherQuestionAppeared(t *testing.T) {
	d := NewAttentionDetector("rt_next", "codex", "p", "proj", nil)
	d.ProcessChunk([]byte("Allow reading the file? [y/N] "))
	before := d.questionShown()
	if d.anotherQuestionSince(before) {
		t.Fatal("nothing changed")
	}
	d.ProcessChunk([]byte("y"))
	if d.anotherQuestionSince(before) {
		t.Fatal("the echo is the same question, and it still waits for Enter")
	}
	d.ProcessChunk([]byte("\r\nDelete the whole folder? [y/N] "))
	if !d.anotherQuestionSince(before) {
		t.Fatal("a second question must not receive the Enter")
	}
}

// An input box under the question changes while the person types.
func TestTypingInABoxUnderTheQuestionStaysTheSameQuestion(t *testing.T) {
	d := NewAttentionDetector("rt_box", "codex", "p", "proj", nil)
	d.ProcessChunk([]byte("Which branch should I use for this change?\r\n> "))
	d.ObserveTerminalInput([]byte("ma"))
	d.ProcessChunk([]byte("ma"))
	if typed, _ := d.AnswerState(); !typed && d.lastKind == AttentionNeedsUser {
		t.Fatal("typing reopened the question for the phone")
	}
}

// A program that rejects the answer asks the same thing again.
func TestTheSameQuestionAskedAgainCanBeAnswered(t *testing.T) {
	d := NewAttentionDetector("rt_again", "codex", "p", "proj", nil)
	d.ProcessChunk([]byte("Select an option (1-3): "))
	d.ObserveTerminalInput([]byte("9"))
	d.ProcessChunk([]byte("9"))
	d.ObserveTerminalInput([]byte("\r"))
	d.ProcessChunk([]byte("\r\nInvalid.\r\nSelect an option (1-3): "))
	if typed, _ := d.AnswerState(); typed || d.lastKind != AttentionNeedsUser {
		t.Fatalf("typed=%v kind=%q, want a fresh question", typed, d.lastKind)
	}
}

// Enter on an empty prompt accepts the default: what comes next is not the
// same question again.
func TestEnterOnAnEmptyPromptDoesNotOfferItAgain(t *testing.T) {
	d := NewAttentionDetector("rt_default", "codex", "p", "proj", nil)
	d.ProcessChunk([]byte("Deseja continuar com a limpeza? "))
	d.ObserveTerminalInput([]byte("\r"))
	d.ProcessChunk([]byte("\r\nInstalling dependencies\r\n"))
	if typed, _ := d.AnswerState(); !typed && d.lastKind == AttentionNeedsUser {
		t.Fatalf("offered again: %q", d.askedLine)
	}
}

func TestTwoSubmissionsDoNotMix(t *testing.T) {
	writes := &timedWrites{}
	sh := &SessionHost{terminalInput: nexusruntime.NewTerminalInputScrubber(writes)}
	var wg sync.WaitGroup
	for _, text := range []string{"first", "second"} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := sh.submitTerminalText([]byte(text)); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	got := strings.Join(writes.data, "")
	if got != "first\rsecond\r" && got != "second\rfirst\r" {
		t.Fatalf("written %q", got)
	}
}
