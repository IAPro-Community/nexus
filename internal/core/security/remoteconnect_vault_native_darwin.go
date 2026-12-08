//go:build darwin

package security

import (
	"errors"

	"github.com/nfx/go-keyring"
)

// errRemoteIdentityMissing keeps the platform-agnostic sentinel aligned with
// the macOS provider's not-found error.
var errRemoteIdentityMissing = keyring.ErrNotFound

func nativeRemoteKeyringMissing(err error) bool {
	return errors.Is(err, errRemoteIdentityMissing)
}

func openNativeIdentityKeyring(service string) (identityKeyring, error) {
	return keyring.Open(service)
}
