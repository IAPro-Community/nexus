//go:build linux

package driver

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

var procRoot = "/proc"

// processTree returns pid and its descendants, grouped by depth.
func processTree(pid int) [][]int {
	var levels [][]int
	seen := map[int]bool{}
	for level := []int{pid}; len(level) > 0 && len(levels) < 4; {
		var next []int
		for _, parent := range level {
			seen[parent] = true
			raw, err := os.ReadFile(filepath.Join(procRoot, strconv.Itoa(parent), "task", strconv.Itoa(parent), "children"))
			if err != nil {
				continue
			}
			for _, field := range strings.Fields(string(raw)) {
				if child, err := strconv.Atoi(field); err == nil && !seen[child] {
					next = append(next, child)
				}
			}
		}
		levels = append(levels, level)
		level = next
	}
	return levels
}

// processStart is the kernel start time of pid, which tells a live process apart
// from a later one that reused its number.
func processStart(pid int) string {
	raw, err := os.ReadFile(filepath.Join(procRoot, strconv.Itoa(pid), "stat"))
	if err != nil {
		return ""
	}
	// The command name may hold spaces, so fields are counted after it.
	end := strings.LastIndexByte(string(raw), ')')
	if end < 0 {
		return ""
	}
	fields := strings.Fields(string(raw[end+1:]))
	if len(fields) < 20 {
		return ""
	}
	return fields[19]
}

// proveClaudeSession reads the live-session record Claude Code keeps per process.
func proveClaudeSession(home string, pid int) string {
	return liveClaudeSession(home, pid).SessionID
}

func claudeTurnIdle(home string, pid int) bool {
	return liveClaudeSession(home, pid).Status == "idle"
}

type claudeSessionRecord struct {
	SessionID string `json:"sessionId"`
	ProcStart string `json:"procStart"`
	Status    string `json:"status"`
}

func liveClaudeSession(home string, pid int) claudeSessionRecord {
	return liveClaudeSessionIn(filepath.Join(home, ".claude"), pid)
}

// liveClaudeSessionIn reads the records kept in a Claude settings folder.
func liveClaudeSessionIn(folder string, pid int) claudeSessionRecord {
	if pid <= 0 {
		return claudeSessionRecord{}
	}
	for _, level := range processTree(pid) {
		for _, candidate := range level {
			raw, err := os.ReadFile(filepath.Join(folder, "sessions", strconv.Itoa(candidate)+".json"))
			if err != nil {
				continue
			}
			var record claudeSessionRecord
			if json.Unmarshal(raw, &record) != nil || record.ProcStart == "" {
				continue
			}
			if record.ProcStart == processStart(candidate) {
				return record
			}
		}
	}
	return claudeSessionRecord{}
}

// proveCodexSession finds the user thread whose writer lock the runtime holds.
// A TUI that visited several threads holds several locks: the one written most
// recently is the conversation in use.
func proveCodexSession(home string, pid int) string {
	if pid <= 0 {
		return ""
	}
	open := threadLocks(home)
	if len(open) == 0 {
		return ""
	}
	held := codex.LockedInodes(procRoot)
	for _, level := range processTree(pid) {
		var best string
		var bestAt time.Time
		for _, candidate := range level {
			if len(held[candidate]) == 0 || sharedCodexService(candidate) {
				continue
			}
			for inode := range held[candidate] {
				id := open[inode]
				if id == "" {
					continue
				}
				if at, ok := userThreadWrittenAt(home, id); ok && at.After(bestAt) {
					best, bestAt = id, at
				}
			}
		}
		if best != "" {
			return best
		}
	}
	return ""
}

// threadLocks maps the inode of each conversation lock in home to its thread.
func threadLocks(home string) map[uint64]string {
	threads := map[uint64]string{}
	locks, _ := filepath.Glob(filepath.Join(home, "thread-writer-locks", "*.lock"))
	for _, lock := range locks {
		id := strings.TrimSuffix(filepath.Base(lock), ".lock")
		info, err := os.Stat(lock)
		if id == "" || strings.HasPrefix(id, ".") || err != nil {
			continue
		}
		if stat, ok := info.Sys().(*syscall.Stat_t); ok {
			threads[stat.Ino] = id
		}
	}
	return threads
}

// sharedCodexService recognizes the background app server of Codex. It serves
// every window of a login, so what it holds says nothing about one of them.
func sharedCodexService(pid int) bool {
	raw, err := os.ReadFile(filepath.Join(procRoot, strconv.Itoa(pid), "cmdline"))
	if err != nil {
		return false
	}
	args := strings.Split(string(raw), "\x00")
	at := slices.Index(args, "app-server")
	return at > 0 && slices.ContainsFunc(args[at:], func(arg string) bool {
		return strings.HasPrefix(strings.TrimPrefix(arg, "--listen="), "unix:")
	})
}

// userThreadWrittenAt reports when a thread a person drives was last written.
// Subagent threads and threads without a rollout cannot be resumed by the user.
func userThreadWrittenAt(home, id string) (time.Time, bool) {
	paths, err := filepath.Glob(filepath.Join(home, "sessions", "*", "*", "*", "rollout-*"+id+".jsonl"))
	if err != nil || len(paths) == 0 {
		return time.Time{}, false
	}
	f, err := os.Open(paths[0])
	if err != nil {
		return time.Time{}, false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return time.Time{}, false
	}
	// session_meta is the first line and can be tens of kilobytes long.
	var meta struct {
		Payload struct {
			ThreadSource string `json:"thread_source"`
		} `json:"payload"`
	}
	if json.NewDecoder(f).Decode(&meta) != nil || meta.Payload.ThreadSource == "subagent" {
		return time.Time{}, false
	}
	return info.ModTime(), true
}

func codexTurnIdle(home string, pid int) bool {
	id := proveCodexSession(home, pid)
	if id == "" {
		return false
	}
	paths, err := filepath.Glob(filepath.Join(home, "sessions", "*", "*", "*", "rollout-*"+id+".jsonl"))
	return err == nil && len(paths) == 1 && rolloutTurnEnded(paths[0])
}

// rolloutTurnEnded reports whether the last task event in the rollout closed a
// turn. Only the tail is read; finding no event proves nothing.
func rolloutTurnEnded(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return false
	}
	const tail = 1 << 20
	buf := make([]byte, min(info.Size(), tail))
	if _, err := f.ReadAt(buf, info.Size()-int64(len(buf))); err != nil {
		return false
	}
	lines := bytes.Split(buf, []byte("\n"))
	for i := len(lines) - 1; i >= 0; i-- {
		var event struct {
			Type    string `json:"type"`
			Payload struct {
				Type string `json:"type"`
			} `json:"payload"`
		}
		if json.Unmarshal(lines[i], &event) != nil || event.Type != "event_msg" {
			continue
		}
		switch event.Payload.Type {
		case "task_complete", "turn_aborted":
			return true
		case "task_started":
			return false
		}
	}
	return false
}
