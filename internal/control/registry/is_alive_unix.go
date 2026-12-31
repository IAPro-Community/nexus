//go:build !windows

package registry

import (
	"os"
	"syscall"
)

// IsProcessAlive checks whether a process with the given PID is currently running.
func IsProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// On Unix, signal 0 tests process existence
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

// IsProcessAliveWithGeneration checks whether a process is alive and its creation time
// roughly matches the recorded hostGeneration (to detect PID recycling).
func IsProcessAliveWithGeneration(pid int, hostGeneration int64) bool {
	if !IsProcessAlive(pid) {
		return false
	}

	if hostGeneration <= 0 {
		return true
	}

	// A process created more than 10 seconds after the recorded generation is
	// very likely a recycled PID.
	start, ok := ProcessStartNanos(pid)
	return !ok || start <= hostGeneration+(10*1e9)
}
