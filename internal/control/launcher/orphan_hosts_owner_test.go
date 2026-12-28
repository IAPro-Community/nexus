package launcher

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func startOwnedHost(t *testing.T) int {
	t.Helper()
	cmd := startLongRunningTestProcess(t)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	// Reap the child as soon as it dies, so a killed host does not linger as a
	// zombie that still looks alive.
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	t.Cleanup(func() { _ = cmd.Process.Kill(); <-done })
	return cmd.Process.Pid
}

func writeOwnerRegistry(t *testing.T, sessions ...registry.RuntimeSession) string {
	t.Helper()
	data, err := json.Marshal(sessions)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "runtimes.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// A caller with an empty or foreign registry must not decide that sessions
// owned by another registry are orphans.
func TestReapOrphanHostsKeepsHostClaimedByItsOwnRegistry(t *testing.T) {
	for _, state := range []registry.RuntimeState{
		registry.StateStarting, registry.StateRunning, registry.StateWaiting,
		registry.StateApproval, registry.StateDetached, registry.StateHandoff,
	} {
		t.Run(string(state), func(t *testing.T) {
			pid := startOwnedHost(t)
			path := writeOwnerRegistry(t, registry.RuntimeSession{RuntimeID: "rt-owned", State: state, HostPID: pid})
			host := HostProcess{PID: pid, RuntimeID: "rt-owned", RegistryPaths: []string{path}}
			if n := ReapOrphanHostsFrom([]HostProcess{host}, nil); n != 0 {
				t.Fatalf("reaped=%d want 0", n)
			}
			if !registry.IsProcessAlive(pid) {
				t.Fatal("live session was killed by a foreign caller")
			}
		})
	}
}

func TestReapOrphanHostsKeepsHostWhenOwnerRegistryIsUnreadable(t *testing.T) {
	pid := startOwnedHost(t)
	path := filepath.Join(t.TempDir(), "runtimes.json")
	if err := os.WriteFile(path, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	host := HostProcess{PID: pid, RuntimeID: "rt-unknown", RegistryPaths: []string{path}}
	if n := ReapOrphanHostsFrom([]HostProcess{host}, nil); n != 0 {
		t.Fatalf("reaped=%d want 0 when ownership cannot be verified", n)
	}
}

func TestReapOrphanHostsKeepsStaleRowWithLiveProcesses(t *testing.T) {
	pid := startOwnedHost(t)
	session := registry.RuntimeSession{RuntimeID: "rt-stale", State: registry.StateStale, HostPID: pid, PID: pid}
	host := HostProcess{PID: pid, RuntimeID: "rt-stale"}
	if n := ReapOrphanHostsFrom([]HostProcess{host}, []registry.RuntimeSession{session}); n != 0 {
		t.Fatalf("reaped=%d want 0", n)
	}
}

func TestReapOrphanHostsStillReapsRealOrphans(t *testing.T) {
	for name, build := range map[string]func(pid int) []registry.RuntimeSession{
		"no row": func(int) []registry.RuntimeSession { return nil },
		"stopped row": func(pid int) []registry.RuntimeSession {
			return []registry.RuntimeSession{{RuntimeID: "rt-orphan", State: registry.StateStopped, HostPID: pid}}
		},
		"replaced by new host": func(pid int) []registry.RuntimeSession {
			return []registry.RuntimeSession{{RuntimeID: "rt-orphan", State: registry.StateRunning, HostPID: pid + 1}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pid := startOwnedHost(t)
			path := writeOwnerRegistry(t, build(pid)...)
			logs := filepath.Join(filepath.Dir(path), "logs")
			if err := os.Mkdir(logs, 0700); err != nil {
				t.Fatal(err)
			}
			host := HostProcess{PID: pid, RuntimeID: "rt-orphan", RegistryPaths: []string{path}}
			if n := ReapOrphanHostsFrom([]HostProcess{host}, nil); n != 1 {
				t.Fatalf("reaped=%d want 1", n)
			}
			line, err := os.ReadFile(filepath.Join(logs, "orphan-reaper.log"))
			if err != nil || !strings.Contains(string(line), "rt-orphan") || !strings.Contains(string(line), "caller_pid") {
				t.Fatalf("reap must record its caller, got %q err=%v", line, err)
			}
		})
	}
}

func TestHostRegistryPathsFollowsTheHostEnvironment(t *testing.T) {
	labeled := hostRegistryPaths([]byte("HOME=/home/a\x00NEXUS_DATA_DIR=/data/x\x00"), "/home/real")
	if len(labeled) != 1 || labeled[0] != filepath.Join("/data/x", "runtimes.json") {
		t.Fatalf("explicit data dir must win, got %v", labeled)
	}
	paths := strings.Join(hostRegistryPaths([]byte("HOME=/sandbox\x00NEXUS_REAL_HOME=/home/a\x00XDG_DATA_HOME=/xdg\x00"), "/home/real"), "\n")
	for _, want := range []string{"/xdg/nexus", "/home/a/.local/share/ai-manager", "/sandbox/.local/share/nexus", "/home/real/.local/share/ai-manager"} {
		if !strings.Contains(paths, filepath.Join(want, "runtimes.json")) {
			t.Fatalf("missing %s in %s", want, paths)
		}
	}
}
