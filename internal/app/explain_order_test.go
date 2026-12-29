package app

import (
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
)

func TestExplainListsAccountsInEntryOrder(t *testing.T) {
	a, b, c := model.Profile{Name: "a"}, model.Profile{Name: "b"}, model.Profile{Name: "c"}
	out := renderSelectionExplanation("claude", &scheduler.SelectionResult{
		SelectedProfile: &b,
		Order:           []string{"b", "a"},
		Evaluations: []scheduler.CandidateEvaluation{
			{Profile: c, RejectReason: "sem login"}, {Profile: a, Eligible: true}, {Profile: b, Eligible: true},
		},
	})
	first, second, last := strings.Index(out, "1. b"), strings.Index(out, "2. a"), strings.Index(out, "sem login")
	if first < 0 || second < first || last < second {
		t.Fatalf("entry order not rendered:\n%s", out)
	}
}
