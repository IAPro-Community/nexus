//go:build darwin

package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func launchdPlistPath(home string) string {
	return filepath.Join(home, "Library", "LaunchAgents", LaunchdLabel+".plist")
}

func Install(ctx context.Context, cfg Config) (Status, error) {
	normalized, err := NormalizeConfig(cfg)
	if err != nil {
		return Status{}, err
	}
	plistPath := launchdPlistPath(normalized.HomeDir)
	if err := os.MkdirAll(filepath.Dir(plistPath), 0o755); err != nil {
		return Status{}, fmt.Errorf("create LaunchAgents dir: %w", err)
	}
	if err := os.WriteFile(plistPath, []byte(RenderLaunchdPlist(normalized)), 0o644); err != nil {
		return Status{}, fmt.Errorf("write launchd plist: %w", err)
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	_, _ = defaultRunner.Run(ctx, "launchctl", "bootout", domain, plistPath)
	if out, err := defaultRunner.Run(ctx, "launchctl", "bootstrap", domain, plistPath); err != nil {
		return Status{}, fmt.Errorf("launchctl bootstrap: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return GetStatus(ctx), nil
}

func Uninstall(ctx context.Context) error {
	plistPath := launchdPlistPath(RealHomeDir())
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	_, _ = defaultRunner.Run(ctx, "launchctl", "bootout", domain, plistPath)
	if err := os.Remove(plistPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove launchd plist: %w", err)
	}
	return nil
}

func Restart(ctx context.Context) error {
	target := fmt.Sprintf("gui/%d/%s", os.Getuid(), LaunchdLabel)
	out, err := defaultRunner.Run(ctx, "launchctl", "kickstart", "-k", target)
	if err != nil {
		return fmt.Errorf("launchctl kickstart: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func GetStatus(ctx context.Context) Status {
	home := RealHomeDir()
	plistPath := launchdPlistPath(home)
	st := Status{
		Supported:      true,
		Platform:       runtime.GOOS,
		Manager:        "launchd",
		UnitPath:       plistPath,
		LogPath:        filepath.Join(home, "Library", "Logs", "nexus-web.log"),
		InstallCommand: DefaultInstallCommand(),
	}
	if _, err := os.Stat(plistPath); err == nil {
		st.Installed = true
		st.Enabled = true
	}
	target := fmt.Sprintf("gui/%d/%s", os.Getuid(), LaunchdLabel)
	if out, err := defaultRunner.Run(ctx, "launchctl", "print", target); err == nil {
		st.Running = strings.Contains(string(out), "state = running")
	}
	return st
}

// ProtectSessionsOnStart is only needed for systemd, which ends the whole
// control group of a service.
func ProtectSessionsOnStart(context.Context) error { return nil }
