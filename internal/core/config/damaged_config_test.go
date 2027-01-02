package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

// A damaged file must not loosen the isolation the person had chosen.
func TestDamagedConfigFallsBackToStrictIsolation(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_CONFIG_DIR", dir)
	resolved, err := ConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(resolved, "config.json")
	damaged := []byte(`{"isolation_preset":"strict",`)
	if err := os.WriteFile(file, damaged, 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig()
	if err == nil {
		t.Fatal("damaged configuration was accepted")
	}
	if cfg.IsolationPreset != model.IsolationStrict {
		t.Fatalf("isolation = %q", cfg.IsolationPreset)
	}
	if got, _ := os.ReadFile(file); string(got) != string(damaged) {
		t.Fatal("the damaged file was changed")
	}
}
