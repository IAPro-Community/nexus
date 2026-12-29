package profilepolicy

// ProcessGone reports whether the process recorded as (pid, generation) is
// provably no longer running. Any inconclusive probe reports false.
func ProcessGone(pid int, generation int64) bool {
	if pid <= 0 {
		return false
	}
	alive, err := processAlive(pid)
	if err != nil {
		return false
	}
	if !alive {
		return true
	}
	current, err := ProcessStartGeneration(pid)
	return err == nil && generation > 0 && current != generation
}
