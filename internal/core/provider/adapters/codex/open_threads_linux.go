package codex

import (
	"os"
	"path/filepath"
	"strings"
)

// OpenThreads returns the conversations some Codex holds for writing, with any
// account or with the login of this computer. The shared service of Codex
// counts too: it keeps writing to what it holds. known is false when this
// cannot be told.
func OpenThreads() (open map[string]bool, known bool) {
	homes, err := codexHomes()
	if err != nil {
		return nil, false
	}
	if _, err := os.ReadFile("/proc/locks"); err != nil {
		return nil, false
	}
	held := map[uint64]bool{}
	for _, inodes := range LockedInodes("/proc") {
		for inode := range inodes {
			held[inode] = true
		}
	}
	open = map[string]bool{}
	for _, home := range homes {
		for _, dir := range []string{home.path, filepath.Join(home.path, ".codex")} {
			locks, _ := filepath.Glob(filepath.Join(dir, "thread-writer-locks", "*.lock"))
			for _, lock := range locks {
				if held[inodeOf(lock)] {
					open[strings.TrimSuffix(filepath.Base(lock), ".lock")] = true
				}
			}
		}
	}
	return open, true
}
