// Package usagegen owns the durable identity generation of a profile root and
// the locks that keep usage observations from outliving the credentials that
// produced them.
//
// Two locks are used together:
//
//   - an in-process mutex serializes every critical section of this binary;
//   - an advisory lock on <data dir>/identity.lock serializes every Nexus
//     process sharing the data directory.
//
// The identity file deliberately lives outside profile roots: deleting or
// renaming a profile moves its root, so a lock inside the root could not
// protect the move itself.
//
// Lock order is always usagegen → quota cache mutex. Callers MUST NOT call
// back into this package while holding another package's cache mutex.
package usagegen

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/steadyread"
)

// Record is the durable identity record kept in account-scope.json. It is
// deliberately separate from profile.json so older profile metadata remains
// readable and legacy snapshots can be quarantined.
type Record struct {
	AccountID       string   `json:"account_id"`
	IdentityVersion string   `json:"identity_version"`
	Identity        string   `json:"identity,omitempty"`
	IdentityHistory []string `json:"identity_history,omitempty"`
}

// ErrSuperseded reports that an observation was captured for a generation that
// no longer owns the profile root: the profile was deleted, recreated under the
// same name, renamed or re-authenticated while the read was in flight.
var ErrSuperseded = errors.New("usage generation superseded")

const (
	maxIdentityHistory = 8
	scopeFileName      = "account-scope.json"
	lockFileName       = "identity.lock"
	profileFileName    = "profile.json"
)

// processMu serializes the critical sections of this binary. It is a plain
// mutex: every entry point takes it once and the *Within helpers exist for the
// paths that already hold it, so no goroutine ever re-enters it.
var processMu sync.Mutex

// WithLock runs fn inside the critical section protected by the in-process
// mutex and by the cross-process identity lock.
//
// It must not be re-entered: use the *Within helpers from fn instead.
func WithLock(fn func() error) error {
	processMu.Lock()
	defer processMu.Unlock()
	dataDir, err := config.DataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return err
	}
	unlock, err := lockFile(filepath.Join(dataDir, lockFileName))
	if err != nil {
		return err
	}
	defer unlock()
	return fn()
}

// withReadLock is WithLock for read-only helpers. It never creates the data
// directory or the lock file: when either is absent there is no profile to read
// (and no concurrent writer that could be holding the lock), so the helpers
// report "absent" instead of materializing state on a read path.
func withReadLock(fn func()) {
	processMu.Lock()
	defer processMu.Unlock()
	dataDir, err := config.DataDir()
	if err != nil {
		return
	}
	lockPath := filepath.Join(dataDir, lockFileName)
	if _, err := os.Stat(lockPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// An atomic record read remains safe before the first lock exists.
			fn()
		}
		return
	}
	unlock, err := lockFile(lockPath)
	if err != nil {
		return
	}
	defer unlock()
	fn()
}

// Scope returns the stable scope for a profile root. An empty identity never
// upgrades an unknown account into an attributed observation. When a verified
// identity changes, a new identity version is created.
//
// A legacy record with an account ID but no identity version receives the
// stable version 1. That makes the root verifiable without pretending an
// identity switch occurred, so its scoped usage cache remains usable.
//
// The whole read-modify-write of account-scope.json runs inside the locks: two
// processes must never compute a version from the same stale record and then
// overwrite each other.
func Scope(provider, profileName, authenticatedIdentity string) (model.AccountScope, error) {
	var scope model.AccountScope
	err := WithLock(func() error {
		var err error
		scope, err = ScopeWithin(provider, profileName, authenticatedIdentity)
		return err
	})
	return scope, err
}

// ScopeWithin is Scope for callers that already hold WithLock.
func ScopeWithin(provider, profileName, authenticatedIdentity string) (model.AccountScope, error) {
	root, err := config.ProfileRoot(provider, profileName)
	if err != nil {
		return model.AccountScope{}, err
	}
	path := filepath.Join(root, scopeFileName)
	var record Record
	fileExisted := false
	data, readErr := steadyread.File(path)
	if readErr == nil {
		if len(strings.TrimSpace(string(data))) == 0 {
			return model.AccountScope{}, fmt.Errorf("read account scope: empty record")
		}
		if err := json.Unmarshal(data, &record); err != nil {
			return model.AccountScope{}, fmt.Errorf("read account scope: %w", err)
		}
		fileExisted = true
	} else if !errors.Is(readErr, os.ErrNotExist) {
		return model.AccountScope{}, fmt.Errorf("read account scope: %w", readErr)
	}
	dirty := !fileExisted
	normalizedHistory := normalizeIdentityHistory(record.IdentityHistory)
	if len(normalizedHistory) != len(record.IdentityHistory) {
		dirty = true
	}
	record.IdentityHistory = normalizedHistory
	identity := strings.TrimSpace(authenticatedIdentity)
	if record.AccountID == "" {
		record.AccountID, err = randomID()
		if err != nil {
			return model.AccountScope{}, err
		}
		record.IdentityVersion = "1"
		dirty = true
	}
	if record.AccountID != "" && record.IdentityVersion == "" {
		// Legacy records predate durable identity versions. Give them the same
		// stable version a newly created record receives, so the scope becomes
		// verifiable without pretending that an identity switch occurred.
		record.IdentityVersion = "1"
		dirty = true
	}
	if identity != "" && record.Identity != "" && !strings.EqualFold(identity, record.Identity) {
		record.IdentityHistory = rememberIdentity(record.IdentityHistory, record.Identity)
		record.IdentityVersion = incrementVersion(record.IdentityVersion)
		dirty = true
	}
	if identity != "" && identity != record.Identity {
		record.Identity = identity
		dirty = true
	}
	if dirty {
		if err := writeRecord(root, path, record); err != nil {
			return model.AccountScope{}, err
		}
	}
	// Keep the durable local account id for future registration, but do not
	// expose an attributable scope until an authenticated identity is known.
	identityVersion := ""
	if record.Identity != "" {
		identityVersion = record.IdentityVersion
	}
	return model.AccountScope{
		ProviderID:      provider,
		ProfileID:       profileName,
		AccountID:       record.AccountID,
		IdentityVersion: identityVersion,
	}, nil
}

func writeRecord(root, path string, record Record) error {
	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	tmpFile, err := os.CreateTemp(root, "account-scope.tmp.*")
	if err != nil {
		return err
	}
	tempPath := tmpFile.Name()
	if err := tmpFile.Chmod(0600); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if _, err := tmpFile.Write(append(data, '\n')); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	return nil
}

// ReadGeneration returns the durable generation recorded for a profile root and
// whether the profile currently exists. It never creates or mutates anything,
// so callers capture it before and after a live probe to detect deletion,
// recreation or an identity switch in flight. The returned scope is a
// generation token: IdentityVersion mirrors the raw record even while no
// identity is associated.
func ReadGeneration(provider, profileName string) (model.AccountScope, bool) {
	var (
		scope model.AccountScope
		found bool
	)
	withReadLock(func() {
		scope, found = readGenerationWithin(provider, profileName)
	})
	return scope, found
}

// ReadGenerationWithin is ReadGeneration for callers that already hold the
// cross-process lock via WithLock.
func ReadGenerationWithin(provider, profileName string) (model.AccountScope, bool) {
	return readGenerationWithin(provider, profileName)
}

func readGenerationWithin(provider, profileName string) (model.AccountScope, bool) {
	root, err := config.ProfileRoot(provider, profileName)
	if err != nil {
		return model.AccountScope{ProviderID: provider, ProfileID: profileName}, false
	}
	if !profileRootExists(root) {
		return model.AccountScope{ProviderID: provider, ProfileID: profileName}, false
	}
	record, found := readRecord(root)
	return model.AccountScope{
		ProviderID:      provider,
		ProfileID:       profileName,
		AccountID:       record.AccountID,
		IdentityVersion: record.IdentityVersion,
	}, found
}

// Current returns the durable scope of an existing profile without creating,
// adopting or bumping anything. Attribution comparisons must use it instead of
// Scope: a late read that resolves a superseded identity would otherwise
// rewrite the record and invalidate the live generation.
func Current(provider, profileName string) (model.AccountScope, bool) {
	var (
		scope model.AccountScope
		found bool
	)
	withReadLock(func() {
		scope, found = currentWithin(provider, profileName)
	})
	return scope, found
}

func currentWithin(provider, profileName string) (model.AccountScope, bool) {
	root, err := config.ProfileRoot(provider, profileName)
	if err != nil || !profileRootExists(root) {
		return model.AccountScope{}, false
	}
	record, found := readRecord(root)
	if !found || record.AccountID == "" || record.Identity == "" {
		return model.AccountScope{}, false
	}
	return model.AccountScope{
		ProviderID:      provider,
		ProfileID:       profileName,
		AccountID:       record.AccountID,
		IdentityVersion: record.IdentityVersion,
	}, true
}

// IsCurrent reports whether scope still owns the profile root.
func IsCurrent(scope model.AccountScope) bool {
	current := false
	withReadLock(func() {
		current = IsCurrentWithin(scope)
	})
	return current
}

// IsCurrentWithin is IsCurrent for callers that already hold WithLock.
func IsCurrentWithin(scope model.AccountScope) bool {
	if !scope.Verifiable() {
		return false
	}
	root, err := config.ProfileRoot(scope.ProviderID, scope.ProfileID)
	if err != nil || !profileRootExists(root) {
		return false
	}
	record, found := readRecord(root)
	if !found || record.AccountID == "" {
		return false
	}
	return record.AccountID == scope.AccountID && record.IdentityVersion == scope.IdentityVersion
}

// Guard runs save only while scope still owns the profile root, holding both
// locks around the revalidation and the write itself. Because the write is in
// the same critical section as the check, a delete/recreate in another Nexus
// process cannot slip between them.
//
// When the generation changes while the write is already committed — only
// possible for a binary that does not participate in the protocol — the file
// written under the superseded scope is removed so it can never be served.
func Guard(scope model.AccountScope, save func() error) error {
	if !scope.Verifiable() || save == nil {
		return ErrSuperseded
	}
	return WithLock(func() error {
		if !IsCurrentWithin(scope) {
			return ErrSuperseded
		}
		if err := save(); err != nil {
			return err
		}
		if !IsCurrentWithin(scope) {
			discardSupersededSnapshot(scope)
			return ErrSuperseded
		}
		return nil
	})
}

// Persist is the write guard for adapters and batch refreshes that receive a
// scope from the profile registry instead of capturing it in this process.
//
// Every root follows Guard's contract: the durable record and profile.json must
// still exist and the scope must match them. There is no profile.json
// exemption; treating its absence as "no generation claim" let a late write
// revive a recreated legacy root.
func Persist(scope model.AccountScope, save func() error) error {
	return Guard(scope, save)
}

// discardSupersededSnapshot removes a cache file that still carries scope after
// that generation stopped owning the profile. A newer generation's own snapshot
// is never touched because its scope key differs.
func discardSupersededSnapshot(scope model.AccountScope) {
	root, err := config.ProfileRoot(scope.ProviderID, scope.ProfileID)
	if err != nil {
		return
	}
	path := filepath.Join(root, "usage.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var snap model.UsageSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return
	}
	if !snap.AccountScope.Verifiable() || snap.AccountScope.Key() != scope.Key() {
		return
	}
	_ = os.Remove(path)
}

// ContainsIdentity reports whether accountID's record still lists identity as
// one of its historical identities.
func ContainsIdentity(provider, profileName, accountID, identity string) bool {
	identity = strings.TrimSpace(identity)
	if identity == "" {
		return false
	}
	found := false
	withReadLock(func() {
		root, err := config.ProfileRoot(provider, profileName)
		if err != nil {
			return
		}
		record, ok := readRecord(root)
		if !ok || record.AccountID != accountID {
			return
		}
		for _, historical := range record.IdentityHistory {
			if strings.EqualFold(strings.TrimSpace(historical), identity) {
				found = true
				return
			}
		}
	})
	return found
}

func readRecord(root string) (Record, bool) {
	data, err := steadyread.File(filepath.Join(root, scopeFileName))
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return Record{}, false
	}
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, false
	}
	return record, true
}

func profileRootExists(root string) bool {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return false
	}
	if _, err := os.Stat(filepath.Join(root, profileFileName)); err != nil {
		return false
	}
	return true
}

func rememberIdentity(history []string, identity string) []string {
	history = normalizeIdentityHistory(history)
	identity = strings.TrimSpace(identity)
	if identity == "" {
		return history
	}
	for _, known := range history {
		if strings.EqualFold(strings.TrimSpace(known), identity) {
			return history
		}
	}
	history = append(history, identity)
	if len(history) > maxIdentityHistory {
		history = history[len(history)-maxIdentityHistory:]
	}
	return history
}

func normalizeIdentityHistory(history []string) []string {
	normalized := make([]string, 0, len(history))
	for _, identity := range history {
		identity = strings.TrimSpace(identity)
		if identity == "" {
			continue
		}
		duplicate := false
		for _, known := range normalized {
			if strings.EqualFold(known, identity) {
				duplicate = true
				break
			}
		}
		if !duplicate {
			normalized = append(normalized, identity)
		}
	}
	if len(normalized) > maxIdentityHistory {
		normalized = normalized[len(normalized)-maxIdentityHistory:]
	}
	return normalized
}

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate account scope id: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func incrementVersion(version string) string {
	var n int
	if _, err := fmt.Sscanf(version, "%d", &n); err != nil || n < 1 {
		n = 1
	}
	return fmt.Sprintf("%d", n+1)
}
