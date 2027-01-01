package sandbox

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// The root is mounted read-only so toolchains keep working, which alone is not
// a boundary: a read-only socket still accepts connections (the user systemd
// and Docker would run any command outside) and a read-only credential can
// still be read. Everything below is hidden from a sandboxed provider.

// privateHomeEntries are folders and files of the real home that hold
// credentials or personal data. Folders of the providers stay visible, without
// their credentials, because profiles link to the histories kept there.
var privateHomeEntries = []string{
	".ssh", ".gnupg", ".aws", ".azure", ".kube", ".docker", ".oci", ".pki",
	".password-store", ".mozilla", ".mcp-auth", ".codex-accounts", ".caam",
	".config", ".local/share/keyrings", ".local/share/containers",
	".local/share/nexus", ".local/share/ai-cli", ".local/share/ai-manager",
	".local/state/nexus", ".local/state/ai-cli", ".local/state/ai-manager",
	".netrc", ".git-credentials", ".npmrc", ".yarnrc.yml", ".pypirc", ".pgpass",
	".my.cnf", ".vault-token", ".Xauthority", ".terraformrc",
	".cargo/credentials", ".cargo/credentials.toml", ".gem/credentials",
	".composer/auth.json", ".m2/settings.xml", ".gradle/gradle.properties",
	".bash_history", ".zsh_history", ".node_repl_history", ".psql_history",
	".claude.json", ".claude.json.backup", ".claude/.credentials.json",
	".claude/settings.json", ".codex/auth.json", ".codex/config.toml",
	".gemini/oauth_creds.json", ".gemini/google_accounts.json",
	".gemini/settings.json", ".gemini/antigravity-cli/antigravity-oauth-token",
	".local/share/opencode/auth.json", ".local/share/opencode/mcp-auth.json",
}

// volatileSystemDirs hold the sockets of the system and of other programs.
var volatileSystemDirs = []string{"/run", "/var/run", "/var/tmp"}

// reopenedSystemPaths are inside volatileSystemDirs and carry no sockets: the
// programs of NixOS and projects kept on removable disks.
var reopenedSystemPaths = []string{"/run/current-system", "/run/media"}

// hidePrivatePaths returns the bwrap arguments that hide the private paths and
// the folders they cover. The arguments come before the mounts of the launch,
// which reopen what it needs.
func hidePrivatePaths(executables []string) (args, hidden []string, err error) {
	empty, err := emptyFile()
	if err != nil {
		return nil, nil, err
	}
	hide := func(path string) {
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil || resolved == "/" || insideAny(resolved, hidden) {
			return
		}
		info, err := os.Stat(resolved)
		if err != nil {
			return
		}
		if info.IsDir() {
			args = append(args, "--tmpfs", resolved)
			hidden = append(hidden, resolved)
		} else {
			args = append(args, "--ro-bind", empty, resolved)
		}
	}
	for _, dir := range volatileSystemDirs {
		hide(dir)
	}
	for _, resolver := range []func() (string, error){config.DataDir, config.StateDir, config.ConfigDir} {
		if dir, err := resolver(); err == nil {
			hide(dir)
		}
	}
	if home := config.BaseHome(); filepath.IsAbs(home) {
		for _, entry := range privateHomeEntries {
			hide(filepath.Join(home, entry))
		}
	}
	for _, path := range reopenedSystemPaths {
		args = append(args, "--ro-bind-try", path, path)
	}
	for _, executable := range executables {
		args = append(args, reopenExecutableArgs(executable, hidden)...)
	}
	return args, hidden, nil
}

// emptyFile is what a hidden file looks like. /dev/null does not work: opening
// it fails inside the sandbox, and tools such as npm stop on that error.
func emptyFile() (string, error) {
	dir, err := config.DataDir()
	if err != nil {
		return "", fmt.Errorf("hide private files: %w", err)
	}
	dir = filepath.Join(dir, "sandbox")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("hide private files: %w", err)
	}
	path := filepath.Join(dir, "empty")
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("hide private files: %w", err)
	}
	return path, file.Close()
}

// reopenExecutableArgs exposes only the program itself when it, or a link that
// leads to it, lives in a hidden folder.
func reopenExecutableArgs(executable string, hidden []string) []string {
	var args []string
	for hops := 0; hops < 16 && filepath.IsAbs(executable); hops++ {
		if insideAny(executable, hidden) {
			args = append(args, "--ro-bind-try", executable, executable)
		}
		target, err := os.Readlink(executable)
		if err != nil {
			break
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(filepath.Dir(executable), target)
		}
		executable = target
	}
	return args
}

// hideListeningSocketsArgs covers the sockets that other programs keep in
// folders that stay visible. A profile home, for example, can hold the control
// socket of a provider that runs without a sandbox. It comes after the mounts.
func hideListeningSocketsArgs(hidden, opened []string, keep string) []string {
	file, err := os.Open("/proc/net/unix")
	if err != nil {
		return nil
	}
	defer file.Close()
	var args []string
	seen := map[string]bool{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		path := listeningSocketPath(scanner.Text())
		if path == "" || path == keep || seen[path] {
			continue
		}
		if insideAny(path, hidden) && !insideAny(path, opened) {
			continue
		}
		seen[path] = true
		// A folder reached through a link was already handled by its real path.
		if resolved, err := filepath.EvalSymlinks(path); err != nil || resolved != path {
			continue
		}
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSocket != 0 {
			args = append(args, "--ro-bind", "/dev/null", path)
		}
	}
	return args
}

// listeningSocketPath reads one line of /proc/net/unix: address, references,
// protocol, flags, type, state, inode and, when it is a file, the path.
func listeningSocketPath(line string) string {
	const acceptsConnections = "00010000"
	fields := strings.Fields(line)
	if len(fields) < 8 || fields[3] != acceptsConnections {
		return ""
	}
	start := strings.Index(line, " /")
	if start < 0 {
		return ""
	}
	return line[start+1:]
}

func insideAny(path string, dirs []string) bool {
	for _, dir := range dirs {
		if path == dir || strings.HasPrefix(path, strings.TrimSuffix(dir, "/")+"/") {
			return true
		}
	}
	return false
}
