//go:build !windows

package claude

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o700); err != nil {
		t.Fatal(err)
	}
}

// backgroundFixture shares conversations and live sessions between two
// accounts, as Nexus does, and leaves the background job in only one.
func backgroundFixture(t *testing.T, pid int) (data string) {
	t.Helper()
	data = t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	shared := t.TempDir()
	for _, profile := range []string{"owner", "other"} {
		dir := filepath.Join(data, "profiles", "claude", profile, "home", ".claude")
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"projects", "sessions"} {
			if err := os.MkdirAll(filepath.Join(shared, name), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(filepath.Join(shared, name), filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	owner := filepath.Join(data, "profiles", "claude", "owner", "home", ".claude")
	writeFixture(t, filepath.Join(owner, "jobs", "4b378624", "state.json"),
		`{"sessionId":"new","movedFromSessionId":"old","cwd":"/work","name":"Parse","createdAt":"2026-12-23T15:42:18Z"}`)
	record, _ := json.Marshal(map[string]any{"pid": pid, "sessionId": "new", "jobId": "4b378624", "kind": "bg", "status": "idle"})
	writeFixture(t, filepath.Join(shared, "sessions", "1.json"), string(record))
	writeFixture(t, filepath.Join(shared, "sessions", "2.json"), `{"pid":`+strconv.Itoa(os.Getpid())+`,"sessionId":"terminal","kind":"interactive"}`)
	writeFixture(t, filepath.Join(shared, "sessions", "3.json"), `{"pid":`+strconv.Itoa(os.Getpid())+`,"procStart":"1","sessionId":"reused-pid"}`)
	writeFixture(t, filepath.Join(shared, "projects", "-work", "new.jsonl"), `{"type":"ai-title"}`+"\n")
	writeFixture(t, filepath.Join(shared, "projects", "-work", "old.jsonl"), `{"type":"user","message":{"content":"hi"}}`+"\n")
	return data
}

func TestBackgroundSessionsNameTheOwningAccount(t *testing.T) {
	backgroundFixture(t, os.Getpid())
	sessions := BackgroundSessions()
	if len(sessions) != 1 {
		t.Fatalf("sessions=%+v, want one", sessions)
	}
	s := sessions[0]
	if s.ID != "4b378624" || s.Profile != "owner" || !s.Running || !s.Idle || s.SessionID != "new" {
		t.Fatalf("session=%+v", s)
	}
	// The new transcript has only metadata, so the content is in the old one.
	if !ConversationEmpty("other", "new") || !ConversationEmpty("", "new") || ConversationEmpty("other", "old") || s.ResumableID() != "old" {
		t.Fatalf("resumable id=%q, want old", s.ResumableID())
	}
	if load := WithBackgroundLoad(map[string]int{"claude:owner": 1}); load["claude:owner"] != 2 || len(load) != 1 {
		t.Fatalf("load=%v", load)
	}
	if open := OpenConversations(); !open["terminal"] || open["new"] {
		t.Fatalf("open=%v, want only the terminal conversation", open)
	}
	if _, err := os.Stat("/proc/self/stat"); err == nil && OpenConversations()["reused-pid"] {
		t.Fatal("a reused PID counted as an open conversation")
	}
}

func TestBackgroundSessionWithoutProcessIsStopped(t *testing.T) {
	backgroundFixture(t, 0)
	if s := BackgroundSessions(); len(s) != 1 || s[0].Running || s[0].SessionID != "new" {
		t.Fatalf("sessions=%+v", s)
	}
	if load := WithBackgroundLoad(map[string]int{}); len(load) != 0 {
		t.Fatalf("stopped session counted: %v", load)
	}
}

func TestStopRunsInTheOwningAccountAndWaitsForTheProcess(t *testing.T) {
	worker := exec.Command("sleep", "60")
	if err := worker.Start(); err != nil {
		t.Fatal(err)
	}
	gone := make(chan struct{})
	go func() { _ = worker.Wait(); close(gone) }()
	t.Cleanup(func() { _ = worker.Process.Kill(); <-gone })
	data := backgroundFixture(t, worker.Process.Pid)
	bin := t.TempDir()
	log := filepath.Join(bin, "log")
	writeFixture(t, filepath.Join(bin, "claude"), "#!/bin/sh\necho \"$CLAUDE_CONFIG_DIR $*\" > "+log+
		"\n(sleep 0.3; kill "+strconv.Itoa(worker.Process.Pid)+") >/dev/null 2>&1 &\n")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CLAUDE_BIN", filepath.Join(bin, "claude"))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := BackgroundSessions()[0].Stop(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-gone:
	case <-time.After(2 * time.Second):
		t.Fatal("Stop returned while the session was still running")
	}
	got, _ := os.ReadFile(log)
	if want := filepath.Join(data, "profiles", "claude", "owner", "home", ".claude") + " stop 4b378624\n"; string(got) != want {
		t.Fatalf("command=%q, want %q", got, want)
	}
}
