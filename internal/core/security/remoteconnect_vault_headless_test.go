package security

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

type stubIdentityVault struct {
	loadPayload []byte
	loadErr     error
	createCalls int
}

func (s *stubIdentityVault) Load(context.Context) ([]byte, error) { return s.loadPayload, s.loadErr }
func (s *stubIdentityVault) Create(context.Context, []byte) error {
	s.createCalls++
	return nil
}

func TestHeadlessVaultSealLoadAndPermissions(t *testing.T) {
	dir := t.TempDir()
	want := []byte("secret-remote-identity-payload-v1")
	sealedPath, err := SealHeadlessRemoteIdentity(context.Background(), dir, want, "")
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	if !HasSealedHeadlessRemoteIdentity(dir) {
		t.Fatal("expected sealed vault to be detected")
	}

	got, err := LoadHeadlessRemoteIdentity(context.Background(), dir, "")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("payload mismatch")
	}

	// Reject world-readable key file on Unix.
	if runtime.GOOS != "windows" {
		keyPath := filepath.Join(dir, headlessVaultKeyFile)
		if err := os.Chmod(keyPath, 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadHeadlessRemoteIdentity(context.Background(), dir, ""); !errors.Is(err, remoteconnect.ErrIdentityVault) {
			t.Fatalf("expected ErrIdentityVault for loose permissions, got %v", err)
		}
		if err := os.Chmod(keyPath, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	// Reject tampered sealed blob.
	raw, err := os.ReadFile(sealedPath)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xff
	if err := os.WriteFile(sealedPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadHeadlessRemoteIdentity(context.Background(), dir, ""); !errors.Is(err, remoteconnect.ErrIdentityVault) {
		t.Fatalf("expected ErrIdentityVault for tampered ciphertext, got %v", err)
	}

	if err := RemoveSealedHeadlessRemoteIdentity(dir); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if HasSealedHeadlessRemoteIdentity(dir) {
		t.Fatal("expected sealed vault to be removed")
	}
}

func TestFallbackRemoteIdentityVaultRules(t *testing.T) {
	dir := t.TempDir()
	sealed := []byte("sealed-payload")
	if _, err := SealHeadlessRemoteIdentity(context.Background(), dir, sealed, ""); err != nil {
		t.Fatal(err)
	}

	// 1. Keyring works -> returns primary payload, ignores sealed.
	primaryOK := &stubIdentityVault{loadPayload: []byte("keyring-payload")}
	got, err := NewFallbackRemoteIdentityVault(primaryOK, dir).Load(context.Background())
	if err != nil || string(got) != "keyring-payload" {
		t.Fatalf("expected keyring payload, got %q err=%v", got, err)
	}

	// 2. Keyring explicitly missing -> does NOT fall back.
	primaryMissing := &stubIdentityVault{loadErr: remoteconnect.ErrIdentityMissing}
	if _, err := NewFallbackRemoteIdentityVault(primaryMissing, dir).Load(context.Background()); !errors.Is(err, remoteconnect.ErrIdentityMissing) {
		t.Fatalf("expected ErrIdentityMissing, got %v", err)
	}

	// 3. Keyring locked/unavailable (ErrIdentityVault) -> falls back to sealed.
	primaryLocked := &stubIdentityVault{loadErr: remoteconnect.ErrIdentityVault}
	got, err = NewFallbackRemoteIdentityVault(primaryLocked, dir).Load(context.Background())
	if err != nil || !bytes.Equal(got, sealed) {
		t.Fatalf("expected sealed fallback payload, got %q err=%v", got, err)
	}

	// 4. Create always goes to primary.
	if err := NewFallbackRemoteIdentityVault(primaryOK, dir).Create(context.Background(), []byte("x")); err != nil {
		t.Fatal(err)
	}
	if primaryOK.createCalls != 1 {
		t.Fatalf("createCalls = %d, want 1", primaryOK.createCalls)
	}
}
