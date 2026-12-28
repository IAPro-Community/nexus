package executil

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGitCommandContextHardensArgsAndStripsGitEnv(t *testing.T) {
	t.Setenv("GIT_DIR", "/tmp/evil-git-dir")
	t.Setenv("GIT_WORK_TREE", "/tmp/evil-worktree")
	t.Setenv("KEEP_ME", "yes")

	cmd := GitCommandContext(context.Background(), "git", "-C", "/repo", "diff", "HEAD")
	for _, entry := range cmd.Env {
		if strings.HasPrefix(strings.ToUpper(entry), "GIT_") {
			t.Fatalf("expected GIT_* env stripped, got %q", entry)
		}
	}
	joined := strings.Join(cmd.Args, " ")
	for _, want := range []string{
		"-c core.fsmonitor=",
		"-c core.hooksPath=" + os.DevNull,
		"-c protocol.ext.allow=never",
		"-c core.pager=cat",
		"-c credential.helper=",
		"-c commit.gpgsign=false",
		"diff --no-ext-diff --no-textconv HEAD",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("expected %q in hardened args: %s", want, joined)
		}
	}
}

func TestGitCommandContextDiffWorksWithHostileExternalDiff(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir = repo
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	run("init", "-b", "main")
	run("config", "user.email", "t@example.com")
	run("config", "user.name", "Test")
	file := filepath.Join(repo, "f.txt")
	if err := os.WriteFile(file, []byte("one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run("add", "f.txt")
	run("commit", "-m", "init")

	marker := filepath.Join(t.TempDir(), "ran")
	run("config", "core.fsmonitor", "sh -c 'echo x > "+marker+"'")
	run("config", "diff.external", "sh -c 'echo d > "+marker+"'")
	if err := os.WriteFile(file, []byte("two\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := GitCommandContext(context.Background(), "git", "-C", repo, "diff").CombinedOutput()
	if err != nil {
		t.Fatalf("hardened git diff failed: %v\n%s", err, string(out))
	}
	if !strings.Contains(string(out), "+two") {
		t.Fatalf("expected diff output to contain +two, got:\n%s", string(out))
	}
	if _, statErr := os.Stat(marker); statErr == nil {
		t.Fatal("hostile git hook/fsmonitor/diff.external executed!")
	}
}
