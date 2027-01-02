package runtime

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMaestroBridgeExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix executable fixture")
	}
	dir := t.TempDir()
	for _, name := range []string{"maestro", "orquestrador-maestro"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", dir)
	t.Setenv("NEXUS_MAESTRO_BIN", "")
	if got, err := MaestroBridgeExecutable(); err != nil || got != filepath.Join(dir, "maestro") {
		t.Fatalf("expected the stable alias, got %q, %v", got, err)
	}
	pin := filepath.Join(dir, "orquestrador-maestro")
	t.Setenv("NEXUS_MAESTRO_BIN", pin)
	if got, err := MaestroBridgeExecutable(); err != nil || got != pin {
		t.Fatalf("expected the configured binary, got %q, %v", got, err)
	}
	t.Setenv("NEXUS_MAESTRO_BIN", filepath.Join(dir, "absent"))
	if _, err := MaestroBridgeExecutable(); err == nil {
		t.Fatal("missing explicit binary must not select another installation")
	}
}
