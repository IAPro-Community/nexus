package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func TestCleanRemovesOnlyAllowedCachesOfIdleProfiles(t *testing.T) {
	root := t.TempDir()
	idle := filepath.Join(root, "claude", "a", "home")
	busy := filepath.Join(root, "claude", "b", "home")
	outside := t.TempDir()
	write(t, filepath.Join(idle, ".cache", "npm", "x"), "cache")
	write(t, filepath.Join(idle, "go", "pkg", "mod", "m", "f.go"), "module")
	if err := os.Chmod(filepath.Join(idle, "go", "pkg", "mod", "m"), 0o500); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(idle, ".claude", "projects", "c.jsonl"), "conversation")
	write(t, filepath.Join(idle, ".config", "yarn", "keep"), "config")
	write(t, filepath.Join(busy, ".cache", "npm", "x"), "cache")
	write(t, filepath.Join(outside, "keep"), "outside")
	if err := os.Symlink(outside, filepath.Join(idle, ".cache", "yarn")); err != nil {
		t.Skip(err)
	}

	plan, err := Plan(root, func(home string) bool { return home == busy })
	if err != nil {
		t.Fatal(err)
	}
	if !exists(filepath.Join(idle, ".cache", "npm", "x")) {
		t.Fatal("planning must not delete")
	}
	if plan.ReclaimableBytes != int64(len("cache")+len("module")) || len(plan.Skipped) != 1 {
		t.Fatalf("plan=%+v", plan)
	}
	if err := Apply(plan); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		filepath.Join(idle, ".cache", "npm"):                  false,
		filepath.Join(idle, "go", "pkg", "mod"):               false,
		filepath.Join(idle, ".claude", "projects", "c.jsonl"): true,
		filepath.Join(idle, ".config", "yarn", "keep"):        true,
		filepath.Join(busy, ".cache", "npm", "x"):             true,
		filepath.Join(outside, "keep"):                        true,
	} {
		if exists(path) != want {
			t.Errorf("%s exists=%v, want %v", path, !want, want)
		}
	}
}

func TestCleanLinksIdenticalClaudeVersions(t *testing.T) {
	root := t.TempDir()
	path := func(profile string) string {
		return filepath.Join(root, "claude", profile, "home", ".local", "share", "claude", "versions", "2.0.0")
	}
	write(t, path("a"), "binary")
	write(t, path("b"), "binary")
	write(t, path("c"), "BINARY")

	plan, err := Plan(root, func(string) bool { return false })
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Links) != 1 || plan.ReclaimableBytes != 6 {
		t.Fatalf("plan=%+v", plan)
	}
	if err := Apply(plan); err != nil {
		t.Fatal(err)
	}
	a, _ := os.Stat(path("a"))
	b, _ := os.Stat(path("b"))
	if !os.SameFile(a, b) {
		t.Fatal("identical versions must share one file")
	}
	if c, _ := os.ReadFile(path("c")); string(c) != "BINARY" {
		t.Fatal("a different file must be preserved")
	}
	again, err := Plan(root, func(string) bool { return false })
	if err != nil || again.ReclaimableBytes != 0 {
		t.Fatalf("second plan=%+v err=%v", again, err)
	}
}
