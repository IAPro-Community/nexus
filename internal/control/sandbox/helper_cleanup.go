package sandbox

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// killSandboxHelperProcesses terminates sandbox helper processes started from
// the given executable. Helpers are short-lived by design (they live while the
// sandboxed provider runs) and are detached, so the launcher cleans them up
// explicitly instead of relying on process-group signals across the user
// namespace.
func killSandboxHelperProcesses(exe string) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return
	}
	resolved := exe
	if target, err := filepath.EvalSymlinks(exe); err == nil {
		resolved = target
	}
	for _, entry := range entries {
		pid, convErr := strconv.Atoi(entry.Name())
		if convErr != nil || pid == os.Getpid() {
			continue
		}
		cmdline, readErr := os.ReadFile(filepath.Join("/proc", entry.Name(), "cmdline"))
		if readErr != nil || len(cmdline) == 0 {
			continue
		}
		args := strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00")
		isHelper := false
		for _, arg := range args {
			if arg == HelperFilterProxy || arg == HelperLoopbackBridge {
				isHelper = true
				break
			}
		}
		if !isHelper {
			continue
		}
		binary := args[0]
		if target, err := filepath.EvalSymlinks(args[0]); err == nil {
			binary = target
		}
		if binary != resolved && args[0] != exe {
			continue
		}
		if process, err := os.FindProcess(pid); err == nil {
			_ = process.Kill()
		}
	}
}
