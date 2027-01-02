package host

import (
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestStatusProbeIsRecognizedAcrossReads(t *testing.T) {
	for name, tc := range map[string]struct {
		chunks []string
		want   int
	}{
		"whole":          {[]string{"a\x1b]7501;?\x1b\\b"}, 1},
		"bell":           {[]string{"\x1b]7501;?\x07"}, 1},
		"split":          {[]string{"x\x1b]75", "01;?\x1b", "\\\x1b[c"}, 1},
		"asked twice":    {[]string{"\x1b]7501;?\x07", "text", "\x1b]7501;?\x07"}, 2},
		"status report":  {[]string{"\x1b]7501;state=working:app=claude\x07"}, 0},
		"our own answer": {[]string{osc7501Support}, 0},
	} {
		var probe statusProbe
		got := 0
		for _, chunk := range tc.chunks {
			if probe.asked([]byte(chunk)) {
				got++
			}
		}
		if got != tc.want {
			t.Errorf("%s: %d queries, want %d", name, got, tc.want)
		}
	}
}

func TestSubTaskEndDoesNotEndTheTurn(t *testing.T) {
	d := NewAttentionDetector("r", "claude", "p", "/w", nil)
	report := func(fields string) { d.ProcessChunk([]byte("\x1b]7501;" + fields + ":app=claude-code\x07")) }
	report("state=working")
	report("state=done:id=sub")
	if d.lastKind != AttentionWorking {
		t.Fatalf("a sub-task ended the turn: %s", d.lastKind)
	}
	report("state=blocked:kind=question:id=sub")
	if d.lastKind != AttentionNeedsUser {
		t.Fatalf("a question of a sub-task was lost: %s", d.lastKind)
	}
	// Two reports in one read: the last one of the agent wins.
	d.ProcessChunk([]byte("\x1b]7501;state=done:app=claude-code\x07\x1b]7501;state=done:id=a/b:app=claude-code\x07\x1b]7501;sta"))
	if d.lastKind != AttentionCompleted || d.oscTail != "\x1b]7501;sta" {
		t.Fatalf("kind=%s tail=%q", d.lastKind, d.oscTail)
	}
}

func TestFailedTurnKeepsTheSessionAlive(t *testing.T) {
	d := NewAttentionDetector("r", "codex", "p", "/w", nil)
	d.ProcessChunk([]byte("\x1b]7501;state=error:app=codex\x07"))
	if d.lastKind != AttentionError || d.lastState != registry.StateRunning {
		t.Fatalf("kind=%s state=%s", d.lastKind, d.lastState)
	}
}
