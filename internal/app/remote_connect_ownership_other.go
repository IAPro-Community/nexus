//go:build !windows && !linux && !darwin

package app

import "errors"

func lockRemoteConnectInstallation(_ string) (func(), error) {
	return nil, errors.New("remote connect installation lock unavailable on this platform")
}
