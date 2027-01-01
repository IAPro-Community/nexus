package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestNexAssistantCoreQueryKindRecognizesExactLocalizedPrompts(t *testing.T) {
	cases := []struct {
		message string
		want    string
	}{
		{message: "Minhas sessões", want: "sessions"},
		{message: "Active sessions", want: "sessions"},
		{message: "Sesiones activas", want: "sessions"},
		{message: "Quanto gastei?", want: "costs"},
		{message: "Cost summary", want: "costs"},
		{message: "Resumen de costos", want: "costs"},
		{message: "Últimas mudanças", want: "changes"},
		{message: "Recent activity", want: "changes"},
		{message: "Historial reciente", want: "changes"},
	}
	for _, tc := range cases {
		got, ok := nexAssistantCoreQueryKind(tc.message)
		if !ok || got != tc.want {
			t.Errorf("nexAssistantCoreQueryKind(%q) = %q, %v; want %q, true", tc.message, got, ok, tc.want)
		}
	}
	if _, ok := nexAssistantCoreQueryKind("Pode analisar todos os custos de ontem?"); ok {
		t.Fatal("open-ended or ranged language must not be silently reduced to an all-time query")
	}
}

func TestNexAssistantQueryWindowUsesUserLocalCalendarAndReportsFallback(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 30, 0, 0, time.UTC)
	base, window := parseNexAssistantQueryWindow("Últimas mudanças desde ontem", "America/Cuiaba", now)
	if base != "ultimas mudancas" || window == nil || window.TimeZone != "America/Cuiaba" || window.UsedUTCFallback {
		t.Fatalf("expected parsed query and supplied timezone, base=%q window=%+v", base, window)
	}
	wantSince := time.Date(2026, 12, 27, 4, 0, 0, 0, time.UTC)
	if !window.Since.Equal(wantSince) || !window.Until.Equal(now) {
		t.Fatalf("yesterday must start at midnight in America/Cuiaba: since=%s until=%s", window.Since, window.Until)
	}

	localized := nexAssistantRangeLabel(window, "pt-BR")
	if !strings.Contains(localized, "2026-12-27 00:00 -04") || !strings.Contains(localized, "America/Cuiaba") {
		t.Fatalf("range label must preserve the user's local time and timezone: %q", localized)
	}

	_, lastWeek := parseNexAssistantQueryWindow("cost summary last 7 days", "UTC", now)
	if lastWeek == nil || lastWeek.Label != "last_7_days" || !lastWeek.Since.Equal(now.AddDate(0, 0, -7)) {
		t.Fatalf("last 7 days should use a rolling local range, got %+v", lastWeek)
	}

	_, fallback := parseNexAssistantQueryWindow("recent changes since yesterday", "Mars/Olympus", now)
	if fallback == nil || !fallback.UsedUTCFallback || fallback.TimeZone != "UTC" {
		t.Fatalf("invalid timezone must be surfaced as a UTC fallback: %+v", fallback)
	}
	if result := applyNexAssistantQueryWindow(nexAssistantCoreQueryResult{Answer: "events", Status: "AVAILABLE"}, fallback, "en"); result.Status != "PARTIAL" || result.Reason != "TIME_ZONE_FELL_BACK_TO_UTC" || !strings.Contains(result.Answer, "uses UTC") {
		t.Fatalf("UTC fallback must remain visible in query metadata and answer: %+v", result)
	}
}

func TestNexSessionsCannotClaimHistoricalState(t *testing.T) {
	_, window := parseNexAssistantQueryWindow("minhas sessoes desde ontem", "America/Cuiaba", time.Now())
	result := applyNexAssistantQueryWindow(
		formatNexSessionsQuery(nexus.HUDState{ProjectID: "proj-a"}, nil, "pt-BR", window), window, "pt-BR",
	)
	if result.Status != "UNAVAILABLE" || result.Reason != "CURRENT_RUNTIME_STATE_ONLY" ||
		!strings.Contains(result.Answer, "não um histórico de sessões por período") || result.RangeStart == nil || result.TimeZone != "America/Cuiaba" {
		t.Fatalf("historical session request must not infer old runtime state: %+v", result)
	}
}

func TestFormatNexSessionsQueryReportsObservedStateAndProjectScope(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	state := nexus.HUDState{ProjectID: "proj-current"}
	sessions := []registry.RuntimeSession{
		{RuntimeID: "rt-running", ProjectID: "proj-current", AgentID: "agent-a", Title: "Worker Alpha", State: registry.StateRunning, UpdatedAt: now},
		{RuntimeID: "rt-input", ProjectID: "proj-current", Title: "Input session", State: registry.StateWaiting, AttentionReason: "user_input", AttentionKind: "needs_user", PromptKind: "free_text", AttentionContext: "Which branch?", UpdatedAt: now.Add(-time.Minute)},
		{RuntimeID: "rt-approval", ProjectID: "proj-current", Title: "Approval session", State: registry.StateApproval, AttentionKind: "needs_user", PromptKind: "yn", AttentionContext: "Apply the change? [y/N]", UpdatedAt: now.Add(-2 * time.Minute)},
		{RuntimeID: "rt-failed", ProjectID: "proj-current", Title: "Failed session", State: registry.StateFailed, LastFault: registry.StartupFaultProviderNotFound, UpdatedAt: now.Add(-3 * time.Minute)},
		{RuntimeID: "rt-stale", ProjectID: "proj-current", Title: "Stale session", State: registry.StateStale, UpdatedAt: now.Add(-4 * time.Minute)},
		{RuntimeID: "rt-other-project", ProjectID: "proj-other", State: registry.StateRunning, UpdatedAt: now.Add(time.Minute)},
		{RuntimeID: "rt-provider-plumbing", Labels: map[string]string{registry.LabelScope: registry.ScopeProvider}, State: registry.StateRunning, UpdatedAt: now},
	}
	result := formatNexSessionsQuery(state, sessions, "pt-BR", nil)
	for _, expected := range []string{"5 sessão(ões)", "3 ativas", "1 aguardando entrada", "1 aguardando aprovação", "1 com falha explícita", "1 marcadas como sem sinal atual", "Inatividade, por si só, não é tratada como falha", "runtime_registry", "rt-running", `user\_input`} {
		if !strings.Contains(result.Answer, expected) {
			t.Errorf("session answer missing %q: %s", expected, result.Answer)
		}
	}
	if len(result.Evidence) != 5 {
		t.Fatalf("expected evidence for five scoped sessions, got %d", len(result.Evidence))
	}
	if result.Evidence[0].ID != "rt-running" || result.Evidence[0].Href != "/p/proj-current/agents" {
		t.Fatalf("latest session evidence should include its owning project route: %+v", result.Evidence[0])
	}
	if strings.Contains(result.Answer, "rt-other-project") || strings.Contains(result.Answer, "rt-provider-plumbing") {
		t.Fatal("query leaked a different project or provider plumbing session")
	}
	if empty := formatNexSessionsQuery(state, nil, "en", nil); !strings.Contains(empty.Answer, "does not prove there was never activity") || len(empty.Evidence) != 0 {
		t.Fatalf("empty registry result must be explicit without implying no past activity: %+v", empty)
	}
}

func TestFormatNexCostsQuerySeparatesReportedAndEstimatedEvidence(t *testing.T) {
	reported, estimated := int64(1234567), int64(4000000)
	totals := store.CostAnalyticsTotals{
		ObservationCount: 3, KnownCostObservations: 2, UnknownCostObservations: 1,
		ReportedCostObservations: 1, EquivalentCostObservations: 1, InferredCostObservations: 0,
		ProviderReportedMicroUSD: reported, APIEquivalentMicroUSD: estimated,
	}
	observations := []store.CostObservation{{
		ID: "cost-observed", ProjectID: "proj-a", Provider: "codex", Model: "model-x",
		CostMicroUSD: &reported, CostKind: store.CostKindProviderReported,
		Source: "provider", Status: "COMPLETED", ObservedAt: time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC),
	}}
	result := formatNexCostsQuery(totals, observations, "proj-a", "pt-BR", nil)
	for _, expected := range []string{"USD $1.234567", "USD $4.000000", "não são faturas", "cost-observed", "provider", "/p/proj-a/resources"} {
		if !strings.Contains(result.Answer, expected) {
			t.Errorf("cost answer missing %q: %s", expected, result.Answer)
		}
	}
	if len(result.Evidence) != 1 || result.Evidence[0].Reason != store.CostKindProviderReported {
		t.Fatalf("expected evidence to retain the observation kind: %+v", result.Evidence)
	}
	unknown := formatNexCostsQuery(store.CostAnalyticsTotals{}, nil, "", "en", nil)
	if !strings.Contains(unknown.Answer, "cannot confirm any spend") || len(unknown.Evidence) != 0 {
		t.Fatalf("missing cost evidence must not become zero spend: %+v", unknown)
	}
}

func TestFormatNexChangesQueryCitesRecordedEventsAndCoverage(t *testing.T) {
	eventTime := time.Date(2026, 12, 28, 8, 30, 0, 0, time.UTC)
	result := formatNexChangesQuery([]store.EventMetadata{{
		ID: "evt-123", AgentID: "agent-1", ProjectID: "proj-a", Kind: "agent.started",
		Source: "agent_lifecycle", Timestamp: eventTime, Summary: "Worker started in project",
	}}, "proj-a", "en", nil)
	for _, expected := range []string{"Recent recorded changes", "evt-123", "agent_lifecycle", "2026-12-28T08:30:00Z", "agent.started", "not a guarantee of complete historical coverage", "/p/proj-a/agents"} {
		if !strings.Contains(result.Answer, expected) {
			t.Errorf("changes answer missing %q: %s", expected, result.Answer)
		}
	}
	if len(result.Evidence) != 1 || result.Evidence[0].Scope != "project:proj-a" {
		t.Fatalf("expected typed event evidence, got %+v", result.Evidence)
	}
	empty := formatNexChangesQuery(nil, "proj-a", "es", nil)
	if !strings.Contains(empty.Answer, "no confirma que no hubo actividad") || len(empty.Evidence) != 0 {
		t.Fatalf("empty event history must state its coverage limitation: %+v", empty)
	}
}

func TestNexAssistantCoreQueriesReadScopedStoreAndReturnEvidence(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")
	st, err := nexus.OpenStore()
	if err != nil {
		t.Fatalf("open isolated store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	project, err := st.CreateProject(store.Project{Name: "Assistant evidence", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	observed := time.Now().UTC().Add(-5 * time.Minute)
	cost := int64(950000)
	if _, err := st.RecordCostObservation(store.CostObservation{
		ProjectID: project.ID, Provider: "codex", CostMicroUSD: &cost,
		CostKind: store.CostKindProviderReported, Source: "provider", Status: "COMPLETED",
		ObservedAt: observed,
	}); err != nil {
		t.Fatalf("record cost observation: %v", err)
	}
	if _, err := st.RecordEventMetadata(store.EventMetadata{
		ProjectID: project.ID, AgentID: "agent-local", Kind: "agent.started",
		Source: "agent_lifecycle", Summary: "Started for query test",
		Timestamp: observed,
	}); err != nil {
		t.Fatalf("record event metadata: %v", err)
	}
	n := nexus.NewWithStoreAndExecutor(st, nil)
	h := &NexusHandler{nexus: n}
	costResult, matched, err := h.runNexAssistantCoreQuery(context.Background(), project.ID, "Quanto gastei?", "pt-BR", "America/Cuiaba", nexus.HUDState{})
	if err != nil || !matched {
		t.Fatalf("cost query did not resolve: matched=%v err=%v", matched, err)
	}
	if !strings.Contains(costResult.Answer, "USD $0.950000") || len(costResult.Evidence) != 1 ||
		costResult.Scope != "project:"+project.ID || costResult.Source != "cost_observations" || costResult.Status != "AVAILABLE" || costResult.GeneratedAt.IsZero() {
		t.Fatalf("cost query did not return scoped ledger evidence: %+v", costResult)
	}
	rangedCost, matched, err := h.runNexAssistantCoreQuery(context.Background(), project.ID, "Quanto gastei desde ontem?", "pt-BR", "America/Cuiaba", nexus.HUDState{})
	if err != nil || !matched || rangedCost.RangeStart == nil || rangedCost.TimeZone != "America/Cuiaba" ||
		!strings.Contains(rangedCost.Answer, "00:00 -04") || rangedCost.RangeStart.After(observed) || !strings.Contains(rangedCost.Answer, "USD $0.950000") {
		t.Fatalf("cost range must use the caller timezone and filter retained data: matched=%v err=%v result=%+v", matched, err, rangedCost)
	}
	changeResult, matched, err := h.runNexAssistantCoreQuery(context.Background(), project.ID, "Últimas mudanças", "pt-BR", "America/Cuiaba", nexus.HUDState{})
	if err != nil || !matched || len(changeResult.Evidence) != 1 || !strings.Contains(changeResult.Answer, "agent.started") {
		t.Fatalf("change query did not return scoped event evidence: matched=%v err=%v result=%+v", matched, err, changeResult)
	}
	if _, matched, err := h.runNexAssistantCoreQuery(context.Background(), "missing-project", "Quanto gastei?", "pt-BR", "America/Cuiaba", nexus.HUDState{}); !matched || err != errNexAssistantProjectNotFound {
		t.Fatalf("unknown project must be rejected, matched=%v err=%v", matched, err)
	}

	// The real assistant route must resolve this exact query locally even when
	// no model provider is configured, and expose the typed evidence metadata.
	h.hud = nexus.NewHUDApplicationService(n)
	body, err := json.Marshal(map[string]string{"project_id": project.ID, "message": "Quanto gastei?", "language": "pt-BR"})
	if err != nil {
		t.Fatalf("encode assistant query: %v", err)
	}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", bytes.NewReader(body))
	h.handleNexAssistant(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected local query to bypass the model provider, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Answer      string                 `json:"answer"`
		Source      string                 `json:"source"`
		Query       string                 `json:"query"`
		Scope       string                 `json:"scope"`
		QuerySource string                 `json:"query_source"`
		QueryStatus string                 `json:"query_status"`
		Evidence    []nexAssistantEvidence `json:"evidence"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode assistant query response: %v", err)
	}
	if response.Source != "nexus_snapshot" || response.Query != "costs" || response.Scope != "project:"+project.ID ||
		response.QuerySource != "cost_observations" || response.QueryStatus != "AVAILABLE" || len(response.Evidence) != 1 ||
		!strings.Contains(response.Answer, "USD $0.950000") {
		t.Fatalf("assistant did not return the local result and source metadata: %+v", response)
	}

	rangeBody, err := json.Marshal(map[string]string{
		"project_id": project.ID, "message": "Últimas mudanças desde ontem", "language": "pt-BR", "time_zone": "America/Cuiaba",
	})
	if err != nil {
		t.Fatalf("encode ranged assistant query: %v", err)
	}
	rangeRecorder := httptest.NewRecorder()
	rangeRequest := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", bytes.NewReader(rangeBody))
	h.handleNexAssistant(rangeRecorder, rangeRequest)
	if rangeRecorder.Code != http.StatusOK {
		t.Fatalf("expected ranged local query to resolve, got %d: %s", rangeRecorder.Code, rangeRecorder.Body.String())
	}
	var rangedResponse struct {
		Answer     string                 `json:"answer"`
		Query      string                 `json:"query"`
		RangeStart *time.Time             `json:"range_start"`
		TimeZone   string                 `json:"time_zone"`
		Evidence   []nexAssistantEvidence `json:"evidence"`
	}
	if err := json.Unmarshal(rangeRecorder.Body.Bytes(), &rangedResponse); err != nil {
		t.Fatalf("decode ranged assistant query: %v", err)
	}
	if rangedResponse.Query != "changes" || rangedResponse.RangeStart == nil || rangedResponse.TimeZone != "America/Cuiaba" ||
		len(rangedResponse.Evidence) != 1 || !strings.Contains(rangedResponse.Answer, "agent.started") {
		t.Fatalf("assistant range result lost its timezone or event evidence: %+v", rangedResponse)
	}
}

func TestNexResumeCombinesRecordedHistoryAndCurrentAttention(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")
	st, err := nexus.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{Name: "Resume", CanonicalPath: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.RecordEventMetadata(store.EventMetadata{ProjectID: project.ID, Kind: "agent.started", Summary: "Known observation", Timestamp: time.Now().Add(-time.Minute)}); err != nil {
		t.Fatal(err)
	}
	h := &NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	for _, q := range []string{"Nex, o que aconteceu desde ontem, quais agentes precisam de mim e como posso continuar de onde parei?", "Where did I leave off yesterday?", "Dónde me quedé ayer?"} {
		got, matched, err := h.runNexAssistantCoreQuery(context.Background(), project.ID, q, "pt-BR", "America/Cuiaba", nexus.HUDState{ProjectID: project.ID})
		if err != nil || !matched || got.Status != "PARTIAL" || got.RangeStart == nil || !strings.Contains(got.Answer, "Known observation") {
			t.Fatal(q, got, matched, err)
		}
	}
}

func TestNexReferenceUsesStructuredIDsAfterReordering(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")
	st, err := nexus.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	h := &NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	state := nexus.HUDState{Agents: []nexus.HUDAgent{{ID: "two", Status: "WORKING"}, {ID: "one", Status: "WORKING"}}}
	history := []nexAssistantTurn{{Role: "user", Content: "Como estão meus agentes?"}, {Role: "assistant", Content: "no markdown", EvidenceIDs: []string{"one", "two"}}}
	got, ok := h.resolveNexAssistantReference(context.Background(), "", "E o segundo agente?", "pt-BR", "UTC", history, state)
	if !ok || len(got.Evidence) != 1 || got.Evidence[0].ID != "two" {
		t.Fatal(got)
	}
	state.Agents = state.Agents[1:]
	got, _ = h.resolveNexAssistantReference(context.Background(), "", "E o segundo agente?", "pt-BR", "UTC", history, state)
	if got.Reason != "REFERENCE_CHANGED" {
		t.Fatal(got)
	}
}

func TestNexDoesNotCountAnAnsweredQuestionAsWaiting(t *testing.T) {
	answered := registry.RuntimeSession{
		RuntimeID: "rt-answered", ProjectID: "p", State: registry.StateWaiting,
		AttentionKind: "needs_user", PromptKind: "yn", AttentionContext: "Continue? [y/N]",
		AttentionRevision: 3, AttentionSubmittedRevision: 3,
	}
	result := formatNexSessionsQuery(nexus.HUDState{ProjectID: "p"}, []registry.RuntimeSession{answered}, "pt-BR", nil)
	if !strings.Contains(result.Answer, "0 aguardando entrada") {
		t.Errorf("answer: %s", result.Answer)
	}
}
