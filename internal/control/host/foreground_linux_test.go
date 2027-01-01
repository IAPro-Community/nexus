//go:build linux

package host

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

// startShellHost opens a real shell with a real terminal. Each agent is started
// with "<name> <name>.sh" and does what its script says.
func startShellHost(t *testing.T, projectID string, agents map[string]string) (*SessionHost, func() registry.RuntimeSession) {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not available")
	}
	program, err := os.ReadFile(bash)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	previous := foregroundInterval
	foregroundInterval = 50 * time.Millisecond
	t.Cleanup(func() { foregroundInterval = previous })
	bin := t.TempDir()
	for name, script := range agents {
		// A copy of bash under the agent's name running the given script.
		if err := os.WriteFile(filepath.Join(bin, name), program, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bin, name+".sh"), []byte(script+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	id := "shell-foreground-" + projectID + filepath.Base(t.TempDir())
	sh, err := NewSessionHost(Config{
		Session:  registry.RuntimeSession{RuntimeID: id, ProviderID: "shell", ProfileID: "local", ProjectID: projectID, ProjectName: "Loja", Title: "Terminal 2", Workspace: bin},
		Registry: reg, Binary: bash, Args: []string{"--norc", "--noprofile", "-i"}, Cwd: bin,
		Env: append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "HOME="+bin),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := sh.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sh.Terminate() })
	return sh, func() registry.RuntimeSession { s, _ := reg.Get(id); return s }
}

func typeLine(t *testing.T, sh *SessionHost, text string) {
	t.Helper()
	if err := sh.writeTerminalInput([]byte(text)); err != nil {
		t.Fatal(err)
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok() {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestTypedAgentAppearsAndLeavesWithItsProcess(t *testing.T) {
	sh, row := startShellHost(t, "p1", map[string]string{"claude": "read -r _"})
	typeLine(t, sh, "claude claude.sh\r")
	eventually(t, "agent recognized", func() bool { _, ok := row().Foreground(); return ok })
	agent, _ := row().Foreground()
	if agent.ProviderID != "claude" || agent.Login != registry.LoginComputer || time.Since(agent.StartedAt) > time.Minute {
		t.Fatalf("agent=%+v", agent)
	}
	typeLine(t, sh, "\x03")
	eventually(t, "agent gone", func() bool { _, ok := row().Foreground(); return !ok })
	if row().State != registry.StateRunning {
		t.Fatalf("the shell stopped: %s", row().State)
	}
}

func TestShellOutsideAProjectStaysAShell(t *testing.T) {
	sh, row := startShellHost(t, "", map[string]string{"claude": "read -r _"})
	typeLine(t, sh, "claude claude.sh\r")
	time.Sleep(400 * time.Millisecond)
	if _, ok := row().Foreground(); ok || sh.watchesForeground() {
		t.Fatal("a terminal outside a project was watched")
	}
}
