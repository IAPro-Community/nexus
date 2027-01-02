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
	".claude/backups",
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

// resolverArgs reopen the list of name servers, which is usually a link into /run.
// Without it a sandbox that keeps the network finds no address.
func resolverArgs() []string {
	resolved, err := filepath.EvalSymlinks("/etc/resolv.conf")
	if err != nil {
		return nil
	}
	return []string{"--ro-bind-try", resolved, resolved}
}

// privateView is what a sandboxed provider sees instead of the private paths.
type privateView struct {
	// args come before the mounts of the launch, which reopen what it needs.
	args []string
	// hidden are the folders shown empty.
	hidden []string
	// assembled are the folders shown without their credentials and sockets.
	assembled []string
	// socketsFirst come before args, and socketsLast after the folders of the
	// launch, which bring their own sockets.
	socketsFirst, socketsLast []string
	// mountPoints are the covered sockets in folders that may be written to.
	mountPoints []string
}

// hidePrivatePaths hides the private paths. The files in writable, the workspace
// when it contains some, are covered where they are: assembling their folders
// would take the write access away from it. opened are the folders of the launch
// and keep is a socket that it needs.
func hidePrivatePaths(executables []string, writable string, opened []string, keep string) (*privateView, error) {
	empty, err := emptyFile()
	if err != nil {
		return nil, err
	}
	view := &privateView{}
	emptyDir := filepath.Join(filepath.Dir(empty), "empty.d")
	if err := os.MkdirAll(emptyDir, 0o700); err != nil {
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
	var sockets []string
	for _, path := range listeningSockets(keep) {
		switch {
		case insideAny(path, opened):
			view.socketsLast = append(view.socketsLast, coverSocket(path, keep, "")...)
			view.mountPoints = append(view.mountPoints, path)
		case !insideAny(path, append([]string{"/tmp", "/dev", "/proc"}, view.hidden...)):
			sockets = append(sockets, path)
		}
	}
	var covered, outside []string
	for _, path := range files {
		folder, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err == nil && writable != "" && insideAny(folder, []string{writable}) {
			covered = append(covered, withCopies(folder, filepath.Base(path))...)
		} else {
			outside = append(outside, path)
		}
	}
	assembly := assembleFolders(home, outside, sockets, view.hidden, opened, empty)
	files = append(covered, assembly.files...)
	view.args, view.assembled = assembly.args, assembly.folders
	for _, path := range assembly.firstSockets {
		view.socketsFirst = append(view.socketsFirst, coverSocket(path, keep, emptyDir)...)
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
	for _, path := range assembly.lateSockets {
		view.args = append(view.args, coverSocket(path, keep, emptyDir)...)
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

// newFileAge is how long a file or folder must exist to be expected to last.
var newFileAge = time.Minute

func newSocket(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && time.Since(info.ModTime()) < newFileAge
}

func newFolder(path string) bool {
	created, ok := creationTime(path)
	return ok && time.Since(created) < newFileAge
}

// listeningSockets are the sockets in files where the programs of the machine
// accept connections. A profile home, for example, can hold the control socket of
// a provider that runs without a sandbox. One created after the launch, in a
// folder that is not assembled, is not covered.
func listeningSockets(keep string) []string {
	file, err := os.Open("/proc/net/unix")
	if err != nil {
		return nil
	}
	defer file.Close()
	var sockets []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		path := listeningSocketPath(scanner.Text())
		if path == "" || path == keep || slices.Contains(sockets, path) {
			continue
		}
		// A folder reached through a link was already handled by its real path.
		if resolved, err := filepath.EvalSymlinks(path); err != nil || resolved != path {
			continue
		}
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSocket != 0 {
			sockets = append(sockets, path)
		}
	}
	return sockets
}

// coverSocket covers a socket in place, or its folder with emptyDir when there is
// nothing else in it.
func coverSocket(path, keep, emptyDir string) []string {
	folder := filepath.Dir(path)
	if emptyDir != "" && folder != filepath.Dir(keep) && onlySockets(folder) {
		return []string{"--ro-bind-try", throughFolder(folder, emptyDir), folder}
	}
	return []string{"--ro-bind-try", throughFolder(folder, "/dev/null"), path}
}

// removeMountPoints deletes the empty files that bwrap leaves where a socket was
// covered and disappeared while the sandbox was opening. The program that owned
// the socket could not open it again.
func removeMountPoints(paths []string) {
	for _, path := range paths {
		// The agent may have put a link where the folder was.
		if realPath(filepath.Dir(path)) != filepath.Dir(path) {
			continue
		}
		info, err := os.Lstat(path)
		if err == nil && info.Mode().IsRegular() && info.Size() == 0 && info.Mode().Perm()&0o222 == 0 {
			_ = os.Remove(path)
		}
	}
}

// LostMountPoint reports that bwrap gave up before starting the command because
// a socket to be covered disappeared meanwhile. Opening again is safe.
func (s *SandboxSpec) LostMountPoint(output string) bool {
	output = strings.TrimSpace(output)
	return !strings.Contains(output, "\n") && slices.ContainsFunc(s.mountPoints, func(path string) bool {
		return strings.HasPrefix(output, "bwrap: Can't create file at "+path+": ")
	})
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
