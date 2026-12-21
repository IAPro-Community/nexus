package claude

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestListConversationsUsesSessionFilesAndCurrentWorkspace(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	workspace := filepath.Join(t.TempDir(), "chatgpt-shared")
	profile := model.Profile{Provider: "claude", Name: "ia8"}
	projectsDir := filepath.Join(data, "profiles", "claude", profile.Name, "home", ".claude", "projects")
	currentProjectName := strings.ReplaceAll(filepath.ToSlash(workspace), "/", "-")
	currentProject := filepath.Join(projectsDir, currentProjectName)
	otherProject := filepath.Join(projectsDir, "-tmp-od-conn-test-pG91v8")
	for _, dir := range []string{currentProject, otherProject} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}

	older := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	newer := older.Add(time.Hour)
	for _, fixture := range []struct {
		path string
		at   time.Time
	}{
		{filepath.Join(currentProject, "current-session.jsonl"), newer},
		{filepath.Join(otherProject, "other-session.jsonl"), older},
		{filepath.Join(currentProject, "not-a-transcript.txt"), newer},
	} {
		if err := os.WriteFile(fixture.path, []byte("{}\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(fixture.path, fixture.at, fixture.at); err != nil {
			t.Fatal(err)
		}
	}

	got, err := New().ListConversations(context.Background(), profile, workspace)
	if err != nil {
		t.Fatalf("ListConversations: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("workspace-scoped sessions=%+v, want one session", got)
	}
	if got[0].ID != "current-session" {
		t.Fatalf("session ID=%q, want transcript filename without extension", got[0].ID)
	}
	if got[0].Workspace != workspace {
		t.Fatalf("session workspace=%q, want %q", got[0].Workspace, workspace)
	}
	if !got[0].UpdatedAt.Equal(newer) {
		t.Fatalf("session updated at=%s, want transcript mtime %s", got[0].UpdatedAt, newer)
	}

	all, err := New().ListConversations(context.Background(), profile, "")
	if err != nil {
		t.Fatalf("ListConversations without workspace: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("all sessions=%+v, want both transcript files", all)
	}
	for _, session := range all {
		if session.ID == "-tmp-od-conn-test-pG91v8" {
			t.Fatalf("project directory was returned as a session ID: %+v", session)
		}
	}
}
