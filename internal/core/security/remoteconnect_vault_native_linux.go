//go:build linux

package security

import "github.com/nfx/go-keyring"

func nativeRemoteKeyringMissing(err error) bool {
	// Linux also wraps D-Bus object/service failures with ErrNotFound. Only a
	// bare ErrNotFound means an exhaustive successful search found no item.
	return err == keyring.ErrNotFound
}
