//go:build !windows

package usagegen

import (
	"errors"
	"os"
	"syscall"
)

// lockFile takes an exclusive advisory lock on the shared identity lock file.
// The returned function releases the lock and closes the descriptor.
//
// flock may be interrupted by a signal before the lock is acquired; the retry
// must reuse the same still-open descriptor, so the loop runs before any
// Close. A successful flock is never interrupted, and only the acquire path is
// retried.
func lockFile(path string) (func(), error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	fd := int(file.Fd())
	for {
		err = syscall.Flock(fd, syscall.LOCK_EX)
		if err == nil {
			break
		}
		if errors.Is(err, syscall.EINTR) {
			continue
		}
		_ = file.Close()
		return nil, err
	}
	return func() {
		_ = syscall.Flock(fd, syscall.LOCK_UN)
		_ = file.Close()
	}, nil
}
