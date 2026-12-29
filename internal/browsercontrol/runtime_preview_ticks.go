package browsercontrol

import "math"

// Keep the clock conversion independent of the Linux /proc reader so the
// overflow boundary can be verified on every supported architecture.
func startTimeWithinGeneration(bootNS int64, startTicks uint64, recordedGeneration int64) bool {
	if recordedGeneration <= 0 {
		return false
	}
	// /proc/uptime has centisecond precision and Linux USER_HZ is 100 on the
	// supported distributions. A 250ms allowance covers sampling/tick error but
	// rejects a PID recycled after the runtime recorded its generation.
	const maxStartTicks = uint64(math.MaxInt64 / 10_000_000)
	if startTicks > maxStartTicks {
		return false
	}
	delta := int64(startTicks) * 10_000_000
	if bootNS > math.MaxInt64-delta {
		return false
	}
	startNS := bootNS + delta
	const allowanceNS = int64(250_000_000)
	if recordedGeneration > math.MaxInt64-allowanceNS {
		return true
	}
	return startNS <= recordedGeneration+allowanceNS
}
