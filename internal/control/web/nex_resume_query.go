package web

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func nexResumeQuery(ctx context.Context, st *store.Store, state nexus.HUDState, kind, language string, window *nexAssistantQueryWindow) (nexAssistantCoreQueryResult, bool, error) {
	var since, until time.Time
	if window != nil {
		since, until = window.Since, window.Until
	}
	events, err := st.ListNexActivity(ctx, state.ProjectID, kind, since, until, 3)
	if err != nil {
		return nexAssistantCoreQueryResult{}, true, err
	}
	if kind == "resume" {
		recent, err := st.ListEventsMetadataRange(state.ProjectID, "", since, until, 3)
		if err != nil {
			return nexAssistantCoreQueryResult{}, true, err
		}
		events = append(events, recent...)
		sort.SliceStable(events, func(i, j int) bool { return events[i].Timestamp.After(events[j].Timestamp) })
		events = events[:min(3, len(events))]
	}
	result := formatNexChangesQuery(events, state.ProjectID, language, window)
	result.Kind = kind
	result.Source = "mission_runs+mission_run_events+mission_intervention_resolutions"
	if state.ProjectID == "" {
		result.Source += "+capacity_events"
	}
	if kind == "decisions" {
		result.Source = "mission_intervention_resolutions"
	}
	if kind == "missions" {
		result.Source = "mission_runs+mission_run_events"
	}
	if kind == "alerts" {
		result.Source = "capacity_events"
		if state.ProjectID != "" {
			result.Status = "UNAVAILABLE"
			result.Reason = "GLOBAL_ALERTS_ONLY"
			result.Answer = "O histórico de alertas de capacidade só está disponível na visão global."
			switch normalizeNexLanguage(language) {
			case "en":
				result.Answer = "Capacity alert history is only available in the global view."
			case "es":
				result.Answer = "El historial de alertas de capacidad solo está disponible en la vista global."
			}
		}
	}
	if kind == "resume" {
		result.Source += "+events_metadata"
	}
	if kind == "resume" || kind == "attention" {
		current := formatNexAttentionQuery(state, language)
		heading := "Para retomar agora, confira as pendências atuais. O histórico abaixo pode incluir itens já resolvidos."
		switch normalizeNexLanguage(language) {
		case "en":
			heading = "To resume, check current priorities. The history below may include resolved items."
		case "es":
			heading = "Para retomar, revisa los pendientes actuales. El historial puede incluir elementos ya resueltos."
		}
		result.Answer = heading + "\n\n" + current.Answer + "\n\n" + result.Answer
		result.Evidence = append(current.Evidence, result.Evidence...)
		result.Source = "hud_snapshot+" + result.Source
		result.Status = "PARTIAL"
		result.Reason = "CURRENT_ATTENTION_AND_RECORDED_ACTIVITY"
	}
	return applyNexAssistantQueryWindow(result, window, language), true, nil
}

// Combine only recognized read-only clauses. Leave unknown instructions intact.
func parseNexLocalQuestion(prompt, zone string, now time.Time) (string, *nexAssistantQueryWindow, bool) {
	prompt = normalizeNexAssistantQueryPrompt(prompt)
	base, window := parseNexAssistantQueryWindow(prompt, zone, now)
	if kind, ok := nexAssistantCoreQueryKind(base); ok {
		return kind, window, true
	}
	for _, connector := range []string{" e ", " and ", " y "} {
		first, last, found := strings.Cut(prompt, connector)
		if !found {
			continue
		}
		if kind, _ := nexAssistantCoreQueryKind(last); kind != "resume" {
			continue
		}
		// The first clause can ask for activity, attention, or both.
		for _, attention := range []string{"quais agentes precisam de mim", "which agents need me", "que agentes me necesitan"} {
			first = strings.TrimSuffix(first, " "+attention)
		}
		first, window = parseNexAssistantQueryWindow(first, zone, now)
		if kind, _ := nexAssistantCoreQueryKind(first); kind == "changes" || kind == "attention" {
			return "resume", window, true
		}
	}
	return "", nil, false
}
