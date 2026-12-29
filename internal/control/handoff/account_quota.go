package handoff

import (
	"fmt"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

// An explicit model binds the handoff to its own pool, even if another
// model family on the target still has capacity.
func checkHandoffQuota(provider, target, requested string, snap model.UsageSnapshot, now time.Time) error {
	if strings.TrimSpace(requested) == "" {
		return nil
	}
	if snap.ProviderID != provider || snap.ProfileID != target || snap.FetchedAt.IsZero() || snap.FetchedAt.After(now) || now.Sub(snap.FetchedAt) > quota.DefaultTTL {
		return fmt.Errorf("handoff unavailable: target quota is missing or stale")
	}
	view := quota.BuildQuotaView(snap, "", snap.Plan)
	projection := view.ProjectionAt(now, quota.DefaultTTL, true, "")
	available, known := quota.ModelGroupCapacity(provider, requested, view)
	if !known || projection.NeedsResetReprobe || projection.TruthState != quota.TruthConfirmed {
		return fmt.Errorf("handoff unavailable: target quota for the requested model is unconfirmed")
	}
	if !available {
		return fmt.Errorf("handoff unavailable: target quota for the requested model is exhausted")
	}
	return nil
}
