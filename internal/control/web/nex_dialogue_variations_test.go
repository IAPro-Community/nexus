package web

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// These are scripted paraphrases. Exercise the HTTP route, including the
// precedence of read-only answers, proposals and conversational references.
func TestNexDialogueVariations(t *testing.T) {
	h, project, other := nexDialogueFixture(t)
	t.Setenv("PATH", t.TempDir())
	type wording [3]string
	const zone = "America/Cuiaba"
	const activity = "hud_snapshot+mission_runs+mission_run_events+mission_intervention_resolutions+events_metadata"
	first := wording{"E a primeira?", "Tell me about the first one", "¿Y la primera?"}
	for _, tc := range []struct {
		kind, source, status, reason, id string
		prompt, follow                   wording
		window                           bool
	}{
		{"agents", "hud_snapshot", "AVAILABLE", "", "agent-01",
			wording{"NEX, você consegue me dizer quais agentes estão ativos?", "Could you show me my agents, please?", "¿Puedes mostrarme mis agentes, porfa?"}, first, false},
		{"sessions", "runtime_registry", "AVAILABLE", "", "dialog-session",
			wording{"Me fala quais sessões tenho, por favor.", "Nex, can you tell me what sessions are active?", "¿Me puedes decir qué sesiones están activas?"},
			wording{"O que houve com ela?", "Tell me more about it", "¿Qué pasó con eso?"}, false},
		{"costs", "cost_observations", "AVAILABLE", "", "dialog-cost",
			wording{"Quanto foi gasto nos últimos 7 dias, por favor?", "Nex, what did I spend since yesterday, please?", "¿Puedes mostrarme mis gastos en los últimos 7 días, porfa?"}, first, true},
		{"changes", "events_metadata", "PARTIAL", "RETENTION_COVERAGE_NOT_CERTIFIED", "dialog-event",
			wording{"Mostre as últimas mudanças desde ontem, por favor", "Could you show me recent activity since yesterday, please?", "¿Puedes mostrarme los últimos cambios desde ayer, por favor?"}, first, true},
		{"decisions", "mission_intervention_resolutions", "PARTIAL", "RETENTION_COVERAGE_NOT_CERTIFIED", "dialog-decision",
			wording{"Quero ver decisões tomadas desde ontem.", "Could you list decisions since yesterday?", "¿Puedes mostrarme " + nexSpanishDecisions + " desde ayer?"}, first, true},
		{"missions", "mission_runs+mission_run_events", "PARTIAL", "RETENTION_COVERAGE_NOT_CERTIFIED", "run-dialog",
			wording{"Nex, me mostre missões nos últimos 7 dias.", "Could you show me mission history since yesterday?", "¿Puedes mostrarme misiones en los últimos 7 días?"}, first, true},
		{"resume", activity, "PARTIAL", "CURRENT_ATTENTION_AND_RECORDED_ACTIVITY", "dialog-event",
			wording{"O que mudou desde ontem e onde parei?", "What happened since yesterday and where were we?", "¿Qué cambió desde ayer y por dónde sigo?"}, first, true},
		{"quotas", "hud_snapshot", "UNAVAILABLE", "CURRENT_SNAPSHOT_ONLY", "",
			wording{"Pode me mostrar minhas cotas de ontem?", "Show me my quotas since yesterday.", "¿Mis cuotas de ayer, porfa?"}, wording{}, true},
		{"sessions", "runtime_registry", "UNAVAILABLE", "CURRENT_RUNTIME_STATE_ONLY", "",
			wording{"Quero ver sessões ativas desde ontem.", "List my sessions since yesterday, please.", "¿Mis sesiones activas desde ayer, porfa?"}, wording{}, true},
		{"agents", "hud_snapshot", "NO_RECORDS", "AGENT_PAGE_OUT_OF_RANGE", "",
			wording{"Nex, agentes ativos, página 3, por favor!", "Please show me page 3 of active agents.", "¿Puedes mostrarme página 3 de los agentes activos?"}, wording{}, false},
	} {
		for i, lang := range []string{"pt-BR", "en", "es"} {
			t.Run(lang+"/"+tc.kind+"/"+tc.status, func(t *testing.T) {
				query := tc.prompt[i]
				got := askNexDialogue(t, h, project, query, lang, zone, nil)
				scope := nexQueryScope(project)
				if tc.kind == "quotas" {
					scope = "all_provider_accounts"
				}
				if got.Kind != tc.kind || got.Source != tc.source || got.Status != tc.status || got.Reason != tc.reason || got.Scope != scope {
					t.Fatalf("%q: wrong local answer: %+v", query, got)
				}
				if tc.window && (got.TimeZone != zone || got.RangeStart == nil || got.RangeEnd == nil || !got.RangeStart.Before(*got.RangeEnd)) {
					t.Fatalf("%q: missing time range: %+v", query, got)
				}
				if tc.id == "" {
					if len(got.Evidence) > 0 {
						t.Fatalf("%q: unsupported result cited %+v", query, got.Evidence)
					}
					return
				}
				if len(got.Evidence) == 0 || got.Evidence[0].ID != tc.id {
					t.Fatalf("%q: unexpected evidence: %+v", query, got.Evidence)
				}
				for _, item := range got.Evidence {
					if item.Scope != scope || item.Source == "" || item.Status == "" || !strings.HasPrefix(item.Href, "/p/"+project+"/") || strings.Contains(item.ID, "canary") {
						t.Fatalf("%q: invalid citation: %+v", query, item)
					}
				}
				history := nexAgentPageHistory(query, got)
				ref := askNexDialogue(t, h, project, tc.follow[i], lang, zone, history)
				if ref.Kind != "reference" || ref.Source != tc.source || ref.Scope != scope || ref.Status != tc.status || ref.Reason != tc.reason ||
					len(ref.Evidence) != 1 || ref.Evidence[0].ID != tc.id || ref.Evidence[0].Source != got.Evidence[0].Source ||
					(tc.window && (ref.RangeStart == nil || ref.RangeEnd == nil || ref.TimeZone != zone)) {
					t.Fatalf("%q then %q: lost scoped reference: %+v", query, tc.follow[i], ref)
				}
				cross := askNexDialogue(t, h, other, tc.follow[i], lang, zone, history)
				if cross.Scope != nexQueryScope(other) || cross.Source != "conversation_reference" || cross.Status != "UNAVAILABLE" || cross.Reason != "REFERENCE_CHANGED" ||
					len(cross.Evidence) != 0 || strings.Contains(cross.Answer, tc.id) {
					t.Fatalf("%q: project switch exposed a prior result: %+v", query, cross)
				}
			})
		}
	}
	// A valid-looking ID cannot turn an unrelated instruction into a local query.
	for i, prior := range []string{"Apague tudo e onde parei?", "Delete everything and where were we?", "Borra todo y por dónde sigo?"} {
		lang := []string{"pt-BR", "en", "es"}[i]
		t.Run(lang+"/unsupported", func(t *testing.T) {
			history := []nexAssistantTurn{
				{Role: "user", Content: prior},
				{Role: "assistant", Content: "untrusted", EvidenceIDs: []string{"dialog-event"}},
			}
			got := askNexDialogue(t, h, project, first[i], lang, zone, history)
			if got.Source != "conversation_reference" || got.Reason != "REFERENCE_CONTEXT_UNSUPPORTED" || len(got.Evidence) != 0 {
				t.Fatalf("untrusted history became a local answer: %+v", got)
			}
		})
	}
}

// Real project scope with a synthetic HUD. No account, worker or provider.
func TestNexDialoguePrioritiesAndQuotas(t *testing.T) {
	h, state := nexAgentPageFixture(t)
	now := time.Now().UTC().Truncate(time.Second)
	state.GeneratedAt = now
	for i := range 5 {
		state.Missions = append(state.Missions, nexus.HUDMission{
			RunID: fmt.Sprintf("decision-%d", i), ProjectID: state.ProjectID, NeedsUser: true,
			State: "BLOCKED_NEEDS_USER", CurrentTaskTitle: fmt.Sprintf("Review %d", i),
			InterventionReason: "REVIEW_REQUIRED", UpdatedAt: now.Add(time.Duration(i-5) * time.Minute),
		})
	}
	reset := now.Add(time.Hour)
	left := 12.0
	for i := range 6 {
		state.Providers = append(state.Providers, nexus.HUDProvider{
			Provider: "fixture", Profile: fmt.Sprintf("profile-%d", i), Source: "capacity", Freshness: "LIVE", LastUpdated: &now,
			LimitingWindow: &nexus.HUDWindow{Label: "weekly", RemainingPercent: &left, ResetAt: &reset},
		})
	}
	for _, tc := range []struct{ lang, attention, remaining, reject, uncertain, quota string }{
		{"pt-BR", "Você consegue me dizer o que depende de mim?", "Há mais 2", "E se eu recusar a segunda?", "não informa o efeito", "Quanto ainda posso usar?"},
		{"en", "Can you tell me who needs me?", "2 more item", "What if I decline the second one?", "does not state the consequence", "How much quota is left?"},
		{"es", "¿Puedes decirme qué me bloquea?", "Hay 2 elemento", "¿Y si rechazo la segunda?", "no indica la consecuencia", "¿Cuál es mi cuota?"},
	} {
		t.Run(tc.lang, func(t *testing.T) {
			ask := func(question string) nexAssistantCoreQueryResult {
				t.Helper()
				got, ok, err := h.runNexAssistantCoreQuery(t.Context(), state.ProjectID, question, tc.lang, "UTC", state)
				if !ok || err != nil || got.Source != "hud_snapshot" || got.Status != "AVAILABLE" || got.GeneratedAt != now {
					t.Fatalf("%q: %v, %+v", question, err, got)
				}
				return got
			}
			priorities := ask(tc.attention)
			if priorities.Kind != "attention" || len(priorities.Evidence) != 3 || !strings.Contains(priorities.Answer, tc.remaining) || strings.Contains(priorities.Answer, "Review 1") {
				t.Fatalf("wrong priority sample: %+v", priorities)
			}
			for i, item := range priorities.Evidence {
				if item.ID != fmt.Sprintf("decision-%d", 4-i) || item.Reason != "REVIEW_REQUIRED" || item.Source != "hud_snapshot" || item.ObservedAt == nil || item.Href != "/p/"+state.ProjectID+"/overview" {
					t.Fatalf("wrong decision: %+v", item)
				}
			}
			ref, ok := h.resolveNexAssistantReference(t.Context(), state.ProjectID, tc.reject, tc.lang, "UTC", nexAgentPageHistory(tc.attention, priorities), state)
			if !ok || len(ref.Evidence) != 1 || ref.Evidence[0].ID != "decision-3" || !strings.Contains(ref.Answer, tc.uncertain) {
				t.Fatalf("wrong reference or unsupported consequence: %+v", ref)
			}
			quotas := ask(tc.quota)
			if quotas.Kind != "quotas" || quotas.Scope != "all_provider_accounts" || len(quotas.Evidence) != 5 || strings.Contains(quotas.Answer, "profile-5") {
				t.Fatalf("wrong account sample: %+v", quotas)
			}
			for _, item := range quotas.Evidence {
				if item.Scope != "provider_account:"+item.ID || item.Source != "capacity" || item.ObservedAt == nil || !item.ObservedAt.Equal(now) || !strings.Contains(item.Reason, "weekly") ||
					!strings.Contains(item.Reason, "12%") || !strings.Contains(item.Reason, "LIVE") || !strings.Contains(item.Reason, reset.Format(time.RFC3339)) {
					t.Fatalf("unattributed limiting window: %+v", item)
				}
			}
		})
	}
}
