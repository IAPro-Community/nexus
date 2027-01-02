//go:build darwin

package registry

import "golang.org/x/sys/unix"

// ProcessStartNanos returns when the process started, as the kernel records it.
func ProcessStartNanos(pid int) (int64, bool) {
	if pid <= 0 {
		return 0, false
	}
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || info.Proc.P_starttime.Sec <= 0 {
		return 0, false
	}
	start := info.Proc.P_starttime
	return int64(start.Sec)*1_000_000_000 + int64(start.Usec)*1_000, true
}
