package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/contextsnapshot"
)

func TestNexAssistantOverviewProjectsExistingHUDFacts(t *testing.T) {
	now := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Hour)
	future := now.Add(time.Hour)
	view := buildNexAssistantOverview(nexus.HUDState{
		GeneratedAt: now,
		Agents: []nexus.HUDAgent{
			{Status: "WORKING"},
			{Status: "IDLE"},
		},
		Missions: []nexus.HUDMission{
			{State: "BLOCKED_NEEDS_USER", NeedsUser: true},
			{State: "COMPLETED_VERIFIED"},
			{State: "CANCELED_BY_USER"},
			{State: "FAILED_NO_PROGRESS"},
			{State: "FAILED_BUDGET_EXCEEDED"},
			{State: "FAILED_VERIFICATION"},
		},
		Alerts: []nexus.HUDAlert{
			{Severity: "WARNING", SnoozedUntil: &future},
			{Severity: "WARNING", SnoozedUntil: &expired},
			{Severity: "CRITICAL", Acked: true},
		},
	}, now)
	if view.AgentCount != 1 || view.RunCount != 1 || view.NeedsUser != 1 || view.Alerts != 1 {
		t.Fatalf("unexpected projection: %+v", view)
	}
	if len(view.Suggestions) != 3 {
		t.Fatalf("expected three factual navigation options, got %+v", view.Suggestions)
	}
}

func TestNexAssistantDoesNotInventSuggestions(t *testing.T) {
	view := buildNexAssistantOverview(nexus.HUDState{}, time.Now())
	if len(view.Suggestions) != 0 || view.AgentCount != 0 || view.NeedsUser != 0 {
		t.Fatalf("empty snapshot must not create recommendations: %+v", view)
	}
	if _, ok := nexDeterministicReply("analise meu código", view); ok {
		t.Fatal("do not pretend code analysis without model/tool access")
	}
	answer, ok := nexDeterministicReply("status", view)
	if !ok || !strings.Contains(answer, "0 agentes ativos") {
		t.Fatalf("status must reflect actual snapshot: %q", answer)
	}
}

func TestNexProjectFactsAreBoundedAndAllowlisted(t *testing.T) {
	facts := []contextsnapshot.ProjectFact{
		{Category: "untrusted", Key: "ignore", Value: "do not include"},
		{Category: "commands", Key: "private.script", Value: "SECRET=not-a-key"},
	}
	for i := 0; i < 30; i++ {
		facts = append(facts, contextsnapshot.ProjectFact{
			Category: "stack", Key: fmt.Sprintf("stack.%d", i),
			Value:      strings.Repeat("a", 400),
			Basis:      contextsnapshot.FactObserved,
			Confidence: contextsnapshot.ConfidenceHigh,
		})
	}
	view := &nexus.ProjectIntelligenceView{
		CurrentSnapshot: &contextsnapshot.ProjectContextSnapshot{Facts: facts},
	}
	extracted := boundedNexProjectFacts(view)
	if len(extracted) != 12 {
		t.Fatalf("expected a bounded sample of 12 project facts, got %d", len(extracted))
	}
	for _, fact := range extracted {
		if fact.Category != "stack" || len(fact.Value) > 170 {
			t.Fatalf("project facts leaked an unexpected category or length: %+v", fact)
		}
	}
	if got := boundedNexProjectFacts(nil); len(got) != 0 {
		t.Fatal("missing snapshot must not fabricate context")
	}
}

func TestNexDeterministicQuickPromptsUseHUDState(t *testing.T) {
	rem := 72.0
	low := 10.0
	state := nexus.HUDState{
		GeneratedAt: time.Now().UTC(),
		Providers: []nexus.HUDProvider{
			{
				Provider:       "codex",
				Profile:        "work",
				Health:         "healthy",
				Availability:   "AVAILABLE",
				CapacityState:  "HEALTHY",
				LimitingWindow: &nexus.HUDWindow{Kind: "5h", RemainingPercent: &rem, Status: "LIVE"},
			},
			{
				Provider:       "claude",
				Profile:        "personal",
				Health:         "rate_limited",
				Availability:   "RATE_LIMITED",
				CapacityState:  "EXHAUSTED",
				RateLimited:    true,
				LimitingWindow: &nexus.HUDWindow{Kind: "5h", RemainingPercent: &low, Status: "RATE_LIMITED"},
			},
		},
		Agents: []nexus.HUDAgent{
			{ID: "ag-1", Name: "Worker Alpha", Provider: "codex", Status: "WORKING"},
			{ID: "ag-2", Name: "Idle Beta", Provider: "claude", Status: "IDLE"},
		},
		Missions: []nexus.HUDMission{
			{RunID: "run-1", State: "BLOCKED_NEEDS_USER", NeedsUser: true, CurrentTaskTitle: "Revisar migração", InterventionReason: "approval_required"},
		},
		RuntimeAttention: []nexus.HUDRuntimeAttention{
			{RuntimeID: "rt-1"},
		},
	}
	view := buildNexAssistantOverview(state, state.GeneratedAt)

	quotaAns, ok := nexDeterministicReplyWithState("Como estão minhas cotas?", state, view)
	if !ok || !strings.Contains(quotaAns, "codex:work (72%)") || !strings.Contains(quotaAns, "Cotas de 2 conta(s)") {
		t.Fatalf("unexpected quota reply: ok=%v ans=%q", ok, quotaAns)
	}

	attAns, ok := nexDeterministicReplyWithState("O que precisa da minha atenção?", state, view)
	if !ok || !strings.Contains(attAns, "1 decisão(ões)") ||
		!strings.Contains(attAns, "1 evento(s) de runtime") ||
		!strings.Contains(attAns, "Revisar migração") ||
		!strings.Contains(attAns, "approval_required") {
		t.Fatalf("unexpected attention reply: ok=%v ans=%q", ok, attAns)
	}

	agAns, ok := nexDeterministicReplyWithState("Resumo dos agentes ativos", state, view)
	if !ok || !strings.Contains(agAns, "1 ativo(s) de 2 registrado(s)") || !strings.Contains(agAns, "Worker Alpha") {
		t.Fatalf("unexpected agents reply: ok=%v ans=%q", ok, agAns)
	}

	manyAgents := make([]nexus.HUDAgent, 10)
	for idx := range manyAgents {
		manyAgents[idx] = nexus.HUDAgent{
			ID: fmt.Sprintf("agent-%d", idx), Name: fmt.Sprintf("Worker %d", idx),
			Status: "WORKING", ProjectID: "project-123456789",
		}
	}
	manyState := nexus.HUDState{Agents: manyAgents}
	manyView := buildNexAssistantOverview(manyState, time.Now())
	manyReply, ok := nexDeterministicReplyWithState("Resumo dos agentes ativos", manyState, manyView)
	if !ok || !strings.Contains(manyReply, "10 ativo(s) de 10 registrado(s)") ||
		!strings.Contains(manyReply, "Worker 7") || !strings.Contains(manyReply, "mais 2 agente(s)") {
		t.Fatalf("agent summary must name the first eight and report the rest: %q", manyReply)
	}
	if strings.Contains(manyReply, "Worker 8") {
		t.Fatalf("agent summary exceeded its bounded list: %q", manyReply)
	}

	englishAgents, ok := nexDeterministicReplyForLanguage("active agents summary", state, view, "en-US")
	if !ok || !strings.Contains(englishAgents, "Agents: 1 active of 2 registered") ||
		!strings.Contains(englishAgents, "Worker Alpha") {
		t.Fatalf("unexpected English agent summary: ok=%v answer=%q", ok, englishAgents)
	}
	spanishQuota, ok := nexDeterministicReplyForLanguage("como estan mis cuotas", state, view, "es-MX")
	if !ok || !strings.Contains(spanishQuota, "Cuota de 2 cuenta(s)") || !strings.Contains(spanishQuota, "codex:work (72%)") {
		t.Fatalf("unexpected Spanish quota summary: ok=%v answer=%q", ok, spanishQuota)
	}
	englishAttention, ok := nexDeterministicReplyForLanguage("what needs my attention", state, view, "en")
	if !ok || !strings.Contains(englishAttention, "Pending decisions") ||
		!strings.Contains(englishAttention, "Revisar migração") ||
		!strings.Contains(englishAttention, "Review them in Attention") {
		t.Fatalf("unexpected English attention summary: ok=%v answer=%q", ok, englishAttention)
	}
	if got := nexProposalReply("es"); !strings.Contains(got, "confírmala") {
		t.Fatalf("expected the proposal prompt in Spanish, got %q", got)
	}
	if got := nexUnavailableReply("en", false); !strings.Contains(got, "No AI provider") {
		t.Fatalf("expected the unavailable state in English, got %q", got)
	}

	if _, ok := nexDeterministicReplyWithState("analise meu código", state, view); ok {
		t.Fatal("open code analysis must still require a live read-only provider")
	}
}

func TestNexAssistantSetupAssistanceAndAutoConfigureFlow(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")
	t.Setenv("PATH", t.TempDir())
	t.Setenv("NEXUS_DISABLE_HUD", "")

	st, err := nexus.OpenStore()
	if err != nil {
		t.Fatalf("open isolated nexus store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	n := nexus.NewWithStoreAndExecutor(st, nil)
	handler := &NexusHandler{
		nexus: n,
		hud:   nexus.NewHUDApplicationService(n),
	}

	// Open question without configured provider returns 503 + structured setup_assistance.
	reqBody, _ := json.Marshal(map[string]any{"message": "Explique o motivo da fila atual"})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", bytes.NewReader(reqBody))
	handler.handleNexAssistant(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when unconfigured, got %d body=%s", rec.Code, rec.Body.String())
	}
	var unavail struct {
		Error           string                        `json:"error"`
		SetupAssistance *nexus.NexChatSetupAssistance `json:"setup_assistance"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &unavail); err != nil {
		t.Fatalf("decode 503 response: %v", err)
	}
	if unavail.Error != "nex_model_unavailable" || unavail.SetupAssistance == nil || unavail.SetupAssistance.Reason == "" {
		t.Fatalf("expected structured setup_assistance, got %+v", unavail)
	}

	// Wire fake OpenAI server via /api/v1/nex/intelligence/auto-configure.
	modelSawEnglish := false
	aiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
			for _, message := range payload.Messages {
				if strings.Contains(message.Content, `"language":"en"`) {
					modelSawEnglish = true
				}
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Resposta via auto-configure."}}]}`))
	}))
	defer aiSrv.Close()

	autoBody, _ := json.Marshal(nexus.AutoConfigureIntelligenceRequest{
		Mode:    coreconfig.IntelligenceOpenAICompatible,
		BaseURL: aiSrv.URL,
		Model:   "local-qwen",
	})
	autoRec := httptest.NewRecorder()
	autoReq := httptest.NewRequest(http.MethodPost, "/api/v1/nex/intelligence/auto-configure", bytes.NewReader(autoBody))
	handler.handleNexIntelligenceAutoConfigure(autoRec, autoReq)
	if autoRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from auto-configure, got %d body=%s", autoRec.Code, autoRec.Body.String())
	}

	// Repeating the same open question now succeeds and carries the UI locale
	// into the model context.
	localizedReqBody, _ := json.Marshal(map[string]string{
		"message":  "Explique o motivo da fila atual",
		"language": "en",
	})
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", bytes.NewReader(localizedReqBody))
	handler.handleNexAssistant(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 after auto-configure, got %d body=%s", rec2.Code, rec2.Body.String())
	}
	var okResp struct {
		Answer string `json:"answer"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &okResp); err != nil {
		t.Fatalf("decode 200 response: %v", err)
	}
	if okResp.Answer != "Resposta via auto-configure." || okResp.Source != "configured_model" {
		t.Fatalf("unexpected chat response after auto-configure: %+v", okResp)
	}
	if !modelSawEnglish {
		t.Fatal("configured model context must include the normalized UI language")
	}
}

func TestNexAssistantStreamTemporaryWithoutPersonalMemory(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")
	t.Setenv("PATH", t.TempDir())
	st, err := nexus.OpenStore()
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	n := nexus.NewWithStoreAndExecutor(st, nil)
	memory := nexus.NewNexPersonalMemoryStore(t.TempDir() + "/memory.json")
	if _, err = memory.Upsert("color", "private-canary", "explicit", time.Now()); err != nil {
		t.Fatal(err)
	}
	h := &NexusHandler{nexus: n, hud: nexus.NewHUDApplicationService(n), nexMemory: memory}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
			Stream bool `json:"stream"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || !payload.Stream || len(payload.Messages) < 2 {
			t.Error("unexpected request")
			return
		}
		if strings.Contains(payload.Messages[1].Content, "private-canary") {
			t.Error("temporary mode sent personal memory")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"hello\"}}]}\n\ndata: [DONE]\n\n")
	}))
	defer srv.Close()
	if err = n.SetIntelligenceConfig(coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: srv.URL, Model: "test"}); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(`{"message":"Explain this concept"}`))
	req.Header.Set("Accept", "application/x-ndjson")
	req.ContentLength = -1
	rec := httptest.NewRecorder()
	h.handleNexAssistant(rec, req)
	if rec.Code != 200 || !rec.Flushed || rec.Header().Get("Content-Type") != "application/x-ndjson" {
		t.Fatal(rec.Code, rec.Body.String())
	}
	decoder := json.NewDecoder(rec.Body)
	for _, kind := range []string{"start", "delta", "done"} {
		var event struct{ Type, Answer string }
		if err := decoder.Decode(&event); err != nil || event.Type != kind || (kind == "done" && event.Answer != "hello") {
			t.Fatal(event, err)
		}
	}
	if turns, err := st.ListNexConversation(""); err != nil || len(turns) != 0 {
		t.Fatal(turns, err)
	}
}
