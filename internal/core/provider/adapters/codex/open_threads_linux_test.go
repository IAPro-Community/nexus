package codex

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
)

func TestOpenThreadsSeesEveryHolder(t *testing.T) {
	data, host := t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("NEXUS_REAL_HOME", host)
	lock := func(home, id string) string {
		file := filepath.Join(home, "thread-writer-locks", id+".lock")
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	account := filepath.Join(data, "profiles", "codex", "ia1", "home")
	lock(account, "free")
	// Held by the computer login, as the shared service of Codex does.
	hold := func(file string) {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("sleep", "60")
		cmd.Args = []string{"codex", "60"}
		cmd.ExtraFiles = []*os.File{f}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_ = f.Close()
		t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	}
	hold(lock(filepath.Join(host, ".codex"), "computer"))
	hold(lock(account, "busy"))
	open, known := OpenThreads()
	if !known || len(open) != 2 || !open["computer"] || !open["busy"] {
		t.Fatalf("open=%v known=%v", open, known)
	}
}
