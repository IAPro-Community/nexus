//go:build linux

package launcher

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

func TestContainedCaptureOutputTempFailureAbortsBeforeSupervisorStart(t *testing.T) {
	data := setupContainedTestProfile(t, "output-temp-failure")
	missingTempRoot := filepath.Join(t.TempDir(), "directory-does-not-exist")
	t.Setenv("TMPDIR", missingTempRoot)
	_, err := runContainedCapture(context.Background(), "/bin/true", nil, os.Environ(), t.TempDir(), model.Profile{
		Provider: "fake",
		Name:     "output-temp-failure",
	})
	if err == nil || !strings.Contains(err.Error(), "create contained output file") {
		t.Fatalf("expected output-temp setup failure before supervisor start, got %v", err)
	}
	assertNoContainmentEvidence(t, data)
	pending, pendingErr := profilepolicy.PendingAdmission("fake", "output-temp-failure")
	if pendingErr != nil {
		t.Fatalf("read admission after temp failure: %v", pendingErr)
	}
	if pending {
		t.Fatal("known no-start output setup failure must abort opacity and release the reservation")
	}
	if err := profilepolicy.SetMonitoringOnly("fake", "output-temp-failure", true); err != nil {
		t.Fatalf("monitoring should be re-enableable after the proven no-start path: %v", err)
	}
}
