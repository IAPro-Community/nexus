package executil

import (
	"context"
	"os"
	"os/exec"
	"strings"
)

// Command creates a non-interactive command without allowing it to flash a
// console window on Windows. Use exec.Command directly for interactive PTYs
// and HideWindow for GUI applications that should remain visible.
func Command(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	HideConsoleWindow(cmd)
	return cmd
}

// CommandContext is the context-aware form of Command.
func CommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	HideConsoleWindow(cmd)
	return cmd
}

// CommandNoConsole hides an unwanted child console without requesting that a
// GUI child's own first top-level window start hidden. Use only for GUI apps.
func CommandNoConsole(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	hideConsoleOnly(cmd)
	return cmd
}

// GitCommandContext preserves platform subprocess behavior while removing
// inherited Git overrides that could redirect a command to another repository
// or index. Repository configuration itself is still trusted by host policy.
func GitCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := CommandContext(ctx, name, args...)
	cmd.Env = make([]string, 0)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	return cmd
}
