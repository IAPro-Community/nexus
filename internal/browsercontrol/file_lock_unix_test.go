//go:build !windows

package browsercontrol

import (
	"path/filepath"
	"syscall"
	"testing"
)

func TestOpenExclusiveLockFileRejectsFIFO(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lock")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	if f, err := openExclusiveLockFile(path); err == nil {
		_ = f.Close()
		t.Fatal("FIFO accepted as an exclusive lock file")
	}
}
