//go:build linux

package host

import (
	"bytes"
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
	// The login folder is the simulated one, whoever runs the test.
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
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

func TestTypedAgentIsRecordedAfterAFailedWrite(t *testing.T) {
	sh, row := startShellHost(t, "p1", map[string]string{"claude": "read -r _"})
	typeLine(t, sh, "claude claude.sh\r")
	eventually(t, "agent recognized", func() bool { _, ok := row().Foreground(); return ok })

	// The registry cannot be written at the moment the agent leaves.
	good := sh.registry
	blocked := filepath.Join(t.TempDir(), "runtimes.json")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	setRegistry := func(reg *registry.Registry) {
		sh.foreground.mu.Lock()
		defer sh.foreground.mu.Unlock()
		sh.foreground.registry = reg
	}
	setRegistry(registry.NewRegistry(blocked))
	typeLine(t, sh, "\r")
	eventually(t, "agent left", func() bool { return !sh.hasForegroundAgent() })
	if _, ok := row().Foreground(); !ok {
		t.Fatal("the write did not fail")
	}
	setRegistry(good)
	eventually(t, "the exit is recorded", func() bool { _, ok := row().Foreground(); return !ok })
}

func TestShellOutsideAProjectStaysAShell(t *testing.T) {
	sh, row := startShellHost(t, "", map[string]string{"claude": "read -r _"})
	typeLine(t, sh, "claude claude.sh\r")
	time.Sleep(400 * time.Millisecond)
	if _, ok := row().Foreground(); ok || sh.watchesForeground() {
		t.Fatal("a terminal outside a project was watched")
	}
}

const say = `say() { printf '\033]7501;%s\033\\' "$1"; }; `

func TestTypedAgentReportsReachThePerson(t *testing.T) {
	sh, row := startShellHost(t, "p1", map[string]string{
		// Asks like a real agent: nothing is said until the terminal answers.
		"claude": say + `stty -echo raw; printf '\033]7501;?\033\\'; IFS= read -r -d '\\' answer; stty sane
case "$answer" in *states=*) ;; *) exit 3 ;; esac
say state=working:app=other; say state=blocked:kind=permission:app=claude-code:msg=UG9zc28gYXBhZ2FyPw==; read -r _`,
		"codex": say + `say state=working:app=codex; read -r _`,
	})
	typeLine(t, sh, "claude claude.sh\r")
	eventually(t, "question shown", func() bool { return row().NeedsYou() })
	if got := row(); got.AttentionContext != "Posso apagar?" || got.AgentProvider() != "claude" || got.Title != "Terminal 2" {
		t.Fatalf("context=%q provider=%s title=%q", got.AttentionContext, got.AgentProvider(), got.Title)
	}
	typeLine(t, sh, "\r")
	eventually(t, "question closed with the agent", func() bool { return !row().NeedsYou() && row().AgentProvider() == "shell" })

	// Another agent right after the first: its first report is its own.
	typeLine(t, sh, "claude claude.sh\r")
	eventually(t, "question shown again", func() bool { return row().NeedsYou() })
	typeLine(t, sh, "\rcodex codex.sh\r")
	eventually(t, "the next agent is working", func() bool {
		return row().AgentProvider() == "codex" && row().AttentionKind == AttentionWorking && row().AttentionContext == ""
	})
}

func TestPlainShellNeitherAnswersNorReports(t *testing.T) {
	sh, row := startShellHost(t, "p1", nil)
	typeLine(t, sh, `printf '\033]7501;?\033\\\033]7501;state=blocked:kind=question:app=claude\033\\'; IFS= read -r -t 1 -d '\' a; echo "got[${#a}]"`+"\r")
	eventually(t, "answer length printed", func() bool {
		out := string(sh.ringBuffer.ReplaySnapshot())
		return bytes.Contains([]byte(out), []byte("got[0]"))
	})
	if row().NeedsYou() || row().AttentionKind == AttentionNeedsUser {
		t.Fatal("a program in a plain shell raised a notice")
	}
}

func TestTypedAgentScreenIsNotRead(t *testing.T) {
	d := NewAttentionDetector("r", "shell", "local", "/w", nil)
	d.SetForeground("claude")
	d.ProcessChunk([]byte("Question 1 of 2\r\nDo you want to proceed? [y/N]\r\n"))
	if d.lastKind != AttentionIdle {
		t.Fatalf("the screen was read: %s", d.lastKind)
	}
}
