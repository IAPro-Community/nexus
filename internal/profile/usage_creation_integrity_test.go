package profile

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProfileCreationRejectsCorruptGeneration(t *testing.T) {
	for _, operation := range []struct {
		name string
		run  func() error
	}{
		{"create", func() error { _, err := Create("codex", "broken"); return err }},
		{"recover", func() error { return RecoverLegacyProfile("codex", "broken") }},
	} {
		t.Run(operation.name, func(t *testing.T) {
			data := t.TempDir()
			t.Setenv("NEXUS_DATA_DIR", data)
			t.Setenv("NEXUS_REAL_HOME", t.TempDir())
			root := filepath.Join(data, "profiles", "codex", "broken")
			if err := os.MkdirAll(filepath.Join(root, "home"), 0700); err != nil {
				t.Fatal(err)
			}
			const corrupt = "{not-json"
			if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(corrupt), 0600); err != nil {
				t.Fatal(err)
			}
			if err := operation.run(); err == nil {
				t.Fatal("corrupt identity generation must reject registration")
			}
			if _, err := os.Stat(filepath.Join(root, "profile.json")); !os.IsNotExist(err) {
				t.Fatalf("failed registration created profile metadata: %v", err)
			}
			raw, err := os.ReadFile(filepath.Join(root, "account-scope.json"))
			if err != nil || string(raw) != corrupt {
				t.Fatalf("corrupt record must be preserved: %q %v", raw, err)
			}
		})
	}
}

func TestUsageGenerationDoesNotInitializeUnregisteredRoot(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	root := filepath.Join(data, "profiles", "codex", "unfinished")
	if err := os.MkdirAll(filepath.Join(root, "home"), 0700); err != nil {
		t.Fatal(err)
	}
	generation := CaptureUsageGeneration("codex", "unfinished")
	if !generation.Superseded("codex", "unfinished") {
		t.Fatal("an unregistered root must not authorize a usage probe")
	}
	if _, err := os.Stat(filepath.Join(root, "account-scope.json")); !os.IsNotExist(err) {
		t.Fatalf("capture changed an unregistered root: %v", err)
	}
}
