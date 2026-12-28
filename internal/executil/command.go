package executil

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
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
// or index, and prepends hardened -c configuration flags to block untrusted
// repository hooks, fsmonitor, pagers, credential helpers, and ext protocols.
// For `diff` subcommands it injects `--no-ext-diff` and `--no-textconv`.
func GitCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	finalArgs := args
	if isGitExecutable(name) {
		finalArgs = hardenGitArgs(args)
	}
	cmd := CommandContext(ctx, name, finalArgs...)
	cmd.Env = make([]string, 0)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
			cmd.Env = append(cmd.Env, entry)
		}
	}
	return cmd
}

func isGitExecutable(name string) bool {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(name)))
	return base == "git" || base == "git.exe"
}

func hardenGitArgs(args []string) []string {
	prefix := []string{
		"-c", "core.fsmonitor=",
		"-c", "core.hooksPath=" + os.DevNull,
		"-c", "core.alternateRefsCommand=",
		"-c", "core.sshCommand=",
		"-c", "core.gitProxy=",
		"-c", "core.pager=cat",
		"-c", "protocol.ext.allow=never",
		"-c", "credential.helper=",
		"-c", "commit.gpgsign=false",
		"-c", "tag.gpgSign=false",
	}
	out := make([]string, 0, len(prefix)+len(args)+2)
	out = append(out, prefix...)
	insertedDiffFlags := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		out = append(out, arg)
		if insertedDiffFlags {
			continue
		}
		if arg == "-C" || arg == "-c" || arg == "--git-dir" || arg == "--work-tree" || arg == "--namespace" {
			if i+1 < len(args) {
				i++
				out = append(out, args[i])
			}
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if arg == "diff" {
			out = append(out, "--no-ext-diff", "--no-textconv")
		}
		insertedDiffFlags = true
	}
	return out
}
