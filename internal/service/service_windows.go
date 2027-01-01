//go:build windows

package service

import (
	"context"
	"fmt"
	"runtime"
	"strings"
)

func Install(ctx context.Context, cfg Config) (Status, error) {
	normalized, err := NormalizeConfig(cfg)
	if err != nil {
		return Status{}, err
	}
	tr := fmt.Sprintf(`"%s" web --listen=%s --port=%d --no-open`, normalized.BinaryPath, normalized.Listen, normalized.Port)
	out, err := defaultRunner.Run(ctx, "schtasks", "/Create", "/F", "/SC", "ONLOGON", "/TN", WindowsTaskName, "/TR", tr)
	if err != nil {
		return Status{}, fmt.Errorf("schtasks /Create: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	_, _ = defaultRunner.Run(ctx, "schtasks", "/Run", "/TN", WindowsTaskName)
	return GetStatus(ctx), nil
}

func Uninstall(ctx context.Context) error {
	_, _ = defaultRunner.Run(ctx, "schtasks", "/End", "/TN", WindowsTaskName)
	out, err := defaultRunner.Run(ctx, "schtasks", "/Delete", "/F", "/TN", WindowsTaskName)
	if err != nil && !strings.Contains(strings.ToLower(string(out)), "cannot find") {
		return fmt.Errorf("schtasks /Delete: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func Restart(ctx context.Context) error {
	_, _ = defaultRunner.Run(ctx, "schtasks", "/End", "/TN", WindowsTaskName)
	out, err := defaultRunner.Run(ctx, "schtasks", "/Run", "/TN", WindowsTaskName)
	if err != nil {
		return fmt.Errorf("schtasks /Run: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func GetStatus(ctx context.Context) Status {
	st := Status{
		Supported:      true,
		Platform:       runtime.GOOS,
		Manager:        "windows-task",
		UnitPath:       WindowsTaskName,
		InstallCommand: DefaultInstallCommand(),
	}
	if out, err := defaultRunner.Run(ctx, "schtasks", "/Query", "/TN", WindowsTaskName, "/FO", "LIST"); err == nil {
		st.Installed = true
		st.Enabled = true
		st.Running = strings.Contains(strings.ToLower(string(out)), "running")
	}
	return st
}

// ProtectSessionsOnStart is only needed for systemd, which ends the whole
// control group of a service.
func ProtectSessionsOnStart(context.Context) error { return nil }
