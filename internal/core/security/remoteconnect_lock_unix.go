//go:build linux || darwin

package security

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

var errRemotePresenceLockBusy = errors.New("remote connect presence lock busy")

// LockRemotePresence serializes one installation's remote identity/presence
// lifecycle. The persistent lock inode is never removed, so processes keep
// coordinating on the same object after crashes.
func LockRemotePresence(dataDir string) (func(), error) {
	if !filepath.IsAbs(dataDir) {
		return nil, errors.New("invalid remote connect data directory")
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, errors.New("remote connect presence lock unavailable")
	}
	var dirStat unix.Stat_t
	if err := unix.Lstat(dataDir, &dirStat); err != nil || dirStat.Mode&unix.S_IFMT != unix.S_IFDIR || dirStat.Uid != uint32(os.Getuid()) || dirStat.Mode&0022 != 0 {
		return nil, errors.New("remote connect data directory must be private")
	}
	path := filepath.Join(dataDir, "remoteconnect-presence.lock")
	fd, err := unix.Open(path, unix.O_CREAT|unix.O_RDWR|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, errors.New("remote connect presence lock unavailable")
	}
	file := os.NewFile(uintptr(fd), path)
	var stat unix.Stat_t
	if err := unix.Fstat(fd, &stat); err != nil || stat.Mode&unix.S_IFMT != unix.S_IFREG || stat.Uid != uint32(os.Getuid()) || stat.Mode&0077 != 0 {
		_ = file.Close()
		return nil, errors.New("remote connect presence lock has unsafe ownership or permissions")
	}
	if err := unix.Flock(fd, unix.LOCK_EX|unix.LOCK_NB); err != nil {
		_ = file.Close()
		if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
			return nil, errRemotePresenceLockBusy
		}
		return nil, errors.New("remote connect presence lock unavailable")
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = unix.Flock(fd, unix.LOCK_UN)
			_ = file.Close()
		})
	}, nil
}

func lockNativeIdentityVault(ctx context.Context, dataDir string) (func(), error) {
	if ctx == nil {
		return nil, errors.New("remote connect identity lock unavailable")
	}
	for {
		unlock, err := LockRemotePresence(dataDir)
		if err == nil {
			return unlock, nil
		}
		if !errors.Is(err, errRemotePresenceLockBusy) {
			return nil, err
		}
		timer := time.NewTimer(25 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}
