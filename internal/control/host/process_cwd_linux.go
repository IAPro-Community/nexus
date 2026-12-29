//go:build linux

package host

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ReadProcessCwd returns the current working directory of pid (or its first
// direct child shell if pid itself sits at the project root). Returns "" when
// unavailable.
func ReadProcessCwd(pid int) string {
	if pid <= 0 {
		return ""
	}
	if cwd := readProcLinkCwd(pid); cwd != "" {
		// If a subshell or child process was spawned inside the PTY, prefer
		// the child's directory when it exists and differs.
		if childCwd := readFirstChildCwd(pid); childCwd != "" {
			return childCwd
		}
		return cwd
	}
	return readFirstChildCwd(pid)
}

func readProcLinkCwd(pid int) string {
	target, err := os.Readlink(filepath.Join("/proc", strconv.Itoa(pid), "cwd"))
	if err != nil {
		return ""
	}
	cleaned := filepath.Clean(strings.TrimSuffix(strings.TrimSpace(target), " (deleted)"))
	if cleaned == "" || cleaned == "." {
		return ""
	}
	info, err := os.Stat(cleaned)
	if err != nil || !info.IsDir() {
		return ""
	}
	return cleaned
}

func readFirstChildCwd(pid int) string {
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "task", strconv.Itoa(pid), "children"))
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(raw))
	for _, field := range fields {
		childPID, parseErr := strconv.Atoi(field)
		if parseErr != nil || childPID <= 0 {
			continue
		}
		if cwd := readProcLinkCwd(childPID); cwd != "" {
			return cwd
		}
	}
	return ""
}
