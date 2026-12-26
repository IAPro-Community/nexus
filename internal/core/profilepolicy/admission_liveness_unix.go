//go:build !windows

package profilepolicy

import (
	"errors"
	"os"
	"syscall"
)

// processAlive reports whether the PID is currently running. A permission
// error is NOT evidence of death: signal 0 reached a protected process, so the
// caller must keep treating it as alive. Any other probe failure is returned so
// callers can fail closed.
//
// Absence of the process reaches this function in two shapes. On Linux,
// os.FindProcess resolves the PID through pidfd_open and rewrites the kernel's
// ESRCH into os.ErrProcessDone, so a dead PID that was already reaped by its
// parent surfaces as ErrProcessDone from Signal rather than as ESRCH. Other
// Unix targets keep the raw syscall error. Both mean the recorded identity is
// gone; every other failure stays ambiguous and is reported to the caller.
func processAlive(pid int) (bool, error) {
	if pid <= 0 {
		return false, nil
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		if errors.Is(err, os.ErrProcessDone) {
			return false, nil
		}
		return false, err
	}
	err = proc.Signal(syscall.Signal(0))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, syscall.EPERM):
		// The process exists; this account simply may not signal it.
		return true, nil
	case errors.Is(err, syscall.ESRCH), errors.Is(err, os.ErrProcessDone):
		return false, nil
	default:
		return false, err
	}
}
