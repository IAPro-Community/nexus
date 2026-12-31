//go:build darwin

package profilepolicy

import (
	"fmt"

	"golang.org/x/sys/unix"
)

// ProcessStartGeneration returns a stable identity token for a live process:
// its start time as the kernel records it. A recycled PID has a different start
// time, so comparing the token proves whether the recorded process identity is
// still the same process.
func ProcessStartGeneration(pid int) (int64, error) {
	if pid <= 0 {
		return 0, fmt.Errorf("invalid pid %d", pid)
	}
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil {
		return 0, fmt.Errorf("read process %d: %w", pid, err)
	}
	start := info.Proc.P_starttime
	if start.Sec <= 0 {
		return 0, fmt.Errorf("start time of process %d is unavailable", pid)
	}
	return int64(start.Sec)*1_000_000_000 + int64(start.Usec)*1_000, nil
}
