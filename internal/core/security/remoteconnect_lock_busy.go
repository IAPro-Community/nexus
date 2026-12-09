package security

import "errors"

// ErrRemotePresenceLockBusy reports that another process or generation owns
// the installation lock. Only this condition is retryable; every other lock
// failure is a configuration or platform error and must fail immediately.
var ErrRemotePresenceLockBusy = errors.New("remote connect presence lock busy")

// RemotePresenceLockBusy reports whether err means the installation lock is
// currently held elsewhere.
func RemotePresenceLockBusy(err error) bool {
	return errors.Is(err, ErrRemotePresenceLockBusy)
}
