//go:build !linux

package launcher

import (
	"context"
	"fmt"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

// runContainedCapture refuses before spawning a provider on platforms without
// a verified process-tree primitive. Tracking one PID cannot prove a detached
// descendant has stopped writing, so execution is not admitted on that path.
func runContainedCapture(_ context.Context, _ string, _ []string, _ []string, _ string, profile model.Profile) (string, error) {
	return "", fmt.Errorf("sandbox execution refused for %s:%s: verified process-tree containment is unavailable on this platform", profile.Provider, profile.Name)
}
