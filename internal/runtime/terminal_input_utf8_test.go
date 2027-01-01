package runtime

import (
	"strings"
	"testing"
	"unicode/utf8"
)

type writeLog struct{ writes []string }

func (w *writeLog) Write(p []byte) (int, error) {
	w.writes = append(w.writes, string(p))
	return len(p), nil
}

// An attached stream is read byte by byte. A shell that receives half a
// character echoes garbage: typing "ação" showed "ao" on the screen.
func TestTerminalInputScrubberNeverSplitsACharacter(t *testing.T) {
	const typed = "ação 日本 🙂 \x1b[A fim"
	out := &writeLog{}
	scrubber := NewTerminalInputScrubber(out)
	defer scrubber.Close()
	for _, b := range []byte(typed) {
		if _, err := scrubber.Write([]byte{b}); err != nil {
			t.Fatal(err)
		}
	}
	for _, write := range out.writes {
		if !utf8.ValidString(write) {
			t.Fatalf("the PTY received half a character: %q", out.writes)
		}
	}
	if got := strings.Join(out.writes, ""); got != typed {
		t.Fatalf("typed %q, delivered %q", typed, got)
	}
}
