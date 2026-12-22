//go:build linux

package driver

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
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
	if pid <= 0 {
		return claudeSessionRecord{}
	}
	for _, level := range processTree(pid) {
		for _, candidate := range level {
			raw, err := os.ReadFile(filepath.Join(home, ".claude", "sessions", strconv.Itoa(candidate)+".json"))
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

// lockedInodes maps each process to the inodes it holds an exclusive flock on.
func lockedInodes() map[int]map[uint64]bool {
	held := map[int]map[uint64]bool{}
	f, err := os.Open(filepath.Join(procRoot, "locks"))
	if err != nil {
		return held
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 6 || fields[1] != "FLOCK" || fields[3] != "WRITE" {
			continue
		}
		pid, err := strconv.Atoi(fields[4])
		if err != nil {
			continue
		}
		parts := strings.Split(fields[5], ":")
		inode, err := strconv.ParseUint(parts[len(parts)-1], 10, 64)
		if err != nil {
			continue
		}
		if held[pid] == nil {
			held[pid] = map[uint64]bool{}
		}
		held[pid][inode] = true
	}
	return held
}

// proveCodexSession finds the user thread whose writer lock the runtime holds.
// A TUI that visited several threads holds several locks: the one written most
// recently is the conversation in use.
func proveCodexSession(home string, pid int) string {
	if pid <= 0 {
		return ""
	}
	locks, err := filepath.Glob(filepath.Join(home, "thread-writer-locks", "*.lock"))
	if err != nil || len(locks) == 0 {
		return ""
	}
	held := lockedInodes()
	for _, level := range processTree(pid) {
		var best string
		var bestAt time.Time
		for _, candidate := range level {
			for _, lock := range locks {
				id := strings.TrimSuffix(filepath.Base(lock), ".lock")
				info, err := os.Stat(lock)
				if id == "" || strings.HasPrefix(id, ".") || err != nil {
					continue
				}
				stat, ok := info.Sys().(*syscall.Stat_t)
				if !ok || !held[candidate][stat.Ino] {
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
