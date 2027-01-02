package launcher

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
)

const (
	runtimeRegistryFile = "runtimes.json"
	orphanReaperLogFile = "orphan-reaper.log"
)

// hostRegistryPaths lists every registry a SessionHost may be recorded in,
// derived from the environment of the host itself. The caller's environment is
// not evidence of ownership: a test binary, a sandboxed profile or a process
// whose data dir changed would otherwise look at an empty registry and treat
// every live session as an orphan. An explicit data dir is authoritative;
// without one, all default locations are candidates.
func hostRegistryPaths(environ []byte, accountHome string) []string {
	if scope := parseHostEnvScope(environ); scope.DataDir != "" {
		return []string{filepath.Join(scope.DataDir, runtimeRegistryFile)}
	}
	env := map[string]string{}
	for _, entry := range strings.Split(string(environ), "\x00") {
		if k, v, ok := strings.Cut(entry, "="); ok && strings.TrimSpace(v) != "" {
			env[k] = v
		}
	}
	bases := []string{env["XDG_DATA_HOME"]}
	for _, home := range []string{
		env["NEXUS_REAL_HOME"], env["AI_REAL_HOME"],
		config.StripProfileSandboxPath(env["HOME"]), env["HOME"], accountHome,
	} {
		if home != "" {
			bases = append(bases, filepath.Join(home, ".local", "share"))
		}
	}
	seen := map[string]bool{}
	var paths []string
	for _, base := range bases {
		if base == "" {
			continue
		}
		for _, name := range []string{"nexus", "ai-cli", "ai-manager"} {
			path := filepath.Join(base, name, runtimeRegistryFile)
			if !seen[path] {
				seen[path] = true
				paths = append(paths, path)
			}
		}
	}
	return paths
}

// sessionClaimsHost reports whether a registry row still owns this process. A
// row that names another host PID belongs to a replacement generation. STALE
// only means that the row could not be validated, so it keeps the host while
// both recorded processes are provably alive.
func sessionClaimsHost(session registry.RuntimeSession, host HostProcess) bool {
	if session.RuntimeID != host.RuntimeID {
		return false
	}
	if session.HostPID != 0 && session.HostPID != host.PID {
		return false
	}
	if session.IsActive() {
		return true
	}
	return session.State == registry.StateStale && session.HostLive() && session.ProviderLive()
}

// hostClaimedByOwner checks the host's own registries, read-only. It fails
// closed: when a registry exists but cannot be read, the host is kept, because
// leaking a process is recoverable and killing a live session is not.
func hostClaimedByOwner(host HostProcess) bool {
	for _, path := range host.RegistryPaths {
		data, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return true
		}
		var sessions []registry.RuntimeSession
		if err := json.Unmarshal(data, &sessions); err != nil {
			return true
		}
		for _, session := range sessions {
			if sessionClaimsHost(session, host) {
				return true
			}
		}
	}
	return false
}

// recordOrphanReap leaves evidence of who ended a host, next to the logs of
// the owner. The reaped host only sees an ordinary stop request, so without
// this line the caller cannot be identified afterwards.
func recordOrphanReap(host HostProcess) {
	for _, path := range host.RegistryPaths {
		logs := filepath.Join(filepath.Dir(path), "logs")
		if info, err := os.Stat(logs); err != nil || !info.IsDir() {
			continue
		}
		file, err := os.OpenFile(filepath.Join(logs, orphanReaperLogFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if err != nil {
			continue
		}
		executable, _ := os.Executable()
		cwd, _ := os.Getwd()
		_, _ = fmt.Fprintf(file, "%s reaped runtime_id=%q host_pid=%d caller_pid=%d caller_ppid=%d caller_exe=%q caller_cwd=%q\n",
			time.Now().Format(time.RFC3339Nano), host.RuntimeID, host.PID, os.Getpid(), os.Getppid(), executable, cwd)
		_ = file.Close()
		return
	}
}
