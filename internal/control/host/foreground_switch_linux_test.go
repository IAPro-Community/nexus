//go:build linux

package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

const typedConversation = "0199aaaa-1111-7222-8333-444455556666"

// recorded leaves the record Claude keeps about its own process.
const recorded = `mkdir -p "$HOME/.claude/sessions"; read -r -a f < /proc/$$/stat
record() { printf '{"sessionId":"` + typedConversation + `","procStart":"%s","status":"%s"}' "${f[21]}" "$1" > "$HOME/.claude/sessions/$$.json"; }
`

func startTypedClaude(t *testing.T, script, line string) (*SessionHost, func() registry.RuntimeSession, protocol.TypedAgentPayload) {
	t.Helper()
	sh, row := startShellHost(t, "p1", map[string]string{"claude": recorded + script, "nexus": ""})
	home := row().Workspace
	t.Setenv("NEXUS_REAL_HOME", home)
	// `nexus` is bash under another name: it runs the file named like the account.
	if err := os.WriteFile(filepath.Join(home, "claude:work"), []byte(`printf '%s\n' "$@" >> switched`), 0600); err != nil {
		t.Fatal(err)
	}
	typeLine(t, sh, line+"\r")
	eventually(t, "conversation proven", func() bool {
		_, data, _ := sh.typedAgent()
		return data.ProviderSessionID != ""
	})
	_, data, _ := sh.typedAgent()
	return sh, row, protocol.TypedAgentPayload{ProfileID: "work", ProviderSessionID: data.ProviderSessionID, StartedAt: data.StartedAt}
}

func switchedTo(row registry.RuntimeSession) string {
	raw, _ := os.ReadFile(filepath.Join(row.Workspace, "switched"))
	return strings.Join(strings.Fields(string(raw)), " ")
}

func TestSwitchContinuesTheConversationInTheSameTerminal(t *testing.T) {
	sh, row, wanted := startTypedClaude(t, "record idle; read -r _", "claude claude.sh --model 'opus[1m]' --add-dir /tmp")
	_, data, _ := sh.typedAgent()
	if data.Blocked != "" || strings.Join(data.Dropped, " ") != "--add-dir" ||
		data.ReturnCommand != "claude --resume "+typedConversation+" --model 'opus[1m]'" {
		t.Fatalf("offer=%+v", data)
	}
	// Two screens ask at once: only one change happens.
	results := make(chan string, 2)
	for range 2 {
		go func() { _, refusal := sh.switchTypedAgent(wanted); results <- refusal }()
	}
	first, second := <-results, <-results
	if (first == "") == (second == "") {
		t.Fatalf("results %q and %q", first, second)
	}
	eventually(t, "account command ran", func() bool { return switchedTo(row()) != "" })
	if got := switchedTo(row()); got != "--resume "+typedConversation+" --model opus[1m]" {
		t.Fatalf("arguments=%q", got)
	}
	if row().State != registry.StateRunning {
		t.Fatalf("terminal state=%s", row().State)
	}
}

func TestSwitchChangesNothingWhenItIsNotSafe(t *testing.T) {
	sh, row, wanted := startTypedClaude(t, `record busy
while read -r word; do record "$word"; done`, "claude claude.sh")
	refuse := func(want string, payload protocol.TypedAgentPayload) {
		t.Helper()
		if _, got := sh.switchTypedAgent(payload); got != want {
			t.Fatalf("refusal=%q, want %q", got, want)
		}
	}
	refuse(protocol.TypedAgentBusy, wanted)

	typeLine(t, sh, "idle\r")
	eventually(t, "agent idle", func() bool { _, data, _ := sh.typedAgent(); return data.Blocked == "" })
	sh.mu.Lock()
	sh.trackInputDraftLocked([]byte("metade de um pedido"))
	sh.mu.Unlock()
	refuse(protocol.TypedAgentDraft, wanted)
	sh.mu.Lock()
	sh.clearInputDraftLocked()
	sh.mu.Unlock()

	other := wanted
	other.StartedAt = wanted.StartedAt.Add(-time.Minute)
	refuse(protocol.TypedAgentChanged, other)
	other = wanted
	other.ProviderSessionID = strings.Replace(typedConversation, "0199", "0200", 1)
	refuse(protocol.TypedAgentChanged, other)
	other = wanted
	other.ProfileID = "work; id"
	refuse(protocol.TypedAgentOption, other)

	t.Setenv("NEXUS_REAL_HOME", t.TempDir())
	refuse(protocol.TypedAgentFolder, wanted)
	if agent, _, _ := sh.typedAgent(); !agent.Running() || switchedTo(row()) != "" {
		t.Fatal("a refused change touched the agent")
	}
}

func TestSwitchNeverForcesTheAgentToClose(t *testing.T) {
	previous := agentExitTimeout
	agentExitTimeout = 300 * time.Millisecond
	t.Cleanup(func() { agentExitTimeout = previous })
	sh, row, wanted := startTypedClaude(t, "trap '' TERM; record idle; while :; do read -r _; done", "claude claude.sh")
	if _, got := sh.switchTypedAgent(wanted); got != protocol.TypedAgentDidNotExit {
		t.Fatalf("refusal=%q", got)
	}
	if agent, _, _ := sh.typedAgent(); !agent.Running() || switchedTo(row()) != "" {
		t.Fatal("the agent was forced or the command was typed")
	}
}

func TestSwitchTypesNothingIntoAScriptThatCalledTheAgent(t *testing.T) {
	previous := agentExitTimeout
	agentExitTimeout = 500 * time.Millisecond
	t.Cleanup(func() { agentExitTimeout = previous })
	sh, row, wanted := startTypedClaude(t, "record idle; read -r _", "bash --norc -c 'claude claude.sh; read -r typed; echo $typed > typed'")
	if _, got := sh.switchTypedAgent(wanted); got != protocol.TypedAgentTerminalBusy {
		t.Fatalf("refusal=%q", got)
	}
	if _, err := os.Stat(filepath.Join(row().Workspace, "typed")); err == nil || switchedTo(row()) != "" {
		t.Fatal("the command went to the script")
	}
}

// Codex closes on request without giving the screen, mouse and keyboard back.
func TestSwitchGivesTheScreenBack(t *testing.T) {
	sh, row, wanted := startTypedClaude(t, `printf '\033[?1049h\033[?1003h'; record idle; read -r _`, "claude claude.sh")
	if _, refusal := sh.switchTypedAgent(wanted); refusal != "" {
		t.Fatal(refusal)
	}
	eventually(t, "account command ran", func() bool { return switchedTo(row()) != "" })
	_, after, _ := strings.Cut(string(sh.ringBuffer.Bytes()), "\x1b[?1049h")
	before, _, typed := strings.Cut(after, "nexus claude:work")
	if !typed || strings.Count(before, "\x1b[?1049l") != 1 || !strings.Contains(before, "\x1b[?1003l") {
		t.Fatalf("output before the command=%q", before)
	}
}

func TestSwitchLeavesACleanScreenAlone(t *testing.T) {
	sh, row, wanted := startTypedClaude(t, `printf '\033[?1049h'; trap "printf '\033[?1049l'; exit" TERM; record idle; read -r _`, "claude claude.sh")
	if _, refusal := sh.switchTypedAgent(wanted); refusal != "" {
		t.Fatal(refusal)
	}
	eventually(t, "account command ran", func() bool { return switchedTo(row()) != "" })
	// Leaving twice would move the cursor over what the agent printed last.
	if out := string(sh.ringBuffer.Bytes()); strings.Count(out, "\x1b[?1049l") != 1 {
		t.Fatalf("output=%q", out)
	}
}

func TestAlternateScreenIsFollowedAcrossChunks(t *testing.T) {
	var screen alternateScreen
	for _, step := range []struct {
		chunk string
		on    bool
	}{{"a\x1b[?10", false}, {"49hb", true}, {"plain", true}, {"\x1b[?1049l\x1b[?1049h", true}, {"\x1b[?1049", true}, {"l", false}} {
		screen.follow([]byte(step.chunk))
		if screen.on.Load() != step.on {
			t.Fatalf("after %q on=%v", step.chunk, screen.on.Load())
		}
	}
}

func TestPlainShellHasNoAgentToSwitch(t *testing.T) {
	sh, _ := startShellHost(t, "p1", nil)
	for _, command := range []protocol.CommandType{protocol.CmdTypedAgent, protocol.CmdSwitchTypedAgent} {
		req, err := protocol.NewRequest(command, protocol.TypedAgentPayload{ProfileID: "work"})
		if err != nil {
			t.Fatal(err)
		}
		if resp := sh.answerTypedAgent(req); resp.OK || resp.Error != protocol.TypedAgentChanged {
			t.Fatalf("%s: %+v", command, resp)
		}
	}
}
