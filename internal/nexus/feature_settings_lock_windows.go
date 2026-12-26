//go:build windows

package nexus

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

var (
	featureSettingsKernel32   = syscall.NewLazyDLL("kernel32.dll")
	featureSettingsLockFileEx = featureSettingsKernel32.NewProc("LockFileEx")
	featureSettingsUnlockFile = featureSettingsKernel32.NewProc("UnlockFileEx")
)

const (
	featureSettingsFailImmediately = 0x00000001
	featureSettingsExclusiveLock   = 0x00000002
	featureSettingsLockViolation   = syscall.Errno(33)
)

func lockFeatureSettingsFile() (func(), error) {
	return lockFeatureSettingsFileContext(context.Background())
}

func lockFeatureSettingsFileContext(ctx context.Context) (func(), error) {
	dir, err := config.DataDir()
	if err != nil {
		return nil, fmt.Errorf("%w: resolve data directory: %v", ErrFeatureSettingsLock, err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("%w: create feature settings directory: %v", ErrFeatureSettingsLock, err)
	}
	file, err := os.OpenFile(filepath.Join(dir, "features.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("%w: open feature settings lock: %v", ErrFeatureSettingsLock, err)
	}
	for {
		if err := ctx.Err(); err != nil {
			_ = file.Close()
			return nil, err
		}
		var overlap syscall.Overlapped
		result, _, callErr := featureSettingsLockFileEx.Call(
			file.Fd(), uintptr(featureSettingsExclusiveLock|featureSettingsFailImmediately), 0, 1, 0, uintptr(unsafe.Pointer(&overlap)),
		)
		if result != 0 {
			if ctxErr := ctx.Err(); ctxErr != nil {
				var unlockOverlap syscall.Overlapped
				_, _, _ = featureSettingsUnlockFile.Call(file.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&unlockOverlap)))
				_ = file.Close()
				return nil, ctxErr
			}
			return func() {
				var unlockOverlap syscall.Overlapped
				_, _, _ = featureSettingsUnlockFile.Call(file.Fd(), 0, 1, 0, uintptr(unsafe.Pointer(&unlockOverlap)))
				_ = file.Close()
			}, nil
		}
		if errno, ok := callErr.(syscall.Errno); !ok || errno != featureSettingsLockViolation {
			_ = file.Close()
			return nil, fmt.Errorf("%w: lock feature settings with LockFileEx: %v", ErrFeatureSettingsLock, callErr)
		}
		timer := time.NewTimer(10 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			_ = file.Close()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}
