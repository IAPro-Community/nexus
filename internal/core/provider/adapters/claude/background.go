package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

// Claude Code keeps background sessions per configuration folder, while Nexus
// accounts share conversations. Only the owning account can open or stop one.

// BackgroundSession is a conversation Claude Code moved to the background.
type BackgroundSession struct {
	ID        string    `json:"id"`
	SessionID string    `json:"session_id"`
	Profile   string    `json:"profile"`
	Workspace string    `json:"workspace"`
	Name      string    `json:"name,omitempty"`
	Running   bool      `json:"running"`
	Idle      bool      `json:"idle"`
	CreatedAt time.Time `json:"created_at"`
	// MovedFrom is the conversation this one continues. Until the first new
	// message, only that transcript holds the content.
	MovedFrom string `json:"moved_from,omitempty"`
	pid       int
	procStart string
}

type liveRecord struct {
	PID       int    `json:"pid"`
	SessionID string `json:"sessionId"`
	ProcStart string `json:"procStart"`
	Kind      string `json:"kind"`
	JobID     string `json:"jobId"`
	Status    string `json:"status"`
}

func (r liveRecord) alive() bool { return recordedProcessAlive(r.PID, r.ProcStart) }

// recordedProcessAlive rejects a reused PID where the start time is readable.
func recordedProcessAlive(pid int, start string) bool {
	if !registry.IsProcessAlive(pid) {
		return false
	}
	raw, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	if err != nil || start == "" {
		return true
	}
	if _, err := strconv.ParseUint(start, 10, 64); err != nil {
		return true
	}
	// The command name may contain spaces; fields are counted after it.
	fields := strings.Fields(string(raw[bytes.LastIndexByte(raw, ')')+1:]))
	return len(fields) < 20 || fields[19] == start
}

func profileConfigDirs() map[string]string {
	root, err := config.ProviderRoot("claude")
	if err != nil {
		return nil
	}
	entries, _ := os.ReadDir(root)
	dirs := make(map[string]string, len(entries))
	for _, e := range entries {
		dirs[e.Name()] = filepath.Join(root, e.Name(), "home", ".claude")
	}
	return dirs
}

// liveRecords reads the running sessions of every account once, even when
// accounts share the same folder.
func liveRecords(dirs map[string]string) []liveRecord {
	seen := map[string]bool{}
	var records []liveRecord
	for _, dir := range dirs {
		folder, err := filepath.EvalSymlinks(filepath.Join(dir, "sessions"))
		if err != nil || seen[folder] {
			continue
		}
		seen[folder] = true
		files, _ := filepath.Glob(filepath.Join(folder, "*.json"))
		for _, file := range files {
			var record liveRecord
			if raw, err := os.ReadFile(file); err == nil && json.Unmarshal(raw, &record) == nil && record.alive() {
				records = append(records, record)
			}
		}
	}
	return records
}

// BackgroundSessions lists the background sessions of every account, newest
// first, including the ones Claude stopped but can still reopen.
func BackgroundSessions() []BackgroundSession {
	dirs := profileConfigDirs()
	running := map[string]liveRecord{}
	for _, record := range liveRecords(dirs) {
		if record.JobID != "" {
			running[record.JobID] = record
		}
	}
	var sessions []BackgroundSession
	for profile, dir := range dirs {
		files, _ := filepath.Glob(filepath.Join(dir, "jobs", "*", "state.json"))
		for _, file := range files {
			var job struct {
				SessionID       string    `json:"sessionId"`
				ResumeSessionID string    `json:"resumeSessionId"`
				MovedFrom       string    `json:"movedFromSessionId"`
				CWD             string    `json:"cwd"`
				Name            string    `json:"name"`
				CreatedAt       time.Time `json:"createdAt"`
			}
			raw, err := os.ReadFile(file)
			if err != nil || json.Unmarshal(raw, &job) != nil {
				continue
			}
			s := BackgroundSession{
				ID: filepath.Base(filepath.Dir(file)), SessionID: job.ResumeSessionID, Profile: profile,
				Workspace: job.CWD, Name: job.Name, CreatedAt: job.CreatedAt, MovedFrom: job.MovedFrom,
			}
			if s.SessionID == "" {
				s.SessionID = job.SessionID
			}
			if record, ok := running[s.ID]; ok {
				s.Running, s.Idle, s.pid, s.procStart = true, record.Status == "idle", record.PID, record.ProcStart
				if record.SessionID != "" {
					s.SessionID = record.SessionID
				}
			}
			sessions = append(sessions, s)
		}
	}
	sort.Slice(sessions, func(i, j int) bool { return sessions[i].CreatedAt.After(sessions[j].CreatedAt) })
	return sessions
}

// OpenConversations returns the conversations open in a terminal right now.
func OpenConversations() map[string]bool {
	open := map[string]bool{}
	for _, record := range liveRecords(profileConfigDirs()) {
		if record.JobID == "" && record.SessionID != "" {
			open[record.SessionID] = true
		}
	}
	return open
}

// WithBackgroundLoad adds running background sessions to the sessions Nexus
// supervises, so account selection sees everything spending the same quota.
func WithBackgroundLoad(load map[string]int) map[string]int {
	for _, s := range BackgroundSessions() {
		if s.Running {
			load["claude:"+s.Profile]++
		}
	}
	return load
}

// ConversationEmpty reports a transcript that holds only metadata. Claude has
// nothing to resume in it. Missing or unrecognized files are not called empty.
func ConversationEmpty(profile, sessionID string) bool {
	path := transcriptPath(profile, sessionID)
	return path != "" && transcriptEmpty(path)
}

func transcriptEmpty(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || info.Size() > transcriptHeadBytes {
		return false
	}
	typed, messages := false, false
	scanLines(f, false, func(line []byte) {
		var rec transcriptRecord
		if json.Unmarshal(line, &rec) != nil || rec.Type == "" {
			return
		}
		typed = true
		messages = messages || rec.Type == "user" || rec.Type == "assistant"
	})
	return typed && !messages
}

// transcriptPath looks in one account, or in all of them when profile is empty:
// shared conversations are listed without an account.
func transcriptPath(profile, sessionID string) string {
	if sessionID == "" || strings.ContainsAny(sessionID, `*?[\/`) {
		return ""
	}
	dirs := profileConfigDirs()
	if profile != "" {
		dirs = map[string]string{profile: dirs[profile]}
	}
	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		if found, _ := filepath.Glob(filepath.Join(dir, "projects", "*", sessionID+".jsonl")); len(found) > 0 {
			return found[0]
		}
	}
	return ""
}

// HasConversation reports whether the account can read the conversation.
func HasConversation(profile, sessionID string) bool { return transcriptPath(profile, sessionID) != "" }

// ResumableID is the conversation to resume once the session has stopped.
func (s BackgroundSession) ResumableID() string {
	if HasConversation(s.Profile, s.SessionID) && !ConversationEmpty(s.Profile, s.SessionID) {
		return s.SessionID
	}
	if HasConversation(s.Profile, s.MovedFrom) {
		return s.MovedFrom
	}
	return ""
}

// RunSessionCommand runs a session command such as attach in the account that
// owns the session. The session's process belongs to Claude, not to Nexus.
func RunSessionCommand(ctx context.Context, profile string, args []string, in io.Reader, out, errOut io.Writer) error {
	bin, err := spec.MustGet("claude").ResolveBinary()
	if err != nil {
		return err
	}
	home, err := config.ProfileHome("claude", profile)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = claudeProfileEnv(home, bin)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, errOut
	return cmd.Run()
}

// Stop ends the background process and waits for it to be gone, so another
// account never writes the same conversation at the same time.
func (s BackgroundSession) Stop(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var output bytes.Buffer
	if err := RunSessionCommand(ctx, s.Profile, []string{"stop", s.ID}, nil, &output, &output); err != nil {
		return errors.Join(err, errors.New(strings.TrimSpace(output.String())))
	}
	for recordedProcessAlive(s.pid, s.procStart) {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nil
}
