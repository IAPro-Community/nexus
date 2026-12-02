package app

import (
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/localization"
)

func TestShortHelpIsGroupedAndCompact(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	out, err := captureStdout(func() error { return Run([]string{"help"}) })
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Get started", "Accounts and quota", "Sessions and runtimes", "setup", "accounts", "runtime", "help all"} {
		if !strings.Contains(out, want) {
			t.Errorf("short help missing %q:\n%s", want, out)
		}
	}
	if lines := strings.Count(out, "\n"); lines > 48 {
		t.Errorf("short help has %d lines, want a compact overview", lines)
	}
	if strings.Contains(out, "memory-migrate") {
		t.Error("short help must not list advanced maintenance commands")
	}
}

func TestHelpAllKeepsEveryDispatchedCommandAndOneLeadDescription(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	out, err := captureStdout(func() error { return Run([]string{"help", "all"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "memory-migrate") || !strings.Contains(out, `nexus run "<goal>"`) {
		t.Errorf("help all must list the full command set:\n%s", out)
	}
	if strings.Contains(out, "Require persistent Lead identity") || strings.Contains(out, "Mission promotion on submit") {
		t.Error("contradictory --lead descriptions must be gone")
	}
}

func TestAccountsAndRuntimeGroupsRejectUnknownVerbs(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	if err := Run([]string{"accounts", "frobnicate"}); err == nil || !strings.Contains(err.Error(), "frobnicate") {
		t.Fatalf("accounts unknown verb error = %v", err)
	}
	if err := Run([]string{"runtime", "frobnicate"}); err == nil || !strings.Contains(err.Error(), "frobnicate") {
		t.Fatalf("runtime unknown verb error = %v", err)
	}
}

func TestAccountsGroupDelegatesToExistingCommands(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	direct, err := captureStdout(func() error { return Run([]string{"paths"}) })
	if err != nil {
		t.Fatal(err)
	}
	if direct == "" {
		t.Fatal("paths printed nothing")
	}
	if err := Run([]string{"accounts", "add", "codex", "grouped", "--no-login"}); err != nil {
		t.Fatalf("accounts add must delegate to add: %v", err)
	}
	out, err := captureStdout(func() error { return Run([]string{"accounts", "profiles"}) })
	if err != nil || !strings.Contains(out, "grouped") {
		t.Fatalf("accounts profiles = %q, %v", out, err)
	}
}
