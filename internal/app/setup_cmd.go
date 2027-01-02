package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/profile"
	"github.com/IAPro-Community/nexus/internal/tui"
)

// setupCmd runs the guided first-run setup. Outside a terminal it prints the
// equivalent checklist instead of failing.
func setupCmd(_ []string) error {
	if !IsTerminal() {
		fmt.Println(localization.T("setup.non_tty", map[string]any{"P": progName()}))
		return nil
	}
	return tui.RunSetup(setupDeps())
}

func setupDeps() tui.SetupDeps {
	return tui.SetupDeps{
		Prog:           progName(),
		Providers:      setupProviders,
		ImportSessions: setupImportSessions,
		Fallback: func() bool {
			cfg, err := config.LoadConfig()
			return err == nil && cfg.AutomaticFallback
		},
		SetFallback: func(enable bool) error {
			cfg, err := config.LoadConfig()
			if err != nil {
				return err
			}
			cfg.AutomaticFallback = enable
			return config.SaveConfig(cfg)
		},
	}
}

func setupProviders() []tui.SetupProvider {
	reg := initRegistry()
	detections := reg.DetectAll(context.Background())
	profiles, _ := profile.List()
	total := map[string]int{}
	authenticated := map[string]int{}
	for _, p := range profiles {
		total[p.Provider]++
		if profile.GetAccountInfo(p.Provider, p.Name).Authenticated {
			authenticated[p.Provider]++
		}
	}
	var out []tui.SetupProvider
	for _, p := range reg.List() {
		id := string(p.ID())
		det := detections[id]
		out = append(out, tui.SetupProvider{
			ID: id, Name: p.Name(), Version: det.Version, Installed: det.Installed,
			Profiles: total[id], Authenticated: authenticated[id],
		})
	}
	return out
}

func setupImportSessions() ([]string, error) {
	results, err := profile.ImportHostSessions(context.Background())
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, res := range results {
		data := map[string]any{"Provider": res.Provider, "Profile": res.Profile}
		switch res.Status {
		case profile.HostSessionImported:
			lines = append(lines, localization.T("setup.import.imported", data))
		case profile.HostSessionAlreadyAuthenticated:
			lines = append(lines, localization.T("setup.import.already", data))
		case profile.HostSessionNoSource:
			lines = append(lines, localization.T("setup.import.no_source", data))
		case profile.HostSessionNotInstalled:
			lines = append(lines, localization.T("setup.import.not_installed", data))
		case profile.HostSessionUnsupported:
			lines = append(lines, localization.T("setup.import.unsupported", data))
		}
	}
	return lines, nil
}

// suggestSetupOnFirstRun prints a one-time hint when no account exists yet.
// It never blocks or changes behavior; the hint is remembered in the state dir.
func suggestSetupOnFirstRun() {
	profiles, err := profile.List()
	if err != nil || len(profiles) > 0 {
		return
	}
	dir, err := config.StateDir()
	if err != nil {
		return
	}
	marker := filepath.Join(dir, "setup-hint-shown")
	if _, err := os.Stat(marker); err == nil {
		return
	}
	fmt.Fprintln(os.Stderr, localization.T("setup.hint.first_run", map[string]any{"P": progName()}))
	_ = os.MkdirAll(dir, 0o700)
	_ = os.WriteFile(marker, []byte("1\n"), 0o600)
}
