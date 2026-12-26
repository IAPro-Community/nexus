package security

import (
	"bytes"
	"context"
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

func TestWindowsRemoteIdentityVault(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	vault, err := NewWindowsRemoteIdentityVault(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := remoteconnect.LoadIdentity(ctx, vault); !errors.Is(err, remoteconnect.ErrIdentityMissing) {
		t.Fatal("missing identity did not fail closed")
	}
	first, err := remoteconnect.ProvisionIdentity(ctx, vault)
	if err != nil {
		t.Fatal(err)
	}
	public, err := first.Enrollment()
	if err != nil {
		t.Fatal(err)
	}
	reopened, err := NewWindowsRemoteIdentityVault(dir)
	if err != nil {
		t.Fatal(err)
	}
	loaded, err := remoteconnect.LoadIdentity(ctx, reopened)
	if err != nil {
		t.Fatal(err)
	}
	again, err := loaded.Enrollment()
	if err != nil || again != public {
		t.Fatal("identity changed after opening the vault again")
	}
	plain, err := vault.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(plain)
	cipher, err := os.ReadFile(vault.path)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cipher, plain) {
		t.Fatal("vault file contains plaintext identity")
	}
	if _, err := remoteconnect.ProvisionIdentity(ctx, reopened); !errors.Is(err, remoteconnect.ErrIdentityExists) {
		t.Fatal("vault allowed identity replacement")
	}
	if err := os.WriteFile(vault.path, []byte("corrupt ciphertext"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := remoteconnect.LoadIdentity(ctx, reopened); !errors.Is(err, remoteconnect.ErrIdentityVault) {
		t.Fatal("corruption was not distinguished from absence")
	}
	if _, err := remoteconnect.ProvisionIdentity(ctx, reopened); !errors.Is(err, remoteconnect.ErrIdentityExists) {
		t.Fatal("corrupt identity was silently overwritten")
	}
}

func TestWindowsRemoteIdentityVaultConcurrentCreation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	errs := make(chan error, 8)
	var wg sync.WaitGroup
	for i := 0; i < cap(errs); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := NewWindowsRemoteIdentityVault(dir)
			if err == nil {
				_, err = remoteconnect.ProvisionIdentity(ctx, v)
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	success := 0
	for err := range errs {
		if err == nil {
			success++
		} else if !errors.Is(err, remoteconnect.ErrIdentityExists) {
			t.Fatalf("unexpected concurrent provision failure: %v", err)
		}
	}
	if success != 1 {
		t.Fatalf("expected exactly one provision, got %d", success)
	}
}
