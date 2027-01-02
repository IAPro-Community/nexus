//go:build windows

package usagegen

import (
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

var (
	identityKernel32     = syscall.NewLazyDLL("kernel32.dll")
	identityLockFileEx   = identityKernel32.NewProc("LockFileEx")
	identityUnlockFileEx = identityKernel32.NewProc("UnlockFileEx")
)

const (
	identityLockExclusive = 0x00000002
	// LockFileEx reports contention as ERROR_LOCK_VIOLATION; the handle is
	// blocking, so this only appears under a race with an unlock.
	errorLockViolation = syscall.Errno(33)
)

// lockFile takes an exclusive lock on the shared identity lock file so profile
// lifecycle mutations and usage writes serialize across processes. The lock is
// retried on transient contention, always reusing the same open handle.
func lockFile(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, fmt.Errorf("open identity lock: %w", err)
	}
	var overlapped syscall.Overlapped
	for attempt := 0; ; attempt++ {
		result, _, callErr := identityLockFileEx.Call(file.Fd(), uintptr(identityLockExclusive), 0, 0xFFFFFFFF, 0xFFFFFFFF, uintptr(unsafe.Pointer(&overlapped)))
		if result != 0 {
			break
		}
		if callErr == errorLockViolation && attempt < 200 {
			time.Sleep(time.Millisecond)
			continue
		}
		_ = file.Close()
		return nil, fmt.Errorf("lock identity state: %w", callErr)
	}
	return func() {
		var unlockOverlapped syscall.Overlapped
		_, _, _ = identityUnlockFileEx.Call(file.Fd(), 0, 0xFFFFFFFF, 0xFFFFFFFF, uintptr(unsafe.Pointer(&unlockOverlapped)))
		_ = file.Close()
	}, nil
}
