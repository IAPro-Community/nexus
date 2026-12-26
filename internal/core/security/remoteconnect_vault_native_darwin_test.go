//go:build darwin

package security

import (
	"context"
	"errors"
	"testing"

	"github.com/nfx/go-keyring"
)

func cleanupRemoteIdentityTestItem(t *testing.T, account string) {
	t.Helper()
	store, err := keyring.Open(remoteIdentityKeyringService)
	if err != nil {
		t.Errorf("open native credential store for cleanup: %v", err)
		return
	}
	if err := store.Delete(context.Background(), account); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		t.Errorf("delete native credential-store test item: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Errorf("close native credential store after cleanup: %v", err)
	}
}
