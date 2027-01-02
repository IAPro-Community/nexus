package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// fingerprintCacheKey identifies one immutable on-disk version of a binary. A
// rewrite changes size or mtime (NTFS mtime resolution is 100ns), so a stale
// entry is never returned for replaced content.
type fingerprintCacheKey struct {
	path    string
	size    int64
	modTime time.Time
}

// fingerprintCacheEntry keeps the file identity of the version that was hashed.
// A replacement file can repeat the path, the size and the timestamp of the
// file it replaces, so the identity is what proves the cached hash still
// belongs to the file that is on disk now.
type fingerprintCacheEntry struct {
	fingerprint string
	info        os.FileInfo
}

var (
	fingerprintCacheMu sync.Mutex
	fingerprintCache   = map[fingerprintCacheKey]fingerprintCacheEntry{}
)

// cachedBinaryFingerprint resolves a cached fingerprint for the exact on-disk
// version being read, when present.
func cachedBinaryFingerprint(path string, info os.FileInfo) (string, bool) {
	key := fingerprintCacheKey{
		path:    normalizedExecutablePath(path),
		size:    info.Size(),
		modTime: info.ModTime(),
	}
	fingerprintCacheMu.Lock()
	defer fingerprintCacheMu.Unlock()
	entry, ok := fingerprintCache[key]
	if !ok {
		return "", false
	}
	if !os.SameFile(entry.info, info) {
		// Another file now occupies the path with the same size and
		// timestamp: the cached hash describes a file that is gone.
		delete(fingerprintCache, key)
		return "", false
	}
	return entry.fingerprint, true
}

func storeBinaryFingerprint(path string, info os.FileInfo, fingerprint string) {
	key := fingerprintCacheKey{
		path:    normalizedExecutablePath(path),
		size:    info.Size(),
		modTime: info.ModTime(),
	}
	fingerprintCacheMu.Lock()
	defer fingerprintCacheMu.Unlock()
	fingerprintCache[key] = fingerprintCacheEntry{fingerprint: fingerprint, info: info}
}

// BinaryFingerprint is a content identity, not a timestamp. It detects an
// in-place upgrade at the same path as well as a removed executable. The
// content hash is memoized per on-disk version (path, size, mtime and file
// identity) so repeated identity recordings of the same executable do not
// re-read a multi-megabyte binary.
func BinaryFingerprint(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", errors.New("binary path is empty")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	// The identity is read from the open handle on purpose: a path lookup can
	// return the file index cached by the directory entry, which still points
	// at the file the path used to hold.
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if cached, ok := cachedBinaryFingerprint(path, info); ok {
		return cached, nil
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	fingerprint := hex.EncodeToString(hash.Sum(nil))
	storeBinaryFingerprint(path, info, fingerprint)
	return fingerprint, nil
}

func normalizedExecutablePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	return filepath.Clean(path)
}

// ValidateAttachCompatibility performs registry-local liveness checks for
// diagnostics and test fixtures. Cross-process attach must still prove the
// live SessionHost process identity through IPC (ValidateLiveProcessIdentity);
// recorded binary fingerprints are diagnostic provenance, not a compatibility
// gate, so upgrading Nexus never invalidates an already-running session.
func ValidateAttachCompatibility(session RuntimeSession) error {
	if session.Transport == "mock" {
		return nil
	}
	if !session.IsActive() && session.State != StateStale {
		return fmt.Errorf("runtime state is %s", session.State)
	}
	if !session.HostLive() {
		return errors.New("runtime host is not live or its generation no longer matches")
	}
	if session.HostPID <= 0 {
		return errors.New("runtime host PID is missing")
	}
	if session.PID <= 0 || !IsProcessAlive(session.PID) {
		return errors.New("runtime provider PID is not alive")
	}
	return nil
}
