package handoff

import (
	"strings"
	"testing"
)

// The digest is what a caller supplies as ResumeEvidence.PrefixHash, so it must
// be a valid SHA-256 hex digest and stable across identical prefixes.
func TestTranscriptPrefixHashIsStableDigest(t *testing.T) {
	first := TranscriptPrefixHash([]byte("turn 1: objetivo e restrição"))
	second := TranscriptPrefixHash([]byte("turn 1: objetivo e restrição"))
	if first != second {
		t.Fatalf("digest is not stable: %s vs %s", first, second)
	}
	if !validPrefixHash(first) {
		t.Fatalf("digest is not a valid prefix hash: %s", first)
	}
	if strings.EqualFold(first, TranscriptPrefixHash([]byte("turn 1: outro texto"))) {
		t.Fatal("different prefixes must not collide in this test")
	}
	if len(first) != 64 {
		t.Fatalf("digest length = %d, want 64", len(first))
	}
}
