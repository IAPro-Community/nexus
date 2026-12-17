package app

import (
	"regexp"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/localization"
)

// Asking for help must never execute the command. Before the per-command help
// pages existed, `--help` was read as an operand: some commands errored, others
// ran their side effect (quota TUI, provider spawn, full diagnostic, data dump).
func TestCommandHelpFlagAnswersBeforeHandlerRuns(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")

	commands := []string{
		"setup", "accounts", "providers", "profiles", "projects", "agents", "plan",
		"sessions", "resume", "runtime", "usage", "status", "doctor", "security",
		"cost", "config", "update", "completion", "run", "bind", "unbind",
		"bindings", "explain", "inspect", "add", "remove", "rename", "login",
		"logout", "use", "import", "paths", "current", "history", "stats",
		"export", "issue-report", "maestro", "version", "release", "conductor",
	}
	for _, command := range commands {
		command := command
		out, err := captureStdout(func() error { return Run([]string{command, "--help"}) })
		if err != nil {
			t.Fatalf("nexus %s --help returned an error: %v", command, err)
		}
		if !strings.Contains(out, progName()+" "+command) {
			t.Errorf("nexus %s --help must show its own usage, got:\n%s", command, out)
		}
		if !strings.Contains(out, "help all") {
			t.Errorf("nexus %s --help must point to the full command list, got:\n%s", command, out)
		}
	}
}

// Commands with a richer native help screen (web remote access, control center,
// tunnel) keep their page; the help request is delegated instead of replacing it
// with the compact topic page.
func TestCommandHelpDelegatesToRicherScreens(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	cases := map[string]string{
		"web":     "Nexus Web Workspace OS",
		"control": "Nexus Control Center",
		"ui":      "Nexus Control Center",
	}
	for command, want := range cases {
		command := command
		out, err := captureStdout(func() error { return Run([]string{command, "--help"}) })
		if err != nil {
			t.Fatalf("nexus %s --help returned an error: %v", command, err)
		}
		if !strings.Contains(out, want) {
			t.Errorf("nexus %s --help must show its native help screen, got:\n%s", command, out)
		}
	}
	// Nested verbs must not run the action when help is requested.
	for _, nested := range [][]string{{"web", "open", "--help"}, {"control", "status", "--help"}, {"runtime", "start", "--help"}} {
		out, err := captureStdout(func() error { return Run(nested) })
		if err != nil {
			t.Fatalf("nexus %v returned an error: %v", nested, err)
		}
		if strings.TrimSpace(out) == "" {
			t.Errorf("nexus %v printed no help", nested)
		}
	}
}

func TestCommandHelpShortFlagMatchesLongFlag(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	long, err := captureStdout(func() error { return Run([]string{"projects", "--help"}) })
	if err != nil {
		t.Fatal(err)
	}
	short, err := captureStdout(func() error { return Run([]string{"projects", "-h"}) })
	if err != nil {
		t.Fatal(err)
	}
	if long != short {
		t.Fatalf("-h and --help must render the same page:\n%q\n%q", long, short)
	}
}

func TestHelpSubcommandRendersCommandPage(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	direct, err := captureStdout(func() error { return Run([]string{"accounts", "--help"}) })
	if err != nil {
		t.Fatal(err)
	}
	viaHelp, err := captureStdout(func() error { return Run([]string{"help", "accounts"}) })
	if err != nil {
		t.Fatal(err)
	}
	if direct != viaHelp {
		t.Fatalf("nexus help accounts must render the same page as nexus accounts --help:\n%q\n%q", direct, viaHelp)
	}
	if !strings.Contains(viaHelp, "accounts add") {
		t.Errorf("accounts help must document the add verb:\n%s", viaHelp)
	}
}

func TestCommandHelpAliasesAndLocalization(t *testing.T) {
	setupTestEnvironment(t)
	// Run resolves the language again, so the page must be asked in pt-BR
	// through the global flag instead of relying on a previous Set.
	out, err := captureStdout(func() error { return Run([]string{"--lang", "pt-BR", "ls", "--help"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, progName()+" profiles") {
		t.Errorf("nexus ls --help must resolve to the profiles page:\n%s", out)
	}
	if !strings.Contains(out, "Opções:") || !strings.Contains(out, "Uso:") {
		t.Errorf("help page must use the pt-BR labels:\n%s", out)
	}
}

// A flag that is not a help request must not be swallowed: the help topics are
// matched on the exact flag, so operands that merely contain the word keep
// reaching the command.
func TestCommandHelpOnlyTriggersOnExactFlags(t *testing.T) {
	if _, ok := commandHelpTopic([]string{"projects", "add", "help-me"}); ok {
		t.Error("a path named help-me must not be read as a help request")
	}
	if _, ok := commandHelpTopic([]string{"projects"}); ok {
		t.Error("a bare command must not be read as a help request")
	}
	if topic, ok := commandHelpTopic([]string{"projects", "add", "--help"}); !ok || topic != "projects" {
		t.Errorf("nexus projects add --help must resolve the projects page, got %q %v", topic, ok)
	}
	if _, ok := commandHelpTopic([]string{"codex", "--help"}); ok {
		t.Error("provider commands keep their merged native help")
	}
}

func TestEveryDispatchHelpTopicHasAPage(t *testing.T) {
	localization.Set("en")
	for _, topic := range []string{"accounts", "runtime", "projects", "plan"} {
		if _, ok := commandHelpPages[topic]; !ok {
			t.Fatalf("group %q has no help page", topic)
		}
	}
	for name := range commandHelpAliases {
		if _, ok := canonicalHelpTopic(name); !ok {
			t.Errorf("alias %q does not resolve to a help page", name)
		}
	}
}

// Bash completion used to list a hardcoded set that already drifted: missing
// setup/projects/agents/plan/cost/accounts/runtime/run and with a duplicated
// entry. The list is now derived, so a documented command is completable.
func TestCompletionCoversEveryDocumentedCommand(t *testing.T) {
	setupTestEnvironment(t)
	localization.Set("en")
	out, err := captureStdout(func() error { return Run([]string{"completion", "bash"}) })
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range completionCommands() {
		if !regexp.MustCompile(`(^|[\s="])` + regexp.QuoteMeta(command) + `([\s"]|$)`).MatchString(out) {
			t.Errorf("bash completion is missing %q:\n%s", command, out)
		}
	}
}

func TestCompletionZshDescribesCommandsInUserLanguage(t *testing.T) {
	setupTestEnvironment(t)
	out, err := captureStdout(func() error { return Run([]string{"--lang", "pt-BR", "completion", "zsh"}) })
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "help.cmd.") {
		t.Errorf("zsh completion leaked a raw i18n key:\n%s", out)
	}
	if !strings.Contains(out, "Cadastrar, listar e limpar projetos.") {
		t.Errorf("zsh completion must describe projects in pt-BR:\n%s", out)
	}
}
