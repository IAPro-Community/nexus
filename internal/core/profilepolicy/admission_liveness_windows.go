//go:build windows

package profilepolicy

import (
	"syscall"
	"unsafe"
)

var (
	admissionLivenessKernel32 = syscall.NewLazyDLL("kernel32.dll")
	admissionLivenessOpen     = admissionLivenessKernel32.NewProc("OpenProcess")
	admissionLivenessExitCode = admissionLivenessKernel32.NewProc("GetExitCodeProcess")
	admissionLivenessClose    = admissionLivenessKernel32.NewProc("CloseHandle")
)

const (
	admissionLivenessQueryLimitedInfo = 0x1000
	admissionLivenessStillActive      = 259
	admissionLivenessAccessDenied     = syscall.Errno(5)
	admissionLivenessInvalidParameter = syscall.Errno(87)
)

// processAlive reports whether the PID is currently running. Access denied
// means the process exists but cannot be inspected; it must not be treated as
// dead. Other open failures are returned so callers can fail closed.
func processAlive(pid int) (bool, error) {
	if pid <= 0 {
		return false, nil
	}
	handle, _, callErr := admissionLivenessOpen.Call(uintptr(admissionLivenessQueryLimitedInfo), 0, uintptr(pid))
	if handle == 0 {
		if callErr == admissionLivenessInvalidParameter {
			return false, nil
		}
		if callErr == admissionLivenessAccessDenied {
			return true, nil
		}
		return false, callErr
	}
	defer admissionLivenessClose.Call(handle)
	var code uint32
	ret, _, callErr := admissionLivenessExitCode.Call(handle, uintptr(unsafe.Pointer(&code)))
	if ret == 0 {
		return false, callErr
	}
	return code == admissionLivenessStillActive, nil
}
