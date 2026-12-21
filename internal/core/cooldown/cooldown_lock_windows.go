//go:build windows

package cooldown

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	cooldownKernel32     = syscall.NewLazyDLL("kernel32.dll")
	cooldownLockFileEx   = cooldownKernel32.NewProc("LockFileEx")
	cooldownUnlockFileEx = cooldownKernel32.NewProc("UnlockFileEx")
)

const cooldownLockExclusive = 0x00000002

func lockCooldownState(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	var overlapped syscall.Overlapped
	for attempt := 0; ; attempt++ {
		result, _, callErr := cooldownLockFileEx.Call(file.Fd(), uintptr(cooldownLockExclusive), 0, 0xFFFFFFFF, 0xFFFFFFFF, uintptr(unsafe.Pointer(&overlapped)))
		if result != 0 {
			break
		}
		if callErr == syscall.Errno(33) && attempt < 200 {
			time.Sleep(time.Millisecond)
			continue
		}
		_ = file.Close()
		return nil, fmt.Errorf("lock cooldown state: %w", callErr)
	}
	return func() {
		var unlockOverlapped syscall.Overlapped
		_, _, _ = cooldownUnlockFileEx.Call(file.Fd(), 0, 0xFFFFFFFF, 0xFFFFFFFF, uintptr(unsafe.Pointer(&unlockOverlapped)))
		_ = file.Close()
	}, nil
}
