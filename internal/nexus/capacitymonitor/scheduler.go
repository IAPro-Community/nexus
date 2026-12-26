package capacitymonitor

import (
	"time"

	sdkcapacity "github.com/IAPro-Community/IAPro-SDK/capacity"
)

// DetermineCollectionInterval calculates the appropriate collection interval based
// on current capacity state and backoff history. Degraded states poll faster;
// failures back off progressively; low-power hosts poll rarely. A positive
// probeMinInterval always wins as a floor so probes are never hammered.
//
// The cadence policy is shared with the SDK; the host owns the polling loop.
func DetermineCollectionInterval(
	state State,
	activeActivity bool,
	lowPower bool,
	consecutiveFailures int,
	probeMinInterval time.Duration,
) time.Duration {
	return sdkcapacity.DetermineCollectionInterval(state, activeActivity, lowPower, consecutiveFailures, probeMinInterval)
}
