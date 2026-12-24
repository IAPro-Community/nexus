package resets

import (
	"context"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/core/reset"
)

func native(ctx context.Context, p model.Profile, authorize reset.Authorize) (reset.Snapshot, string) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var snap reset.Snapshot
	var outcome string
	switch p.Provider {
	case "claude":
		snap, outcome = claude.ProbeResets(ctx, p, authorize)
	case "codex":
		snap, outcome = codex.ProbeResets(ctx, p, authorize)
	default:
		return reset.Snapshot{Status: "unsupported"}, ""
	}
	if outcome == "" && (snap.Status == "surface" || snap.Status == reset.Unknown || snap.Status == reset.Partial) {
		return browserFallback(ctx, p, snap, authorize)
	}
	return snap, outcome
}
