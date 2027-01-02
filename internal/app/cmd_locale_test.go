package app

import (
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// CLI messages used to be hardcoded Portuguese while the help followed the
// resolved locale: an English invocation read Portuguese errors. These flows
// now go through the catalog, so both languages must be honored.
func TestProjectCommandsFollowTheLocale(t *testing.T) {
	setupTestEnvironment(t)

	englishErr := Run([]string{"projects", "add"})
	if englishErr == nil || !strings.Contains(englishErr.Error(), "provide the project path") {
		t.Fatalf("en: projects add must explain the missing path in English, got %v", englishErr)
	}
	portugueseErr := Run([]string{"--lang", "pt-BR", "projects", "add"})
	if portugueseErr == nil || !strings.Contains(portugueseErr.Error(), "informe o caminho do projeto") {
		t.Fatalf("pt-BR: projects add must explain the missing path in Portuguese, got %v", portugueseErr)
	}

	englishHeader, err := captureStdout(func() error { return Run([]string{"projects", "list"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(englishHeader, "=== Projects registered in Nexus ===") {
		t.Fatalf("en: list header not localized:\n%s", englishHeader)
	}
	portugueseHeader, err := captureStdout(func() error { return Run([]string{"--lang", "pt-BR", "projects", "list"}) })
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(portugueseHeader, "=== Projetos Registrados no Nexus ===") {
		t.Fatalf("pt-BR: list header not localized:\n%s", portugueseHeader)
	}

	englishVerb := Run([]string{"projects", "frobnicate"})
	if englishVerb == nil || !strings.Contains(englishVerb.Error(), "unknown project subcommand") {
		t.Fatalf("en: unknown project subcommand must be reported in English, got %v", englishVerb)
	}
	portugueseVerb := Run([]string{"--lang", "pt-BR", "projects", "frobnicate"})
	if portugueseVerb == nil || !strings.Contains(portugueseVerb.Error(), "subcomando de projeto desconhecido") {
		t.Fatalf("pt-BR: unknown project subcommand must be reported in Portuguese, got %v", portugueseVerb)
	}
}

// Without a terminal the session picker could only answer with the raw
// "could not open a new TTY" error; it must point at the non-interactive path.
func TestResumePickerWithoutTTYExplainsTheAlternative(t *testing.T) {
	setupTestEnvironment(t)
	err := Run([]string{"resume"})
	if err == nil {
		t.Fatal("resume without a terminal must fail")
	}
	message := err.Error()
	if strings.Contains(message, "could not open a new TTY") {
		t.Fatalf("raw TTY error leaked to the user: %v", err)
	}
	if !strings.Contains(message, "resume <id>") || !strings.Contains(message, "sessions") {
		t.Fatalf("error must point at the non-interactive alternatives, got %v", err)
	}
}

// `projects prune` describes a destructive operation: its list header, dry-run
// warning and "nothing to remove" line were fixed Portuguese, so an English
// operator read a Portuguese explanation before deciding whether to pass --apply.
func TestProjectPruneOutputFollowsTheLocale(t *testing.T) {
	setupTestEnvironment(t)

	english, err := captureStdout(func() error { return Run([]string{"--lang", "en", "projects", "prune"}) })
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Projects without usage evidence", "nothing to remove"} {
		if !strings.Contains(english, want) {
			t.Fatalf("en: prune output missing %q:\n%s", want, english)
		}
	}
	portuguese, err := captureStdout(func() error {
		return Run([]string{"--lang", "pt-BR", "projects", "prune"})
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Projetos sem evidência de uso", "nada a remover"} {
		if !strings.Contains(portuguese, want) {
			t.Fatalf("pt-BR: prune output missing %q:\n%s", want, portuguese)
		}
	}

	badFlag := Run([]string{"--lang", "en", "projects", "prune", "--nope"})
	if badFlag == nil || !strings.Contains(badFlag.Error(), "unknown option: --nope") {
		t.Fatalf("en: unknown prune option must be reported in English, got %v", badFlag)
	}
}

// `cost summary` is a read-only report of money: its labels were Portuguese
// under every locale. Pin the rendered title/labels per language.
func TestCostHumanOutputFollowsTheLocale(t *testing.T) {
	for _, tc := range []struct{ locale, title, label string }{
		{"pt-BR", "=== Resumo de custo (7 dias) ===", "Observações"},
		{"en", "=== Cost summary (7 days) ===", "Observations"},
		{"es", "=== Resumen de costo (7 días) ===", "Observaciones"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			nexus.ResetDefaultForTest()
			t.Setenv("NEXUS_DATA_DIR", t.TempDir())
			t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
			t.Cleanup(nexus.ResetDefaultForTest)

			previous := localization.Current()
			localization.Set(tc.locale)
			t.Cleanup(func() { localization.Set(previous) })

			out, err := captureStdout(func() error {
				return costSummaryCmd([]string{"--days", "7"})
			})
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{tc.title, tc.label, "LOCAL_COST_OBSERVATIONS"} {
				if !strings.Contains(out, want) {
					t.Fatalf("%s: cost summary missing %q:\n%s", tc.locale, want, out)
				}
			}
		})
	}
}

// The delegation prompts are instructions sent to the model, but they must
// follow the UI language: a Portuguese instruction on an English interface
// pushes the synthesis back into Portuguese.
func TestDelegationPromptsFollowTheLocale(t *testing.T) {
	previous := localization.Current()
	t.Cleanup(func() { localization.Set(previous) })

	localization.Set("pt-BR")
	if got := delegationActionLabel("complete Mission"); got != "concluir a Mission" {
		t.Fatalf("pt-BR action=%q", got)
	}
	ptPrompt := localization.T("delegation.missionFailure", map[string]any{
		"Run": "run_1", "Action": delegationActionLabel("complete Mission"), "Error": "boom",
	})
	if !strings.Contains(ptPrompt, "não conseguiu concluir a Mission") {
		t.Fatalf("pt-BR prompt not natural Portuguese: %q", ptPrompt)
	}

	localization.Set("en")
	if got := delegationActionLabel("wait for Mission"); got != "wait for the Mission" {
		t.Fatalf("en action=%q", got)
	}
	enPrompt := localization.T("delegation.missionFailure", map[string]any{
		"Run": "run_1", "Action": delegationActionLabel("complete Mission"), "Error": "boom",
	})
	if !strings.Contains(enPrompt, "could not complete the Mission") {
		t.Fatalf("en prompt not English: %q", enPrompt)
	}
	if strings.Contains(enPrompt, "não conseguiu") {
		t.Fatalf("en prompt kept Portuguese copy: %q", enPrompt)
	}

	// Unknown tokens stay untouched rather than inventing a translation.
	if got := delegationActionLabel("some new action"); got != "some new action" {
		t.Fatalf("unknown action must pass through, got %q", got)
	}
}
