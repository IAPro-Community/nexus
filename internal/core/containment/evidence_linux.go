//go:build linux

package containment

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Only the Linux subreaper writes and re-checks this evidence.

// readProof parses a supervisor attestation. Any read or parse failure is an
// unproven subtree, never an empty one.
func readProof(path string) (Proof, error) {
	var proof Proof
	raw, err := os.ReadFile(path)
	if err != nil {
		return proof, err
	}
	if err := json.Unmarshal(raw, &proof); err != nil {
		return proof, err
	}
	if proof.Kind == "" {
		return Proof{}, errors.New("attestation has no containment kind")
	}
	return proof, nil
}

// writeStarted publishes a supervisor identity atomically: a partially written
// or torn file would be worse than no file, because a reader must never treat a
// truncated identity as proof.
func writeStarted(path string, started Started) error {
	return writeAtomicJSON(path, started)
}

// writeProof persists the emptiness attestation of a supervisor.
func writeProof(path string, proof Proof) error {
	return writeAtomicJSON(path, proof)
}

// writeAtomicJSON writes the value through a temporary file in the destination
// directory and renames it, so every reader sees either no file or a complete
// document.
func writeAtomicJSON(path string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".tmp.*")
	if err != nil {
		return err
	}
	tempPath := tmp.Name()
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tempPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tempPath)
		return err
	}
	if err := os.Rename(tempPath, path); err != nil {
		_ = os.Remove(tempPath)
		return fmt.Errorf("publish %s: %w", filepath.Base(path), err)
	}
	return nil
}
