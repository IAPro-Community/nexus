package security

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/sys/windows"
)

// LockRemotePresence uses an OS-owned byte-range lock on a persistent local
// file. Closing the process releases the lock even after a crash. Do not
// unlink the file: competing processes must refer to the same lock object.
// The installation directory must be private and on a local filesystem.
func LockRemotePresence(dataDir string) (func(), error) {
	if !filepath.IsAbs(dataDir) {
		return nil, errors.New("invalid remote connect data directory")
	}
	f, err := os.OpenFile(filepath.Join(dataDir, "remoteconnect-presence.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, errors.New("remote connect presence lock unavailable")
	}
	var overlap windows.Overlapped
	if err := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &overlap); err != nil {
		_ = f.Close()
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return nil, ErrRemotePresenceLockBusy
		}
		return nil, errors.New("remote connect presence lock unavailable")
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &overlap)
			_ = f.Close()
		})
	}, nil
}
