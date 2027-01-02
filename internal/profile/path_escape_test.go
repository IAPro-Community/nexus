package profile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// A name is one folder below its provider. Anything else could remove or read
// what belongs to other accounts, or to the machine.
func TestProfileNamesNeverLeaveTheirFolder(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	other := filepath.Join(data, "profiles", "claude", "work", "profile.json")
	if err := os.MkdirAll(filepath.Dir(other), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(other, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, id := range [][2]string{
		{"codex", ".."}, {"codex", "."}, {"codex", ""}, {"codex", "..."}, {"codex", "../claude"},
		{"codex", `..\claude`}, {"codex", "../../.."}, {"..", "profiles"}, {"", "work"},
		{"../profiles/claude", "work"}, {"codex", "a\x00b"}, {"codex", "/etc"}, {"codex", "C:evil"},
	} {
		if root, err := config.ProfileRoot(id[0], id[1]); err == nil {
			t.Errorf("ProfileRoot(%q, %q) = %q", id[0], id[1], root)
		}
		if home, err := config.ProfileHome(id[0], id[1]); err == nil {
			t.Errorf("ProfileHome(%q, %q) = %q", id[0], id[1], home)
		}
		if err := Delete(id[0], id[1]); err == nil {
			t.Errorf("Delete(%q, %q) was accepted", id[0], id[1])
		}
		if _, err := os.Stat(other); err != nil {
			t.Fatalf("Delete(%q, %q) removed another account", id[0], id[1])
		}
	}
	for _, name := range []string{".", "..", "..."} {
		if ValidateName(name) == nil {
			t.Errorf("ValidateName(%q) accepted a folder reference", name)
		}
	}
	for _, name := range []string{"work", "a.b", ".hidden", "ia8", "first.last-2"} {
		if err := ValidateName(name); err != nil {
			t.Errorf("ValidateName(%q) = %v", name, err)
		}
		if root, err := config.ProfileRoot("codex", name); err != nil || root != filepath.Join(data, "profiles", "codex", name) {
			t.Errorf("ProfileRoot(codex, %q) = %q, %v", name, root, err)
		}
	}
}
