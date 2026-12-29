package web

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

const nexAgentPageSize = 5

var nexNumberedAgentPage = regexp.MustCompile(`^(?:(?:agentes(?: ativos| activos)?|(?:active )?agents) (?:pagina|page) ([0-9]+)|(?:pagina|page) ([0-9]+) (?:de (?:los )?agentes(?: ativos| activos)?|of (?:active )?agents))$`)

func nexAgentPageNumber(message string) (int, bool) {
	matches := nexNumberedAgentPage.FindStringSubmatch(normalizeNexAssistantQueryPrompt(message))
	if matches == nil {
		return 1, false
	}
	page, err := strconv.ParseUint(matches[1]+matches[2], 10, 31)
	if err != nil {
		return 0, true
	}
	return int(page), true
}

func nexNextAgentPage(message string) bool {
	switch normalizeNexAssistantQueryPrompt(message) {
	case "mais agentes", "e os proximos", "mais agentes ativos", "proximos agentes", "os proximos agentes", "os proximos", "proximos", "proxima pagina",
		"more agents", "more active agents", "next agents", "next page", "the next page", "the next agents", "next",
		"mas agentes", "mas agentes activos", "siguientes agentes", "proximos agentes activos", "los proximos agentes", "los siguientes agentes", "los siguientes", "siguientes", "siguiente pagina", "pagina siguiente":
		return true
	default:
		return false
	}
}

// The HUD is cached and may reorder by recent activity between questions.
// Sort a separate index by stable ID, leaving the shared projection untouched.
type nexAgentList struct {
	total  int
	active []*nexus.HUDAgent
}

func scopedNexAgents(state nexus.HUDState) nexAgentList {
	list := nexAgentList{}
	if strings.EqualFold(state.System.Agents, "UNAVAILABLE") {
		return list
	}
	for i := range state.Agents {
		agent := &state.Agents[i]
		if state.ProjectID != "" && agent.ProjectID != state.ProjectID {
			continue
		}
		list.total++
		if nexAgentIsActive(agent.Status) {
			list.active = append(list.active, agent)
		}
	}
	slices.SortFunc(list.active, func(a, b *nexus.HUDAgent) int {
		if len(a.ID) != len(b.ID) {
			return len(a.ID) - len(b.ID)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return list
}

func nexAgentPageContextMissing(language, projectID, reason string) nexAssistantCoreQueryResult {
	result := nexAssistantReferenceUnavailable(language, projectID, reason)
	switch language {
	case "en":
		result.Answer = "I need an agent list to continue. Ask for “active agents” or “agents page 2”."
	case "es":
		result.Answer = "Necesito una lista de agentes para continuar. Pide «agentes activos» o «agentes página 2»."
	default:
		result.Answer = "Preciso de uma lista de agentes para continuar. Peça “agentes ativos” ou “agentes página 2”."
	}
	return result
}

func (h *NexusHandler) continueNexAgentPage(ctx context.Context, projectID, language string, history []nexAssistantTurn, state nexus.HUDState) nexAssistantCoreQueryResult {
	language = normalizeNexLanguage(language)
	if _, err := h.nexAssistantQueryStore(ctx, projectID); err != nil || state.ProjectID != projectID {
		return nexAssistantReferenceUnavailable(language, projectID, "REFERENCE_REVALIDATION_FAILED")
	}
	n := len(history)
	if n < 2 || history[n-1].Role != "assistant" || history[n-2].Role != "user" {
		return nexAgentPageContextMissing(language, projectID, "REFERENCE_CONTEXT_MISSING")
	}
	previous := strings.TrimPrefix(normalizeNexIntent(history[n-2].Content), "nex ")
	kind, _ := nexAssistantCoreQueryKind(previous)
	page, _ := nexAgentPageNumber(previous)
	if nexNextAgentPage(previous) {
		// The first page may be outside the bounded chat history. Locate the
		// last page by its exact evidence IDs, never by parsing the answer.
		page = 0
	} else if kind != "agents" || page < 1 {
		return nexAgentPageContextMissing(language, projectID, "REFERENCE_CONTEXT_UNSUPPORTED")
	}
	ids := history[n-1].EvidenceIDs
	if len(ids) == 0 || len(ids) > nexAgentPageSize {
		return nexAgentPageContextMissing(language, projectID, "REFERENCE_CONTEXT_MISSING")
	}
	return formatNexAgentPage(state, language, page, ids)
}

func nexAgentReferencePage(state nexus.HUDState, language, selectedID string, legacy bool) nexAssistantCoreQueryResult {
	list := scopedNexAgents(state)
	for i, agent := range list.active {
		if agent.ID == selectedID || (legacy && nexEvidenceCode(agent.ID, 96) == "`"+selectedID+"`") {
			return list.formatPage(state, language, i/nexAgentPageSize+1)
		}
	}
	return nexAssistantReferenceUnavailable(language, state.ProjectID, "REFERENCE_CHANGED")
}

func formatNexAgentsQuery(state nexus.HUDState, language string) nexAssistantCoreQueryResult {
	return formatNexAgentPage(state, language, 1, nil)
}

func formatNexAgentPage(state nexus.HUDState, language string, page int, after []string) nexAssistantCoreQueryResult {
	list := scopedNexAgents(state)
	language = normalizeNexLanguage(language)
	if strings.EqualFold(state.System.Agents, "UNAVAILABLE") {
		return list.formatPage(state, language, 1)
	}
	if len(after) != 0 {
		start := slices.IndexFunc(list.active, func(a *nexus.HUDAgent) bool { return a.ID == after[0] })
		if start < 0 || start%nexAgentPageSize != 0 || (page != 0 && page != start/nexAgentPageSize+1) ||
			min(nexAgentPageSize, len(list.active)-start) != len(after) {
			return nexAssistantReferenceUnavailable(language, state.ProjectID, "REFERENCE_CHANGED")
		}
		for i, id := range after {
			if id == "" || list.active[start+i].ID != id {
				return nexAssistantReferenceUnavailable(language, state.ProjectID, "REFERENCE_CHANGED")
			}
		}
		page = start/nexAgentPageSize + 2
	}
	return list.formatPage(state, language, page)
}

func (list nexAgentList) formatPage(state nexus.HUDState, language string, page int) nexAssistantCoreQueryResult {
	activeCount, total := len(list.active), list.total
	pages := max(1, (activeCount+nexAgentPageSize-1)/nexAgentPageSize)
	if page < 1 || page > pages {
		answer := fmt.Sprintf("Não há agentes ativos nessa página. Consulte uma página de 1 a %d.", pages)
		switch language {
		case "en":
			answer = fmt.Sprintf("There are no active agents on that page. Choose a page from 1 to %d.", pages)
		case "es":
			answer = fmt.Sprintf("No hay agentes activos en esa página. Elige una página de 1 a %d.", pages)
		}
		return nexAssistantCoreQueryResult{
			Kind: "agents", Scope: nexQueryScope(state.ProjectID), GeneratedAt: state.GeneratedAt,
			Source: "hud_snapshot", Status: "NO_RECORDS", Reason: "AGENT_PAGE_OUT_OF_RANGE",
			Answer: answer, Evidence: []nexAssistantEvidence{},
		}
	}
	start := (page - 1) * nexAgentPageSize
	sample := list.active[start:min(start+nexAgentPageSize, activeCount)]
	status, reason := "AVAILABLE", ""
	if strings.EqualFold(state.System.Agents, "UNAVAILABLE") {
		status, reason = "UNAVAILABLE", "AGENT_SNAPSHOT_UNAVAILABLE"
	}
	var answer string
	switch language {
	case "en":
		answer = fmt.Sprintf("The latest snapshot has %d active agent(s) out of %d registered.", activeCount, total)
	case "es":
		answer = fmt.Sprintf("La instantánea más reciente tiene %d agente(s) activo(s) de %d registrados.", activeCount, total)
	default:
		answer = fmt.Sprintf("O snapshot mais recente tem %d agente(s) ativo(s) de %d cadastrados.", activeCount, total)
	}
	if status == "UNAVAILABLE" {
		sample = nil
		switch language {
		case "en":
			answer = "The agent snapshot is unavailable right now, so I cannot confirm active agent counts."
		case "es":
			answer = "La instantánea de agentes no está disponible, así que no puedo confirmar cuántos están activos."
		default:
			answer = "O snapshot de agentes está indisponível agora; não consigo confirmar quantos estão ativos."
		}
	}
	evidence := make([]nexAssistantEvidence, 0, len(sample))
	for _, agent := range sample {
		name := strings.TrimSpace(agent.Name)
		if name == "" {
			name = nexAgentLabel(language) + " " + shortNexIdentifier(agent.ID)
		}
		if agent.Provider != "" {
			name += " · " + agent.Provider
		}
		entry := nexAssistantEvidence{
			ID: boundedNexEvidenceValue(agent.ID, 128), Kind: "agent", Scope: nexQueryScope(agent.ProjectID),
			ObservedAt: nil, Source: "hud_snapshot", Status: boundedNexEvidenceValue(agent.Status, 64),
			Href: nexProjectSourceHref(agent.ProjectID, "agents"),
		}
		if agent.StartedAt != nil {
			entry.ObservedAt = nexEvidenceTime(*agent.StartedAt)
		}
		evidence = append(evidence, entry)
		answer += "\n" + nexEvidenceLine(language, entry, name)
	}
	if status == "AVAILABLE" && activeCount > nexAgentPageSize {
		switch language {
		case "en":
			answer += fmt.Sprintf("\nPage %d of %d.", page, pages)
		default:
			answer += fmt.Sprintf("\nPágina %d de %d.", page, pages)
		}
	}
	if remaining := activeCount - start - len(evidence); status == "AVAILABLE" && remaining > 0 {
		switch language {
		case "en":
			answer += fmt.Sprintf("\n%d more active agent(s). Ask for “more agents” to continue.", remaining)
		case "es":
			answer += fmt.Sprintf("\nHay %d agente(s) activo(s) más. Pide «más agentes» para continuar.", remaining)
		default:
			answer += fmt.Sprintf("\nHá mais %d agente(s) ativo(s) para ver. Peça “mais agentes” para continuar.", remaining)
		}
	}
	return nexAssistantCoreQueryResult{
		Kind: "agents", Scope: nexQueryScope(state.ProjectID), GeneratedAt: state.GeneratedAt,
		Source: "hud_snapshot", Status: status, Reason: reason,
		Answer: strings.TrimSpace(answer), Evidence: evidence,
	}
}
