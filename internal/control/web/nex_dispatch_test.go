package web

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func nexDispatchFixture(t *testing.T) (*NexusHandler, string, *atomic.Int32) {
	t.Helper()
	h, state := nexAgentPageFixture(t)
	t.Setenv("PATH", t.TempDir())
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"fixture response"}}]}`)
	}))
	t.Cleanup(server.Close)
	cfg := coreconfig.NewDefaultConfig()
	cfg.Intelligence = coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: server.URL, Model: "fixture"}
	if err := coreconfig.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	return h, state.ProjectID, &calls
}

func TestNexQuickPromptsStayLocalWithConfiguredProvider(t *testing.T) {
	h, projectID, calls := nexDispatchFixture(t)
	// These are the localized quick prompts sent verbatim by NexChatTab.
	for _, tc := range []struct{ language, prompt, kind string }{
		{"pt-BR", "Como estão minhas cotas?", "quotas"},
		{"pt-BR", "O que precisa da minha atenção?", "attention"},
		{"pt-BR", "Resumo dos agentes ativos", "agents"},
		{"en", "How are my quotas looking?", "quotas"},
		{"en", "What needs my attention?", "attention"},
		{"en", "Summary of active agents", "agents"},
		{"es", "¿Cómo están mis cuotas?", "quotas"},
		{"es", "¿Qué requiere mi atención?", "attention"},
		{"es", "Resumen de agentes activos", "agents"},
	} {
		t.Run(tc.language+"/"+tc.kind, func(t *testing.T) {
			result := askNexDialogue(t, h, projectID, tc.prompt, tc.language, "", nil)
			if result.Kind != tc.kind {
				t.Errorf("got %q, want %q", result.Kind, tc.kind)
			}
		})
	}
	if n := calls.Load(); n != 0 {
		t.Fatalf("local quick prompts made %d provider calls", n)
	}
}

func TestNexSpendGuardRechecksLedgerBeforeModelCall(t *testing.T) {
	h, projectID, calls := nexDispatchFixture(t)
	initial, err := h.hud.State(t.Context(), projectID)
	if err != nil || initial.Cost == nil || initial.Cost.BudgetLevel != nexus.CostBudgetDisabled {
		t.Fatalf("expected warm HUD with disabled budget, got %+v, %v", initial.Cost, err)
	}
	st := h.nexus.Store()
	prefs := store.DefaultCostPreferences()
	prefs.WindowDays = 30
	prefs.HardLimitMicroUSD = 500
	if err := st.PutCostPreferences(prefs); err != nil {
		t.Fatal(err)
	}
	// Within the configured budget window, outside the HUD's seven-day view.
	cost := prefs.HardLimitMicroUSD
	if _, err := st.RecordCostObservation(store.CostObservation{
		ID: "chat-budget", ProjectID: projectID, Provider: "codex", CostKind: store.CostKindProviderReported,
		CostMicroUSD: &cost, Source: "provider", Status: "COMPLETED", ObservedAt: time.Now().AddDate(0, 0, -10),
	}); err != nil {
		t.Fatal(err)
	}
	ask := func() *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"project_id":%q,"message":"Explain this concept"}`, projectID)
		w := httptest.NewRecorder()
		h.handleNexAssistant(w, httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(body)))
		return w
	}
	if w := ask(); w.Code != http.StatusPaymentRequired || !strings.Contains(w.Body.String(), "spend_cap_exceeded") || calls.Load() != 0 {
		t.Fatalf("expected local spend refusal, got HTTP %d %s, calls %d", w.Code, w.Body.String(), calls.Load())
	}
	prefs.HardLimitMicroUSD++
	if err := st.PutCostPreferences(prefs); err != nil {
		t.Fatal(err)
	}
	if w := ask(); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "fixture response") || calls.Load() != 1 {
		t.Fatalf("expected one allowed call, got HTTP %d %s, calls %d", w.Code, w.Body.String(), calls.Load())
	}
}
