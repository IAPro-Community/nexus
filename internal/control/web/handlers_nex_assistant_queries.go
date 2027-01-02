package web

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

var errNexAssistantProjectNotFound = errors.New("nex assistant project not found")

type nexAssistantEvidence struct {
	ID         string     `json:"id"`
	Kind       string     `json:"kind"`
	Scope      string     `json:"scope"`
	ObservedAt *time.Time `json:"observed_at,omitempty"`
	Source     string     `json:"source"`
	Status     string     `json:"status,omitempty"`
	Reason     string     `json:"reason,omitempty"`
	Href       string     `json:"href,omitempty"`
}

type nexAssistantCoreQueryResult struct {
	Kind        string                 `json:"query"`
	Scope       string                 `json:"scope"`
	GeneratedAt time.Time              `json:"generated_at"`
	Source      string                 `json:"source"`
	Status      string                 `json:"status"`
	Reason      string                 `json:"reason,omitempty"`
	RangeStart  *time.Time             `json:"range_start,omitempty"`
	RangeEnd    *time.Time             `json:"range_end,omitempty"`
	TimeZone    string                 `json:"time_zone,omitempty"`
	Answer      string                 `json:"answer"`
	Evidence    []nexAssistantEvidence `json:"evidence"`
}

type nexAssistantQueryWindow struct {
	Since           time.Time
	Until           time.Time
	TimeZone        string
	Location        *time.Location
	Label           string
	UsedUTCFallback bool
}

func parseNexAssistantQueryWindow(message, timeZone string, now time.Time) (string, *nexAssistantQueryWindow) {
	normalized := normalizeNexIntent(message)
	windowSuffixes := []struct {
		suffix string
		label  string
	}{
		{suffix: "desde ontem", label: "since_yesterday"},
		{suffix: "since yesterday", label: "since_yesterday"},
		{suffix: "desde ayer", label: "since_yesterday"},
		{suffix: "de ontem", label: "since_yesterday"},
		{suffix: "de ayer", label: "since_yesterday"},
		{suffix: "ontem", label: "since_yesterday"},
		{suffix: "ayer", label: "since_yesterday"},
		{suffix: "yesterday", label: "since_yesterday"},
		// Match the longer phrases first so the article is not left in the query.
		{suffix: "en los ultimos 7 dias", label: "last_7_days"},
		{suffix: "nos ultimos 7 dias", label: "last_7_days"},
		{suffix: "los ultimos 7 dias", label: "last_7_days"},
		{suffix: "ultimos 7 dias", label: "last_7_days"},
		{suffix: "last 7 days", label: "last_7_days"},
	}
	base := normalized
	label := ""
	for _, candidate := range windowSuffixes {
		suffix := candidate.suffix
		if strings.HasSuffix(normalized, " "+suffix) {
			base = strings.TrimSpace(strings.TrimSuffix(normalized, suffix))
			label = candidate.label
			break
		}
	}
	if label == "" {
		return normalized, nil
	}
	zone := strings.TrimSpace(timeZone)
	location, err := time.LoadLocation(zone)
	usedUTCFallback := false
	if zone == "" || err != nil {
		location = time.UTC
		zone = "UTC"
		usedUTCFallback = true
	}
	localNow := now.In(location)
	var since time.Time
	if label == "last_7_days" {
		since = localNow.AddDate(0, 0, -7)
	} else {
		yesterday := localNow.AddDate(0, 0, -1)
		since = time.Date(yesterday.Year(), yesterday.Month(), yesterday.Day(), 0, 0, 0, 0, location)
	}
	return base, &nexAssistantQueryWindow{
		Since: since, Until: now, TimeZone: zone, Location: location,
		Label: label, UsedUTCFallback: usedUTCFallback,
	}
}

func nexAssistantRangeMetadata(window *nexAssistantQueryWindow) (*time.Time, *time.Time, string) {
	if window == nil {
		return nil, nil, ""
	}
	start, end := window.Since, window.Until
	return &start, &end, window.TimeZone
}

func nexAssistantRangeLabel(window *nexAssistantQueryWindow, language string) string {
	if window == nil {
		return ""
	}
	localStart := window.Since.In(window.Location).Format("2006-01-02 15:04 MST")
	localEnd := window.Until.In(window.Location).Format("2006-01-02 15:04 MST")
	switch normalizeNexLanguage(language) {
	case "en":
		return fmt.Sprintf("from %s through %s (%s)", localStart, localEnd, window.TimeZone)
	case "es":
		return fmt.Sprintf("desde %s hasta %s (%s)", localStart, localEnd, window.TimeZone)
	default:
		return fmt.Sprintf("de %s até %s (%s)", localStart, localEnd, window.TimeZone)
	}
}

func rangeReason(window *nexAssistantQueryWindow) string {
	if window != nil && window.UsedUTCFallback {
		return "TIME_ZONE_FELL_BACK_TO_UTC"
	}
	return ""
}

func applyNexAssistantQueryWindow(result nexAssistantCoreQueryResult, window *nexAssistantQueryWindow, language string) nexAssistantCoreQueryResult {
	if window == nil {
		return result
	}
	result.RangeStart, result.RangeEnd, result.TimeZone = nexAssistantRangeMetadata(window)
	if window.UsedUTCFallback {
		switch normalizeNexLanguage(language) {
		case "en":
			result.Answer += "\n\nThe requested time zone was unavailable, so this range uses UTC."
		case "es":
			result.Answer += "\n\nNo se pudo usar la zona horaria solicitada; el período se calculó en UTC."
		default:
			result.Answer += "\n\nNão consegui usar o fuso informado; calculei o período em UTC."
		}
		result.Status = "PARTIAL"
		if result.Reason == "" {
			result.Reason = rangeReason(window)
		}
	}
	return result
}

func limitNexAssistantSnapshotRange(result nexAssistantCoreQueryResult, window *nexAssistantQueryWindow, language string) nexAssistantCoreQueryResult {
	if window == nil {
		return result
	}
	result.Status = "UNAVAILABLE"
	result.Reason = "CURRENT_SNAPSHOT_ONLY"
	result.RangeStart, result.RangeEnd, result.TimeZone = nexAssistantRangeMetadata(window)
	result.Evidence = []nexAssistantEvidence{}
	switch normalizeNexLanguage(language) {
	case "en":
		result.Answer = "This source reports only the current snapshot and cannot confirm which records existed during the requested period. " + nexAssistantRangeLabel(window, language) + "."
	case "es":
		result.Answer = "Esta fuente solo informa la instantánea actual y no puede confirmar qué registros existían durante el período solicitado. " + nexAssistantRangeLabel(window, language) + "."
	default:
		result.Answer = "Esta fonte informa apenas o snapshot atual e não confirma quais registros existiam no período solicitado. " + nexAssistantRangeLabel(window, language) + "."
	}
	return result
}

func normalizeNexAssistantQueryPrompt(message string) string {
	normalized := strings.TrimSpace(strings.TrimPrefix(normalizeNexIntent(message), "¿"))
	prefixes := []string{
		"nex", "e agora", "poderia me dizer", "voce consegue me dizer", "consegue me dizer", "pode me dizer", "quero saber",
		"could you tell me", "can you tell me", "i want to know", "right now",
		"me puedes decir", "puedes decirme", "quiero saber", "y ahora",
		"por favor me mostre", "por favor mostre", "por favor mostrar", "pode me mostrar", "pode mostrar",
		"me mostre", "me mostra", "me diga", "me fala", "fale", "quero ver", "mostre", "mostra", "mostrar", "liste", "listar", "lista",
		"please show me", "could you show me", "can you show me", "could you list", "can you list", "please list", "show me", "list", "show",
		"por favor muestrame", "puedes mostrarme", "puedes mostrar", "muestrame", "muestra", "mostrarme", "dime",
	}
	for range 3 {
		stripped := false
		for _, prefix := range prefixes {
			if strings.HasPrefix(normalized, prefix+" ") {
				normalized = strings.TrimSpace(strings.TrimPrefix(normalized, prefix))
				stripped = true
				break
			}
		}
		if !stripped {
			break
		}
	}
	for _, suffix := range []string{" por favor", " para mim", " pra mim", " please", " for me", " porfa"} {
		normalized = strings.TrimSpace(strings.TrimSuffix(normalized, suffix))
	}
	return normalized
}

func nexAssistantCoreQueryKind(message string) (string, bool) {
	switch normalizeNexAssistantQueryPrompt(message) {
	case "como continuar", "como retomo o trabalho", "onde paramos", "de onde continuo", "por onde recomeco", "resumo da manha",
		"where were we", "where did we leave off", "how do i resume work", "morning summary",
		"donde nos quedamos", "como retomo el trabajo", "por donde sigo", "resumen de la mañana",
		"how can i pick up where i left off", "como puedo continuar donde me quede", "onde parei", "onde eu parei", "retomar projeto", "retomar o projeto", "como posso continuar de onde parei", "where did i leave off", "resume project", "donde me quede", "retomar el proyecto":
		return "resume", true
	case "historico de decisoes", "decisoes", "decisoes tomadas", "decision history", "decisions", nexSpanishDecisionHistory, nexSpanishDecisions:
		return "decisions", true
	case "historico de missoes", "missoes", "mission history", "missions", "historial de misiones", "misiones":
		return "missions", true
	case "historico de alertas", "alertas", "alert history", "alerts", "historial de alertas de capacidad":
		return "alerts", true
	case "minhas sessoes", "minhas sessoes ativas", "sessoes", "sessoes ativas", "sessoes do projeto", "sessoes em execucao",
		"sessoes rodando", "listar minhas sessoes", "listar sessoes", "mostrar minhas sessoes", "mostrar sessoes",
		"quais sao minhas sessoes", "quais sao as sessoes", "quais sessoes estao ativas", "quais sessoes tenho",
		"my sessions", "my active sessions", "active sessions", "sessions", "what sessions are active", "show my sessions", "list sessions", "show active sessions",
		"mis sesiones", "mis sesiones activas", "sesiones activas", "que sesiones estan activas", "las sesiones activas", "mostrar sesiones", "listar sesiones":
		return "sessions", true
	case "quanto gastei", "quanto foi gasto", "quanto custa", "custos", "meus custos", "custo", "custo do projeto",
		"gastos", "meus gastos", "gasto total", "resumo de custos", "resumo de gastos",
		"how much did i spend", "what did i spend", "how much is spent", "how much did this project cost",
		"my costs", "my spend", "project costs", "costs", "cost summary", "spend summary",
		"cuanto gaste", "cuanto costo", "cuanto cuestan", "costos", "mis costos", "mis gastos", "resumen de costos", "resumen de gastos":
		return "costs", true
	case "o que mudou neste projeto", "o que aconteceu", "what happened", "que paso", "ultimas mudancas", "o que mudou", "o que mudou recentemente", "atividade recente", "atividades recentes",
		"historico recente", "mudancas", "mudancas recentes", "ultimas atividades", "as ultimas mudancas",
		"recent changes", "show recent changes", "what changed", "what changed recently", "recent activity", "recent history", "changes",
		"ultimos cambios", "los ultimos cambios", "que cambio", "que cambio recientemente", "actividad reciente", "historial reciente", "mostrar cambios", "cambios":
		return "changes", true
	case "agents", "como estao meus agentes", "how are my agents", "como estan mis agentes", "resumo dos agentes ativos", "agentes", "agentes ativos", "como estao os agentes", "meus agentes", "meus agentes ativos",
		"quais agentes estao ativos", "listar agentes", "active agents summary", "summary of active agents", "active agents", "my agents", "list agents", "show active agents",
		"resumen de agentes activos", "agentes activos", "como estan los agentes", "mis agentes", "listar agentes activos":
		return "agents", true
	case "quanto ainda posso usar", "quanto resta da minha cota", "how much quota is left", "how much quota do i have left", "cuanta cuota me queda",
		"como estao minhas cotas", "como estao as cotas", "cotas", "as cotas", "minhas cotas", "resumo de cotas", "status das cotas",
		"what are my quotas", "how are my quotas", "how are my quotas looking", "quota status", "my quotas", "quotas", "quota", "cual es mi cuota", "como estan mis cuotas", "resumen de cuotas", "mis cuotas", "cuotas", "cuota":
		return "quotas", true
	case "o que resta", "o que ainda resta", "o que falta", "o que falta fazer", "o que ainda falta fazer", "o que ficou para tras", "o que esta me bloqueando", "quem precisa de mim", "tem alguma pendencia", "o que depende de mim",
		"what is left", "what's left", "what remains", "what's still pending", "what is blocking me", "who needs me", "what do i still need to do",
		"que falta", "que falta por hacer", "que queda pendiente", "que me bloquea", "quien me necesita", "que queda por hacer",
		"quais agentes precisam de mim", "which agents need me", "que agentes me necesitan", "o que precisa da minha atencao", "precisa de atencao", "o que precisa de atencao", "pendencias", "o que ficou pendente", "o que esta pendente",
		"decisoes pendentes", "alertas ativos", "alertas atuais", "missoes aguardando minha decisao",
		"what needs my attention", "needs attention", "pending work", "what is pending", "pending decisions", "active alerts", "current alerts",
		"que necesita mi atencion", "que requiere mi atencion", "que esta pendiente", nexSpanishDecisions + " pendientes", "alertas activos", "alertas actuales":
		return "attention", true
	default:
		if _, explicit := nexAgentPageNumber(message); explicit {
			return "agents", true
		}
		return "", false
	}
}

func nexAgentIsActive(status string) bool {
	return strings.EqualFold(status, "WORKING") || strings.EqualFold(status, "RUNNING")
}

func formatNexQuotaQuery(state nexus.HUDState, language string) nexAssistantCoreQueryResult {
	language = normalizeNexLanguage(language)
	if len(state.Providers) == 0 {
		answer := "Nenhuma conta de provedor está conectada neste snapshot."
		switch language {
		case "en":
			answer = "No provider accounts are connected in this snapshot."
		case "es":
			answer = "No hay cuentas de proveedores conectadas en esta instantánea."
		}
		status, reason := "NO_RECORDS", "NO_PROVIDER_ACCOUNTS"
		if strings.EqualFold(state.System.Capacity, "UNAVAILABLE") || strings.EqualFold(state.System.Resources, "UNAVAILABLE") || strings.EqualFold(state.System.Resources, "SNAPSHOT_UNAVAILABLE") {
			status, reason = "UNAVAILABLE", "QUOTA_SNAPSHOT_UNAVAILABLE"
			switch language {
			case "en":
				answer = "Provider quota data is unavailable right now, so I cannot confirm whether any accounts are connected."
			case "es":
				answer = "Los datos de cuotas de proveedores no están disponibles; no puedo confirmar si hay cuentas conectadas."
			default:
				answer = "Os dados de cotas dos provedores estão indisponíveis agora; não consigo confirmar se há contas conectadas."
			}
		}
		return nexAssistantCoreQueryResult{
			Kind: "quotas", Scope: "all_provider_accounts", GeneratedAt: state.GeneratedAt,
			Source: "hud_snapshot", Status: status, Reason: reason,
			Answer: answer, Evidence: []nexAssistantEvidence{},
		}
	}
	limited, low := 0, 0
	evidence := make([]nexAssistantEvidence, 0, min(5, len(state.Providers)))
	var answer string
	switch language {
	case "en":
		answer = fmt.Sprintf("Quota snapshot for %d provider account(s). The highlighted limiting window is the account window that defines the available capacity.", len(state.Providers))
	case "es":
		answer = fmt.Sprintf("Instantánea de cuotas para %d cuenta(s) de proveedor. La ventana limitante destacada es la que define la capacidad disponible de la cuenta.", len(state.Providers))
	default:
		answer = fmt.Sprintf("Snapshot de cotas para %d conta(s) de provedor. A janela limitante destacada é a que define a capacidade disponível da conta.", len(state.Providers))
	}
	for index, provider := range state.Providers {
		if provider.RateLimited || strings.EqualFold(provider.Availability, "RATE_LIMITED") || strings.EqualFold(provider.Availability, "UNAVAILABLE") {
			limited++
		}
		window := provider.LimitingWindow
		name := provider.DisplayName
		if name == "" {
			name = provider.Provider
		}
		if provider.Profile != "" {
			name += ":" + provider.Profile
		}
		status := provider.Availability
		if status == "" {
			status = provider.CapacityState
		}
		if status == "" {
			status = provider.Health
		}
		if status == "" {
			status = "UNKNOWN"
		}
		reasonParts := make([]string, 0, 3)
		if window != nil {
			windowName := window.Label
			if windowName == "" {
				windowName = window.Kind
			}
			if windowName != "" {
				prefix := "janela limitante "
				switch language {
				case "en":
					prefix = "limiting window "
				case "es":
					prefix = "ventana limitante "
				}
				reasonParts = append(reasonParts, prefix+windowName)
			}
			if window.RemainingPercent != nil {
				remaining := *window.RemainingPercent
				if remaining < quota.NearLimitPercent {
					low++
				}
				suffix := " restante"
				if language == "en" {
					suffix = " remaining"
				}
				reasonParts = append(reasonParts, fmt.Sprintf("%.0f%%%s", remaining, suffix))
			}
			if window.ResetAt != nil {
				prefix := "reinicia em "
				switch language {
				case "en":
					prefix = "resets "
				case "es":
					prefix = "se restablece "
				}
				reasonParts = append(reasonParts, prefix+window.ResetAt.UTC().Format(time.RFC3339))
			} else if window.ResetDescription != "" {
				reasonParts = append(reasonParts, window.ResetDescription)
			}
		} else {
			note := "nenhuma janela limitante destacada no registro"
			switch language {
			case "en":
				note = "no highlighted limiting window reported"
			case "es":
				note = "sin ventana limitante destacada en el registro"
			}
			reasonParts = append(reasonParts, note)
		}
		if provider.Freshness != "" {
			prefix := "atualização "
			switch language {
			case "en":
				prefix = "freshness "
			case "es":
				prefix = "vigencia "
			}
			reasonParts = append(reasonParts, prefix+provider.Freshness)
		}
		if index < 5 {
			source := provider.Source
			if source == "" {
				source = "hud_snapshot"
			}
			var observedAt *time.Time
			if provider.LastUpdated != nil {
				observedAt = nexEvidenceTime(*provider.LastUpdated)
			}
			entry := nexAssistantEvidence{
				ID:   boundedNexEvidenceValue(provider.Provider+":"+provider.Profile, 128),
				Kind: "provider_quota", Scope: "provider_account:" + boundedNexEvidenceValue(provider.Provider+":"+provider.Profile, 128),
				ObservedAt: observedAt, Source: boundedNexEvidenceValue(source, 80),
				Status: boundedNexEvidenceValue(status, 64), Reason: boundedNexEvidenceValue(strings.Join(reasonParts, "; "), 180),
				Href: nexProjectSourceHref(state.ProjectID, "resources"),
			}
			evidence = append(evidence, entry)
			answer += "\n" + nexEvidenceLine(language, entry, name)
		}
	}
	if limited > 0 || low > 0 {
		var suffix string
		switch language {
		case "en":
			suffix = fmt.Sprintf("\n%d account(s) are limited or unavailable; %d have less than %d%% remaining in the highlighted window.", limited, low, quota.NearLimitPercent)
		case "es":
			suffix = fmt.Sprintf("\n%d cuenta(s) están limitadas o no disponibles; %d tienen menos del %d%% en la ventana destacada.", limited, low, quota.NearLimitPercent)
		default:
			suffix = fmt.Sprintf("\n%d conta(s) estão limitadas ou indisponíveis; %d têm menos de %d%% na janela destacada.", limited, low, quota.NearLimitPercent)
		}
		answer += suffix
	}
	if len(state.Providers) > len(evidence) {
		switch language {
		case "en":
			answer += fmt.Sprintf("\n%d account(s) omitted from the evidence sample.", len(state.Providers)-len(evidence))
		case "es":
			answer += fmt.Sprintf("\n%d cuenta(s) quedan fuera de la muestra de evidencias.", len(state.Providers)-len(evidence))
		default:
			answer += fmt.Sprintf("\n%d conta(s) ficaram fora da amostra de evidências.", len(state.Providers)-len(evidence))
		}
	}
	status, reason := "AVAILABLE", ""
	if strings.EqualFold(state.System.Capacity, "UNAVAILABLE") || strings.EqualFold(state.System.Resources, "UNAVAILABLE") || strings.EqualFold(state.System.Resources, "SNAPSHOT_UNAVAILABLE") {
		status, reason = "PARTIAL", "QUOTA_SNAPSHOT_UNAVAILABLE"
	}
	return nexAssistantCoreQueryResult{
		Kind: "quotas", Scope: "all_provider_accounts", GeneratedAt: state.GeneratedAt,
		Source: "hud_snapshot", Status: status, Reason: reason, Answer: strings.TrimSpace(answer), Evidence: evidence,
	}
}

func nexLocalDataUnavailableReply(language string) string {
	switch normalizeNexLanguage(language) {
	case "en":
		return "I could not read the local Nexus records for this query."
	case "es":
		return "No pude leer los registros locales de Nexus para esta consulta."
	default:
		return "Não consegui ler os registros locais do Nexus para esta consulta."
	}
}

func nexProjectSourceHref(projectID, surface string) string {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return ""
	}
	switch surface {
	case "agents", "resources", "overview":
		return "/p/" + url.PathEscape(projectID) + "/" + surface
	default:
		return ""
	}
}

func nexQueryScope(projectID string) string {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" {
		return "all_projects"
	}
	return "project:" + boundedNexEvidenceValue(projectID, 128)
}

func nexEvidenceTime(value time.Time) *time.Time {
	if value.IsZero() {
		return nil
	}
	utc := value.UTC()
	return &utc
}

func boundedNexEvidenceValue(value string, limit int) string {
	value = strings.Join(strings.Fields(security.Redact(value)), " ")
	if limit > 0 && len(value) > limit {
		value = strings.ToValidUTF8(value[:limit], "") + "…"
	}
	return value
}

func safeNexEvidenceText(value string, limit int) string {
	value = boundedNexEvidenceValue(value, limit)
	return strings.NewReplacer(
		"\\", "\\\\", "`", "\\`", "*", "\\*", "_", "\\_",
		"[", "\\[", "]", "\\]", "(", "\\(", ")", "\\)",
		"<", "&lt;", ">", "&gt;", "|", "\\|",
	).Replace(value)
}

func nexEvidenceCode(value string, limit int) string {
	value = strings.ReplaceAll(boundedNexEvidenceValue(value, limit), "`", "'")
	return "`" + value + "`"
}

func nexEvidenceLine(language string, evidence nexAssistantEvidence, title string) string {
	when := "horário não registrado"
	switch language {
	case "en":
		when = "time not recorded"
	case "es":
		when = "hora no registrada"
	}
	if evidence.ObservedAt != nil {
		when = evidence.ObservedAt.UTC().Format(time.RFC3339)
	}
	id := nexEvidenceCode(evidence.ID, 96)
	status := nexEvidenceCode(evidence.Status, 64)
	source := nexEvidenceCode(evidence.Source, 80)
	title = safeNexEvidenceText(title, 180)
	line := "- **" + title + "** — "
	switch language {
	case "en":
		line += fmt.Sprintf("status %s; observed %s; source %s; ID %s", status, when, source, id)
	case "es":
		line += fmt.Sprintf("estado %s; observado %s; fuente %s; ID %s", status, when, source, id)
	default:
		line += fmt.Sprintf("estado %s; observado em %s; fonte %s; ID %s", status, when, source, id)
	}
	if evidence.Reason != "" && evidence.Kind != "activity_event" {
		reason := safeNexEvidenceText(evidence.Reason, 180)
		switch language {
		case "en":
			line += "; recorded reason: " + reason
		case "es":
			line += "; motivo registrado: " + reason
		default:
			line += "; motivo registrado: " + reason
		}
	}
	if evidence.Href != "" {
		switch language {
		case "en":
			line += " — [Open in Nexus](" + evidence.Href + ")"
		case "es":
			line += " — [Abrir en Nexus](" + evidence.Href + ")"
		default:
			line += " — [Abrir no Nexus](" + evidence.Href + ")"
		}
	}
	return line
}

func formatNexSessionsQuery(state nexus.HUDState, sessions []registry.RuntimeSession, language string, window *nexAssistantQueryWindow) nexAssistantCoreQueryResult {
	language = normalizeNexLanguage(language)
	if window != nil {
		var answer string
		switch language {
		case "en":
			answer = "The runtime registry shows current state, not session history by date range. I can report which sessions are registered now, but cannot confirm which were active during the requested period."
		case "es":
			answer = "El registro de runtime muestra el estado actual, no un historial de sesiones por período. Puedo informar qué sesiones aparecen ahora, pero no confirmar cuáles estaban activas durante el período solicitado."
		default:
			answer = "O registro de runtime mostra o estado atual, não um histórico de sessões por período. Posso informar quais constam agora, mas não confirmar quais estavam ativas no período solicitado."
		}
		return nexAssistantCoreQueryResult{
			Kind: "sessions", Scope: nexQueryScope(state.ProjectID), GeneratedAt: time.Now().UTC(),
			Source: "runtime_registry", Status: "UNAVAILABLE", Reason: "CURRENT_RUNTIME_STATE_ONLY",
			Answer: answer, Evidence: []nexAssistantEvidence{},
		}
	}
	visible := make([]registry.RuntimeSession, 0, len(sessions))
	for _, session := range sessions {
		if session.IsProviderScoped() {
			continue
		}
		if state.ProjectID != "" && session.ProjectID != state.ProjectID {
			continue
		}
		visible = append(visible, session)
	}
	sort.SliceStable(visible, func(i, j int) bool {
		return visible[i].UpdatedAt.After(visible[j].UpdatedAt)
	})
	active, waiting, approval, failed, noSignal := 0, 0, 0, 0, 0
	for _, session := range visible {
		if session.IsActive() {
			active++
		}
		needsYou := session.NeedsYou()
		switch session.State {
		case registry.StateWaiting:
			if needsYou {
				waiting++
			}
		case registry.StateApproval:
			if needsYou {
				approval++
			}
		case registry.StateFailed:
			failed++
		case registry.StateStale:
			noSignal++
		}
	}
	if len(visible) == 0 {
		answer := "Não há sessões registradas no escopo consultado. Isso não prova que nunca houve atividade; só informa o conteúdo atual do registro local."
		switch language {
		case "en":
			answer = "There are no sessions registered in this scope. This does not prove there was never activity; it only describes the current local registry."
		case "es":
			answer = "No hay sesiones registradas en el alcance consultado. Esto no demuestra que nunca hubo actividad; solo describe el registro local actual."
		}
		return nexAssistantCoreQueryResult{
			Kind: "sessions", Scope: nexQueryScope(state.ProjectID), GeneratedAt: time.Now().UTC(),
			Source: "runtime_registry", Status: "NO_RECORDS", Reason: "NO_VISIBLE_RUNTIME_RECORDS",
			Answer: answer, Evidence: []nexAssistantEvidence{},
		}
	}
	var answer string
	switch language {
	case "en":
		answer = fmt.Sprintf("The current runtime registry has %d visible session(s): %d active, %d waiting for input, %d awaiting approval, %d explicitly failed, and %d marked stale (no current signal). Inactivity alone is not treated as failure.", len(visible), active, waiting, approval, failed, noSignal)
	case "es":
		answer = fmt.Sprintf("El registro actual contiene %d sesión(es) visibles: %d activas, %d esperando entrada, %d esperando aprobación, %d con fallo explícito y %d marcadas como obsoletas (sin señal actual). La inactividad por sí sola no se considera fallo.", len(visible), active, waiting, approval, failed, noSignal)
	default:
		answer = fmt.Sprintf("O registro atual tem %d sessão(ões) visíveis: %d ativas, %d aguardando entrada, %d aguardando aprovação, %d com falha explícita e %d marcadas como sem sinal atual (STALE). Inatividade, por si só, não é tratada como falha.", len(visible), active, waiting, approval, failed, noSignal)
	}
	limit := min(5, len(visible))
	evidence := make([]nexAssistantEvidence, 0, limit)
	answer += "\n\n"
	for _, session := range visible[:limit] {
		name := session.Title
		if strings.TrimSpace(name) == "" {
			name = session.ProviderID + ":" + session.ProfileID
		}
		reason := string(session.LastFault)
		if session.AttentionReason != "" {
			reason = session.AttentionReason
		}
		entry := nexAssistantEvidence{
			ID: boundedNexEvidenceValue(session.RuntimeID, 128), Kind: "runtime_session", Scope: nexQueryScope(session.ProjectID),
			ObservedAt: nexEvidenceTime(session.UpdatedAt), Source: "runtime_registry",
			Status: boundedNexEvidenceValue(string(session.State), 64), Reason: boundedNexEvidenceValue(reason, 180),
			Href: nexProjectSourceHref(session.ProjectID, "agents"),
		}
		evidence = append(evidence, entry)
		answer += nexEvidenceLine(language, entry, name) + "\n"
	}
	if len(visible) > limit {
		switch language {
		case "en":
			answer += fmt.Sprintf("Showing the %d most recently updated sessions.", limit)
		case "es":
			answer += fmt.Sprintf("Se muestran las %d sesiones actualizadas más recientemente.", limit)
		default:
			answer += fmt.Sprintf("Mostrando as %d sessões atualizadas mais recentemente.", limit)
		}
	}
	return nexAssistantCoreQueryResult{
		Kind: "sessions", Scope: nexQueryScope(state.ProjectID), GeneratedAt: time.Now().UTC(),
		Source: "runtime_registry", Status: "AVAILABLE", Answer: strings.TrimSpace(answer), Evidence: evidence,
	}
}

func formatNexCostsQuery(
	totals store.CostAnalyticsTotals,
	observations []store.CostObservation,
	projectID string,
	language string,
	window *nexAssistantQueryWindow,
) nexAssistantCoreQueryResult {
	language = normalizeNexLanguage(language)
	if totals.ObservationCount == 0 {
		answer := "O ledger local não contém observações de custo para este escopo; não consigo confirmar um gasto."
		switch language {
		case "en":
			answer = "The local ledger has no cost observations for this scope, so I cannot confirm any spend."
		case "es":
			answer = "El ledger local no contiene observaciones de costo para este alcance; no puedo confirmar un gasto."
		}
		if window != nil {
			switch language {
			case "en":
				answer = "The local ledger has no cost observations in this time range, so I cannot confirm spend for it. " + nexAssistantRangeLabel(window, language) + "."
			case "es":
				answer = "El ledger local no tiene observaciones de costo en este período, así que no puedo confirmar el gasto. " + nexAssistantRangeLabel(window, language) + "."
			default:
				answer = "O ledger local não tem observações de custo neste período; não consigo confirmar o gasto. " + nexAssistantRangeLabel(window, language) + "."
			}
		}
		return nexAssistantCoreQueryResult{
			Kind: "costs", Scope: nexQueryScope(projectID), GeneratedAt: time.Now().UTC(),
			Source: "cost_observations", Status: "NO_RECORDS", Reason: "NO_COST_OBSERVATIONS",
			Answer: answer, Evidence: []nexAssistantEvidence{},
		}
	}
	reported := formatNexUSD(totals.ProviderReportedMicroUSD)
	equivalent := formatNexUSD(totals.APIEquivalentMicroUSD)
	inferred := formatNexUSD(totals.InferredMicroUSD)
	var answer string
	switch language {
	case "en":
		answer = fmt.Sprintf("Across the cost observations retained in this scope (%d records): provider-reported values %s (%d records); API-equivalent estimates %s (%d records); inferred values %s (%d records); %d records have unknown cost. Estimates and inferred values are not provider invoices.", totals.ObservationCount, reported, totals.ReportedCostObservations, equivalent, totals.EquivalentCostObservations, inferred, totals.InferredCostObservations, totals.UnknownCostObservations)
	case "es":
		answer = fmt.Sprintf("En las observaciones de costo conservadas para este alcance (%d registros): valores informados por proveedores %s (%d registros); equivalentes de API estimados %s (%d registros); valores inferidos %s (%d registros); %d registros tienen costo desconocido. Las estimaciones e inferencias no son facturas del proveedor.", totals.ObservationCount, reported, totals.ReportedCostObservations, equivalent, totals.EquivalentCostObservations, inferred, totals.InferredCostObservations, totals.UnknownCostObservations)
	default:
		answer = fmt.Sprintf("No histórico de observações de custo retidas neste escopo (%d registros): valores reportados por provedores %s (%d registros); equivalentes de API estimados %s (%d registros); valores inferidos %s (%d registros); %d registros têm custo desconhecido. Estimativas e valores inferidos não são faturas do provedor.", totals.ObservationCount, reported, totals.ReportedCostObservations, equivalent, totals.EquivalentCostObservations, inferred, totals.InferredCostObservations, totals.UnknownCostObservations)
	}
	if window != nil {
		period := nexAssistantRangeLabel(window, language)
		switch language {
		case "en":
			answer = "Period " + period + ". " + answer
		case "es":
			answer = "Período " + period + ". " + answer
		default:
			answer = "Período " + period + ". " + answer
		}
	}
	evidence := make([]nexAssistantEvidence, 0, min(3, len(observations)))
	answer += "\n\n"
	for _, observation := range observations[:min(3, len(observations))] {
		label := observation.Provider
		if observation.Model != "" {
			label += " · " + observation.Model
		}
		scopeProjectID := observation.ProjectID
		if scopeProjectID == "" {
			scopeProjectID = projectID
		}
		entry := nexAssistantEvidence{
			ID: boundedNexEvidenceValue(observation.ID, 128), Kind: "cost_observation", Scope: nexQueryScope(scopeProjectID),
			ObservedAt: nexEvidenceTime(observation.ObservedAt), Source: boundedNexEvidenceValue(observation.Source, 80),
			Status: boundedNexEvidenceValue(observation.Status, 64), Reason: boundedNexEvidenceValue(observation.CostKind, 64),
			Href: nexProjectSourceHref(scopeProjectID, "resources"),
		}
		evidence = append(evidence, entry)
		answer += nexEvidenceLine(language, entry, label) + "\n"
	}
	if len(observations) == 0 {
		switch language {
		case "en":
			answer += "No individual observation was returned for source inspection."
		case "es":
			answer += "No hay registros para consultar la fuente de cada observación."
		default:
			answer += "Nenhuma observação individual foi retornada para inspecionar a origem."
		}
	}
	status := "AVAILABLE"
	reason := ""
	if totals.UnknownCostObservations > 0 {
		status = "PARTIAL"
		reason = "UNKNOWN_COST_OBSERVATIONS"
	}
	return nexAssistantCoreQueryResult{
		Kind: "costs", Scope: nexQueryScope(projectID), GeneratedAt: time.Now().UTC(),
		Source: "cost_observations", Status: status, Reason: reason, Answer: strings.TrimSpace(answer), Evidence: evidence,
	}
}

func formatNexUSD(microUSD int64) string {
	whole := microUSD / 1_000_000
	fraction := microUSD % 1_000_000
	if fraction < 0 {
		fraction = -fraction
	}
	return fmt.Sprintf("USD $%d.%06d", whole, fraction)
}

func formatNexChangesQuery(events []store.EventMetadata, projectID, language string, window *nexAssistantQueryWindow) nexAssistantCoreQueryResult {
	language = normalizeNexLanguage(language)
	if len(events) == 0 {
		answer := "Não há eventos no histórico local para este escopo. Isso não confirma que não houve atividade; a consulta só pode relatar eventos que foram registrados."
		switch language {
		case "en":
			answer = "There are no events in the local history for this scope. This does not confirm there was no activity; this query can only report recorded events."
		case "es":
			answer = "No hay eventos en el historial local para este alcance. Esto no confirma que no hubo actividad; la consulta solo puede informar eventos registrados."
		}
		if window != nil {
			switch language {
			case "en":
				answer = "No recorded events were found in the local history for this time range. This does not confirm there was no activity. " + nexAssistantRangeLabel(window, language) + "."
			case "es":
				answer = "No se encontraron eventos registrados en el historial local para este período. Esto no confirma que no hubo actividad. " + nexAssistantRangeLabel(window, language) + "."
			default:
				answer = "Não encontrei eventos registrados no histórico local neste período. Isso não confirma que não houve atividade. " + nexAssistantRangeLabel(window, language) + "."
			}
		}
		return nexAssistantCoreQueryResult{
			Kind: "changes", Scope: nexQueryScope(projectID), GeneratedAt: time.Now().UTC(),
			Source: "events_metadata", Status: "NO_RECORDS", Reason: "NO_RECORDED_EVENTS",
			Answer: answer, Evidence: []nexAssistantEvidence{},
		}
	}
	evidence := make([]nexAssistantEvidence, 0, len(events))
	answer := "Mudanças recentes registradas:\n\n"
	switch language {
	case "en":
		answer = "Recent recorded changes:\n\n"
	case "es":
		answer = "Cambios recientes registrados:\n\n"
	}
	for _, event := range events {
		source := event.Source
		if strings.TrimSpace(source) == "" {
			source = "events_metadata"
		}
		target := "overview"
		if event.AgentID != "" {
			target = "agents"
		}
		scopeProjectID := event.ProjectID
		if scopeProjectID == "" {
			scopeProjectID = projectID
		}
		entry := nexAssistantEvidence{
			ID: boundedNexEvidenceValue(event.ID, 128), Kind: "activity_event", Scope: nexQueryScope(scopeProjectID),
			ObservedAt: nexEvidenceTime(event.Timestamp), Source: boundedNexEvidenceValue(source, 80),
			Status: boundedNexEvidenceValue(event.Kind, 64), Reason: boundedNexEvidenceValue(event.Summary, 180),
			Href: nexProjectSourceHref(scopeProjectID, target),
		}
		evidence = append(evidence, entry)
		title := event.Kind
		if event.Summary != "" {
			title = event.Summary
		}
		answer += nexEvidenceLine(language, entry, title) + "\n"
	}
	switch language {
	case "en":
		answer += "This is the newest recorded sample, not a guarantee of complete historical coverage."
	case "es":
		answer += "Esta es la muestra registrada más reciente, no una garantía de cobertura histórica completa."
	default:
		answer += "Esta é a amostra registrada mais recente, não uma garantia de cobertura histórica completa."
	}
	if window != nil {
		period := nexAssistantRangeLabel(window, language)
		switch language {
		case "en":
			answer = strings.Replace(answer, "Recent recorded changes:", "Recent recorded changes "+period+":", 1)
		case "es":
			answer = strings.Replace(answer, "Cambios recientes registrados:", "Cambios recientes registrados "+period+":", 1)
		default:
			answer = strings.Replace(answer, "Mudanças recentes registradas:", "Mudanças recentes registradas "+period+":", 1)
		}
	}
	return nexAssistantCoreQueryResult{
		Kind: "changes", Scope: nexQueryScope(projectID), GeneratedAt: time.Now().UTC(),
		Source: "events_metadata", Status: "PARTIAL", Reason: "RETENTION_COVERAGE_NOT_CERTIFIED",
		Answer: strings.TrimSpace(answer), Evidence: evidence,
	}
}

type nexAssistantAttentionItem struct {
	evidence nexAssistantEvidence
	title    string
}

func formatNexAttentionQuery(state nexus.HUDState, language string) nexAssistantCoreQueryResult {
	language = normalizeNexLanguage(language)
	now := time.Now().UTC()
	items := make([]nexAssistantAttentionItem, 0, len(state.Missions)+len(state.Alerts)+len(state.RuntimeAttention))
	decisionCount, alertCount, runtimeCount := 0, 0, 0

	for _, mission := range state.Missions {
		if !mission.NeedsUser {
			continue
		}
		decisionCount++
		title := strings.TrimSpace(mission.CurrentTaskTitle)
		if title == "" {
			title = "Missão " + shortNexIdentifier(mission.RunID)
		}
		items = append(items, nexAssistantAttentionItem{
			title: title,
			evidence: nexAssistantEvidence{
				ID: boundedNexEvidenceValue(mission.RunID, 128), Kind: "mission_decision",
				Scope: nexQueryScope(mission.ProjectID), ObservedAt: nexEvidenceTime(mission.UpdatedAt),
				Source: "hud_snapshot", Status: boundedNexEvidenceValue(mission.State, 64),
				Reason: boundedNexEvidenceValue(mission.InterventionReason, 180),
				Href:   nexProjectSourceHref(mission.ProjectID, "overview"),
			},
		})
	}

	for _, attention := range state.RuntimeAttention {
		runtimeCount++
		title := attention.Reason
		if title == "" {
			title = attention.Provider
		}
		if title == "" {
			switch language {
			case "en":
				title = "Session waiting for a response"
			case "es":
				title = "Sesión esperando una respuesta"
			default:
				title = "Sessão aguardando resposta"
			}
		}
		items = append(items, nexAssistantAttentionItem{
			title: title,
			evidence: nexAssistantEvidence{
				ID: boundedNexEvidenceValue(attention.RuntimeID, 128), Kind: "runtime_attention",
				Scope: nexQueryScope(attention.ProjectID), ObservedAt: nexEvidenceTime(attention.UpdatedAt),
				Source: "runtime_registry", Status: boundedNexEvidenceValue(attention.PromptKind, 64),
				Reason: boundedNexEvidenceValue(attention.Reason, 180),
				Href:   nexProjectSourceHref(attention.ProjectID, "agents"),
			},
		})
	}

	for _, alert := range state.Alerts {
		if alert.Acked || (alert.SnoozedUntil != nil && alert.SnoozedUntil.After(now)) {
			continue
		}
		alertCount++
		title := strings.TrimSpace(alert.Category)
		if alert.Provider != "" {
			title += " · " + alert.Provider
		}
		if alert.Profile != "" {
			title += ":" + alert.Profile
		}
		items = append(items, nexAssistantAttentionItem{
			title: title,
			evidence: nexAssistantEvidence{
				ID: boundedNexEvidenceValue(alert.Fingerprint, 128), Kind: "operational_alert",
				Scope: nexQueryScope(state.ProjectID), ObservedAt: nexEvidenceTime(alert.LastObservedAt),
				Source: "hud_snapshot", Status: boundedNexEvidenceValue(alert.Severity, 64),
				Reason: boundedNexEvidenceValue(alert.Reason, 180),
				Href:   nexProjectSourceHref(state.ProjectID, "resources"),
			},
		})
	}

	sort.SliceStable(items, func(i, j int) bool {
		left, right := items[i].evidence.ObservedAt, items[j].evidence.ObservedAt
		if left == nil {
			return false
		}
		if right == nil {
			return true
		}
		return left.After(*right)
	})

	missionsUnavailable := strings.EqualFold(state.System.Missions, "UNAVAILABLE")
	alertsUnavailable := strings.EqualFold(state.System.Capacity, "UNAVAILABLE") ||
		strings.EqualFold(state.System.Resources, "UNAVAILABLE") ||
		strings.EqualFold(state.System.Resources, "SNAPSHOT_UNAVAILABLE")
	status, reason := "AVAILABLE", ""
	if missionsUnavailable || alertsUnavailable {
		status, reason = "PARTIAL", "HUD_COMPONENT_UNAVAILABLE"
	} else if len(items) == 0 {
		status, reason = "NO_RECORDS", "NO_ACTIVE_ATTENTION_ITEMS"
	}

	snapshotAt := state.GeneratedAt
	if snapshotAt.IsZero() {
		snapshotAt = now
	}
	var summary string
	switch language {
	case "en":
		summary = fmt.Sprintf("In the latest Nexus snapshot: %d pending mission decision(s), %d session(s) waiting for input or approval, and %d active alert(s).", decisionCount, runtimeCount, alertCount)
	case "es":
		summary = fmt.Sprintf("En la instantánea más reciente de Nexus: %d decisión(es) de misión pendientes, %d sesión(es) esperando entrada o aprobación y %d alerta(s) activa(s).", decisionCount, runtimeCount, alertCount)
	default:
		summary = fmt.Sprintf("No snapshot mais recente do Nexus: %d decisão(ões) de missão pendente(s), %d sessão(ões) aguardando entrada ou aprovação e %d alerta(s) ativo(s).", decisionCount, runtimeCount, alertCount)
	}
	if missionsUnavailable || alertsUnavailable {
		switch language {
		case "en":
			summary += " Some sources are unavailable, so these counts may be incomplete."
		case "es":
			summary += " Algunas fuentes no están disponibles, por lo que estos conteos pueden estar incompletos."
		default:
			summary += " Algumas fontes estão indisponíveis, então estes totais podem estar incompletos."
		}
	}
	if len(items) == 0 && status == "NO_RECORDS" {
		switch language {
		case "en":
			summary += " Nothing is marked for review in this snapshot."
		case "es":
			summary += " Nada aparece marcado para revisión en esta instantánea."
		default:
			summary += " Nada aparece marcado para revisão neste snapshot."
		}
	}

	evidence := make([]nexAssistantEvidence, 0, min(3, len(items)))
	if len(items) > 0 {
		switch language {
		case "en":
			summary += "\n\nMost recently observed items:"
		case "es":
			summary += "\n\nElementos observados más recientemente:"
		default:
			summary += "\n\nItens observados mais recentemente:"
		}
		for _, item := range items[:min(3, len(items))] {
			evidence = append(evidence, item.evidence)
			summary += "\n" + nexEvidenceLine(language, item.evidence, item.title)
		}
	}
	if len(items) > 3 {
		switch language {
		case "en":
			summary += fmt.Sprintf("\n%d more item(s) are available in the project Attention, Agents, or Resources views.", len(items)-3)
		case "es":
			summary += fmt.Sprintf("\nHay %d elemento(s) más en las vistas Atención, Agentes o Recursos del proyecto.", len(items)-3)
		default:
			summary += fmt.Sprintf("\nHá mais %d item(ns) nas áreas Atenção, Agentes ou Recursos do projeto.", len(items)-3)
		}
	}
	return nexAssistantCoreQueryResult{
		Kind: "attention", Scope: nexQueryScope(state.ProjectID), GeneratedAt: snapshotAt,
		Source: "hud_snapshot", Status: status, Reason: reason,
		Answer: summary, Evidence: evidence,
	}
}

func (h *NexusHandler) nexAssistantQueryStore(ctx context.Context, projectID string) (*store.Store, error) {
	if h == nil || h.nexus == nil || h.nexus.Store() == nil {
		return nil, fmt.Errorf("nex local query store unavailable")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st := h.nexus.Store()
	if projectID != "" {
		if _, err := st.GetProject(projectID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, errNexAssistantProjectNotFound
			}
			return nil, err
		}
	}
	return st, nil
}

func (h *NexusHandler) runNexAssistantCoreQuery(
	ctx context.Context,
	projectID string,
	message string,
	language string,
	timeZone string,
	state nexus.HUDState,
) (nexAssistantCoreQueryResult, bool, error) {
	prompt := strings.TrimPrefix(normalizeNexIntent(message), "nex ")
	kind, window, matched := parseNexLocalQuestion(prompt, timeZone, time.Now())
	if !matched {
		return nexAssistantCoreQueryResult{}, false, nil
	}
	projectID = strings.TrimSpace(projectID)
	st, err := h.nexAssistantQueryStore(ctx, projectID)
	if err != nil {
		return nexAssistantCoreQueryResult{}, true, err
	}
	if kind == "resume" || kind == "decisions" || kind == "missions" || kind == "alerts" || (kind == "attention" && window != nil) {
		if state.ProjectID != projectID {
			return nexAssistantCoreQueryResult{}, true, errNexAssistantProjectNotFound
		}
		return nexResumeQuery(ctx, st, state, kind, language, window)
	}
	if kind == "attention" {
		return limitNexAssistantSnapshotRange(formatNexAttentionQuery(state, language), window, language), true, nil
	}
	if kind == "agents" {
		if state.ProjectID != projectID {
			return nexAssistantCoreQueryResult{}, true, errNexAssistantProjectNotFound
		}
		base, _ := parseNexAssistantQueryWindow(normalizeNexAssistantQueryPrompt(prompt), timeZone, time.Now())
		page, _ := nexAgentPageNumber(base)
		return limitNexAssistantSnapshotRange(formatNexAgentPage(state, language, page, nil), window, language), true, nil
	}
	if kind == "quotas" {
		return limitNexAssistantSnapshotRange(formatNexQuotaQuery(state, language), window, language), true, nil
	}
	switch kind {
	case "sessions":
		sessions := h.nexus.RuntimeRegistry().List()
		result := formatNexSessionsQuery(nexus.HUDState{ProjectID: projectID}, sessions, language, window)
		return applyNexAssistantQueryWindow(result, window, language), true, nil
	case "costs":
		filter := store.CostObservationFilter{ProjectID: projectID}
		if window != nil {
			filter.Since = window.Since
			filter.Until = window.Until
		}
		totals, err := st.SummarizeCostEvidence(filter)
		if err != nil {
			return nexAssistantCoreQueryResult{}, true, err
		}
		filter.Limit = 3
		observations, err := st.ListCostObservations(filter)
		if err != nil {
			return nexAssistantCoreQueryResult{}, true, err
		}
		result := formatNexCostsQuery(totals, observations, projectID, language, window)
		return applyNexAssistantQueryWindow(result, window, language), true, nil
	case "changes":
		var events []store.EventMetadata
		var err error
		if window != nil {
			events, err = st.ListEventsMetadataRange(projectID, "", window.Since, window.Until, 3)
		} else {
			events, err = st.ListEventsMetadata(projectID, "", 3)
		}
		if err != nil {
			return nexAssistantCoreQueryResult{}, true, err
		}
		result := formatNexChangesQuery(events, projectID, language, window)
		return applyNexAssistantQueryWindow(result, window, language), true, nil
	default:
		return nexAssistantCoreQueryResult{}, false, nil
	}
}

type nexAssistantReferenceRequest struct {
	index          int
	asksForEffect  bool
	requiresSingle bool
}

func nexAssistantReferencePhrase(text string, phrases ...string) bool {
	text = " " + strings.TrimSpace(text) + " "
	for _, phrase := range phrases {
		if strings.Contains(text, " "+phrase+" ") {
			return true
		}
	}
	return false
}

func parseNexAssistantReferenceRequest(message string) (nexAssistantReferenceRequest, bool) {
	normalized := normalizeNexIntent(message)
	ordinals := [][]string{
		{"a primeira", "o primeiro", "the first", "first one", "la primera", "el primero", "numero 1", "number 1"},
		{"a segunda", "o segundo", "the second", "second one", "la segunda", "el segundo", "numero 2", "number 2"},
		{"a terceira", "o terceiro", "the third", "third one", "la tercera", "el tercero", "numero 3", "number 3"},
		{"a quarta", "o quarto", "the fourth", "fourth one", "la cuarta", "el cuarto", "numero 4", "number 4"},
		{"a quinta", "o quinto", "the fifth", "fifth one", "la quinta", "el quinto", "numero 5", "number 5"},
	}
	shortOrdinals := [][]string{
		{"primeira", "primeiro", "first", "primera", "primero", "1"},
		{"segunda", "segundo", "second", "2"},
		{"terceira", "terceiro", "third", "tercera", "tercero", "3"},
		{"quarta", "quarto", "fourth", "cuarta", "cuarto", "4"},
		{"quinta", "quinto", "fifth", "quinta", "quinto", "5"},
	}
	for index, phrases := range ordinals {
		short := len(strings.Fields(normalized)) <= 3 && nexAssistantReferencePhrase(normalized, shortOrdinals[index]...)
		if !short && !nexAssistantReferencePhrase(normalized, phrases...) {
			continue
		}
		effect := nexAssistantReferencePhrase(normalized,
			"recusar", "rejeitar", "aprovar", "aceitar", "cancelar",
			"recusasse", "rejeitasse", "reject", "rejected", "decline", "declined", "approve", "approved", "accept", "accepted", "cancel",
			"rechazar", "rechazo", "rechace", "aprobar", "aprobaria", "aceptar", "aceptaria",
		)
		return nexAssistantReferenceRequest{index: index, asksForEffect: effect}, true
	}
	pronounFollowups := []string{
		"ele", "ela", "isso", "e ele", "e ela", "e isso", "sobre ele", "sobre ela", "sobre isso",
		"esse item", "essa decisao", "this item", "that item", "that decision",
		"o que houve com ele", "o que houve com ela", "me fale mais sobre isso",
		"it", "what about it", "tell me more about it", "and it", "and that one",
		"eso", "ese elemento", "esa decision", "y eso", "y ese elemento", "y esa decision", "que paso con eso", "cuentame mas sobre eso",
	}
	if nexAssistantReferencePhrase(normalized, pronounFollowups...) {
		return nexAssistantReferenceRequest{index: 0, requiresSingle: true}, true
	}
	return nexAssistantReferenceRequest{}, false
}

func nexAssistantCitationIDs(answer string) []string {
	const marker = "ID `"
	ids := make([]string, 0, 5)
	seen := make(map[string]struct{})
	for _, line := range strings.Split(answer, "\n") {
		start := strings.Index(line, marker)
		if start < 0 {
			continue
		}
		start += len(marker)
		end := strings.IndexByte(line[start:], '`')
		if end <= 0 {
			continue
		}
		id := strings.TrimSpace(line[start : start+end])
		if id == "" {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}
	return ids
}

func latestNexAssistantQueryContext(history []nexAssistantTurn) (string, string, bool) {
	for assistantIndex := len(history) - 1; assistantIndex >= 0; assistantIndex-- {
		if history[assistantIndex].Role != "assistant" {
			continue
		}
		for userIndex := assistantIndex - 1; userIndex >= 0; userIndex-- {
			if history[userIndex].Role == "user" {
				return history[userIndex].Content, history[assistantIndex].Content, true
			}
		}
		return "", history[assistantIndex].Content, true
	}
	return "", "", false
}

func nexAssistantReferenceUnavailable(language string, projectID string, reason string) nexAssistantCoreQueryResult {
	answer := "Não consigo vincular essa referência a uma evidência atual. Diga o nome do item ou faça a consulta novamente."
	switch language {
	case "en":
		answer = "I cannot link that reference to current evidence. Name the item or run the query again."
	case "es":
		answer = "No puedo vincular esa referencia con una evidencia actual. Di el nombre del elemento o repite la consulta."
	}
	switch reason {
	case "REFERENCE_CHANGED":
		switch language {
		case "en":
			answer = "That referenced item is no longer in the current result. I cannot tell whether it was completed, removed, or changed; run the query again to see the current list."
		case "es":
			answer = "Ese elemento ya no aparece en el resultado actual. No puedo confirmar si se completó, se quitó o cambió; repite la consulta para ver la lista actual."
		default:
			answer = "Esse item já não aparece no resultado atual. Não consigo confirmar se foi concluído, removido ou alterado; refaça a consulta para ver a lista atual."
		}
	case "REFERENCE_AMBIGUOUS":
		switch language {
		case "en":
			answer = "There are multiple cited items in the previous answer. Say which one, such as the first, second, or third."
		case "es":
			answer = "La respuesta anterior tiene varios elementos citados. Indica cuál, por ejemplo el primero, segundo o tercero."
		default:
			answer = "A resposta anterior tem vários itens citados. Diga qual deles, por exemplo o primeiro, o segundo ou o terceiro."
		}
	}
	return nexAssistantCoreQueryResult{
		Kind: "reference", Scope: nexQueryScope(projectID), GeneratedAt: time.Now().UTC(),
		Source: "conversation_reference", Status: "UNAVAILABLE", Reason: reason,
		Answer: answer, Evidence: []nexAssistantEvidence{},
	}
}

func (h *NexusHandler) resolveNexAssistantReference(
	ctx context.Context,
	projectID string,
	message string,
	language string,
	timeZone string,
	history []nexAssistantTurn,
	state nexus.HUDState,
) (nexAssistantCoreQueryResult, bool) {
	prompt := strings.TrimPrefix(normalizeNexIntent(message), "nex ")
	if nexNextAgentPage(prompt) {
		return h.continueNexAgentPage(ctx, projectID, language, history, state), true
	}
	// A numbered page is a new query, not an ordinal citation.
	if _, explicit := nexAgentPageNumber(prompt); explicit {
		return nexAssistantCoreQueryResult{}, false
	}
	reference, isReference := parseNexAssistantReferenceRequest(message)
	if !isReference {
		return nexAssistantCoreQueryResult{}, false
	}
	language = normalizeNexLanguage(language)
	previousMessage, previousAnswer, found := latestNexAssistantQueryContext(history)
	if !found {
		return nexAssistantReferenceUnavailable(language, projectID, "REFERENCE_CONTEXT_MISSING"), true
	}
	// Use the same parser as the original query so compound questions and
	// courtesy suffixes retain their time window when a citation is revisited.
	previousPrompt := strings.TrimPrefix(normalizeNexIntent(previousMessage), "nex ")
	previousKind, previousWindow, matched := parseNexLocalQuestion(previousPrompt, timeZone, time.Now())
	previousPage := nexNextAgentPage(previousPrompt)
	if !matched && !previousPage {
		return nexAssistantReferenceUnavailable(language, projectID, "REFERENCE_CONTEXT_UNSUPPORTED"), true
	}
	var previousIDs []string
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].Role == "assistant" {
			previousIDs = history[i].EvidenceIDs
			break
		}
	}
	legacy := len(previousIDs) == 0
	if legacy {
		previousIDs = nexAssistantCitationIDs(previousAnswer)
	}
	if reference.requiresSingle && len(previousIDs) > 1 {
		return nexAssistantReferenceUnavailable(language, projectID, "REFERENCE_AMBIGUOUS"), true
	}
	if reference.index >= len(previousIDs) {
		return nexAssistantReferenceUnavailable(language, projectID, "REFERENCE_NOT_IN_PREVIOUS_ANSWER"), true
	}
	selectedID := previousIDs[reference.index]
	var current nexAssistantCoreQueryResult
	var err error
	if previousWindow == nil && (previousKind == "agents" || previousPage) {
		// A cited agent can move to another page without leaving this scope.
		_, err = h.nexAssistantQueryStore(ctx, projectID)
		matched = state.ProjectID == projectID
		if matched && err == nil {
			current = nexAgentReferencePage(state, language, selectedID, legacy)
		}
	} else {
		current, matched, err = h.runNexAssistantCoreQuery(ctx, projectID, previousMessage, language, timeZone, state)
	}
	if err != nil || !matched {
		return nexAssistantReferenceUnavailable(language, projectID, "REFERENCE_REVALIDATION_FAILED"), true
	}
	var selected *nexAssistantEvidence
	for index := range current.Evidence {
		if current.Evidence[index].ID == selectedID || (legacy && nexEvidenceCode(current.Evidence[index].ID, 96) == "`"+selectedID+"`") {
			selected = &current.Evidence[index]
			break
		}
	}
	if selected == nil {
		return nexAssistantReferenceUnavailable(language, projectID, "REFERENCE_CHANGED"), true
	}
	citation := nexEvidenceLine(language, *selected, selected.ID)
	ordinal := fmt.Sprint(reference.index + 1)
	answer := "A referência " + ordinal + " corresponde a:\n" + citation
	switch language {
	case "en":
		answer = "Reference " + ordinal + " points to:\n" + citation
	case "es":
		answer = "La referencia " + ordinal + " corresponde a:\n" + citation
	}
	if reference.asksForEffect {
		switch language {
		case "en":
			answer += "\nThe chat has not approved, rejected, or changed this item. The current record does not state the consequence of that choice; review it in Nexus before deciding."
		case "es":
			answer += "\nEl chat no aprobó, rechazó ni cambió este elemento. El registro actual no indica la consecuencia de esa decisión; revísalo en Nexus antes de decidir."
		default:
			answer += "\nO chat não aprovou, recusou nem alterou esse item. O registro atual não informa o efeito dessa escolha; revise-o no Nexus antes de decidir."
		}
	}
	result := nexAssistantCoreQueryResult{
		Kind: "reference", Scope: current.Scope, GeneratedAt: current.GeneratedAt,
		Source: current.Source, Status: current.Status, Reason: current.Reason,
		RangeStart: current.RangeStart, RangeEnd: current.RangeEnd, TimeZone: current.TimeZone,
		Answer: answer, Evidence: []nexAssistantEvidence{*selected},
	}
	return result, true
}
