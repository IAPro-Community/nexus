package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestContinuityAndFuzzGateRunsInCI guards the continuous-proof contract from
// the quality track: the continuity/handoff suite must run in CI with the race
// detector, and every untrusted-input parser must be fuzzed for a bounded time
// on each relevant change. Without this, the handoff proof and the parsers can
// regress silently between releases.
func TestContinuityAndFuzzGateRunsInCI(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, ".github/workflows/ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	ci := string(data)

	if !strings.Contains(ci, "continuity-fuzz:") {
		t.Fatal("ci.yml lost the continuity/fuzz gate job")
	}
	for _, required := range []string{
		// The handoff/continuity proof runs under the race detector.
		"go test -race -count=1 -timeout=25m ./internal/control/handoff",
		// Each parser of untrusted input keeps a bounded fuzz budget.
		"-fuzz '^FuzzHandoffPackDecode$'",
		"-fuzz '^FuzzAuditEntryHashStability$'",
		"-fuzz '^FuzzProtocolRequestResponse$'",
		"-fuzz '^FuzzSlashPrefixRouter$'",
		"-fuzz '^FuzzReadBoundedLine$'",
		"-fuzz '^FuzzRedact$'",
	} {
		if !strings.Contains(ci, required) {
			t.Errorf("ci.yml missing continuity/fuzz contract %q", required)
		}
	}
}
