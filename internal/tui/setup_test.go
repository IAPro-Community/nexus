package tui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/IAPro-Community/nexus/internal/localization"
)

func key(r string) tea.KeyMsg {
	if r == "enter" {
		return tea.KeyMsg{Type: tea.KeyEnter}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(r)}
}

func send(m tea.Model, msg tea.Msg) (tea.Model, tea.Cmd) { return m.Update(msg) }

func runCmd(t *testing.T, cmd tea.Cmd, m tea.Model) tea.Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	out, _ := send(m, cmd())
	return out
}

func TestSetupWizardWalksThroughEveryStep(t *testing.T) {
	useLocale(t, "en")
	var saved *bool
	deps := SetupDeps{
		Prog: "nexus",
		Providers: func() []SetupProvider {
			return []SetupProvider{
				{ID: "codex", Name: "Codex", Installed: true, Profiles: 1, Authenticated: 1},
				{ID: "agy", Name: "AGY", Installed: true, Profiles: 0},
				{ID: "zcode", Name: "ZCode"},
			}
		},
		ImportSessions: func() ([]string, error) { return []string{"codex: already signed in"}, nil },
		Fallback:       func() bool { return false },
		SetFallback:    func(v bool) error { saved = &v; return nil },
	}
	m := NewSetupModel(deps)
	m = runCmd(t, m.Init(), m)

	view := m.View()
	for _, want := range []string{"Step 1 of 5", "Codex", "installed", "not installed"} {
		if !strings.Contains(view, want) {
			t.Fatalf("detect step missing %q:\n%s", want, view)
		}
	}

	m, _ = send(m, key("enter"))
	if !strings.Contains(m.View(), "Reuse the logins") {
		t.Fatalf("import step not shown:\n%s", m.View())
	}
	var cmd tea.Cmd
	m, cmd = send(m, key("i"))
	m = runCmd(t, cmd, m)
	if !strings.Contains(m.View(), "codex: already signed in") {
		t.Fatalf("import result not shown:\n%s", m.View())
	}
	if m, cmd = send(m, key("i")); cmd != nil {
		t.Fatal("import must run only once")
	}

	m, _ = send(m, key("enter"))
	acc := m.View()
	if !strings.Contains(acc, "Codex: 1 signed-in") || !strings.Contains(acc, "nexus accounts add agy") {
		t.Fatalf("accounts step must show signed-in and missing accounts:\n%s", acc)
	}

	m, _ = send(m, key("enter"))
	if !strings.Contains(m.View(), "Currently: OFF") {
		t.Fatalf("fallback step must show current state:\n%s", m.View())
	}
	m, _ = send(m, key("y"))
	if saved == nil || !*saved {
		t.Fatal("pressing y must enable fallback through SetFallback")
	}
	if !strings.Contains(m.View(), "All set") || !strings.Contains(m.View(), "Automatic switching enabled.") {
		t.Fatalf("done step missing:\n%s", m.View())
	}
	if _, cmd := send(m, key("enter")); cmd == nil {
		t.Fatal("enter on the last step must quit")
	}
}

func TestSetupWizardFallbackErrorKeepsStepAndShowsMessage(t *testing.T) {
	useLocale(t, "en")
	m := NewSetupModel(SetupDeps{
		Providers:   func() []SetupProvider { return nil },
		Fallback:    func() bool { return true },
		SetFallback: func(bool) error { return errors.New("disk full") },
	})
	m = runCmd(t, m.Init(), m)
	for i := 0; i < 3; i++ {
		m, _ = send(m, key("enter"))
	}
	m, _ = send(m, key("n"))
	if view := m.View(); !strings.Contains(view, "disk full") || !strings.Contains(view, "Automatic account switching") {
		t.Fatalf("a failed save must stay on the fallback step with the error:\n%s", view)
	}
}

func TestSetupWizardQuitKeys(t *testing.T) {
	for _, k := range []string{"q", "esc"} {
		m := NewSetupModel(SetupDeps{})
		msg := key(k)
		if k == "esc" {
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		}
		if _, cmd := send(m, msg); cmd == nil {
			t.Fatalf("%s must quit the wizard", k)
		}
	}
}

func TestSetupWizardWithoutInstalledProvidersExplainsNextStep(t *testing.T) {
	useLocale(t, "en")
	m := NewSetupModel(SetupDeps{Providers: func() []SetupProvider { return []SetupProvider{{ID: "codex", Name: "Codex"}} }})
	m = runCmd(t, m.Init(), m)
	m, _ = send(m, key("enter"))
	m, _ = send(m, key("enter"))
	if !strings.Contains(m.View(), "No provider CLI detected") {
		t.Fatalf("missing guidance when nothing is installed:\n%s", m.View())
	}
}

// useLocale pins the catalog for one test and restores it afterwards: the
// package default is pt-BR (see TestMain), and a leaked "en" used to make
// later assertions depend on test order.
func useLocale(t *testing.T, locale string) {
	t.Helper()
	previous := localization.Current()
	localization.Set(locale)
	t.Cleanup(func() { localization.Set(previous) })
}
