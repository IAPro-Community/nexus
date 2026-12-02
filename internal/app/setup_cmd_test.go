package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/localization"
)

func TestSetupWithoutTerminalPrintsChecklist(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	out, err := captureStdout(func() error { return Run([]string{"setup"}) })
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"accounts add <provider>", "config fallback enable"} {
		if !strings.Contains(out, want) {
			t.Fatalf("checklist missing %q:\n%s", want, out)
		}
	}
}

func TestFirstRunHintIsShownOnceWhenThereAreNoAccounts(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	suggestSetupOnFirstRun()
	dir, err := config.StateDir()
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "setup-hint-shown")
	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("first run must leave a marker so the hint shows once: %v", err)
	}
}
