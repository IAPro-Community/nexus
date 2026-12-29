package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestNexCostPreviewNeverDispatchesOrSaves(t *testing.T) {
	h, project, calls := nexDispatchFixture(t)
	send := func(payload string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.handleNexAssistant(w, httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(payload)))
		return w
	}
	for _, message := range []string{"status", "explain this concept"} {
		payload := fmt.Sprintf(`{"cost_preview":true,"project_id":%q,"message":%q,"persist":true,"request_id":"preview-only"}`, project, message)
		w := send(payload)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `"source":"unknown"`) || strings.Contains(w.Body.String(), "estimated_microusd") || strings.Contains(w.Body.String(), "cost_confirmation") {
			t.Fatalf("preview: %d %s", w.Code, w.Body.String())
		}
	}
	w := send(fmt.Sprintf(`{"project_id":%q,"message":"explain this concept","cost_confirmation_token":"stale"}`, project))
	if w.Code != 402 || calls.Load() != 0 {
		t.Fatalf("stale approval or preview dispatched: %d, calls=%d", w.Code, calls.Load())
	}
	thread, err := h.nexus.Store().OpenNexThread(project, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if rows, err := thread.ListNexConversation(8); err != nil || len(rows) != 0 {
		t.Fatal("preview wrote a conversation", err)
	}
}

func TestNexCostConfirmationBindsOnlyOneOperation(t *testing.T) {
	h := &NexusHandler{}
	body := nexAssistantChatRequest{Message: "sensitive text", ProjectID: "p", ConversationID: "thread", RequestID: "request-1", Persist: true, History: []nexAssistantTurn{{Role: "user", Content: "old"}}}
	quote := nexus.NexSpendQuote{Decision: nexus.NexSpendDecision{Allowed: true}, Estimate: nexus.NexCostEstimate{Fallback: true, Provider: "codex", Profile: "backup", Model: "m", Source: "unknown"}}
	w := httptest.NewRecorder()
	if h.allowNexCost(w, body, quote, "session") || w.Code != 402 || strings.Contains(w.Body.String(), body.Message) {
		t.Fatal(w.Body.String())
	}
	var response struct {
		Confirmation nexCostConfirmation `json:"cost_confirmation"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Confirmation.Token == "" || !response.Confirmation.ExpiresAt.After(time.Now()) {
		t.Fatal(w.Body.String(), err)
	}
	body.CostConfirmationToken = response.Confirmation.Token
	reject := func(b nexAssistantChatRequest, q nexus.NexSpendQuote, session string) {
		t.Helper()
		w := httptest.NewRecorder()
		if h.allowNexCost(w, b, q, session) || w.Code != 402 || strings.Contains(w.Body.String(), "cost_confirmation") {
			t.Fatalf("unexpected consent: %d %s", w.Code, w.Body.String())
		}
	}
	reject(body, quote, "other")
	reject(body, quote, "")
	for _, change := range []func(*nexAssistantChatRequest){
		func(b *nexAssistantChatRequest) { b.Message += "!" },
		func(b *nexAssistantChatRequest) { b.ProjectID = "other" },
		func(b *nexAssistantChatRequest) { b.ConversationID = "other" },
		func(b *nexAssistantChatRequest) { b.RequestID = "other-request" },
		func(b *nexAssistantChatRequest) { b.Persist = false },
		func(b *nexAssistantChatRequest) { b.ReplaceSequence = 10 },
		func(b *nexAssistantChatRequest) { b.History = nil },
	} {
		b := body
		change(&b)
		reject(b, quote, "session")
	}
	for _, change := range []func(*nexus.NexSpendQuote){
		func(q *nexus.NexSpendQuote) { q.Estimate.Profile = "other" },
		func(q *nexus.NexSpendQuote) { q.Estimate.Model = "other" },
		func(q *nexus.NexSpendQuote) { q.Estimate.Fallback = false },
		func(q *nexus.NexSpendQuote) { q.Budget.KnownCostMicroUSD++ },
		func(q *nexus.NexSpendQuote) { q.Limits[1]++ },
		func(q *nexus.NexSpendQuote) { q.Decision = nexus.NexSpendDecision{Code: "spend_cap_exceeded"} },
	} {
		q := quote
		change(&q)
		reject(body, q, "session")
	}
	var wg sync.WaitGroup
	var granted atomic.Int32
	for range 12 {
		wg.Go(func() {
			if h.allowNexCost(httptest.NewRecorder(), body, quote, "session") {
				granted.Add(1)
			}
		})
	}
	wg.Wait()
	if granted.Load() != 1 {
		t.Fatalf("granted %d times", granted.Load())
	}
	reject(body, quote, "session")
	expired := h.nexCosts.issue([32]byte{}, time.Now().Add(-3*time.Minute))
	if h.nexCosts.take([32]byte{}, expired.Token, time.Now()) {
		t.Fatal("expired confirmation accepted")
	}
}

func TestNexCostContextBoundsStoredHistory(t *testing.T) {
	h, project, _ := nexDispatchFixture(t)
	thread, err := h.nexus.Store().OpenNexThread(project, "", true)
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("á", nexHistoryBytes)
	if _, err := thread.SaveExchange("stored-pair", long, long, "configured_model", store.NexExchangeOptions{HistoryExchanges: 10}); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct{ Messages []struct{ Content string } }
		var prompt struct{ History []nexAssistantTurn }
		if json.NewDecoder(r.Body).Decode(&payload) != nil || len(payload.Messages) != 2 || json.Unmarshal([]byte(payload.Messages[1].Content), &prompt) != nil || len(prompt.History) != 2 || len(prompt.History[0].Content) != nexHistoryBytes || len(prompt.History[1].Content) != nexHistoryBytes {
			t.Error("unbounded model history")
		}
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"ok"}}]}`)
	}))
	defer srv.Close()
	config := coreconfig.NewDefaultConfig()
	config.Intelligence = coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: srv.URL, Model: "fixture"}
	if err := coreconfig.SaveConfig(config); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.handleNexAssistant(w, httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(fmt.Sprintf(`{"project_id":%q,"message":"explain the concept","persist":true,"request_id":"next-pair"}`, project))))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"answer":"ok"`) {
		t.Fatalf("wrong response: %d %s", w.Code, w.Body.String())
	}
}
