package runtime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mkdirs(t *testing.T, home string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(home, filepath.FromSlash(d)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAugmentedPathAppendsExistingUserDirs(t *testing.T) {
	home := t.TempDir()
	mkdirs(t, home, ".local/bin", ".bun/bin", ".nvm/versions/node/v9.0.0/bin", ".nvm/versions/node/v22.17.0/bin")

	got := filepath.SplitList(AugmentedPath(home, "/usr/bin"))

	want := []string{
		"/usr/bin",
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".bun", "bin"),
		filepath.Join(home, ".nvm", "versions", "node", "v22.17.0", "bin"),
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("PATH = %v, want %v", got, want)
	}
}

func TestAugmentedPathIsIdempotent(t *testing.T) {
	home := t.TempDir()
	mkdirs(t, home, ".local/bin")
	once := AugmentedPath(home, "/usr/bin")
	if twice := AugmentedPath(home, once); twice != once {
		t.Fatalf("second pass changed PATH: %q != %q", twice, once)
	}
}

// Terminals the guide opens type `nexus login`; a portable copy is not on PATH.
func TestOwnCLIFolderIsAddedOnlyWhenItHoldsNexus(t *testing.T) {
	dir := t.TempDir()
	desktop := filepath.Join(dir, "nexus-desktop")
	if got := withOwnCLI("/usr/bin", desktop); got != "/usr/bin" {
		t.Fatalf("a folder without the CLI was added: %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "nexus"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	want := "/usr/bin" + string(os.PathListSeparator) + dir
	if got := withOwnCLI("/usr/bin", desktop); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := withOwnCLI(want, desktop); got != want {
		t.Fatalf("added twice: %q", got)
	}
}
