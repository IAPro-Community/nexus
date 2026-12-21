//go:build windows

package profilepolicy

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	admissionModKernel32     = syscall.NewLazyDLL("kernel32.dll")
	admissionProcOpenProcess = admissionModKernel32.NewProc("OpenProcess")
	admissionProcGetTimes    = admissionModKernel32.NewProc("GetProcessTimes")
	admissionProcCloseHandle = admissionModKernel32.NewProc("CloseHandle")
)

const admissionProcessQueryLimitedInfo = 0x1000

// ProcessStartGeneration returns the process creation time in nanoseconds as a
// stable identity token for a live process.
func ProcessStartGeneration(pid int) (int64, error) {
	if pid <= 0 {
		return 0, fmt.Errorf("invalid pid %d", pid)
	}
	h, _, callErr := admissionProcOpenProcess.Call(uintptr(admissionProcessQueryLimitedInfo), 0, uintptr(pid))
	if h == 0 {
		return 0, fmt.Errorf("open process %d: %v", pid, callErr)
	}
	defer admissionProcCloseHandle.Call(h)
	var creationTime, exitTime, kernelTime, userTime syscall.Filetime
	ret, _, callErr := admissionProcGetTimes.Call(
		h,
		uintptr(unsafe.Pointer(&creationTime)),
		uintptr(unsafe.Pointer(&exitTime)),
		uintptr(unsafe.Pointer(&kernelTime)),
		uintptr(unsafe.Pointer(&userTime)),
	)
	if ret == 0 {
		return 0, fmt.Errorf("process times %d: %v", pid, callErr)
	}
	generation := creationTime.Nanoseconds()
	if generation <= 0 {
		return 0, fmt.Errorf("process %d has no creation time", pid)
	}
	return generation, nil
}
