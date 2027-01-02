package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// explainFactorKey maps a scheduler score factor to its localized sentence.
// Factors with no user-facing meaning (plain authentication) are omitted.
func explainFactorText(f scheduler.ScoreFactor) string {
	data := map[string]any{
		"Value": fmt.Sprintf("%.0f", f.Value),
		"Floor": fmt.Sprintf("%.0f", f.Floor),
	}
	switch f.Code {
	case "capacity", "priority", "bound", "binding_ignored",
		"default", "opaque_quota", "unknown_quota", "unmeasured_capacity", "open_sessions", "plan_capacity":
		return localization.T("explain.factor."+f.Code, data)
	}
	return ""
}

func explainFactors(factors []scheduler.ScoreFactor) []string {
	out := make([]string, 0, len(factors))
	for _, f := range factors {
		if text := explainFactorText(f); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// renderSelectionExplanation describes an account selection in plain language.
// Raw scores stay available through `nexus explain <provider> --json`.
func renderSelectionExplanation(provider string, res *scheduler.SelectionResult) string {
	if res == nil || len(res.Evaluations) == 0 {
		// The empty answer is the first thing a new user reads here: say how to
		// create the missing account instead of only reporting the absence.
		hint := localization.T("explain.no_profiles_hint", map[string]any{
			"Command": fmt.Sprintf("%s accounts add %s <name>", progName(), provider),
		})
		return localization.T("explain.no_profiles", map[string]any{"Provider": provider}) + "\n" + hint + "\n"
	}

	var sb strings.Builder
	sb.WriteString(localization.T("explain.title", map[string]any{"Provider": strings.ToUpper(provider)}) + "\n\n")

	if res.SelectedProfile != nil {
		sb.WriteString(localization.T("explain.choice", map[string]any{"Profile": res.SelectedProfile.Name}) + "\n")
		for _, ev := range res.Evaluations {
			if ev.Profile.Name != res.SelectedProfile.Name {
				continue
			}
			if reasons := explainFactors(ev.Factors); len(reasons) > 0 {
				sb.WriteString(localization.T("explain.because", map[string]any{"Reasons": strings.Join(reasons, "; ")}) + "\n")
			} else if res.Reason != "" {
				sb.WriteString(localization.T("explain.because", map[string]any{"Reasons": res.Reason}) + "\n")
			}
		}
	} else {
		sb.WriteString(localization.T("explain.none_eligible") + "\n")
	}
	sb.WriteString("\n")

	// Queued accounts first, numbered in the order they enter; then the rest.
	position := make(map[string]int, len(res.Order))
	for i, name := range res.Order {
		position[name] = i + 1
	}
	ranked := slices.Clone(res.Evaluations)
	slices.SortStableFunc(ranked, func(a, b scheduler.CandidateEvaluation) int {
		last := len(res.Order) + 1
		return cmp.Compare(cmp.Or(position[a.Profile.Name], last), cmp.Or(position[b.Profile.Name], last))
	})
	for _, ev := range ranked {
		name := ev.Profile.Name
		if n := position[name]; n > 0 {
			name = fmt.Sprintf("%d. %s", n, name)
		}
		if res.SelectedProfile != nil && ev.Profile.Name == res.SelectedProfile.Name {
			name += " *"
		}
		if !ev.Eligible {
			fmt.Fprintf(&sb, "  %-24s %s\n", name, localization.T("explain.rejected", map[string]any{"Reason": ev.RejectReason}))
			continue
		}
		fmt.Fprintf(&sb, "  %-24s %s\n", name, strings.Join(explainFactors(ev.Factors), "; "))
	}
	sb.WriteString("\n" + localization.T("explain.tip", map[string]any{"Command": fmt.Sprintf("%s explain %s --json", progName(), provider)}) + "\n")
	return sb.String()
}
