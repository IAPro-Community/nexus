package launcher

import (
	"path/filepath"
	"testing"
)

// assertNoContainmentEvidence proves a released run left no durable evidence
// behind. Release cleans started and attestation files only after the state
// write dropped the reservation.
func assertNoContainmentEvidence(t *testing.T, data string) {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(data, "containment", "*.json"))
	if err != nil {
		t.Fatalf("glob containment evidence: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("released containment evidence must be removed, still present: %v", matches)
	}
}
