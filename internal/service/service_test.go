package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderSystemdUserUnit(t *testing.T) {
	unit := RenderSystemdUserUnit(Config{
		BinaryPath: "/home/dev/.local/bin/nexus",
		HomeDir:    "/home/dev",
		Listen:     "127.0.0.1",
		Port:       13000,
	})
	for _, want := range []string{
		"ExecStart=/home/dev/.local/bin/nexus web --listen=127.0.0.1 --port=13000 --no-open",
		"Restart=always",
		"RestartSec=3",
		`Environment="HOME=/home/dev"`,
		`Environment="DBUS_SESSION_BUS_ADDRESS=unix:path=%t/bus"`,
		"WantedBy=default.target",
	} {
		if !strings.Contains(unit, want) {
			t.Fatalf("unit missing %q:\n%s", want, unit)
		}
	}
}

func TestRenderLaunchdPlist(t *testing.T) {
	plist := RenderLaunchdPlist(Config{
		BinaryPath: "/usr/local/bin/nexus",
		HomeDir:    "/Users/dev",
		Listen:     "127.0.0.1",
		Port:       14000,
	})
	for _, want := range []string{
		"<string>com.iapro.nexus</string>",
		"<string>/usr/local/bin/nexus</string>",
		"<string>--port=14000</string>",
		"<key>KeepAlive</key><true/>",
	} {
		if !strings.Contains(plist, want) {
			t.Fatalf("plist missing %q:\n%s", want, plist)
		}
	}
}

func TestSanitizeBinaryPathRejectsProfiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".local", "share", "ai-manager", "profiles", "agy", "home")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "nexus")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := SanitizeBinaryPath(bin); err == nil {
		t.Fatal("expected profile-sandboxed binary to be rejected")
	}

	safe := filepath.Join(t.TempDir(), "nexus")
	if err := os.WriteFile(safe, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := SanitizeBinaryPath(safe)
	if err != nil {
		t.Fatalf("unexpected error for safe binary: %v", err)
	}
	if got == "" {
		t.Fatal("expected resolved path")
	}
}

func TestStripProfileSuffix(t *testing.T) {
	got := stripProfileSuffix("/home/dev/.local/share/ai-manager/profiles/agy/acct/home")
	if filepath.ToSlash(got) != "/home/dev" {
		t.Fatalf("got %q, want /home/dev", got)
	}
	if got := stripProfileSuffix("/home/dev"); filepath.ToSlash(got) != "/home/dev" {
		t.Fatalf("got %q, want /home/dev", got)
	}
}

// After the package is removed the unit stays enabled; systemd must skip it
// instead of restarting a missing binary forever.
func TestRenderSystemdUserUnitSkipsWithoutBinary(t *testing.T) {
	unit := RenderSystemdUserUnit(Config{BinaryPath: "/usr/local/bin/nexus"})
	section, _, found := strings.Cut(unit, "[Service]")
	if !found || !strings.Contains(section, "ConditionFileIsExecutable=/usr/local/bin/nexus\n") {
		t.Fatalf("[Unit] has no executable condition:\n%s", unit)
	}
}
