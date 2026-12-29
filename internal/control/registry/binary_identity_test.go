package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBinaryFingerprintDetectsInPlaceReplacement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "provider")
	if err := os.WriteFile(path, []byte("old"), 0700); err != nil {
		t.Fatal(err)
	}
	fingerprint, err := BinaryFingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("new"), 0700); err != nil {
		t.Fatal(err)
	}
	// The memo is keyed by the on-disk version. Windows defers the last-write
	// timestamp update, so the version marker is committed explicitly here:
	// without it the replacement can stay invisible to the memo for an
	// arbitrary amount of time on NTFS.
	commitVersionMarker(t, path)
	changed, err := BinaryFingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	if changed == fingerprint {
		t.Fatal("expected an in-place replacement to change the fingerprint")
	}
}

// TestBinaryFingerprintDetectsReplacementFileWithSameVersion proves a file
// replaced by another file that repeats the size and the timestamp of the old
// one still gets a new fingerprint: the file identity changed.
func TestBinaryFingerprintDetectsReplacementFileWithSameVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "provider")
	if err := os.WriteFile(path, []byte("old"), 0700); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	fingerprint, err := BinaryFingerprint(path)
	if err != nil {
		t.Fatal(err)
	}

	replacement := filepath.Join(filepath.Dir(path), "provider.new")
	if err := os.WriteFile(replacement, []byte("new"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(replacement, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(replacement, path); err != nil {
		t.Fatal(err)
	}

	changed, err := BinaryFingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	if changed == fingerprint {
		t.Fatal("expected a replaced file to change the fingerprint")
	}
}

// commitVersionMarker moves the version marker of a file forward so a rewrite
// is observable to the fingerprint memo on every platform.
func commitVersionMarker(t *testing.T, path string) {
	t.Helper()
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatalf("commit version marker: %v", err)
	}
}

// TestValidateAttachCompatibilityUsesLiveProcessNotBinaryFingerprint proves
// recorded binary identity is diagnostic provenance, not an attach gate: a
// live host survives a Nexus upgrade. Cross-process attach additionally proves
// process identity over IPC; this helper only checks registry-local liveness.
func TestValidateAttachCompatibilityUsesLiveProcessNotBinaryFingerprint(t *testing.T) {
	session := RuntimeSession{
		RuntimeID:                 "legacy",
		State:                     StateRunning,
		Transport:                 "ipc",
		PID:                       os.Getpid(),
		HostPID:                   os.Getpid(),
		HostGeneration:            time.Now().UnixNano(),
		HostBinaryPath:            "/missing/old-nexus",
		HostBinaryFingerprint:     "deadbeef",
		ProviderBinaryPath:        "/missing/old-provider",
		ProviderBinaryFingerprint: "cafebabe",
	}
	if err := ValidateAttachCompatibility(session); err != nil {
		t.Fatalf("live runtime with old binary provenance rejected: %v", err)
	}
	recoverable := session
	recoverable.State = StateStale
	if err := ValidateAttachCompatibility(recoverable); err != nil {
		t.Fatalf("live STALE runtime must remain locally attachable for recovery: %v", err)
	}
}

func TestValidateAttachCompatibilityRejectsDeadHost(t *testing.T) {
	session := RuntimeSession{
		RuntimeID: "dead-host",
		State:     StateRunning,
		Transport: "ipc",
		PID:       os.Getpid(),
		HostPID:   99999999,
	}
	if err := ValidateAttachCompatibility(session); err == nil || !strings.Contains(err.Error(), "host") {
		t.Fatalf("expected dead host rejection, got %v", err)
	}
}

// TestBinaryFingerprintMemoizesPerOnDiskVersion pins the fingerprint memo:
// repeated hashing of the same on-disk version (same path, size and mtime)
// must not re-read the binary, while a genuinely different version re-hashes
// and a removed binary still fails.
func TestBinaryFingerprintMemoizesPerOnDiskVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nexus")
	if err := os.WriteFile(path, []byte("nexus-binary-v1"), 0700); err != nil {
		t.Fatal(err)
	}
	first, err := BinaryFingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	// Same on-disk version (identical size and mtime): the memo returns the
	// hash it already computed instead of reading the file again.
	if err := os.WriteFile(path, []byte("nexus-binary-vX"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	cached, err := BinaryFingerprint(path)
	if err != nil {
		t.Fatalf("memoized fingerprint must resolve, got %v", err)
	}
	if cached != first {
		t.Fatalf("memoized fingerprint changed: %q != %q", cached, first)
	}

	// A different on-disk version must invalidate the memo.
	future := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	second, err := BinaryFingerprint(path)
	if err != nil {
		t.Fatal(err)
	}
	if second == first {
		t.Fatal("fingerprint of a different on-disk version must differ")
	}

	// A removed binary still fails.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := BinaryFingerprint(path); err == nil {
		t.Fatal("expected missing binary to fail the fingerprint read")
	}
}
