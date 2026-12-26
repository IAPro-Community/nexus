package app

import (
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	"github.com/IAPro-Community/nexus/internal/localization"
)

func explainFixture() *scheduler.SelectionResult {
	winner := model.Profile{Provider: "agy", Name: "expiring"}
	return &scheduler.SelectionResult{
		SelectedProfile: &winner,
		Evaluations: []scheduler.CandidateEvaluation{
			{Profile: winner, Eligible: true, Score: 123.4, Factors: []scheduler.ScoreFactor{
				{Code: "capacity", Value: 40}, {Code: "resets_soon"}}},
			{Profile: model.Profile{Provider: "agy", Name: "late"}, Eligible: true, Factors: []scheduler.ScoreFactor{
				{Code: "capacity", Value: 60}}},
			{Profile: model.Profile{Provider: "agy", Name: "offline"}, Eligible: false, RejectReason: "authentication required"},
		},
	}
}

func TestRenderSelectionExplanationIsPlainAndLocalized(t *testing.T) {
	defer localization.Set(localization.Current())

	for lang, want := range map[string][]string{
		"en":    {"Chosen account: expiring", "40% quota available", "resets soon", "not eligible"},
		"pt-BR": {"Conta escolhida: expiring", "40% de cota disponível", "renova em breve", "não elegível"},
		"es":    {"Cuenta elegida: expiring", "40% de cuota disponible", "se renueva pronto", "no elegible"},
	} {
		localization.Set(lang)
		out := renderSelectionExplanation("agy", explainFixture())
		for _, fragment := range want {
			if !strings.Contains(out, fragment) {
				t.Errorf("%s: output missing %q:\n%s", lang, fragment, out)
			}
		}
		if strings.Contains(out, "123.4") || strings.Contains(out, "score") {
			t.Errorf("%s: raw scoring must stay out of plain output:\n%s", lang, out)
		}
	}
}

func TestRenderSelectionExplanationWithoutProfiles(t *testing.T) {
	localization.Set("en")
	if out := renderSelectionExplanation("codex", &scheduler.SelectionResult{}); !strings.Contains(out, "No profiles configured for codex") {
		t.Fatalf("unexpected output: %q", out)
	}
}
