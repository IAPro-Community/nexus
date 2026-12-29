//go:build linux || darwin

package app

import (
	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

func newRemoteEnrollmentVault(dataDir string) (remoteconnect.IdentityVault, error) {
	primary, err := security.NewSystemRemoteIdentityVault(dataDir)
	if err != nil {
		return nil, err
	}
	return security.NewFallbackRemoteIdentityVault(primary, dataDir), nil
}
