//go:build darwin

package security

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

func cleanupRemoteIdentityTestItem(t *testing.T, account string) {
	t.Helper()
	store, err := openNativeIdentityKeyring(remoteIdentityKeyringService)
	if err != nil {
		t.Error(err)
		return
	}
	defer store.Close()
	v := store.(*darwinVault)
	if err := v.query(context.Background(), account, 0, 0, v.remove); err != nil && !nativeRemoteKeyringMissing(err) {
		t.Error(err)
	}
}

func TestDarwinKeychainCreateOnly(t *testing.T) {
	if os.Getenv("NEXUS_TEST_REMOTE_NATIVE_VAULT") != "1" {
		t.Skip("requires a test Keychain")
	}
	store, err := openNativeIdentityKeyring(remoteIdentityKeyringService)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account := fmt.Sprintf("%x", sha256.Sum256([]byte(t.TempDir())))
	ctx := context.Background()
	if err := store.Set(ctx, account, []byte("first")); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cleanupRemoteIdentityTestItem(t, account) })
	if err := store.Set(ctx, account, []byte("second")); !errors.Is(err, remoteconnect.ErrIdentityExists) {
		t.Fatalf("duplicate: %v", err)
	}
	got, err := store.Get(ctx, account)
	if err != nil || string(got) != "first" {
		t.Fatal("duplicate changed the original item")
	}
}
