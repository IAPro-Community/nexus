package usagegen

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func setupDataDir(t *testing.T) string {
	t.Helper()
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	return data
}

func createRoot(t *testing.T, data, provider, profile string, withMetadata bool) string {
	t.Helper()
	root := filepath.Join(data, "profiles", provider, profile)
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if withMetadata {
		if err := os.WriteFile(filepath.Join(root, profileFileName), []byte("{}\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestScopeSerializesConcurrentIdentitySwitches(t *testing.T) {
	setupDataDir(t)
	const provider, name, workers = "gen-test", "work", 6
	createRoot(t, os.Getenv("NEXUS_DATA_DIR"), provider, name, true)

	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			_, err := Scope(provider, name, "identity-"+string(rune('a'+i))+"@example.test")
			errs <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("scope: %v", err)
		}
	}

	record, found := readRecord(mustRoot(t, provider, name))
	if !found {
		t.Fatal("scope record missing")
	}
	// Every identity switch is applied exactly once: a lost update between two
	// read-modify-write passes would collapse two increments into one.
	wantVersion := strconv.Itoa(workers)
	if record.IdentityVersion != wantVersion {
		t.Fatalf("identity version = %q, want %q (lost update)", record.IdentityVersion, wantVersion)
	}
	if len(record.IdentityHistory) != workers-1 {
		t.Fatalf("identity history = %v, want %d identities", record.IdentityHistory, workers-1)
	}
}

func mustRoot(t *testing.T, provider, name string) string {
	t.Helper()
	root := filepath.Join(os.Getenv("NEXUS_DATA_DIR"), "profiles", provider, name)
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("root %s: %v", root, err)
	}
	return root
}

func TestGuardRejectsSupersededGeneration(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "work"
	root := createRoot(t, data, provider, name, true)

	scope, err := Scope(provider, name, "first@example.test")
	if err != nil {
		t.Fatal(err)
	}
	written := 0
	if err := Guard(scope, func() error {
		written++
		return os.WriteFile(filepath.Join(root, "usage.json"), []byte("{}\n"), 0600)
	}); err != nil {
		t.Fatalf("current generation must be writable: %v", err)
	}
	if written != 1 {
		t.Fatalf("save ran %d times, want 1", written)
	}

	// Deleting and recreating the root invalidates the captured generation.
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	createRoot(t, data, provider, name, true)
	if _, err := Scope(provider, name, "first@example.test"); err != nil {
		t.Fatal(err)
	}
	err = Guard(scope, func() error {
		written++
		return os.WriteFile(filepath.Join(root, "usage.json"), []byte("{}\n"), 0600)
	})
	if !errors.Is(err, ErrSuperseded) {
		t.Fatalf("guard accepted a superseded generation: %v", err)
	}
	if written != 1 {
		t.Fatal("save ran for a superseded generation")
	}
}

func TestPersistRefusesDeletedAndUnrecordedRoots(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "legacy"
	root := createRoot(t, data, provider, name, false)

	// A verifiable scope must always match the durable record. A root without
	// profile.json carries no exemption: otherwise a recreated legacy root
	// would accept the previous generation's late write.
	scope := model.AccountScope{ProviderID: provider, ProfileID: name, AccountID: "account", IdentityVersion: "1"}
	usagePath := filepath.Join(root, "usage.json")
	err := Persist(scope, func() error {
		return os.WriteFile(usagePath, []byte("{}\n"), 0600)
	})
	if !errors.Is(err, ErrSuperseded) {
		t.Fatalf("persist accepted a scope that owns no durable record: %v", err)
	}
	if _, statErr := os.Stat(usagePath); !os.IsNotExist(statErr) {
		t.Fatalf("persist wrote for an unrecorded root (%v)", statErr)
	}

	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	err = Persist(scope, func() error {
		return os.MkdirAll(root, 0700)
	})
	if !errors.Is(err, ErrSuperseded) {
		t.Fatalf("persist recreated a deleted profile root: %v", err)
	}
	if _, statErr := os.Stat(root); !os.IsNotExist(statErr) {
		t.Fatalf("persist recreated the profile root (%v)", statErr)
	}
}

// TestPersistRejectsRecreatedRootWithoutMetadata covers the legacy-root escape
// hatch: a root recreated without profile.json must not accept a late write
// captured from the generation that was deleted.
func TestPersistRejectsRecreatedRootWithoutMetadata(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "recreated"
	root := createRoot(t, data, provider, name, true)
	oldScope, err := Scope(provider, name, "first@example.test")
	if err != nil {
		t.Fatal(err)
	}

	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	createRoot(t, data, provider, name, false)
	if _, err := Scope(provider, name, "first@example.test"); err != nil {
		t.Fatal(err)
	}

	written := false
	usagePath := filepath.Join(root, "usage.json")
	err = Persist(oldScope, func() error {
		written = true
		return os.WriteFile(usagePath, []byte("{}\n"), 0600)
	})
	if !errors.Is(err, ErrSuperseded) {
		t.Fatalf("persist accepted the previous generation of a recreated legacy root: %v", err)
	}
	if written {
		t.Fatal("save ran for a superseded legacy root")
	}
	if _, statErr := os.Stat(usagePath); !os.IsNotExist(statErr) {
		t.Fatalf("superseded legacy write reached the cache (%v)", statErr)
	}
}

func TestPersistKeepsSnapshotUnderGuardedSection(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "work"
	createRoot(t, data, provider, name, true)
	scope, err := Scope(provider, name, "work@example.test")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(data, "profiles", provider, name, "usage.json")
	snap := model.UsageSnapshot{Status: model.UsageLive, Account: "work@example.test"}
	if err := Persist(scope, func() error {
		payload, marshalErr := json.Marshal(snap)
		if marshalErr != nil {
			return marshalErr
		}
		return os.WriteFile(path, payload, 0600)
	}); err != nil {
		t.Fatalf("persist: %v", err)
	}
	persisted, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("guarded write did not reach the cache: %v", err)
	}
	var decoded model.UsageSnapshot
	if err := json.Unmarshal(persisted, &decoded); err != nil || decoded.Account != "work@example.test" {
		t.Fatalf("cache content = %q (%v)", persisted, err)
	}
}

func TestCurrentNeverCreatesState(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "absent"
	if _, ok := Current(provider, name); ok {
		t.Fatal("absent profile reported a current scope")
	}
	if _, ok := ReadGeneration(provider, name); ok {
		t.Fatal("absent profile reported a generation")
	}
	if _, err := os.Stat(filepath.Join(data, "profiles", provider, name)); !os.IsNotExist(err) {
		t.Fatalf("read-only helpers created the profile root (%v)", err)
	}
}

func TestIsCurrentRequiresMatchingVersion(t *testing.T) {
	data := setupDataDir(t)
	const provider, name = "gen-test", "work"
	createRoot(t, data, provider, name, true)
	first, err := Scope(provider, name, "a@example.test")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Scope(provider, name, "b@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if IsCurrent(first) {
		t.Fatal("previous identity version still reported as current")
	}
	if !IsCurrent(second) {
		t.Fatal("current identity version rejected")
	}
	stale := second
	stale.IdentityVersion = "99"
	if IsCurrent(stale) {
		t.Fatal("unknown identity version reported as current")
	}
}

func TestReadGenerationFailsClosedWhenLockUnavailable(t *testing.T) {
	data := setupDataDir(t)
	createRoot(t, data, "gen-test", "work", true)
	if _, err := Scope("gen-test", "work", "synthetic@example.test"); err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(data, lockFileName)
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(lock, 0700); err != nil {
		t.Fatal(err)
	}
	if scope, ok := ReadGeneration("gen-test", "work"); ok {
		t.Fatalf("lock failure exposed an unprotected generation: %+v", scope)
	}
}
