// SPDX-License-Identifier: MIT
// Package sandbox provides the host OS sandbox boundaries Nexus can apply
// around a provider launch. It is intentionally provider-agnostic so the
// launcher (which wraps the process) and provider drivers (which report
// capability evidence) can depend on it without an import cycle.
//
// Boundaries:
//
//   - read-only: workspace mounted read-only, profile home writable (the CLI
//     must persist its own session/config), everything else read-only or,
//     for credentials, sockets and other programs, hidden (private_paths.go).
//   - workspace-write: workspace mounted read-write, everything else
//     read-only, profile home writable.
//   - network lock: the process runs in a private network namespace with no
//     external interface. Loopback stays available, and only explicitly
//     forwarded host loopback ports (Nexus local gateway) are reachable. A
//     loopback filter proxy denies every external destination for tools that
//     honor HTTP(S)_PROXY.
//
// Linux uses bubblewrap (bwrap); macOS uses sandbox-exec. When the mechanism
// is absent the sandbox is reported unavailable and callers must fail closed.
package sandbox

import (
	"fmt"
	"maps"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/core/config"
)

// SandboxMode describes the OS-level filesystem/network boundary applied to a
// provider process. It is a launch option (`Options["sandbox"]`) and is only
// honored when a real OS sandbox is available on the host; callers that need
// verified isolation must probe enforcement before promoting a capability.
type SandboxMode string

const (
	// SandboxNone disables the wrapper (default: provider runs as before).
	SandboxNone SandboxMode = ""
	// SandboxReadOnly mounts the workspace read-only, locks non-forwarded
	// network and keeps the profile home writable.
	SandboxReadOnly SandboxMode = "readonly"
	// SandboxReadOnlyOnline locks the files like SandboxReadOnly but keeps the
	// host network, for a CLI that calls its model itself and is started
	// with read-only tools. Linux only; never selectable from saved options.
	SandboxReadOnlyOnline SandboxMode = "readonly-online"
	// SandboxWorkspaceWrite mounts the workspace read-write, locks
	// non-forwarded network and keeps the profile home writable.
	SandboxWorkspaceWrite SandboxMode = "write"
)

// SandboxSpec is the resolved wrapper for one provider launch.
type SandboxSpec struct {
	Mode      SandboxMode
	Binary    string   // bwrap or sandbox-exec
	Args      []string // wrapper argv prefix; provider binary/args follow
	Mechanism string   // "bwrap" | "sandbox-exec"
	// Cleanup removes launch-scoped host files (empty mount points). It
	// must be called only after the wrapped process exits.
	Cleanup func()
	// mountPoints are the sockets to be covered in folders of the launch.
	mountPoints []string
}

// LoopbackForward names host loopback TCP ports that are mounted into the
// private network namespace. Only the listed ports are forwarded; everything
// else stays unreachable.
type LoopbackForward struct {
	Ports []int
}

// ParseLoopbackPorts parses a comma-separated port list ("18080,49374").
func ParseLoopbackPorts(raw string) (*LoopbackForward, error) {
	forward := &LoopbackForward{}
	for _, field := range strings.Split(raw, ",") {
		field = strings.TrimSpace(field)
		if field == "" {
			continue
		}
		port, err := strconv.Atoi(field)
		if err != nil || port <= 0 || port > 65535 {
			return nil, fmt.Errorf("invalid loopback forward port %q", field)
		}
		forward.Ports = append(forward.Ports, port)
	}
	return forward, nil
}

// HostMount exposes one host directory inside the sandbox. Read-only mounts are
// visible but cannot be modified; writable mounts are bound read-write.
type HostMount struct {
	Path     string
	Writable bool
}

// DefaultForwardPorts are the Nexus loopback services a sandboxed provider may
// need while the rest of the network stays locked: the local model gateway and
// the Nexus control/API listener used by Browser MCP helpers.
var DefaultForwardPorts = []int{18080, 39535}

// ParseSandboxMode normalizes the option value. Unknown values fail closed.
func ParseSandboxMode(raw string) (SandboxMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "":
		return SandboxNone, nil
	case "readonly", "read-only", "read_only":
		return SandboxReadOnly, nil
	case "write", "workspace-write", "workspace_write":
		return SandboxWorkspaceWrite, nil
	default:
		return SandboxNone, fmt.Errorf("unsupported sandbox mode %q (expected readonly or write)", raw)
	}
}

// sandboxBinaryLookup is the host binary resolver. Tests may replace it to
// simulate a host without bwrap/sandbox-exec (fail-closed verification).
var sandboxBinaryLookup = func(name string) (string, error) { return exec.LookPath(name) }

func resolveSandboxBinary() (string, error) {
	switch runtime.GOOS {
	case "linux":
		bin, err := sandboxBinaryLookup("bwrap")
		if err != nil {
			return "", fmt.Errorf("bwrap not found: OS sandbox unavailable on this host")
		}
		return bin, nil
	case "darwin":
		bin, err := sandboxBinaryLookup("sandbox-exec")
		if err != nil {
			return "", fmt.Errorf("sandbox-exec not found: OS sandbox unavailable on this host")
		}
		return bin, nil
	default:
		return "", fmt.Errorf("OS sandbox is not implemented on %s", runtime.GOOS)
	}
}

// SandboxAvailable reports whether this host can build the requested boundary.
// The Linux network lock needs a usable loopback helper interpreter.
func SandboxAvailable(mode SandboxMode) bool {
	if mode == SandboxNone {
		return true
	}
	bin, err := resolveSandboxBinary()
	if err != nil || strings.TrimSpace(bin) == "" {
		return false
	}
	if runtime.GOOS == "linux" {
		if _, err := sandboxBinaryLookup("python3"); err != nil {
			return false
		}
	}
	return true
}

// NetworkPolicy describes how the sandboxed process can reach the network.
type NetworkPolicy string

const (
	// NetworkLoopbackOnly allows loopback traffic (including explicitly
	// forwarded host ports) and denies every external destination.
	NetworkLoopbackOnly NetworkPolicy = "loopback_only"
	// NetworkOpen is the host network, used only by SandboxReadOnlyOnline.
	NetworkOpen NetworkPolicy = "open"
)

// loopbackNoProxy matches every host so clients that honor NO_PROXY for
// loopback addresses never bypass the filter proxy.
const loopbackNoProxy = "*"

func loopbackNoProxyEntries(ports []int) []string {
	entries := make([]string, 0, len(ports)*3)
	for _, port := range ports {
		if port <= 0 || port > 65535 {
			continue
		}
		entries = append(entries, fmt.Sprintf("127.0.0.1:%d", port), fmt.Sprintf("localhost:%d", port), fmt.Sprintf("[::1]:%d", port))
	}
	return entries
}

// proxyArgs are the provider-side environment for the loopback filter proxy.
func proxyArgs(port int) []string {
	proxy := fmt.Sprintf("http://127.0.0.1:%d", port)
	return []string{
		"HTTP_PROXY=" + proxy,
		"HTTPS_PROXY=" + proxy,
		"http_proxy=" + proxy,
		"https_proxy=" + proxy,
		"ALL_PROXY=" + proxy,
		"all_proxy=" + proxy,
		"NO_PROXY=" + loopbackNoProxy,
		"no_proxy=" + loopbackNoProxy,
	}
}

// SandboxProxyEnv reports the proxy environment variables BuildSandbox sets.
func SandboxProxyEnv(port int) []string { return proxyArgs(port) }

// BuildSandbox wraps the provider command with an OS sandbox.
//
// Linux (bubblewrap):
//
//	ro-bind / / (system read-only), dev/proc/tmpfs, workspace bind
//	(read-only or read-write by mode), profile home bind (writable), a private
//	network namespace (--unshare-net) with helper processes for the loopback
//	filter proxy and any explicitly forwarded host loopback port.
//
// macOS (sandbox-exec): a Seatbelt profile denying file writes outside the
// workspace (readonly mode) and denying non-loopback network.
func BuildSandbox(mode SandboxMode, workspace, providerBinary string, providerArgs, env []string) (*SandboxSpec, []string, []string, error) {
	return BuildSandboxWithLoopback(mode, workspace, providerBinary, providerArgs, env, nil)
}

// BuildSandboxWithLoopback is BuildSandbox plus explicit host loopback
// forwards. A forwarded port is reachable inside the sandbox on the same port;
// every other destination still fails closed.
func BuildSandboxWithLoopback(mode SandboxMode, workspace, providerBinary string, providerArgs, env []string, forward *LoopbackForward) (*SandboxSpec, []string, []string, error) {
	return BuildSandboxWithOptions(mode, workspace, providerBinary, providerArgs, env, SandboxOptions{Forward: forward})
}

// SandboxOptions carries the launch-scoped host surface a sandboxed provider
// needs: extra writable/read-only mounts and explicit loopback forwards.
type SandboxOptions struct {
	Mounts []HostMount
	// Forward exposes host loopback ports (nil forwards nothing).
	Forward *LoopbackForward
	// NoProxyPorts are loopback ports whose clients must talk to them
	// directly (NO_PROXY env) instead of through the filter proxy.
	NoProxyPorts []int
	// BridgeSocket is the sandbox-visible path of the launcher-owned SOCKS5
	// control socket used by the loopback bridge (mount it in the sandbox).
	BridgeSocket string
}

// workspaceContainsPrivateFiles is true for the home, for a folder above it and
// for the folder of a provider, such as ~/.claude.
func workspaceContainsPrivateFiles(workspace string) bool {
	home, err := filepath.EvalSymlinks(config.BaseHome())
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(workspace); err == nil {
		workspace = resolved
	}
	return slices.ContainsFunc(privateHomeFiles, func(file string) bool {
		path := filepath.Join(home, file)
		if insideAny(path, []string{workspace}) {
			return true
		}
		// The folder or the file may be a link, as with dotfiles kept in a project.
		if folder, err := filepath.EvalSymlinks(filepath.Dir(path)); err == nil && insideAny(filepath.Join(folder, filepath.Base(path)), []string{workspace}) {
			return true
		}
		target, err := filepath.EvalSymlinks(path)
		return err == nil && insideAny(target, []string{workspace})
	})
}

// launchedFiles are the programs to keep visible. The first argument counts only
// when it is the script that the binary interprets: any other path is data.
func launchedFiles(helper, binary string, args []string) []string {
	files := []string{helper, binary}
	if len(args) > 0 && filepath.IsAbs(args[0]) {
		switch strings.ToLower(filepath.Ext(args[0])) {
		case ".js", ".mjs", ".cjs", ".py":
			files = append(files, args[0])
		}
	}
	return files
}

// BuildSandboxWithOptions is the full sandbox builder.
func BuildSandboxWithOptions(mode SandboxMode, workspace, providerBinary string, providerArgs, env []string, opts SandboxOptions) (*SandboxSpec, []string, []string, error) {
	if mode == SandboxNone {
		return nil, append([]string{providerBinary}, providerArgs...), env, nil
	}
	bin, err := resolveSandboxBinary()
	if err != nil {
		return nil, nil, nil, err
	}
	if strings.TrimSpace(workspace) == "" {
		return nil, nil, nil, fmt.Errorf("sandbox requires an explicit workspace path")
	}
	absWorkspace, err := filepath.Abs(workspace)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("sandbox workspace: %w", err)
	}
	var forwardPorts []int
	if opts.Forward != nil {
		for _, p := range opts.Forward.Ports {
			if p > 0 && p < 65536 {
				forwardPorts = append(forwardPorts, p)
			}
		}
	}
	// The isolated provider profile home contains the CLI auth/session state
	// and must stay writable; resolve it from the launch env.
	profileHome := envValue(env, "HOME")

	spec := &SandboxSpec{Mode: mode, Binary: bin}
	switch runtime.GOOS {
	case "linux":
		online := mode == SandboxReadOnlyOnline
		// bwrap cannot mount on a path that goes through a link.
		links := map[string]string{absWorkspace: realPath(absWorkspace)}
		absWorkspace = realPath(absWorkspace)
		helperExe, err := sandboxHelperExecutable()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("sandbox helper executable: %w", err)
		}
		proxyPort, err := freeLoopbackPort()
		if err != nil {
			return nil, nil, nil, fmt.Errorf("sandbox network lock: %w", err)
		}
		spec.Mechanism = "bwrap"
		// Helpers run as the Nexus binary itself (same artifact) and their
		// stdio is redirected so the supervised process sees only the
		// provider's own streams.
		prefix := strings.Join(quoteAll(helperLaunchArgs), " ")
		launch := "(setsid " + shellQuote(helperExe) + " " + prefix + " " + HelperFilterProxy +
			" --allow " + shellQuote(strings.Join(forwardPortsFormatted(opts.Forward), ",")) +
			" --listen 127.0.0.1:" + fmt.Sprint(proxyPort) + " >/dev/null 2>&1 </dev/null &) ; "
		bridgeSocket := strings.TrimSpace(opts.BridgeSocket)
		if !online && len(forwardPorts) > 0 && bridgeSocket != "" {
			launch += "(setsid " + shellQuote(helperExe) + " " + prefix + " " + HelperLoopbackBridge +
				" --ports " + shellQuote(strings.Join(intsToStrings(forwardPorts), ",")) +
				" --socket " + shellQuote(bridgeSocket) +
				" >/dev/null 2>&1 </dev/null &) ; "
		}
		shellCmd := launch + "exec " + shellQuote(providerBinary) + joinShellArgs(providerArgs)
		args := []string{
			"--ro-bind", "/", "/",
			"--dev", "/dev",
			"--proc", "/proc",
			"--tmpfs", "/tmp",
			// The helpers above live in this process namespace, so they end
			// with the provider, and the provider cannot see or signal others.
			"--unshare-pid",
			"--unshare-ipc",
			"--die-with-parent",
			"--chdir", absWorkspace,
		}
		if online {
			shellCmd = "exec " + shellQuote(providerBinary) + joinShellArgs(providerArgs)
		} else {
			args = append(args, "--unshare-net")
		}
		mounts := []HostMount{}
		opened := []string{absWorkspace}
		for _, mount := range append([]HostMount{{Path: profileHome, Writable: true}}, opts.Mounts...) {
			if mount.Path == "" || !filepath.IsAbs(mount.Path) {
				continue
			}
			link := filepath.Clean(mount.Path)
			mount.Path = realPath(link)
			if mount.Path == absWorkspace || mount.Path == "/" {
				continue
			}
			if info, statErr := os.Stat(mount.Path); statErr != nil || !info.IsDir() {
				continue
			}
			links[link] = mount.Path
			mounts = append(mounts, mount)
			opened = append(opened, mount.Path)
		}
		// A workspace that contains private files comes first, so that they are
		// hidden inside it too.
		containsPrivate := workspaceContainsPrivateFiles(absWorkspace)
		writable := ""
		if containsPrivate {
			writable = absWorkspace
		}
		private, err := hidePrivatePaths(launchedFiles(helperExe, providerBinary, providerArgs), writable, opened, bridgeSocket)
		if err != nil {
			return nil, nil, nil, err
		}
		args = append(args, private.socketsFirst...)
		workspaceMount := []string{"--ro-bind", absWorkspace, absWorkspace}
		if mode == SandboxWorkspaceWrite {
			workspaceMount[0] = "--bind"
		}
		if containsPrivate {
			args = append(args, workspaceMount...)
		}
		args = append(args, private.args...)
		if online {
			args = append(args, resolverArgs()...)
		}
		if bridgeSocket != "" {
			if _, statErr := os.Stat(bridgeSocket); statErr == nil {
				args = append(args, "--bind", bridgeSocket, bridgeSocket)
			}
		}
		for _, mount := range mounts {
			if mount.Writable {
				args = append(args, "--bind", mount.Path, mount.Path)
			} else {
				args = append(args, "--ro-bind", mount.Path, mount.Path)
			}
		}
		if !containsPrivate {
			args = append(args, workspaceMount...)
		}
		args = append(args, private.socketsLast...)
		for _, dir := range private.assembled {
			if !insideAny(dir, opened) {
				args = append(args, "--remount-ro", dir)
			}
		}
		// The provider may use either path, and the link may be in a folder that is
		// shown empty.
		for _, link := range slices.Sorted(maps.Keys(links)) {
			if link != links[link] && insideAny(link, append([]string{"/tmp"}, private.hidden...)) && !insideAny(link, opened) {
				args = append(args, "--symlink", links[link], link)
			}
		}
		// The provider binary lives outside the workspace; --ro-bind / / above
		// already exposes it read-only. Helpers run in the same namespace.
		args = append(args, "--", "/bin/sh", "-c", shellCmd)
		spec.Args = args
		if len(private.mountPoints) > 0 {
			spec.mountPoints = private.mountPoints
			spec.Cleanup = func() { removeMountPoints(private.mountPoints) }
		}
		env = append(withoutEnv(env, temporaryDirEnv...), "TMPDIR=/tmp", "TMP=/tmp", "TEMP=/tmp")
		if online {
			return spec, args, env, nil
		}
		noProxy := strings.Join(append([]string{loopbackNoProxy}, loopbackNoProxyEntries(opts.NoProxyPorts)...), ",")
		wrappedEnv := append(append([]string(nil), env...), proxyArgs(proxyPort)...)
		wrappedEnv = append(wrappedEnv, "NO_PROXY="+noProxy, "no_proxy="+noProxy)
		return spec, args, wrappedEnv, nil
	case "darwin":
		if mode == SandboxReadOnlyOnline {
			return nil, nil, nil, fmt.Errorf("sandbox mode %s is not verified on this system", mode)
		}
		spec.Mechanism = "sandbox-exec"
		profile, err := seatbeltProfile(mode, absWorkspace, profileHome)
		if err != nil {
			return nil, nil, nil, err
		}
		args := append([]string{"-p", profile, providerBinary}, providerArgs...)
		spec.Args = args
		return spec, args, env, nil
	default:
		return nil, nil, nil, fmt.Errorf("OS sandbox is not implemented on %s", runtime.GOOS)
	}
}

// forwardPortsFormatted lists the loopback CONNECT targets the filter proxy
// may bridge (the explicitly forwarded services the bridge listens on).
func forwardPortsFormatted(forward *LoopbackForward) []string {
	if forward == nil {
		return nil
	}
	var out []string
	for _, port := range forward.Ports {
		if port > 0 && port < 65536 {
			out = append(out, fmt.Sprint(port))
		}
	}
	return out
}

func quoteAll(values []string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, shellQuote(value))
	}
	return out
}

func intsToStrings(values []int) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		out = append(out, fmt.Sprint(value))
	}
	return out
}

func seatbeltProfile(mode SandboxMode, workspace, profileHome string) (string, error) {
	// The profile is always consumed by macOS, so its paths use slashes even
	// when it is rendered on another platform.
	workspaceLiteral, err := seatbeltPathLiteral(workspace, "workspace")
	if err != nil {
		return "", err
	}
	profileHomeLiteral := ""
	if profileHome != "" {
		profileHomeLiteral, err = seatbeltPathLiteral(path.Clean(profileHome), "profile home")
		if err != nil {
			return "", err
		}
	}
	var b strings.Builder
	b.WriteString("(version 1)\n(deny default)\n")
	b.WriteString("(allow process*)\n(allow sysctl-read)\n(allow mach-lookup)\n")
	b.WriteString("(allow file-read*)\n")
	writeRule := "(allow file-write*"
	if mode == SandboxReadOnly {
		writeRule += " (subpath \"/dev\")"
	} else {
		writeRule += " (subpath " + workspaceLiteral + ") (subpath \"/dev\")"
	}
	if profileHomeLiteral != "" && strings.HasPrefix(path.Clean(profileHome), "/") {
		writeRule += " (subpath " + profileHomeLiteral + ")"
	}
	writeRule += ")"
	b.WriteString(writeRule + "\n")
	b.WriteString("(allow network* (local ip \"localhost:*\" \"127.0.0.1:*\" \"::1:*\"))\n")
	b.WriteString("(deny network*)\n")
	return b.String(), nil
}

// SBPL path literals cannot safely include quotes, backslashes, or control
// characters. Refuse the sandbox launch instead of interpolating those bytes
// into policy source where they could change the policy structure.
func seatbeltPathLiteral(value, label string) (string, error) {
	if !utf8.ValidString(value) {
		return "", fmt.Errorf("sandbox %s path is not valid UTF-8", label)
	}
	for _, r := range value {
		if r == '"' || r == '\\' || unicode.IsControl(r) {
			return "", fmt.Errorf("sandbox %s path contains a character unsupported by the macOS sandbox profile", label)
		}
	}
	return strconv.Quote(value), nil
}

func freeLoopbackPort() (int, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	address, ok := listener.Addr().(*net.TCPAddr)
	_ = listener.Close()
	if !ok || address.Port == 0 {
		return 0, fmt.Errorf("could not allocate a loopback port")
	}
	return address.Port, nil
}

const singleQuote = "'"

func shellQuote(value string) string {
	return singleQuote + strings.ReplaceAll(value, singleQuote, singleQuote+"\\"+singleQuote+singleQuote) + singleQuote
}

func joinShellArgs(args []string) string {
	var b strings.Builder
	for _, arg := range args {
		b.WriteString(" ")
		b.WriteString(shellQuote(arg))
	}
	return b.String()
}

func realPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}

// temporaryDirEnv name the temporary folder. The one of the host may be read-only
// inside the sandbox, which brings its own.
var temporaryDirEnv = []string{"TMPDIR", "TMP", "TEMP"}

func withoutEnv(env []string, keys ...string) []string {
	return slices.DeleteFunc(slices.Clone(env), func(entry string) bool {
		name, _, _ := strings.Cut(entry, "=")
		return slices.Contains(keys, name)
	})
}

func envValue(env []string, key string) string {
	prefix := key + "="
	for i := len(env) - 1; i >= 0; i-- {
		if strings.HasPrefix(env[i], prefix) {
			return strings.TrimPrefix(env[i], prefix)
		}
	}
	return ""
}

// ProviderSandboxMode reads the launch option without failing unknown values
// (they were validated by ParseSandboxMode at the boundary).
func ProviderSandboxMode(opts map[string]any) SandboxMode {
	if opts == nil {
		return SandboxNone
	}
	raw, _ := opts["sandbox"].(string)
	mode, err := ParseSandboxMode(raw)
	if err != nil {
		return SandboxNone
	}
	return mode
}

// SandboxEnvMarker is set on the provider process environment when the OS
// sandbox wrapper is active, so probes and evidence can tell the run was
// sandboxed even after the wrapper argv is hidden by the host handshake.
const SandboxEnvMarker = "NEXUS_OS_SANDBOX"

// NetworkEnvMarker records the network policy applied by the OS sandbox.
const NetworkEnvMarker = "NEXUS_OS_SANDBOX_NETWORK"

// EnsureSandboxAvailable fails closed when the host cannot build the boundary.
func EnsureSandboxAvailable(mode SandboxMode) error {
	if mode == SandboxNone {
		return nil
	}
	if !SandboxAvailable(mode) {
		_, err := resolveSandboxBinary()
		return err
	}
	return nil
}

// WorkspaceReadOnly reports whether a mode guarantees read-only workspace
// access at the OS boundary.
func (m SandboxMode) WorkspaceReadOnly() bool {
	return m == SandboxReadOnly || m == SandboxReadOnlyOnline
}

// NetworkDenied reports whether a mode guarantees no external network at the
// OS boundary.
func (m SandboxMode) NetworkDenied() bool { return m == SandboxReadOnly || m == SandboxWorkspaceWrite }
