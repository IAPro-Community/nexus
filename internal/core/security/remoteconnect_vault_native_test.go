//go:build linux || darwin

package security

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

type testIdentityKeyring struct {
	mu         sync.Mutex
	values     map[string][]byte
	getCalls   int
	getErr     error
	setErr     error
	closeCalls int
}

func (s *testIdentityKeyring) Get(_ context.Context, account string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.getCalls++
	if s.getErr != nil {
		return nil, s.getErr
	}
	value, ok := s.values[account]
	if !ok {
		return nil, errRemoteIdentityMissing
	}
	return append([]byte(nil), value...), nil
}

func (s *testIdentityKeyring) Set(_ context.Context, account string, value []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.setErr != nil {
		return s.setErr
	}
	s.values[account] = append([]byte(nil), value...)
	return nil
}

func (s *testIdentityKeyring) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closeCalls++
	return nil
}

func (s *testIdentityKeyring) closes() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closeCalls
}

func TestRunRemoteVaultOperationRequiresConfirmedAbsenceAndIsCreateOnly(t *testing.T) {
	dir := t.TempDir()
	store := &testIdentityKeyring{values: make(map[string][]byte)}
	open := func(string) (identityKeyring, error) { return store, nil }
	locks := make(map[string]*sync.Mutex)
	var locksMu sync.Mutex
	lock := func(ctx context.Context, path string) (func(), error) {
		locksMu.Lock()
		mutex := locks[path]
		if mutex == nil {
			mutex = &sync.Mutex{}
			locks[path] = mutex
		}
		locksMu.Unlock()
		for !mutex.TryLock() {
			timer := time.NewTimer(time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return nil, ctx.Err()
			case <-timer.C:
			}
		}
		return mutex.Unlock, nil
	}
	request := remoteVaultRequest{Operation: "create", DataDir: dir, Payload: []byte("identity-payload")}
	if got := runRemoteVaultOperation(context.Background(), request, open, lock); got.Status != "ok" {
		t.Fatalf("first create status = %q, want ok", got.Status)
	}
	if got := runRemoteVaultOperation(context.Background(), request, open, lock); got.Status != "exists" {
		t.Fatalf("second create status = %q, want exists", got.Status)
	}
	loaded := runRemoteVaultOperation(context.Background(), remoteVaultRequest{Operation: "load", DataDir: dir}, open, lock)
	if loaded.Status != "ok" || !bytes.Equal(loaded.Payload, request.Payload) {
		t.Fatal("stored identity did not round-trip")
	}
	clear(loaded.Payload)
}

func TestRunRemoteVaultOperationDoesNotTreatKeyringFailureAsMissing(t *testing.T) {
	dir := t.TempDir()
	store := &testIdentityKeyring{values: make(map[string][]byte), getErr: errors.New("lookup failed")}
	open := func(string) (identityKeyring, error) { return store, nil }
	lock := func(context.Context, string) (func(), error) { return func() {}, nil }
	request := remoteVaultRequest{Operation: "create", DataDir: dir, Payload: []byte("identity-payload")}
	if got := runRemoteVaultOperation(context.Background(), request, open, lock); got.Status != "error" {
		t.Fatalf("wrapped keyring failure status = %q, want error", got.Status)
	}
	if len(store.values) != 0 {
		t.Fatal("failed keyring probe wrote an identity")
	}
}

func TestCreateRemoteIdentityDoesNotReconcileBeforeWriteAttempt(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("same-identity-payload")
	accountHash := sha256.Sum256([]byte(dir))
	account := hex.EncodeToString(accountHash[:])
	store := &testIdentityKeyring{values: map[string][]byte{account: append([]byte(nil), payload...)}}
	open := func(string) (identityKeyring, error) { return store, nil }
	lockFailure := errors.New("installation lock unavailable")
	lock := func(context.Context, string) (func(), error) { return nil, lockFailure }
	if err := createRemoteIdentity(context.Background(), dir, payload, open, lock); !errors.Is(err, remoteconnect.ErrIdentityVault) {
		t.Fatalf("creation with a failed lock returned %v, want vault error", err)
	}
	if store.getCalls != 0 {
		t.Fatal("creation reconciled a pre-existing equal payload without attempting a write")
	}
}

func TestLockRemotePresenceContextWaitsForAndHonorsCancellation(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	unlock, err := LockRemotePresence(dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer cancel()
	if _, err := lockNativeIdentityVault(ctx, dir); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("lock wait error = %v, want context deadline", err)
	}
	unlock()
	if unlockAgain, err := LockRemotePresence(dir); err != nil {
		t.Fatalf("lock was not released: %v", err)
	} else {
		unlockAgain()
	}
}

func TestSystemRemoteIdentityVaultRejectsRelativeDirectory(t *testing.T) {
	if _, err := NewSystemRemoteIdentityVault("relative"); !errors.Is(err, remoteconnect.ErrIdentityVault) {
		t.Fatalf("relative data directory error = %v", err)
	}
}

func TestSystemRemoteIdentityVaultCanonicalizesDirectoryAliases(t *testing.T) {
	dir := t.TempDir()
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(dir, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	canonical, err := NewSystemRemoteIdentityVault(dir)
	if err != nil {
		t.Fatal("canonical data directory was rejected")
	}
	viaAlias, err := NewSystemRemoteIdentityVault(alias)
	if err != nil {
		t.Fatal("aliased data directory was rejected")
	}
	if canonical.(*nativeRemoteIdentityVault).dataDir != viaAlias.(*nativeRemoteIdentityVault).dataDir {
		t.Fatal("physical installation aliases resolved to distinct native identities")
	}
}

func TestRemoteIdentityVaultLiveSecretService(t *testing.T) {
	if os.Getenv("NEXUS_TEST_REMOTE_NATIVE_VAULT") != "1" {
		t.Skip("set NEXUS_TEST_REMOTE_NATIVE_VAULT=1 to exercise the real OS keyring")
	}
	dataDir := t.TempDir()
	if err := os.Chmod(dataDir, 0700); err != nil {
		t.Fatal(err)
	}
	vault, err := NewSystemRemoteIdentityVault(dataDir)
	if err != nil {
		t.Fatal("native vault constructor failed")
	}
	if vault == nil {
		t.Fatal("native vault constructor returned nil")
	}
	nativeVault := vault.(*nativeRemoteIdentityVault)
	accountHash := sha256.Sum256([]byte(nativeVault.dataDir))
	account := hex.EncodeToString(accountHash[:])
	t.Cleanup(func() { cleanupRemoteIdentityTestItem(t, account) })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	payload := []byte("remote-connect-live-vault-check")
	if _, err := vault.Load(ctx); !errors.Is(err, remoteconnect.ErrIdentityMissing) {
		t.Fatalf("initial real credential-store load error = %v, want missing", err)
	}
	if err := vault.Create(ctx, payload); err != nil {
		t.Fatal("real credential-store create failed")
	}
	loaded, err := vault.Load(ctx)
	if err != nil || !bytes.Equal(loaded, payload) {
		t.Fatal("real credential-store round-trip failed")
	}
	clear(loaded)
	if err := vault.Create(ctx, []byte("different-identity-payload")); !errors.Is(err, remoteconnect.ErrIdentityExists) {
		t.Fatal("real credential-store allowed identity overwrite")
	}
}

// A store returned together with an open error must not leak its connection.
func TestRunRemoteVaultOperationClosesPartiallyOpenedStore(t *testing.T) {
	dir := t.TempDir()
	store := &testIdentityKeyring{}
	open := func(string) (identityKeyring, error) {
		return store, errors.New("partial open failure")
	}
	lock := func(context.Context, string) (func(), error) { return func() {}, nil }

	response := runRemoteVaultOperation(context.Background(), remoteVaultRequest{Operation: "load", DataDir: dir}, open, lock)
	if response.Status != "error" {
		t.Fatalf("partial open must report error, got %q", response.Status)
	}
	if got := store.closes(); got != 1 {
		t.Fatalf("partially opened store must be closed once, got %d", got)
	}
}

func TestNativeDuplicateRaceDoesNotReconcileAsOwnWrite(t *testing.T) {
	store := &testIdentityKeyring{values: map[string][]byte{}, setErr: remoteconnect.ErrIdentityExists}
	err := createRemoteIdentity(context.Background(), t.TempDir(), []byte("race"),
		func(string) (identityKeyring, error) { return store, nil },
		func(context.Context, string) (func(), error) { return func() {}, nil })
	if !errors.Is(err, remoteconnect.ErrIdentityExists) || store.getCalls != 1 {
		t.Fatalf("duplicate: %v, reads=%d", err, store.getCalls)
	}
}
