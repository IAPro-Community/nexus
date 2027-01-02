package tui

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/localization"
)

func capturePrinted(t *testing.T, locale string, print func()) string {
	t.Helper()
	previous := localization.Current()
	localization.Set(locale)
	t.Cleanup(func() { localization.Set(previous) })

	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stdout = w
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()
	print()
	os.Stdout = old
	_ = w.Close()
	<-done
	_ = r.Close()
	return buf.String()
}

// `nexus usage` printed Portuguese headers and status markers under every
// locale: an English invocation read "Nexus · Uso por grupo de modelo" and
// "PROVEDOR". The table is the command's whole output, so the language leak
// was hard to miss.
func TestUsageTableFollowsTheLocale(t *testing.T) {
	rows := []UsageTableRow{{
		Provider: "claude", Profile: "work", Account: "dev@example.com", Plan: "Max",
		Windows: []UsageWindowCell{{Kind: "5h", Value: "—"}, {Kind: "weekly", Value: "—"}}, Status: "SEM LOGIN",
	}}
	unconfigured := []InstalledProviderInfo{{
		ID: "cursor", Name: "Cursor CLI", Version: "2026.08.11", Installed: true,
	}}

	cases := []struct {
		locale, title, provider, accountHeader, status, hint string
	}{
		{"pt-BR", "Nexus · Uso por grupo de modelo", "PROVEDOR", "CONTA", "SEM LOGIN", "Perfis sem login"},
		{"en", "Nexus · Usage by model group", "PROVIDER", "ACCOUNT", "NO LOGIN", "Profiles without a login"},
		{"es", "Nexus · Uso por grupo de modelo", "PROVEEDOR", "CUENTA", "SIN SESIÓN", "Los perfiles sin sesión"},
	}
	for _, tc := range cases {
		t.Run(tc.locale, func(t *testing.T) {
			out := capturePrinted(t, tc.locale, func() { printUsageTable(rows, unconfigured) })
			for _, want := range []string{tc.title, tc.provider, tc.accountHeader, tc.status, tc.hint} {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q:\n%s", want, out)
				}
			}
			// Installed CLIs show tool + version; the old label overflowed the
			// column and the ellipsis cut the version in half.
			if !strings.Contains(out, "Cursor CLI 2026.08.11") {
				t.Errorf("installed CLI label lost its version:\n%s", out)
			}
		})
	}
}

func TestInstalledCLILabelKeepsTheVersion(t *testing.T) {
	cases := []struct{ name, version, want string }{
		{"Claude Code", "2.1.301 (Claude Code)", "Claude Code 2.1.301"},
		{"Codex", "codex-cli 0.177.4", "Codex 0.177.4"},
		{"Cursor CLI", "2026.08.11", "Cursor CLI 2026.08.11"},
		{"OpenCode", "", "OpenCode"},
	}
	for _, tc := range cases {
		if got := installedCLILabel(tc.name, tc.version); got != tc.want {
			t.Errorf("%q + %q = %q, want %q", tc.name, tc.version, got, tc.want)
		}
	}
}
