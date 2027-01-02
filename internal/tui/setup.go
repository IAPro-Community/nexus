package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/IAPro-Community/nexus/internal/localization"
)

// SetupProvider is one provider row shown by the first-run setup wizard.
type SetupProvider struct {
	ID            string
	Name          string
	Version       string
	Installed     bool
	Profiles      int
	Authenticated int
}

// SetupDeps injects the data and side effects the wizard needs, keeping the TUI
// independent from provider detection and config persistence.
type SetupDeps struct {
	Providers      func() []SetupProvider
	ImportSessions func() ([]string, error)
	Fallback       func() bool
	SetFallback    func(bool) error
	Prog           string
}

type setupStep int

const (
	setupStepDetect setupStep = iota
	setupStepImport
	setupStepAccounts
	setupStepFallback
	setupStepDone
	setupStepCount
)

type setupProvidersMsg struct{ providers []SetupProvider }
type setupImportMsg struct {
	lines []string
	err   error
}

type setupModel struct {
	deps      SetupDeps
	step      setupStep
	providers []SetupProvider
	loading   bool
	importing bool
	imported  bool
	lines     []string
	importErr error
	fallback  bool
	saved     string
	saveErr   error
	quitting  bool
}

// NewSetupModel creates the first-run setup wizard model.
func NewSetupModel(deps SetupDeps) tea.Model {
	m := setupModel{deps: deps, loading: true}
	if deps.Fallback != nil {
		m.fallback = deps.Fallback()
	}
	return m
}

// RunSetup runs the interactive first-run setup wizard.
func RunSetup(deps SetupDeps) error {
	_, err := tea.NewProgram(NewSetupModel(deps)).Run()
	return err
}

func (m setupModel) loadProviders() tea.Cmd {
	return func() tea.Msg {
		if m.deps.Providers == nil {
			return setupProvidersMsg{}
		}
		return setupProvidersMsg{providers: m.deps.Providers()}
	}
}

func (m setupModel) Init() tea.Cmd { return m.loadProviders() }

func (m setupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case setupProvidersMsg:
		m.providers = msg.providers
		m.loading = false
		return m, nil
	case setupImportMsg:
		m.importing = false
		m.imported = true
		m.lines = msg.lines
		m.importErr = msg.err
		m.loading = true
		return m, m.loadProviders()
	case tea.KeyMsg:
		return m.handleKey(msg.String())
	}
	return m, nil
}

func (m setupModel) handleKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "ctrl+c", "q", "esc":
		m.quitting = true
		return m, tea.Quit
	}
	switch m.step {
	case setupStepImport:
		if (k == "i" || k == "I") && !m.importing && !m.imported && m.deps.ImportSessions != nil {
			m.importing = true
			importFn := m.deps.ImportSessions
			return m, func() tea.Msg {
				lines, err := importFn()
				return setupImportMsg{lines: lines, err: err}
			}
		}
	case setupStepFallback:
		switch k {
		case "y", "Y":
			return m.applyFallback(true)
		case "n", "N":
			return m.applyFallback(false)
		}
	case setupStepDone:
		if k == "enter" {
			m.quitting = true
			return m, tea.Quit
		}
		return m, nil
	}
	if k == "enter" && !m.importing && m.step < setupStepDone {
		m.step++
	}
	return m, nil
}

func (m setupModel) applyFallback(enable bool) (tea.Model, tea.Cmd) {
	if m.deps.SetFallback != nil {
		if err := m.deps.SetFallback(enable); err != nil {
			m.saveErr = err
			return m, nil
		}
	}
	m.fallback = enable
	if enable {
		m.saved = localization.T("setup.fallback.saved_on")
	} else {
		m.saved = localization.T("setup.fallback.saved_off")
	}
	m.step = setupStepDone
	return m, nil
}

func (m setupModel) View() string {
	if m.quitting {
		return ""
	}
	title := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("15"))
	accent := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	sub := lipgloss.NewStyle().Foreground(lipgloss.Color("242"))
	warn := lipgloss.NewStyle().Foreground(lipgloss.Color("208"))

	var sb strings.Builder
	sb.WriteString(title.Render(localization.T("setup.title")) + "  " +
		sub.Render(localization.T("setup.step", map[string]any{"N": int(m.step) + 1, "Total": int(setupStepCount)})) + "\n\n")

	switch m.step {
	case setupStepDetect:
		sb.WriteString(accent.Render(localization.T("setup.detect.heading")) + "\n\n")
		if m.loading {
			sb.WriteString(sub.Render(localization.T("setup.detect.loading")) + "\n")
			break
		}
		for _, p := range m.providers {
			state := localization.T("setup.not_installed")
			if p.Installed {
				state = localization.T("setup.installed")
			}
			fmt.Fprintf(&sb, "  %-14s %-14s %s\n", p.Name, state,
				localization.T("setup.accounts_count", map[string]any{"Count": p.Profiles}))
		}
	case setupStepImport:
		sb.WriteString(accent.Render(localization.T("setup.import.heading")) + "\n\n")
		sb.WriteString(localization.T("setup.import.body") + "\n\n")
		switch {
		case m.importing:
			sb.WriteString(sub.Render(localization.T("setup.import.running")) + "\n")
		case m.imported:
			for _, line := range m.lines {
				sb.WriteString("  " + line + "\n")
			}
			if m.importErr != nil {
				sb.WriteString(warn.Render(localization.T("setup.import.error", map[string]any{"Error": m.importErr.Error()})) + "\n")
			}
		}
	case setupStepAccounts:
		sb.WriteString(accent.Render(localization.T("setup.accounts.heading")) + "\n\n")
		installed := 0
		for _, p := range m.providers {
			if !p.Installed {
				continue
			}
			installed++
			if p.Authenticated > 0 {
				fmt.Fprintf(&sb, "  ✓ %s\n", localization.T("setup.accounts.ok", map[string]any{"Name": p.Name, "Count": p.Authenticated}))
			} else {
				cmd := fmt.Sprintf("%s accounts add %s", m.prog(), p.ID)
				fmt.Fprintf(&sb, "  ! %s\n", warn.Render(localization.T("setup.accounts.missing", map[string]any{"Name": p.Name, "Command": cmd})))
			}
		}
		if installed == 0 {
			sb.WriteString(warn.Render(localization.T("setup.accounts.none_installed")) + "\n")
		}
	case setupStepFallback:
		sb.WriteString(accent.Render(localization.T("setup.fallback.heading")) + "\n\n")
		sb.WriteString(localization.T("setup.fallback.body") + "\n\n")
		state := "setup.fallback.state_off"
		if m.fallback {
			state = "setup.fallback.state_on"
		}
		sb.WriteString(title.Render(localization.T(state)) + "\n")
		if m.saveErr != nil {
			sb.WriteString(warn.Render(m.saveErr.Error()) + "\n")
		}
	case setupStepDone:
		sb.WriteString(accent.Render(localization.T("setup.done.heading")) + "\n\n")
		if m.saved != "" {
			sb.WriteString(m.saved + "\n\n")
		}
		sb.WriteString(localization.T("setup.done.cmds", map[string]any{"P": m.prog()}) + "\n")
	}

	sb.WriteString("\n" + sub.Render(m.keyHint()))
	return sb.String() + "\n"
}

func (m setupModel) prog() string {
	if m.deps.Prog != "" {
		return m.deps.Prog
	}
	return "nexus"
}

func (m setupModel) keyHint() string {
	switch m.step {
	case setupStepImport:
		return localization.T("setup.keys.import")
	case setupStepFallback:
		return localization.T("setup.fallback.prompt")
	case setupStepDone:
		return localization.T("setup.keys.done")
	}
	return localization.T("setup.keys.next")
}
