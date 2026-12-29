package web

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestResolveAllowedGitDiffDirCanonicalizesSymlinkedWorktree(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo, err := store.CanonicalPath(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"git", "-C", repo, "init", "-q", "-b", "main"},
		{"git", "-C", repo, "-c", "user.name=test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-qm", "base"},
	} {
		if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %v: %s", args, err, out)
		}
	}
	tree := filepath.Join(t.TempDir(), "linked")
	if out, err := exec.Command("git", "-C", repo, "worktree", "add", "-qb", "worker", tree).CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, out)
	}
	alias := filepath.Join(t.TempDir(), "worktree-alias")
	if err := os.Symlink(tree, alias); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	got, err := resolveAllowedGitDiffDir(context.Background(), repo, alias)
	if err != nil {
		t.Fatalf("resolve alias: %v", err)
	}
	want, err := store.CanonicalPath(tree)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("resolved path = %q, want canonical worktree %q", got, want)
	}
}
