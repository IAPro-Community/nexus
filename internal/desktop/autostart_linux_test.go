//go:build linux

package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxHUDAutoStartIsExplicitlyOptIn(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	manager := NewAutoStartManagerWithOptions(AutoStartOptions{
		AppName:  "Nexus HUD",
		AppID:    "com.iapro.nexus.hud",
		ExecPath: "/tmp/nexus-hud",
	})
	path := filepath.Join(home, ".config", "autostart", "com.iapro.nexus.hud.desktop")

	if manager.IsEnabled() {
		t.Fatal("autostart must remain disabled until the user opts in")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("unexpected autostart entry before opt-in: %v", err)
	}

	if err := manager.SetEnabled(true); err != nil {
		t.Fatalf("enable autostart: %v", err)
	}
	if !manager.IsEnabled() {
		t.Fatal("autostart should be enabled after explicit opt-in")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read autostart entry: %v", err)
	}
	if text := string(data); !strings.Contains(text, "Exec=\"/tmp/nexus-hud\"") || strings.Contains(text, "--minimized") {
		t.Fatalf("HUD autostart entry must use its own executable without inherited desktop args: %q", text)
	}

	if err := manager.SetEnabled(false); err != nil {
		t.Fatalf("disable autostart: %v", err)
	}
	if manager.IsEnabled() {
		t.Fatal("autostart should be disabled after opt-out")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("autostart entry remained after opt-out: %v", err)
	}
}
