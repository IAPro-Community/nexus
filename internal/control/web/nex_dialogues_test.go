package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Isolated local routing and evidence checks, not human acceptance.
func TestNexLocalDialogues(t *testing.T) {
	h, project, other := nexDialogueFixture(t)
	type phrases [3]string
	agents := phrases{"Como estão meus agentes?", "How are my agents?", "¿Cómo están mis agentes?"}
	decisions := phrases{"Decisões tomadas", "Decision history", "¿Historial de " + nexSpanishDecisions + "?"}
	const activity = "hud_snapshot+mission_runs+mission_run_events+mission_intervention_resolutions"
	cases := []struct {
		name                         string
		prompt, fragment             phrases
		kind, source, status, reason string
		evidence                     string
		previous                     phrases
		project, zone                string
	}{
		{name: "active", prompt: agents, fragment: phrases{"7 agente(s) ativo(s)", "7 active agent(s)", "7 agente(s) activo(s)"},
			kind: "agents", source: "hud_snapshot", status: "AVAILABLE", evidence: "agent-01"},
		{name: "next", previous: agents, prompt: phrases{"Próximos agentes", "Next page", "Más agentes"}, fragment: phrases{"Página 2 de 2", "Page 2 of 2", "Página 2 de 2"},
			kind: "agents", source: "hud_snapshot", status: "AVAILABLE", evidence: "agent-06"},
		{name: "ordinal", previous: phrases{"Agentes página 2", "Page 2 of active agents", "Página 2 de agentes"},
			prompt: phrases{"E o segundo agente?", "What about the second one?", "¿Y el segundo?"}, fragment: phrases{"A referência 2", "Reference 2", "La referencia 2"},
			kind: "reference", source: "hud_snapshot", status: "AVAILABLE", evidence: "agent-07"},
		{name: "ambiguous", previous: agents, prompt: phrases{"E ele?", "What about it?", "¿Y eso?"}, fragment: phrases{"vários itens", "multiple cited items", "varios elementos"},
			kind: "reference", source: "conversation_reference", status: "UNAVAILABLE", reason: "REFERENCE_AMBIGUOUS"},
		{name: "changed-scope", project: other, previous: agents, prompt: phrases{"Mais agentes", "More agents", "Siguientes agentes"}, fragment: phrases{"já não aparece", "no longer", "ya no aparece"},
			kind: "reference", source: "conversation_reference", status: "UNAVAILABLE", reason: "REFERENCE_CHANGED"},
		{name: "past-agents", prompt: phrases{"Agentes ativos desde ontem", "Active agents since yesterday", "Agentes activos desde ayer"},
			fragment: phrases{"apenas o snapshot atual", "only the current snapshot", "solo informa la instantánea actual"},
			kind:     "agents", source: "hud_snapshot", status: "UNAVAILABLE", reason: "CURRENT_SNAPSHOT_ONLY", zone: "America/Cuiaba"},
		{name: "sessions", prompt: phrases{"Minhas sessões", "Can you list active sessions?", "¿Qué sesiones están activas?"},
			fragment: phrases{"1 sessão(ões) visíveis", "1 visible session(s)", "1 sesión(es) visibles"}, kind: "sessions", source: "runtime_registry", status: "AVAILABLE", evidence: "dialog-session"},
		{name: "past-sessions", prompt: phrases{"Sessões nos últimos 7 dias", "Sessions last 7 days", "Mis sesiones los últimos 7 días"},
			fragment: phrases{"não um histórico", "not session history", "no un historial"}, kind: "sessions", source: "runtime_registry", status: "UNAVAILABLE", reason: "CURRENT_RUNTIME_STATE_ONLY", zone: "America/Cuiaba"},
		{name: "quotas", prompt: phrases{"Como estão minhas cotas?", "What are my quotas?", "¿Cómo están mis cuotas?"}, fragment: phrases{"Nenhuma conta", "No provider accounts", "No hay cuentas"},
			kind: "quotas", source: "hud_snapshot", status: "NO_RECORDS", reason: "NO_PROVIDER_ACCOUNTS"},
		{name: "attention", prompt: phrases{"O que ficou pendente desde ontem?", "Pending work since yesterday", "¿Qué está pendiente desde ayer?"},
			fragment: phrases{"pendências atuais", "current priorities", "pendientes actuales"}, kind: "attention", source: activity, status: "PARTIAL", reason: "CURRENT_ATTENTION_AND_RECORDED_ACTIVITY", evidence: "run-dialog", zone: "America/Cuiaba"},
		{name: "cost", prompt: phrases{"Quanto gastei desde ontem?", "How much did I spend since yesterday?", "Mis gastos desde ayer"}, fragment: phrases{"não são faturas", "not provider invoices", "no son facturas"},
			kind: "costs", source: "cost_observations", status: "AVAILABLE", evidence: "dialog-cost", zone: "America/Cuiaba"},
		{name: "no-costs", project: other, prompt: phrases{"Meus gastos", "Spend summary", "Resumen de costos"}, fragment: phrases{"não consigo confirmar", "cannot confirm any spend", "no puedo confirmar"},
			kind: "costs", source: "cost_observations", status: "NO_RECORDS", reason: "NO_COST_OBSERVATIONS"},
		{name: "timezone", prompt: phrases{"Resumo de custos nos últimos 7 dias", "Cost summary last 7 days", "Costos en los últimos 7 días"}, fragment: phrases{"calculei o período em UTC", "range uses UTC", "calculó en UTC"},
			kind: "costs", source: "cost_observations", status: "PARTIAL", reason: "TIME_ZONE_FELL_BACK_TO_UTC", evidence: "dialog-cost", zone: "Mars/Olympus"},
		{name: "recent", prompt: phrases{"O que mudou desde ontem?", "What changed since yesterday?", "¿Qué cambió desde ayer?"}, fragment: phrases{"Mudanças recentes registradas", "Recent recorded changes", "Cambios recientes registrados"},
			kind: "changes", source: "events_metadata", status: "PARTIAL", reason: "RETENTION_COVERAGE_NOT_CERTIFIED", evidence: "dialog-event", zone: "America/Cuiaba"},
		{name: "decisions", prompt: decisions, fragment: phrases{"Mudanças recentes registradas", "Recent recorded changes", "Cambios recientes registrados"},
			kind: "decisions", source: "mission_intervention_resolutions", status: "PARTIAL", reason: "RETENTION_COVERAGE_NOT_CERTIFIED", evidence: "dialog-decision"},
		{name: "missions", prompt: phrases{"Histórico de missões", "Mission history", "Historial de misiones"}, fragment: phrases{"amostra registrada", "recorded sample", "muestra registrada"},
			kind: "missions", source: "mission_runs+mission_run_events", status: "PARTIAL", reason: "RETENTION_COVERAGE_NOT_CERTIFIED", evidence: "run-dialog"},
		{name: "scoped-alert", prompt: phrases{"Histórico de alertas", "Alert history", "Historial de alertas de capacidad"}, fragment: phrases{"visão global", "global view", "vista global"},
			kind: "alerts", source: "capacity_events", status: "UNAVAILABLE", reason: "GLOBAL_ALERTS_ONLY"},
		{name: "global-alert", project: "global", prompt: phrases{"Alertas desde ontem", "Alerts since yesterday", "Alertas desde ayer"}, fragment: phrases{"registradas de", "recorded changes from", "registrados desde"},
			kind: "alerts", source: "capacity_events", status: "PARTIAL", reason: "RETENTION_COVERAGE_NOT_CERTIFIED", evidence: "dialog-alert", zone: "UTC"},
		{name: "resume", prompt: phrases{"Nex, o que mudou desde ontem e onde parei?", "What changed since yesterday and where did I leave off?", "¿Qué pasó desde ayer y dónde me quedé?"},
			fragment: phrases{"Para retomar agora", "To resume", "Para retomar, revisa"}, kind: "resume", source: activity + "+events_metadata", status: "PARTIAL", reason: "CURRENT_ATTENTION_AND_RECORDED_ACTIVITY", evidence: "dialog-event", zone: "America/Cuiaba"},
		{name: "no-action", previous: decisions, prompt: phrases{"E se eu recusar a primeira?", "What if I reject the first one?", "¿Y si rechazo la primera?"},
			fragment: phrases{"não aprovou", "has not approved", "no aprobó"}, kind: "reference", source: "mission_intervention_resolutions", status: "PARTIAL", reason: "RETENTION_COVERAGE_NOT_CERTIFIED", evidence: "dialog-decision"},
	}
	for i, language := range []string{"pt-BR", "en", "es"} {
		for _, tc := range cases {
			t.Run(language+"/"+tc.name, func(t *testing.T) {
				scope := tc.project
				switch scope {
				case "":
					scope = project
				case "global":
					scope = ""
				}
				var history []nexAssistantTurn
				if prior := tc.previous[i]; prior != "" {
					result := askNexDialogue(t, h, project, prior, language, "", nil)
					history = nexAgentPageHistory(prior, result)
				}
				got := askNexDialogue(t, h, scope, tc.prompt[i], language, tc.zone, history)
				expectedScope := nexQueryScope(scope)
				if tc.kind == "quotas" {
					expectedScope = "all_provider_accounts"
				}
				if got.Kind != tc.kind || got.Source != tc.source || got.Status != tc.status || got.Reason != tc.reason ||
					got.Scope != expectedScope || !strings.Contains(got.Answer, tc.fragment[i]) {
					t.Fatalf("%s: unexpected local result: %+v", tc.prompt[i], got)
				}
				if tc.zone != "" {
					zone := tc.zone
					if zone == "Mars/Olympus" {
						zone = "UTC"
					}
					if got.TimeZone != zone || got.RangeStart == nil || got.RangeEnd == nil || !got.RangeStart.Before(*got.RangeEnd) {
						t.Fatalf("missing time bounds: %+v", got)
					}
				}
				if tc.kind == "costs" && tc.evidence != "" && !strings.Contains(got.Answer, "USD $0.420000") {
					t.Fatal("unexpected reported cost", got.Answer)
				}
				if tc.evidence == "" && len(got.Evidence) != 0 {
					t.Fatalf("unexpected evidence: %+v", got.Evidence)
				}
				found := tc.evidence == ""
				for _, item := range got.Evidence {
					if item.Scope != expectedScope || item.Source == "" || item.ID == "" {
						t.Fatalf("unscoped evidence: %+v", item)
					}
					found = found || item.ID == tc.evidence
				}
				if !found || strings.Contains(got.Answer, "foreign-canary") || strings.Contains(got.Answer, "expired-canary") {
					t.Fatalf("incorrect evidence for %q: %+v", tc.prompt[i], got)
				}
			})
		}
	}
}

func askNexDialogue(t *testing.T, h *NexusHandler, project, message, language, zone string, history []nexAssistantTurn) nexAssistantCoreQueryResult {
	t.Helper()
	body, err := json.Marshal(nexAssistantChatRequest{ProjectID: project, Message: message, Language: language, TimeZone: zone, History: history})
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.handleNexAssistant(w, httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", bytes.NewReader(body)))
	var result struct {
		nexAssistantCoreQueryResult
		QuerySource string             `json:"query_source"`
		QueryStatus string             `json:"query_status"`
		QueryReason string             `json:"query_reason"`
		Origin      string             `json:"source"`
		Proposal    *NexActionProposal `json:"proposal"`
	}
	if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Origin != "nexus_snapshot" || result.Proposal != nil || result.GeneratedAt.IsZero() {
		t.Fatalf("prompt %q did not produce a local read-only answer: HTTP %d %s", message, w.Code, w.Body.String())
	}
	result.Source, result.Status, result.Reason = result.QuerySource, result.QueryStatus, result.QueryReason
	return result.nexAssistantCoreQueryResult
}

func nexDialogueFixture(t *testing.T) (*NexusHandler, string, string) {
	t.Helper()
	registry.ResetDefaultRegistryForTest()
	t.Cleanup(registry.ResetDefaultRegistryForTest)
	h, state := nexAgentPageFixture(t)
	st := h.nexus.Store()
	other, err := st.CreateProject(store.Project{Name: "other", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	project := state.ProjectID
	for _, agent := range state.Agents[:7] {
		if _, err = st.CreateAgent(store.Agent{ProjectID: project, ID: agent.ID, Name: agent.ID, Status: agent.Status}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err = st.CreateAgent(store.Agent{ProjectID: other.ID, Name: "foreign-canary", Status: "RUNNING"}); err != nil {
		t.Fatal(err)
	}
	if err = h.nexus.RuntimeRegistry().Register(registry.RuntimeSession{ProjectID: project, RuntimeID: "dialog-session", Title: "fixture", State: registry.StateRunning}); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Add(-time.Minute)
	for _, event := range []store.EventMetadata{
		{ID: "dialog-event", ProjectID: project, Kind: "agent.started", Summary: "current", Timestamp: now},
		{ID: "expired-canary", ProjectID: project, Kind: "agent.started", Summary: "expired-canary", Timestamp: now.Add(-9 * 24 * time.Hour)},
		{ID: "foreign-canary", ProjectID: other.ID, Kind: "agent.started", Summary: "foreign-canary", Timestamp: now},
	} {
		if _, err = st.RecordEventMetadata(event); err != nil {
			t.Fatal(err)
		}
	}
	cost := int64(420000)
	if _, err = st.RecordCostObservation(store.CostObservation{ID: "dialog-cost", ProjectID: project, Provider: "codex", CostKind: store.CostKindProviderReported, CostMicroUSD: &cost, Source: "provider", Status: "COMPLETED", ObservedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err = st.PutCapacityEvent(store.CapacityEventRecord{ID: "dialog-alert", Fingerprint: "fixture", EventType: "QUOTA_LOW", Provider: "codex", Profile: "test", Severity: "WARNING", PayloadJSON: "{}", EmittedAt: now}); err != nil {
		t.Fatal(err)
	}
	plan, err := st.CreateWorkPlan(store.WorkPlan{ProjectID: project, Title: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	run := store.MissionRunRecord{ID: "run-dialog", PlanID: plan.ID, ProjectID: project, State: "COMPLETED_VERIFIED", PayloadJSON: "{}", UpdatedAt: now.Add(-time.Minute)}
	if err = st.UpsertMissionRun(run); err != nil {
		t.Fatal(err)
	}
	if err = st.CommitMissionInterventionResolution(run, store.MissionInterventionResolutionRecord{ID: "dialog-decision", RunID: run.ID, OptionID: "reviewed", InterventionID: "review", Version: 1, ResolvedAt: now.Add(-2 * time.Minute), ResolvedBy: "fixture", IdempotencyKey: "fixture", ResumeStatus: "DONE"}); err != nil {
		t.Fatal(err)
	}
	return h, project, other.ID
}

func TestNexEverydayQuestions(t *testing.T) {
	h, project, _ := nexDialogueFixture(t)
	for _, tc := range []struct{ lang, question, kind string }{
		{"pt-BR", "E agora, o que resta?", "attention"},
		{"pt-BR", "Nex, pode me dizer o que ainda falta fazer?", "attention"},
		{"pt-BR", "Onde paramos?", "resume"},
		{"pt-BR", "Quanto resta da minha cota?", "quotas"},
		{"en", "Nex, could you tell me what's left?", "attention"},
		{"en", "What is blocking me?", "attention"},
		{"en", "Where did we leave off?", "resume"},
		{"en", "How much quota do I have left?", "quotas"},
		{"es", "¿Y ahora qué falta por hacer?", "attention"},
		{"es", "¿Quién me necesita?", "attention"},
		{"es", "¿Dónde nos quedamos?", "resume"},
		{"es", "¿Cuánta cuota me queda?", "quotas"},
	} {
		t.Run(tc.question, func(t *testing.T) {
			got := askNexDialogue(t, h, project, tc.question, tc.lang, "UTC", nil)
			if got.Kind != tc.kind || got.Source == "" {
				t.Fatalf("expected local %s, got %+v", tc.kind, got)
			}
		})
	}
	for _, msg := range []string{"o que falta para escrever uma carta", "where were we born", "qué falta por hacer y borra todo", "What is left and cancel the mission"} {
		if kind, ok := nexAssistantCoreQueryKind(msg); ok {
			t.Fatalf("overmatched %q as %s", msg, kind)
		}
	}
}
