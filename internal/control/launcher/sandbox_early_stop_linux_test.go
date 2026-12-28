//go:build linux

package launcher

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// A person can stop an answer the instant after sending it. The supervisor has
// not published its identity yet, so the first request to stop is refused; it
// must reach the supervisor anyway instead of leaving the agent working.
func TestContainedCaptureStopsAgentCanceledWhileStarting(t *testing.T) {
	setupContainedTestProfile(t, "early-stop")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	_, err := runContainedCapture(ctx, "/bin/sleep", []string{"20"}, os.Environ(), t.TempDir(), model.Profile{
		Provider: "fake",
		Name:     "early-stop",
	})
	if err == nil {
		t.Fatal("a canceled run must not report success")
	}
	if took := time.Since(started); took > 10*time.Second {
		t.Fatalf("the agent went on for %s after it was stopped", took)
	}
	pending, pendingErr := profilepolicy.PendingAdmission("fake", "early-stop")
	if pendingErr != nil {
		t.Fatal(pendingErr)
	}
	if pending {
		t.Fatal("the attested stop must release the reservation")
	}
}
