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

// F3 with a modifier has the shape of a cursor position report. It is a key.
func TestTerminalInputScrubberKeepsModifiedF3(t *testing.T) {
	for typed, want := range map[string]string{
		"\x1b[1;2R":   "\x1b[1;2R",
		"\x1b[1;5R":   "\x1b[1;5R",
		"\x1b[1;8R":   "\x1b[1;8R",
		"\x1b[24;80R": "",
		"\x1b[1;1R":   "",
		"\x1b[1;12R":  "",
	} {
		out := &writeLog{}
		scrubber := NewTerminalInputScrubber(out)
		if _, err := scrubber.Write([]byte(typed)); err != nil {
			t.Fatal(err)
		}
		_ = scrubber.Close()
		if got := strings.Join(out.writes, ""); got != want {
			t.Errorf("%q delivered %q, want %q", typed, got, want)
		}
	}
}
