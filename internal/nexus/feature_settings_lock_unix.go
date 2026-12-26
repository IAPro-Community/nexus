//go:build !windows

package nexus

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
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
		err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			if ctxErr := ctx.Err(); ctxErr != nil {
				_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
				_ = file.Close()
				return nil, ctxErr
			}
			return func() {
				_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
				_ = file.Close()
			}, nil
		}
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) {
			_ = file.Close()
			return nil, fmt.Errorf("%w: lock feature settings: %v", ErrFeatureSettingsLock, err)
		}
		if err := waitForFeatureSettingsLock(ctx); err != nil {
			_ = file.Close()
			return nil, err
		}
	}
}

func waitForFeatureSettingsLock(ctx context.Context) error {
	timer := time.NewTimer(10 * time.Millisecond)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
