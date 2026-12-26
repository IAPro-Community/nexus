package promotion

import (
	"strings"
	"testing"
)

func TestLineShadowHoldsEnterAndTracksEditing(t *testing.T) {
	shadow := NewLineShadow()
	event := shadow.Consume([]byte("implemente backend\b e frontend\r"))
	if got, want := string(event.Forward), "implemente backend\b e frontend"; got != want {
		t.Fatalf("forward mismatch: got %q want %q", got, want)
	}
	if !event.Submit || event.Line != "implemente backen e frontend" {
		t.Fatalf("unexpected submit event: %+v", event)
	}
}

func TestLineShadowActionsKeepInputOrderedAroundSubmissions(t *testing.T) {
	shadow := NewLineShadow()
	event := shadow.Consume([]byte("first\rsecond\rthird"))
	if got, want := string(event.Forward), "firstsecondthird"; got != want {
		t.Fatalf("combined forwarding mismatch: got %q want %q", got, want)
	}
	if len(event.Actions) != 3 {
		t.Fatalf("got %d ordered actions, want 3: %+v", len(event.Actions), event.Actions)
	}
	want := []LineAction{
		{Forward: []byte("first"), Line: "first", Submit: true},
		{Forward: []byte("second"), Line: "second", Submit: true},
		{Forward: []byte("third")},
	}
	for index, expected := range want {
		actual := event.Actions[index]
		if string(actual.Forward) != string(expected.Forward) || actual.Line != expected.Line || actual.Submit != expected.Submit {
			t.Errorf("action %d = %+v, want %+v", index, actual, expected)
		}
	}
}

func TestLineShadowDoesNotLeakControlSequencesOrPasteIntoShadow(t *testing.T) {
	shadow := NewLineShadow()
	input := []byte("go \x1b[2K\x1b[200~backend\nfrontend\x1b[201~ api\r")
	event := shadow.Consume(input)
	if string(event.Forward) != string(input[:len(input)-1]) {
		t.Fatalf("control/paste bytes were not forwarded byte-for-byte: got %q", event.Forward)
	}
	if event.Line != "go backend\nfrontend api" {
		t.Fatalf("bracketed paste missing from shadow: %q", event.Line)
	}
}

func TestLineShadowKeepsOSCCPRAndJSONBytesOutOfPrompt(t *testing.T) {
	shadow := NewLineShadow()
	input := []byte("fix \x1b]0;title\x07\x1b[6n{\"command\":\"input\"}\r")
	event := shadow.Consume(input)
	if string(event.Forward) != string(input[:len(input)-1]) {
		t.Fatalf("non-enter bytes changed: got %q", event.Forward)
	}
	if event.Line != "fix {\"command\":\"input\"}" {
		t.Fatalf("OSC/CPR leaked into prompt shadow: %q", event.Line)
	}
}

func TestLineShadowOffIsPassthrough(t *testing.T) {
	shadow := NewLineShadow()
	shadow.SetEnabled(false)
	event := shadow.Consume([]byte("hello\r"))
	if string(event.Forward) != "hello\r" || event.Submit {
		t.Fatalf("disabled shadow must passthrough: %+v", event)
	}
}

func TestLineShadowEscapeAndCtrlReset(t *testing.T) {
	shadow := NewLineShadow()
	shadow.Consume([]byte("hello"))
	if got := shadow.Consume([]byte{0x1b}); string(got.Forward) != "\x1b" || shadow.Line() != "hello" {
		t.Fatalf("plain escape should forward without mutating line: %+v line=%q", got, shadow.Line())
	}
	shadow.Consume([]byte{0x03})
	if shadow.Line() != "" {
		t.Fatalf("ctrl key must reset shadow, got %q", shadow.Line())
	}
}

func TestLineShadowBackspaceRemovesUTF8Rune(t *testing.T) {
	shadow := NewLineShadow()
	shadow.Consume([]byte("olá"))
	shadow.Consume([]byte{0x7f})
	if got := shadow.Line(); got != "ol" {
		t.Fatalf("backspace should remove complete UTF-8 rune, got %q", got)
	}
}

func TestLineShadowKeepsSS3NavigationOutOfPrompt(t *testing.T) {
	shadow := NewLineShadow()

	var forwarded []byte
	for _, chunk := range [][]byte{{0x1b}, {'O'}, {'A'}, []byte("answer\r")} {
		event := shadow.Consume(chunk)
		forwarded = append(forwarded, event.Forward...)
		if event.Submit {
			if event.Line != "answer" {
				t.Fatalf("SS3 navigation leaked into logical prompt: %q", event.Line)
			}
		}
	}

	if got, want := string(forwarded), "\x1bOAanswer"; got != want {
		t.Fatalf("SS3 bytes changed: got %q want %q", got, want)
	}
}

func TestLineShadowMarksOversizedBracketedPaste(t *testing.T) {
	for name, content := range map[string]string{
		"bytes": strings.Repeat("x", maxPasteBytes+1),
		"lines": strings.Repeat("line\n", maxPasteLines+1),
	} {
		t.Run(name, func(t *testing.T) {
			shadow := NewLineShadow()
			shadow.Consume([]byte("\x1b[200~" + content + "\x1b[201~"))
			event := shadow.Consume([]byte("\r"))
			if !event.Truncated || len(event.SubmissionTruncated) != 1 || !event.SubmissionTruncated[0] {
				t.Fatalf("oversized paste must be marked before admission: %+v", event)
			}
		})
	}
}

func TestLineShadowMarksOversizedTypedLine(t *testing.T) {
	shadow := NewLineShadow()
	shadow.Consume([]byte(strings.Repeat("x", maxPasteBytes+1)))
	event := shadow.Consume([]byte("\r"))
	if !event.Truncated || len(event.Line) != maxPasteBytes {
		t.Fatalf("oversized typed line was not bounded and marked: line=%d event=%+v", len(event.Line), event)
	}
}
