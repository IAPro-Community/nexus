package conversation

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSharedClaudeStoreIsListedOnceWithoutAnOwnerAccount(t *testing.T) {
	data, hostHome, shared := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	t.Setenv("AI_MANAGER_DATA_DIR", data)
	t.Setenv("AI_CLI_DATA_DIR", data)
	t.Setenv("NEXUS_REAL_HOME", hostHome)
	t.Setenv("AI_REAL_HOME", hostHome)
	t.Setenv("HOME", hostHome)
	t.Setenv("USERPROFILE", hostHome)
	t.Setenv("APPDATA", filepath.Join(hostHome, "AppData", "Roaming"))
	t.Setenv("LOCALAPPDATA", filepath.Join(hostHome, "AppData", "Local"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(hostHome, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(hostHome, ".local", "share"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(hostHome, ".cache"))
	project := filepath.Join(shared, "-work-app")
	if err := os.MkdirAll(project, 0700); err != nil {
		t.Fatal(err)
	}
	for id, entrypoint := range map[string]string{"human": "cli", "robot": "sdk-cli"} {
		line := `{"type":"user","cwd":"/work/app","entrypoint":"` + entrypoint + `","message":{"content":"ola"}}` + "\n"
		if err := os.WriteFile(filepath.Join(project, id+".jsonl"), []byte(line), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"ia1", "ia2"} {
		root := filepath.Join(data, "profiles", "claude", name)
		if err := os.MkdirAll(filepath.Join(root, "home", ".claude"), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "profile.json"), []byte(`{"provider":"claude","name":"`+name+`"}`), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(shared, filepath.Join(root, "home", ".claude", "projects")); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}

	got, err := ListOtherReadOnly(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("shared store should be listed once: %+v", got)
	}
	for _, c := range got {
		if c.Profile != "" {
			t.Fatalf("shared conversation must not be tied to one account: %+v", c)
		}
		if c.Workspace != "/work/app" || c.Automation != (c.ID == "robot") {
			t.Fatalf("metadata not carried: %+v", c)
		}
	}

	visible := WithoutAutomation(got)
	if len(visible) != 1 || visible[0].ID != "human" {
		t.Fatalf("automation should be hidden: %+v", visible)
	}
}
