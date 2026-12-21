package handoff

import (
	"os"
	"strings"
	"testing"
)

// The checkpoint must always carry the typed pack, and because the capture
// runs no gate it must label the tests as unverified rather than passing.
func TestCheckpointCarriesUnverifiedPack(t *testing.T) {
	cp := CaptureWorkCheckpoint(os.TempDir(), "rt-1", "codex", "work", "sess-1", "", "objetivo")
	if cp.Pack == nil {
		t.Fatal("checkpoint must carry the typed pack")
	}
	if cp.Pack.VerifiedTests {
		t.Fatal("capture never runs gates; the pack must not claim verified tests")
	}
	if err := cp.Pack.Validate(); err != nil {
		t.Fatalf("captured pack must validate: %v", err)
	}
	if got := cp.Pack.RenderShort(); !strings.Contains(got, "Objective:") {
		t.Fatalf("rendered pack is missing the objective:\n%s", got)
	}
}
