//go:build linux

package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

// fakeProc builds a /proc tree: pid -> (start time, children).
func fakeProc(t *testing.T, processes map[int]string, children map[int]string) string {
	t.Helper()
	root := t.TempDir()
	for pid, start := range processes {
		fields := "S"
		for range 18 {
			fields += " 0"
		}
		dir := filepath.Join(root, fmt.Sprint(pid))
		writeFile(t, filepath.Join(dir, "stat"), fmt.Sprintf("%d (a b) %s %s 0\n", pid, fields, start))
		writeFile(t, filepath.Join(dir, "task", fmt.Sprint(pid), "children"), children[pid])
	}
	previous := procRoot
	procRoot = root
	t.Cleanup(func() { procRoot = previous })
	return root
}

func TestProveClaudeSessionMatchesProcessStartTime(t *testing.T) {
	home := t.TempDir()
	fakeProc(t, map[int]string{10: "500", 11: "900"}, map[int]string{10: "11"})
	record := filepath.Join(home, ".claude", "sessions", "11.json")

	writeFile(t, record, `{"pid":11,"sessionId":"abc","procStart":"111"}`)
	if got := proveClaudeSession(home, 10); got != "" {
		t.Fatalf("a record from a recycled pid must not be trusted, got %q", got)
	}
	writeFile(t, record, `{"pid":11,"sessionId":"abc","procStart":"900"}`)
	if got := proveClaudeSession(home, 10); got != "abc" {
		t.Fatalf("session=%q, want abc from the child process", got)
	}
}

func TestProveCodexSessionUsesLockHeldByTheProcess(t *testing.T) {
	home := t.TempDir()
	proc := fakeProc(t, map[int]string{20: "1"}, nil)
	const (
		older = "01a00000-0000-7000-8000-000000000001"
		newer = "01a00000-0000-7000-8000-000000000002"
		child = "01a00000-0000-7000-8000-000000000003"
		other = "01a00000-0000-7000-8000-000000000004"
	)
	locks := ""
	for i, thread := range []struct {
		id, source string
		pid        int
		age        time.Duration
	}{
		{older, "user", 20, time.Hour},
		{newer, "user", 20, time.Minute},
		{child, "subagent", 20, 0},
		{other, "user", 999, 0},
	} {
		lock := filepath.Join(home, "thread-writer-locks", thread.id+".lock")
		writeFile(t, lock, "")
		info, err := os.Stat(lock)
		if err != nil {
			t.Fatal(err)
		}
		locks += fmt.Sprintf("%d: FLOCK  ADVISORY  WRITE %d 08:02:%d 0 EOF\n", i+1, thread.pid, info.Sys().(*syscall.Stat_t).Ino)
		rollout := filepath.Join(home, "sessions", "2026", "12", "21", "rollout-2026-12-21T10-00-00-"+thread.id+".jsonl")
		writeFile(t, rollout, `{"type":"session_meta","payload":{"thread_source":"`+thread.source+`"}}`+"\n")
		at := time.Now().Add(-thread.age)
		if err := os.Chtimes(rollout, at, at); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, filepath.Join(proc, "locks"), locks)

	if got := proveCodexSession(home, 20); got != newer {
		t.Fatalf("session=%q, want the newest user thread held by the process", got)
	}
	if got := proveCodexSession(home, 21); got != "" {
		t.Fatalf("a process holding no thread lock proves nothing, got %q", got)
	}
}

// The background service of Codex holds the conversations of every window.
func TestSharedCodexServiceProvesNoWindow(t *testing.T) {
	home := t.TempDir()
	proc := fakeProc(t, map[int]string{20: "1", 21: "2"}, map[int]string{20: "21"})
	writeFile(t, filepath.Join(proc, "21", "cmdline"), "/opt/codex\x00app-server\x00--listen\x00unix://\x00")
	window := TypedAgent{ProviderID: "codex", PID: 20, Start: "1", folder: folder(home)}
	writeFile(t, filepath.Join(proc, "locks"), "")
	if window.HeldByService() {
		t.Fatal("no conversation is open yet")
	}
	const id = "01a00000-0000-7000-8000-000000000001"
	lock := filepath.Join(home, "thread-writer-locks", id+".lock")
	writeFile(t, lock, "")
	info, err := os.Stat(lock)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(home, "sessions", "2026", "12", "21", "rollout-2026-12-21T10-00-00-"+id+".jsonl"), `{"type":"session_meta","payload":{"thread_source":"user"}}`+"\n")
	writeFile(t, filepath.Join(proc, "locks"), fmt.Sprintf("1: FLOCK  ADVISORY  WRITE 21 08:02:%d 0 EOF\n", info.Sys().(*syscall.Stat_t).Ino))
	if got := proveCodexSession(home, 20); got != "" {
		t.Fatalf("session=%q from a service other windows share", got)
	}
	if !window.HeldByService() {
		t.Fatal("the service was not recognized")
	}
	window.args = []string{"--no-daemon"}
	if window.HeldByService() {
		t.Fatal("this window does not use the service")
	}
}

func TestTurnIdleRequiresProof(t *testing.T) {
	home := t.TempDir()
	fakeProc(t, map[int]string{30: "7"}, nil)
	record := filepath.Join(home, ".claude", "sessions", "30.json")
	writeFile(t, record, `{"sessionId":"abc","procStart":"7","status":"busy"}`)
	if claudeTurnIdle(home, 30) {
		t.Fatal("a busy session is not idle")
	}
	writeFile(t, record, `{"sessionId":"abc","procStart":"7","status":"idle"}`)
	if !claudeTurnIdle(home, 30) {
		t.Fatal("want idle")
	}
	rollout := filepath.Join(home, "r.jsonl")
	writeFile(t, rollout, `{"type":"event_msg","payload":{"type":"task_complete"}}`+"\n"+`{"type":"event_msg","payload":{"type":"task_started"}}`+"\n")
	if rolloutTurnEnded(rollout) {
		t.Fatal("a started task is still running")
	}
	writeFile(t, rollout, `{"type":"event_msg","payload":{"type":"task_started"}}`+"\n"+`{"type":"event_msg","payload":{"type":"task_complete"}}`+"\n")
	if !rolloutTurnEnded(rollout) {
		t.Fatal("want ended")
	}
}
