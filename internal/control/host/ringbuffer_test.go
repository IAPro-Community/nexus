package host

import (
	"strings"
	"testing"
)

// Review item 5: reattaching clients must not receive half an ANSI escape
// sequence from the wrapped ring. The replay snapshot starts at a line
// boundary; the raw copy stays available for metadata/tests.
func TestReplaySnapshotAlignsWrappedRingToLineBoundary(t *testing.T) {
	rb := NewRingBuffer(32)
	// Fill beyond capacity so the ring wraps mid-line.
	if _, err := rb.Write([]byte("0123456789")); err != nil {
		t.Fatal(err)
	}
	if _, err := rb.Write([]byte("\x1b[31mred-line\nclean-start\n")); err != nil {
		t.Fatal(err)
	}
	raw := string(rb.Bytes())
	snap := string(rb.ReplaySnapshot())
	if len(snap) == 0 || snap == raw {
		t.Fatalf("wrapped ring replay must resync at a line boundary: raw=%q snap=%q", raw, snap)
	}
	if snap[0] == '\x1b' || snap[0] == '[' {
		t.Fatalf("replay starts mid-escape: %q", snap)
	}
	if !strings.HasPrefix(snap, "clean-start\n") {
		t.Fatalf("replay not aligned after newline: %q", snap)
	}
}

func TestReplaySnapshotReturnsWholeUnwrappedBuffer(t *testing.T) {
	rb := NewRingBuffer(64)
	if _, err := rb.Write([]byte("no-newline-tail")); err != nil {
		t.Fatal(err)
	}
	if got := string(rb.ReplaySnapshot()); got != "no-newline-tail" {
		t.Fatalf("unwrapped buffer must be replayed whole, got %q", got)
	}
}
