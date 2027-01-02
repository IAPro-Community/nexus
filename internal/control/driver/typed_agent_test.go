//go:build linux

package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeProcess struct {
	parent, group int
	exe           string
	args          []string
	env           []string
}

// fakeTerminal builds /proc for a shell (pid 100) and what runs in front of it.
func fakeTerminal(t *testing.T, foreground int, processes map[int]fakeProcess) string {
	t.Helper()
	root := t.TempDir()
	processes[100] = fakeProcess{parent: 1, group: 100, exe: "/usr/bin/zsh", args: []string{"zsh"}}
	children := map[int]string{}
	for pid, p := range processes {
		children[p.parent] += fmt.Sprintf("%d ", pid)
	}
	for pid, p := range processes {
		dir := filepath.Join(root, fmt.Sprint(pid))
		// state ppid pgrp session tty tpgid, then fields up to the start time.
		stat := fmt.Sprintf("%d (a b) S %d %d 100 34816 %d%s %d 0\n", pid, p.parent, p.group, foreground, strings.Repeat(" 0", 13), pid*10)
		writeFile(t, filepath.Join(dir, "stat"), stat)
		writeFile(t, filepath.Join(dir, "cmdline"), strings.Join(p.args, "\x00")+"\x00")
		writeFile(t, filepath.Join(dir, "environ"), strings.Join(p.env, "\x00")+"\x00")
		writeFile(t, filepath.Join(dir, "task", fmt.Sprint(pid), "children"), children[pid])
		if err := os.Symlink(p.exe, filepath.Join(dir, "exe")); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(root, "stat"), "btime 1000\n")
	previous := procRoot
	procRoot = root
	t.Cleanup(func() { procRoot = previous })
	return root
}

func TestFindTypedAgent(t *testing.T) {
	const npm = "/home/u/.nvm/lib/node_modules"
	claude := fakeProcess{parent: 100, group: 200, exe: npm + "/@anthropic-ai/claude-code/bin/claude.exe", args: []string{"claude"}}
	withArgs := func(p fakeProcess, args ...string) fakeProcess { p.args = args; return p }
	node := func(args ...string) fakeProcess {
		return fakeProcess{parent: 100, group: 200, exe: "/usr/bin/node", args: append([]string{"node"}, args...)}
	}
	codex := func(args ...string) fakeProcess {
		return fakeProcess{parent: 100, group: 200, exe: "/opt/codex/bin/codex", args: append([]string{"codex"}, args...)}
	}
	for name, tc := range map[string]struct {
		foreground int
		processes  map[int]fakeProcess
		provider   string
		pid        int
	}{
		"claude":             {200, map[int]fakeProcess{200: claude}, "claude", 200},
		"claude with prompt": {200, map[int]fakeProcess{200: withArgs(claude, "claude", "--model", "opus", "fix the mcp test")}, "claude", 200},
		"versioned install":  {200, map[int]fakeProcess{200: {parent: 100, group: 200, exe: "/home/u/.local/share/claude/versions/2.1.9", args: []string{"claude"}}}, "claude", 200},
		"claude by node":     {200, map[int]fakeProcess{200: node(npm + "/@anthropic-ai/claude-code/cli.js")}, "claude", 200},
		"codex by node":      {200, map[int]fakeProcess{200: node("/home/u/.nvm/bin/codex", "--yolo"), 201: {parent: 200, group: 200, exe: "/v/codex", args: []string{"/v/codex", "--yolo"}}}, "codex", 200},
		"codex resume":       {200, map[int]fakeProcess{200: codex("resume", "x")}, "codex", 200},
		"inside a script":    {200, map[int]fakeProcess{200: {parent: 100, group: 200, exe: "/bin/bash", args: []string{"bash", "./work.sh"}}, 201: {parent: 200, group: 200, exe: claude.exe, args: []string{"claude"}}}, "claude", 201},
		"print mode":         {200, map[int]fakeProcess{200: withArgs(claude, "claude", "-p", "hi")}, "", 0},
		"print after model":  {200, map[int]fakeProcess{200: withArgs(claude, "claude", "--model", "opus", "--print")}, "", 0},
		"claude mcp":         {200, map[int]fakeProcess{200: withArgs(claude, "claude", "mcp", "list")}, "", 0},
		"codex exec":         {200, map[int]fakeProcess{200: codex("-m", "gpt", "exec", "hi")}, "", 0},
		"nexus claude":       {200, map[int]fakeProcess{200: {parent: 100, group: 200, exe: "/usr/bin/nexus", args: []string{"nexus", "claude"}}, 300: {parent: 200, group: 300, exe: claude.exe, args: []string{"claude"}}}, "", 0},
		"shell at prompt":    {100, map[int]fakeProcess{200: claude}, "", 0},
		"another program":    {200, map[int]fakeProcess{200: {parent: 100, group: 200, exe: "/usr/bin/vim", args: []string{"vim", "claude"}}}, "", 0},
		"server by node":     {200, map[int]fakeProcess{200: node("server.js", "codex")}, "", 0},
	} {
		t.Run(name, func(t *testing.T) {
			fakeTerminal(t, tc.foreground, tc.processes)
			agent, ok := FindTypedAgent(100)
			if ok != (tc.provider != "") || agent.ProviderID != tc.provider || agent.PID != tc.pid {
				t.Fatalf("got %q pid %d (%v), want %q pid %d", agent.ProviderID, agent.PID, ok, tc.provider, tc.pid)
			}
			if got := ShellInForeground(100); got != (tc.foreground == 100) {
				t.Fatalf("shell in foreground = %v", got)
			}
		})
	}
}

func TestTypedAgentFollowsItsOwnFolder(t *testing.T) {
	data, home, custom := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	exe := "/opt/claude"
	account := filepath.Join(data, "profiles", "claude", "work", "home")
	for name, tc := range map[string]struct {
		env    []string
		folder string
		login  string
	}{
		"computer":      {[]string{"HOME=" + home, "SECRET=x"}, filepath.Join(home, ".claude"), "computer"},
		"custom folder": {[]string{"HOME=" + home, "CLAUDE_CONFIG_DIR=" + custom}, custom, "computer"},
		"nexus account": {[]string{"HOME=" + account}, filepath.Join(account, ".claude"), "nexus"},
	} {
		t.Run(name, func(t *testing.T) {
			fakeTerminal(t, 200, map[int]fakeProcess{200: {parent: 100, group: 200, exe: exe, args: []string{"claude"}, env: tc.env}})
			record := filepath.Join(tc.folder, "sessions", "200.json")
			writeFile(t, record, `{"sessionId":"abc","procStart":"1","status":"idle"}`)
			agent, ok := FindTypedAgent(100)
			if !ok || agent.Login != tc.login {
				t.Fatalf("agent=%+v ok=%v", agent, ok)
			}
			if agent.SessionID() != "" || agent.Idle() {
				t.Fatal("a record of another process proved a conversation")
			}
			writeFile(t, record, `{"sessionId":"abc","procStart":"2000","status":"idle"}`)
			if agent.SessionID() != "abc" || !agent.Idle() {
				t.Fatalf("session=%q idle=%v", agent.SessionID(), agent.Idle())
			}
			if agent.StartedAt.Unix() != 1020 || !agent.Running() {
				t.Fatalf("started=%v running=%v", agent.StartedAt, agent.Running())
			}
			for _, text := range []string{fmt.Sprintf("%v", agent), fmt.Sprintf("%+v", agent)} {
				if strings.Contains(text, tc.folder) || strings.Contains(text, "SECRET") {
					t.Fatalf("the folder or the environment can reach a log: %s", text)
				}
			}
		})
	}
}
