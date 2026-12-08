//go:build windows || linux || darwin

package app

import "github.com/IAPro-Community/nexus/internal/core/security"

func lockRemoteConnectInstallation(dir string) (func(), error) {
	return security.LockRemotePresence(dir)
}
