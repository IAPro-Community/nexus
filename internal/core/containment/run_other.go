//go:build !linux

package containment

import (
	"crypto/rand"
	"encoding/hex"
	"path/filepath"
)

// Supported reports whether this build implements a re-checkable containment
// primitive end to end. No other platform does yet, so every opaque reservation
// stays blocked until an operator recovers it.
func Supported() bool {
	return false
}

// NewRunID returns a random identifier that binds one containment run to its
// started record and its emptiness attestation.
func NewRunID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// RunPaths returns the durable evidence paths of one containment run inside the
// Nexus data directory. They live outside profile roots so a rename or a
// delete/recreate cannot erase evidence of work that may still be running.
func RunPaths(dataDir, runID string) (startedPath, proofPath string) {
	base := filepath.Join(dataDir, "containment", runID)
	return base + ".started.json", base + ".empty.json"
}
