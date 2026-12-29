package scheduler

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/lease"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

// launchHolder names the process taking a launch lease, so that a later launch
// can tell whether an expired record was abandoned. Generation 0 means the
// platform cannot identify process starts; only the PID is checked then.
func launchHolder(nonce []byte) string {
	generation, err := profilepolicy.ProcessStartGeneration(os.Getpid())
	if err != nil {
		generation = 0
	}
	return fmt.Sprintf("nexus-%d.%d.%x", os.Getpid(), generation, nonce)
}

// orphanedLaunch reports whether a lease is expired and was left by a Nexus
// process that is provably gone. Time alone is not proof; holders of other
// products, or with no process identity, are never considered orphaned.
func orphanedLaunch(record lease.Record, now time.Time) bool {
	rest, ours := strings.CutPrefix(record.Holder, "nexus-")
	if !ours || now.Before(record.ExpiresAt) {
		return false
	}
	var pid int
	var generation int64
	if _, err := fmt.Sscanf(rest, "%d.%d.", &pid, &generation); err != nil {
		return false
	}
	return profilepolicy.ProcessGone(pid, generation)
}

// reclaimOrphanedLaunch releases an orphaned lease (launcher killed by Ctrl-C,
// closed terminal or crash). The spawned runtime, if any, is still excluded by
// profile admission, which this lease does not replace.
func reclaimOrphanedLaunch(ctx context.Context, store lease.Store, coordinator *lease.Coordinator, key lease.Key) error {
	record, err := store.Load(ctx, key)
	if err != nil {
		return err
	}
	if !orphanedLaunch(record, time.Now()) {
		return lease.ErrReconcile
	}
	err = coordinator.ReconcileExpired(ctx, key, record.Fence, true)
	if errors.Is(err, lease.ErrStale) {
		return nil // another launch reclaimed it first; Acquire decides
	}
	return err
}
