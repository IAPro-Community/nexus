//go:build linux

package driver

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

// statFields returns the fields of /proc/<pid>/stat after the command name,
// which may itself hold spaces and parentheses.
func statFields(pid int) []string {
	raw, err := os.ReadFile(filepath.Join(procRoot, strconv.Itoa(pid), "stat"))
	if err != nil {
		return nil
	}
	end := bytes.LastIndexByte(raw, ')')
	if end < 0 {
		return nil
	}
	fields := strings.Fields(string(raw[end+1:]))
	if len(fields) < 20 {
		return nil
	}
	return fields
}

const (
	statGroup      = 2
	statForeground = 5
	statStart      = 19
)

// foregroundGroup is the process group that owns the terminal of pid.
func foregroundGroup(pid int) int {
	fields := statFields(pid)
	if fields == nil {
		return 0
	}
	group, _ := strconv.Atoi(fields[statForeground])
	return group
}

// ShellInForeground reports whether the shell itself is waiting for a command.
func ShellInForeground(shellPID int) bool {
	fields := statFields(shellPID)
	return fields != nil && fields[statGroup] == fields[statForeground]
}

// FindTypedAgent returns the agent in front of the terminal of a shell. Only
// processes of the foreground group count, so what an agent or `nexus claude`
// runs elsewhere is never taken for it.
func FindTypedAgent(shellPID int) (TypedAgent, bool) {
	group := foregroundGroup(shellPID)
	if group <= 1 || ShellInForeground(shellPID) {
		return TypedAgent{}, false
	}
	for _, level := range processTree(group) {
		for _, pid := range level {
			fields := statFields(pid)
			if fields == nil || fields[statGroup] != strconv.Itoa(group) {
				continue
			}
			dir := filepath.Join(procRoot, strconv.Itoa(pid))
			exe, _ := os.Readlink(filepath.Join(dir, "exe"))
			cmdline, err := os.ReadFile(filepath.Join(dir, "cmdline"))
			if err != nil {
				continue
			}
			argv := strings.Split(strings.TrimSuffix(string(cmdline), "\x00"), "\x00")
			// The running file may have been replaced by an update.
			provider, args := agentCommand(strings.TrimSuffix(exe, " (deleted)"), argv)
			if provider == "" {
				continue
			}
			if !interactiveAgent(provider, args) {
				return TypedAgent{}, false
			}
			agent := TypedAgent{
				ProviderID: provider, PID: pid, Start: fields[statStart],
				StartedAt: startedAt(fields[statStart]), args: args, folder: processFolder(dir, provider),
			}
			agent.Login = loginOf(agent.folder)
			return agent, true
		}
	}
	return TypedAgent{}, false
}

func startedAt(ticks string) time.Time {
	raw, err := os.ReadFile(filepath.Join(procRoot, "stat"))
	if err != nil {
		return time.Time{}
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if boot, ok := strings.CutPrefix(line, "btime "); ok {
			seconds, err := strconv.ParseInt(strings.TrimSpace(boot), 10, 64)
			since, err2 := strconv.ParseInt(ticks, 10, 64)
			if err == nil && err2 == nil {
				// USER_HZ is 100 on Linux.
				return time.Unix(seconds, since*int64(10*time.Millisecond)).UTC()
			}
		}
	}
	return time.Time{}
}

// processFolder reads three variables of the process and forgets the rest.
func processFolder(dir, provider string) folder {
	raw, err := os.ReadFile(filepath.Join(dir, "environ"))
	if err != nil {
		return ""
	}
	value := func(name string) string {
		for _, entry := range bytes.Split(raw, []byte{0}) {
			if found, ok := bytes.CutPrefix(entry, []byte(name+"=")); ok {
				return string(found)
			}
		}
		return ""
	}
	return agentFolder(provider, value("HOME"), value("CLAUDE_CONFIG_DIR"), value("CODEX_HOME"))
}

// Running reports whether this very process still runs.
func (a TypedAgent) Running() bool {
	fields := statFields(a.PID)
	return fields != nil && fields[0] != "Z" && fields[statStart] == a.Start
}

// AskToExit asks this very process to end. Nothing here ever forces it.
func (a TypedAgent) AskToExit() error {
	if !a.Running() {
		return nil
	}
	return syscall.Kill(a.PID, syscall.SIGTERM)
}

// SessionID is the conversation proven to belong to this process, or "".
func (a TypedAgent) SessionID() string {
	if a.folder == "" || !a.Running() {
		return ""
	}
	if a.ProviderID == "codex" {
		return proveCodexSession(string(a.folder), a.PID)
	}
	return liveClaudeSessionIn(string(a.folder), a.PID).SessionID
}

// Idle reports that the agent is between answers. False means busy or unknown.
func (a TypedAgent) Idle() bool {
	if a.folder == "" || !a.Running() {
		return false
	}
	if a.ProviderID == "codex" {
		return codexTurnIdle(string(a.folder), a.PID)
	}
	return liveClaudeSessionIn(string(a.folder), a.PID).Status == "idle"
}

// HeldByService reports that the conversations of this Codex are kept open by
// the background service its windows share. Which one belongs to this window
// cannot be told, and the service keeps it open after the window closes.
func (a TypedAgent) HeldByService() bool {
	if a.ProviderID != "codex" || a.folder == "" || slices.Contains(a.args, "--no-daemon") {
		return false
	}
	open := threadLocks(string(a.folder))
	for pid, inodes := range codex.LockedInodes(procRoot) {
		for inode := range inodes {
			if open[inode] != "" && sharedCodexService(pid) {
				return true
			}
		}
	}
	return false
}
