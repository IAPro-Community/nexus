//go:build !windows

package fallback

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/containment"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
)

const fallbackDescendantReadyEnv = "NEXUS_FALLBACK_DESCENDANT_READY"

// A direct provider may leave a child behind after it exits. Linux executes
// that provider under the verified subreaper: the descendant is drained before
// Release accepts the containment proof, so monitoring cannot race the child
// and the profile does not remain stuck afterward.
func TestMonitoringDirectExecutionContainsAndReleasesDescendant(t *testing.T) {
	if !containment.Supported() {
		t.Skip("this build has no verified containment primitive")
	}
	admissionFallbackFixture(t, "codex", "direct")
	tracker := cooldown.NewTracker()
	executor := NewExecutor(scheduler.NewSelector(config.NewDefaultConfig(), quota.NewEngine(quota.DefaultTTL), tracker), tracker)
	candidates := []model.Profile{{Provider: "codex", Name: "direct"}}
	ready := filepath.Join(t.TempDir(), "descendant-ready")

	err := executor.RunWithFallbackStrategyContext(context.Background(), "codex", t.TempDir(), "direct", candidates, nil, false, false, func(ctx context.Context, _ model.Profile) (model.Failure, error) {
		env := append(os.Environ(), fallbackDescendantReadyEnv+"="+ready)
		_, runErr := nexusruntime.RunInteractiveWithProfileContext(ctx, "/bin/sh", []string{
			"-c", `sleep 60 & echo "$!" > "$NEXUS_FALLBACK_DESCENDANT_READY"; exit 0`,
		}, env, t.TempDir(), "codex", "direct")
		return model.Failure{}, runErr
	})
	if err != nil {
		t.Fatalf("contained direct execution with a surviving descendant: %v", err)
	}
	if _, err := os.Stat(ready); err != nil {
		t.Fatalf("fixture never started the descendant: %v", err)
	}
	pending, err := profilepolicy.PendingAdmission("codex", "direct")
	if err != nil {
		t.Fatalf("pending admission: %v", err)
	}
	if pending {
		t.Fatal("the run callback should release its proven-empty containment reservation")
	}
	if err := profilepolicy.SetMonitoringOnly("codex", "direct", true); err != nil {
		t.Fatalf("activation should recover after subreaper drained the descendant: %v", err)
	}
}
