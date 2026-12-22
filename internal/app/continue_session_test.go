package app

import (
	"os"
	"path/filepath"
	"reflect"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"testing"
)

func TestResolveContinueSessionUsesClaudeTranscriptIDFromCurrentWorkspace(t *testing.T) {
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	workspace := filepath.Join(t.TempDir(), "chatgpt-shared")
	workspaceProject := claude.ProjectDirName(filepath.ToSlash(workspace))
	projectsDir := filepath.Join(data, "profiles", "claude", "ia8", "home", ".claude", "projects")
	currentProject := filepath.Join(projectsDir, workspaceProject)
	otherProject := filepath.Join(projectsDir, "-tmp-od-conn-test-pG91v8")
	for _, dir := range []string{currentProject, otherProject} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range []string{
		filepath.Join(currentProject, "current-session.jsonl"),
		filepath.Join(otherProject, "other-session.jsonl"),
	} {
		if err := os.WriteFile(path, []byte("{}\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	profile, args, err := resolveContinueSession("claude", "ia8", workspace)
	if err != nil {
		t.Fatalf("resolveContinueSession: %v", err)
	}
	if profile != "ia8" {
		t.Fatalf("resolved profile=%q, want ia8", profile)
	}
	if want := []string{"--resume", "current-session"}; !reflect.DeepEqual(args, want) {
		t.Fatalf("resume args=%v, want %v", args, want)
	}
}
