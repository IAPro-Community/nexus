//go:build linux

package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func systemdUnitPath(home string) string {
	return filepath.Join(home, ".config", "systemd", "user", ServiceName+".service")
}

// Install writes the systemd --user unit, enables/restarts it, and attempts to
// enable user lingering so the service starts at boot before graphical login.
func Install(ctx context.Context, cfg Config) (Status, error) {
	normalized, err := NormalizeConfig(cfg)
	if err != nil {
		return Status{}, err
	}
	unitPath := systemdUnitPath(normalized.HomeDir)
	if err := os.MkdirAll(filepath.Dir(unitPath), 0o755); err != nil {
		return Status{}, fmt.Errorf("create systemd user dir: %w", err)
	}
	content := RenderSystemdUserUnit(normalized)
	if err := os.WriteFile(unitPath, []byte(content), 0o644); err != nil {
		return Status{}, fmt.Errorf("write systemd unit: %w", err)
	}
	if out, err := defaultRunner.Run(ctx, "systemctl", "--user", "daemon-reload"); err != nil {
		return Status{}, fmt.Errorf("systemctl --user daemon-reload: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	if out, err := defaultRunner.Run(ctx, "systemctl", "--user", "enable", "--now", ServiceName+".service"); err != nil {
		return Status{}, fmt.Errorf("systemctl --user enable --now: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	var warnings []string
	if normalized.User != "" {
		if _, err := defaultRunner.Run(ctx, "loginctl", "enable-linger", normalized.User); err != nil {
			warnings = append(warnings, fmt.Sprintf("Não foi possível ativar linger automaticamente. Para iniciar no boot sem login gráfico, execute: sudo loginctl enable-linger %s", normalized.User))
		}
	}
	status := getStatusLinux(ctx, defaultRunner, normalized.HomeDir, normalized.User)
	status.Warnings = append(warnings, status.Warnings...)
	return status, nil
}

// Uninstall disables and removes the systemd --user unit.
func Uninstall(ctx context.Context) error {
	home := RealHomeDir()
	unitPath := systemdUnitPath(home)
	_, _ = defaultRunner.Run(ctx, "systemctl", "--user", "disable", "--now", ServiceName+".service")
	if err := os.Remove(unitPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove systemd unit: %w", err)
	}
	_, _ = defaultRunner.Run(ctx, "systemctl", "--user", "daemon-reload")
	return nil
}

// protectSessions updates a unit written before sessions survived a restart.
func protectSessions(ctx context.Context, runner CommandRunner, home string) error {
	unitPath := systemdUnitPath(home)
	data, err := os.ReadFile(unitPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read systemd unit: %w", err)
	}
	updated, changed := withSessionSafeKillMode(string(data))
	if !changed {
		return nil
	}
	temp := unitPath + ".tmp"
	if err := os.WriteFile(temp, []byte(updated), 0o644); err != nil {
		return fmt.Errorf("write systemd unit: %w", err)
	}
	if err := os.Rename(temp, unitPath); err != nil {
		return fmt.Errorf("replace systemd unit: %w", err)
	}
	if out, err := runner.Run(ctx, "systemctl", "--user", "daemon-reload"); err != nil {
		return fmt.Errorf("systemctl --user daemon-reload: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ProtectSessionsOnStart lets the running service repair its own unit, so that
// a restart made outside Nexus keeps the sessions too. It acts only when
// systemd started this very process.
func ProtectSessionsOnStart(ctx context.Context) error {
	if os.Getenv("SYSTEMD_EXEC_PID") != strconv.Itoa(os.Getpid()) {
		return nil
	}
	return protectSessions(ctx, defaultRunner, RealHomeDir())
}

// Restart restarts the installed systemd --user service.
func Restart(ctx context.Context) error {
	// Restarting with the old unit would end every open session.
	if err := protectSessions(ctx, defaultRunner, RealHomeDir()); err != nil {
		return err
	}
	out, err := defaultRunner.Run(ctx, "systemctl", "--user", "restart", ServiceName+".service")
	if err != nil {
		return fmt.Errorf("systemctl --user restart: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// GetStatus inspects the systemd --user service without mutating host state.
func GetStatus(ctx context.Context) Status {
	return getStatusLinux(ctx, defaultRunner, RealHomeDir(), CurrentUsername())
}

func getStatusLinux(ctx context.Context, runner CommandRunner, home, userName string) Status {
	unitPath := systemdUnitPath(home)
	st := Status{
		Supported:      true,
		Platform:       runtime.GOOS,
		Manager:        "systemd-user",
		UnitPath:       unitPath,
		LogPath:        "journalctl --user -u " + ServiceName + ".service -f",
		InstallCommand: DefaultInstallCommand(),
	}
	if data, err := os.ReadFile(unitPath); err == nil {
		st.Installed = true
		st.BinaryPath = parseSystemdExecStart(string(data))
	}
	if out, err := runner.Run(ctx, "systemctl", "--user", "is-enabled", ServiceName+".service"); err == nil {
		val := strings.TrimSpace(string(out))
		st.Enabled = val == "enabled" || val == "enabled-runtime"
	}
	if out, err := runner.Run(ctx, "systemctl", "--user", "is-active", ServiceName+".service"); err == nil {
		st.Running = strings.TrimSpace(string(out)) == "active"
	}
	if userName != "" {
		if out, err := runner.Run(ctx, "loginctl", "show-user", userName, "-p", "Linger"); err == nil {
			if linger, ok := parseLingerOutput(string(out)); ok {
				st.LingerEnabled = &linger
				if st.Installed && !linger {
					st.Warnings = append(st.Warnings, fmt.Sprintf("Linger desativado: sem ele o serviço só sobe após login. Execute: sudo loginctl enable-linger %s", userName))
				}
			}
		}
	}
	return st
}

func parseLingerOutput(out string) (bool, bool) {
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Linger=") {
			val := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(line, "Linger=")))
			return val == "yes", true
		}
	}
	return false, false
}

func parseSystemdExecStart(unitContent string) string {
	for _, line := range strings.Split(unitContent, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ExecStart=") {
			raw := strings.TrimSpace(strings.TrimPrefix(line, "ExecStart="))
			if fields := strings.Fields(raw); len(fields) > 0 {
				return fields[0]
			}
		}
	}
	return ""
}

// withSessionSafeKillMode adds the setting to a unit written by an older
// version. A unit that already chooses a KillMode is the user's decision.
func withSessionSafeKillMode(unit string) (string, bool) {
	lines := strings.Split(unit, "\n")
	serviceLine := -1
	for i, line := range lines {
		switch trimmed := strings.TrimSpace(line); {
		case strings.HasPrefix(trimmed, "KillMode="):
			return unit, false
		case trimmed == "[Service]" && serviceLine < 0:
			serviceLine = i
		}
	}
	if serviceLine < 0 {
		return unit, false
	}
	lines = append(lines[:serviceLine+1], append([]string{systemdKillMode}, lines[serviceLine+1:]...)...)
	return strings.Join(lines, "\n"), true
}
