//go:build !windows

package terminal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The runtime hands the provider an open, locked file through ExtraFiles. The
// lock is the proof that the provider is still alive if Nexus dies, so the
// backend has to pass the descriptor on to the child.
func TestTerminalBackendPassesExtraFilesToTheChild(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inherited")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	cmd := exec.Command("/bin/sh", "-c", "echo inherited >&3")
	cmd.ExtraFiles = []*os.File{file}
	backend := NewBackend()
	if err := backend.Start(cmd, 24, 80); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer backend.Close()
	if err := backend.Wait(); err != nil {
		t.Fatalf("child could not write to the inherited descriptor: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil || strings.TrimSpace(string(got)) != "inherited" {
		t.Fatalf("inherited file = %q, %v", got, err)
	}
}
