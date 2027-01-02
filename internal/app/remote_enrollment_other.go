//go:build !windows && !linux && !darwin

package app

import (
	"errors"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

func newRemoteEnrollmentVault(_ string) (remoteconnect.IdentityVault, error) {
	return nil, errors.New("remote connect native identity vault is not available on this platform")
}
