package sandbox

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// The root is mounted read-only so toolchains keep working, which alone is not
// a boundary: a read-only socket still accepts connections (the user systemd
// and Docker would run any command outside) and a read-only credential can
// still be read. Everything below is hidden from a sandboxed provider.

// privateHomeDirs are folders of the real home with credentials or personal
// data. The folders of the providers stay visible, without the files below,
// because profiles link to the histories kept there.
var privateHomeDirs = []string{
	".ssh", ".gnupg", ".aws", ".azure", ".kube", ".docker", ".oci", ".pki",
	".password-store", ".mozilla", ".mcp-auth", ".codex-accounts", ".caam",
	".config", ".local/share/keyrings", ".local/share/containers",
	".local/share/nexus", ".local/share/ai-cli", ".local/share/ai-manager",
	".local/state/nexus", ".local/state/ai-cli", ".local/state/ai-manager",
}

var privateHomeFiles = []string{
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

// privateView is what a sandboxed provider sees instead of the private paths.
type privateView struct {
	// args come before the mounts of the launch, which reopen what it needs.
	args []string
	// hidden are the folders shown empty.
	hidden []string
	// assembled are the folders shown without their credentials.
	assembled []string
	emptyDir  string
}

// hidePrivatePaths hides the private paths. inPlace covers the files where they
// are instead of assembling their folders, which would take the write access
// away from a workspace that contains them.
func hidePrivatePaths(executables []string, inPlace bool) (*privateView, error) {
	empty, err := emptyFile()
	if err != nil {
		return nil, err
	}
	view := &privateView{emptyDir: filepath.Join(filepath.Dir(empty), "empty.d")}
	if err := os.MkdirAll(view.emptyDir, 0o700); err != nil {
		return nil, fmt.Errorf("hide private files: %w", err)
	}
	var dirs, files []string
	for _, resolver := range []func() (string, error){config.DataDir, config.StateDir, config.ConfigDir} {
		if dir, err := resolver(); err == nil {
			dirs = append(dirs, dir)
		}
	}
	home := config.BaseHome()
	if filepath.IsAbs(home) {
		for _, entry := range privateHomeDirs {
			dirs = append(dirs, filepath.Join(home, entry))
		}
		for _, entry := range privateHomeFiles {
			files = append(files, filepath.Join(home, entry))
		}
	}
	for _, dir := range append(append([]string{}, volatileSystemDirs...), dirs...) {
		if resolved, err := filepath.EvalSymlinks(dir); err == nil && resolved != "/" && !insideAny(resolved, view.hidden) {
			view.hidden = append(view.hidden, resolved)
		}
	}
	if !inPlace {
		view.args, files, view.assembled = assembleFolders(home, files, view.hidden, empty)
	}
	// Inside the assembled folders, so after them.
	for _, dir := range view.hidden {
		view.args = append(view.args, "--tmpfs", dir)
	}
	for _, path := range files {
		if resolved, err := filepath.EvalSymlinks(path); err == nil && !insideAny(resolved, view.hidden) {
			view.args = append(view.args, "--ro-bind", empty, resolved)
		}
	}
	for _, path := range reopenedSystemPaths {
		view.args = append(view.args, "--ro-bind-try", path, path)
	}
	for _, executable := range executables {
		view.args = append(view.args, reopenExecutableArgs(executable, view.hidden)...)
	}
	return view, nil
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

// reopenExecutableArgs exposes the program, and the installation it needs, when
// it or a link that leads to it lives in a hidden folder.
func reopenExecutableArgs(executable string, hidden []string) []string {
	var args []string
	for hops := 0; hops < 16 && filepath.IsAbs(executable); hops++ {
		if insideAny(executable, hidden) {
			root := installRoot(executable, hidden)
			args = append(args, "--ro-bind-try", root, root)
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

// newSocketAge is how long a socket of a read-only folder must exist to be
// covered. bwrap refuses to start when one disappears while it mounts, and the
// sockets that come and go are new ones. A socket created there after the launch
// is not covered either.
var newSocketAge = time.Minute

// socketCoverArgs covers the sockets that other programs keep in folders that
// stay visible. A profile home, for example, can hold the control socket of a
// provider that runs without a sandbox. The first covers come before every other
// mount, so that little time passes, and the last after the folders of the
// launch, which bring their own sockets.
func (v *privateView) socketCoverArgs(opened []string, keep string) (first, last []string) {
	file, err := os.Open("/proc/net/unix")
	if err != nil {
		return nil, nil
	}
	defer file.Close()
	hidden := append([]string{"/tmp", "/dev", "/proc"}, v.hidden...)
	seen := map[string]bool{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		path := listeningSocketPath(scanner.Text())
		if path == "" || path == keep || seen[path] {
			continue
		}
		seen[path] = true
		folder := filepath.Dir(path)
		// A folder reached through a link was already handled by its real path.
		if resolved, err := filepath.EvalSymlinks(path); err != nil || resolved != path {
			continue
		}
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSocket == 0 {
			continue
		}
		if insideAny(path, opened) {
			last = append(last, "--ro-bind-try", throughFolder(folder, "/dev/null"), path)
			continue
		}
		if insideAny(path, hidden) || slices.Contains(v.assembled, folder) || seen[folder] || time.Since(info.ModTime()) < newSocketAge {
			continue
		}
		if folder != filepath.Dir(keep) && onlySockets(folder) {
			seen[folder] = true
			first = append(first, "--ro-bind-try", throughFolder(folder, v.emptyDir), folder)
		} else {
			first = append(first, "--ro-bind-try", throughFolder(folder, "/dev/null"), path)
		}
	}
	return first, last
}

// throughFolder names target by a route that only exists while folder does, so
// that bwrap skips the mount when the folder is gone.
func throughFolder(folder, target string) string {
	return folder + strings.Repeat("/..", strings.Count(folder, "/")) + target
}

func onlySockets(folder string) bool {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if entry.Type()&os.ModeSocket == 0 {
			return false
		}
	}
	return true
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
