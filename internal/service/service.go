package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const (
	// ServiceName identifies the background Nexus Web service on Linux.
	ServiceName = "iapro-nexus-web"
	// LaunchdLabel identifies the LaunchAgent on macOS.
	LaunchdLabel = "com.iapro.nexus"
	// WindowsTaskName identifies the per-user Scheduled Task on Windows.
	WindowsTaskName = "IAProNexusWeb"
	// DefaultListen is the safe loopback bind address.
	DefaultListen = "127.0.0.1"
	// DefaultPort matches web.DefaultPort without creating an import cycle.
	DefaultPort = 13000
)

// Config describes how the OS background service launches `nexus web`.
type Config struct {
	BinaryPath string
	HomeDir    string
	DataDir    string
	Listen     string
	Port       int
	User       string
}

// Status reports the observed state of the OS background service.
type Status struct {
	Supported      bool     `json:"supported"`
	Platform       string   `json:"platform"`
	Manager        string   `json:"manager"`
	Installed      bool     `json:"installed"`
	Enabled        bool     `json:"enabled"`
	Running        bool     `json:"running"`
	LingerEnabled  *bool    `json:"linger_enabled,omitempty"`
	UnitPath       string   `json:"unit_path,omitempty"`
	BinaryPath     string   `json:"binary_path,omitempty"`
	LogPath        string   `json:"log_path,omitempty"`
	Warnings       []string `json:"warnings,omitempty"`
	InstallCommand string   `json:"install_command"`
}

// CommandRunner abstracts external OS service tool execution for unit tests.
type CommandRunner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

type execCommandRunner struct{}

func (execCommandRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	return cmd.CombinedOutput()
}

var defaultRunner CommandRunner = execCommandRunner{}

var profileDirPattern = regexp.MustCompile(`/\.(?:local/share/(?:nexus|ai-manager|ai-cli))/profiles/.*$`)

// RealHomeDir returns the operator's real home directory, stripping any
// profile-sandbox suffix injected by AI agent launchers.
func RealHomeDir() string {
	if explicit := strings.TrimSpace(os.Getenv("NEXUS_REAL_HOME")); explicit != "" {
		return stripProfileSuffix(explicit)
	}
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		if u, uErr := user.Current(); uErr == nil && u.HomeDir != "" {
			return stripProfileSuffix(u.HomeDir)
		}
		return ""
	}
	return stripProfileSuffix(home)
}

func stripProfileSuffix(p string) string {
	clean := filepath.ToSlash(strings.TrimSpace(p))
	stripped := profileDirPattern.ReplaceAllString(clean, "")
	if stripped == "" {
		return clean
	}
	return filepath.FromSlash(stripped)
}

// CurrentUsername returns the current OS user's login name.
func CurrentUsername() string {
	if u, err := user.Current(); err == nil && strings.TrimSpace(u.Username) != "" {
		return strings.TrimSpace(u.Username)
	}
	if name := strings.TrimSpace(os.Getenv("USER")); name != "" {
		return name
	}
	return ""
}

// SanitizeBinaryPath resolves symlinks and refuses profile-sandboxed paths.
func SanitizeBinaryPath(candidate string) (string, error) {
	raw := strings.TrimSpace(candidate)
	if raw == "" {
		return "", errors.New("binary path is required")
	}
	abs, err := filepath.Abs(raw)
	if err != nil {
		return "", fmt.Errorf("resolve binary path: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("resolve binary symlink: %w", err)
	}
	slash := filepath.ToSlash(resolved)
	if strings.Contains(slash, "/profiles/") {
		return "", fmt.Errorf("refusing profile-sandboxed nexus binary: %s", resolved)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", fmt.Errorf("stat binary: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("binary path is not a regular file: %s", resolved)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0 {
		return "", fmt.Errorf("binary is not executable: %s", resolved)
	}
	return resolved, nil
}

// NormalizeConfig fills safe defaults for Config.
func NormalizeConfig(cfg Config) (Config, error) {
	if strings.TrimSpace(cfg.BinaryPath) == "" {
		exe, err := os.Executable()
		if err != nil {
			return Config{}, fmt.Errorf("detect executable: %w", err)
		}
		cfg.BinaryPath = exe
	}
	bin, err := SanitizeBinaryPath(cfg.BinaryPath)
	if err != nil {
		return Config{}, err
	}
	cfg.BinaryPath = bin
	if strings.TrimSpace(cfg.HomeDir) == "" {
		cfg.HomeDir = RealHomeDir()
	} else {
		cfg.HomeDir = stripProfileSuffix(cfg.HomeDir)
	}
	if strings.TrimSpace(cfg.Listen) == "" {
		cfg.Listen = DefaultListen
	}
	if cfg.Port <= 0 || cfg.Port > 65535 {
		cfg.Port = DefaultPort
	}
	if strings.TrimSpace(cfg.User) == "" {
		cfg.User = CurrentUsername()
	}
	return cfg, nil
}

// DefaultInstallCommand returns the CLI command users run to enable the service.
func DefaultInstallCommand() string {
	return "nexus service install --enable-remote"
}

// systemdKillMode stops only the web server. Terminals opened by Nexus live in
// the same control group, and the systemd default would end all of them on
// every restart.
const systemdKillMode = "KillMode=process"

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

// RenderSystemdUserUnit builds the systemd --user unit file for `nexus web`.
func RenderSystemdUserUnit(cfg Config) string {
	listen := cfg.Listen
	if strings.TrimSpace(listen) == "" {
		listen = DefaultListen
	}
	port := cfg.Port
	if port <= 0 || port > 65535 {
		port = DefaultPort
	}
	var b strings.Builder
	b.WriteString("[Unit]\n")
	b.WriteString("Description=IAPro Nexus Web Control Center\n")
	b.WriteString("After=network-online.target graphical-session.target\n")
	b.WriteString("Wants=network-online.target\n")
	fmt.Fprintf(&b, "ConditionFileIsExecutable=%s\n\n", cfg.BinaryPath)
	b.WriteString("[Service]\n")
	b.WriteString("Type=simple\n")
	fmt.Fprintf(&b, "ExecStart=%s web --listen=%s --port=%d --no-open\n", cfg.BinaryPath, listen, port)
	b.WriteString("Restart=always\n")
	b.WriteString("RestartSec=3\n")
	b.WriteString(systemdKillMode + "\n")
	if strings.TrimSpace(cfg.HomeDir) != "" {
		fmt.Fprintf(&b, "Environment=\"HOME=%s\"\n", escapeSystemdValue(cfg.HomeDir))
	}
	if strings.TrimSpace(cfg.DataDir) != "" {
		fmt.Fprintf(&b, "Environment=\"NEXUS_DATA_DIR=%s\"\n", escapeSystemdValue(cfg.DataDir))
	}
	b.WriteString("Environment=\"XDG_RUNTIME_DIR=%t\"\n")
	b.WriteString("Environment=\"DBUS_SESSION_BUS_ADDRESS=unix:path=%t/bus\"\n\n")
	b.WriteString("[Install]\n")
	b.WriteString("WantedBy=default.target\n")
	return b.String()
}

func escapeSystemdValue(v string) string {
	v = strings.ReplaceAll(v, `\`, `\\`)
	v = strings.ReplaceAll(v, `"`, `\"`)
	return v
}

// RenderLaunchdPlist builds the macOS LaunchAgent property list for `nexus web`.
func RenderLaunchdPlist(cfg Config) string {
	listen := cfg.Listen
	if strings.TrimSpace(listen) == "" {
		listen = DefaultListen
	}
	port := cfg.Port
	if port <= 0 || port > 65535 {
		port = DefaultPort
	}
	logPath := filepath.Join(cfg.HomeDir, "Library", "Logs", "nexus-web.log")
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n")
	b.WriteString(`<plist version="1.0"><dict>` + "\n")
	b.WriteString("  <key>Label</key><string>" + xmlEscape(LaunchdLabel) + "</string>\n")
	b.WriteString("  <key>ProgramArguments</key><array>\n")
	fmt.Fprintf(&b, "    <string>%s</string>\n", xmlEscape(cfg.BinaryPath))
	b.WriteString("    <string>web</string>\n")
	fmt.Fprintf(&b, "    <string>--listen=%s</string>\n", xmlEscape(listen))
	fmt.Fprintf(&b, "    <string>--port=%d</string>\n", port)
	b.WriteString("    <string>--no-open</string>\n")
	b.WriteString("  </array>\n")
	b.WriteString("  <key>RunAtLoad</key><true/>\n")
	b.WriteString("  <key>KeepAlive</key><true/>\n")
	b.WriteString("  <key>ThrottleInterval</key><integer>3</integer>\n")
	if strings.TrimSpace(cfg.HomeDir) != "" {
		b.WriteString("  <key>EnvironmentVariables</key><dict>\n")
		fmt.Fprintf(&b, "    <key>HOME</key><string>%s</string>\n", xmlEscape(cfg.HomeDir))
		if strings.TrimSpace(cfg.DataDir) != "" {
			fmt.Fprintf(&b, "    <key>NEXUS_DATA_DIR</key><string>%s</string>\n", xmlEscape(cfg.DataDir))
		}
		b.WriteString("  </dict>\n")
	}
	fmt.Fprintf(&b, "  <key>StandardOutPath</key><string>%s</string>\n", xmlEscape(logPath))
	fmt.Fprintf(&b, "  <key>StandardErrorPath</key><string>%s</string>\n", xmlEscape(logPath))
	b.WriteString("</dict></plist>\n")
	return b.String()
}

func xmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, `"`, "&quot;")
	return s
}
