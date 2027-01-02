//go:build !linux && !windows && !darwin

package profilepolicy

import "fmt"

// ProcessStartGeneration is unavailable on this platform. Callers treat the
// error as "cannot prove process absence" and keep reservations blocked.
func ProcessStartGeneration(pid int) (int64, error) {
	return 0, fmt.Errorf("process start generation is unavailable on this platform (pid %d)", pid)
}
