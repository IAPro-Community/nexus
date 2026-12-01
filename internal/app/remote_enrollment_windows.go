package app

import (
	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

func newRemoteEnrollmentVault(dataDir string) (remoteconnect.IdentityVault, error) {
	return security.NewWindowsRemoteIdentityVault(dataDir)
}
