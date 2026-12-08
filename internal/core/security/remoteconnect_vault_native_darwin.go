//go:build darwin

package security

import (
	"errors"

	"github.com/nfx/go-keyring"
)

func nativeRemoteKeyringMissing(err error) bool {
	return errors.Is(err, keyring.ErrNotFound)
}
