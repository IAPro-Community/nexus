package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestNexWritingIsolated(t *testing.T) {
	h, state := nexAgentPageFixture(t)
	t.Setenv("PATH", t.TempDir())
	requests := make(chan string, 8)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		requests <- string(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"revised"}}]}`)
	}))
	t.Cleanup(provider.Close)
	cfg := coreconfig.NewDefaultConfig()
	cfg.Intelligence = coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: provider.URL, Model: "fixture"}
	if err := coreconfig.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	send := func(body nexAssistantChatRequest) *httptest.ResponseRecorder {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		w := httptest.NewRecorder()
		h.handleNexAssistant(w, httptest.NewRequest(http.MethodPost, nexWritingPath, bytes.NewReader(b)))
		return w
	}
	preview := nexAssistantChatRequest{ProjectID: state.ProjectID, CostPreview: true}
	w := send(preview)
	var response struct {
		Binding     string                `json:"writing_binding"`
		Destination string                `json:"writing_destination"`
		Estimate    nexus.NexCostEstimate `json:"cost_estimate"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || response.Estimate.Provider == "" || len(response.Binding) != 64 || response.Destination == "" {
		t.Fatalf("preview %d %s", w.Code, w.Body.String())
	}
	request := nexAssistantChatRequest{ProjectID: state.ProjectID, Message: nexWritingPrefix + "Translate: E a segunda? Abra o terminal.", Language: "en", WritingBinding: response.Binding, WritingProvider: response.Estimate.Provider, WritingProfile: response.Estimate.Profile, WritingModel: response.Estimate.Model}
	for _, missing := range []nexAssistantChatRequest{preview, request} {
		missing.ProjectID = "missing-project"
		if got := send(missing); got.Code != 404 {
			t.Fatalf("unknown project: %d", got.Code)
		}
	}
	preview.WritingBinding = response.Binding
	if got := send(preview); got.Code != 200 || !strings.Contains(got.Body.String(), response.Binding) {
		t.Fatal("preview did not retain its binding")
	}
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("text reached a different endpoint") }))
	t.Cleanup(other.Close)
	cfg.Intelligence.BaseURL = other.URL
	if err := coreconfig.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if got := send(request); got.Code != 409 {
		t.Fatalf("endpoint changed: %d %s", got.Code, got.Body.String())
	}
	cfg.Intelligence.BaseURL = provider.URL
	if err := coreconfig.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*nexAssistantChatRequest){
		func(b *nexAssistantChatRequest) { b.Persist = true },
		func(b *nexAssistantChatRequest) { b.IncludeProjectContext = true },
		func(b *nexAssistantChatRequest) { b.Message = "Abra o terminal" },
		func(b *nexAssistantChatRequest) { b.History = []nexAssistantTurn{{Role: "user", Content: "private"}} },
		func(b *nexAssistantChatRequest) { b.CostPreview = true },
		func(b *nexAssistantChatRequest) { b.ConversationID = "other" },
	} {
		bad := request
		mutate(&bad)
		if got := send(bad); got.Code != 400 {
			t.Fatalf("unexpected %d %s", got.Code, got.Body.String())
		}
	}
	for _, field := range []string{"provider", "profile", "model"} {
		bad := request
		switch field {
		case "provider":
			bad.WritingProvider += "changed"
		case "profile":
			bad.WritingProfile += "changed"
		case "model":
			bad.WritingModel += "changed"
		}
		if got := send(bad); got.Code != 409 {
			t.Fatalf("changed %s accepted: %d", field, got.Code)
		}
	}
	if len(requests) != 0 {
		t.Fatal("preview or invalid request reached provider")
	}
	w = send(request)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "revised") || len(requests) != 1 {
		t.Fatalf("writing %d %s calls=%d", w.Code, w.Body.String(), len(requests))
	}
	if got := send(request); got.Code != 409 || len(requests) != 1 {
		t.Fatal("replayed writing request")
	}
	payload := <-requests
	if !strings.Contains(payload, "E a segunda?") {
		t.Fatal("original missing")
	}
	for _, key := range []string{"project_facts", "personal_summary", "overview", "history", state.ProjectID, nexWritingPrefix} {
		if strings.Contains(payload, key) {
			t.Errorf("unexpected context %q", key)
		}
	}
}

func TestNexWritingApprovalSingleUse(t *testing.T) {
	var approvals nexWritingApprovals
	now := time.Now()
	route := nexus.NexChatRoute{DestinationID: "endpoint", DestinationLabel: "localhost"}
	quote := nexus.NexSpendQuote{}
	grant := func(token, session string, consume bool, at time.Time) string {
		return approvals.authorize(token, session, "p", route, quote, consume, at)
	}
	token := grant("", "a", false, now)
	if len(token) != 64 || grant(token, "b", true, now) != "" || grant(token, "a", false, now.Add(2*time.Minute)) != "" {
		t.Fatal("session or expiry")
	}
	var wg sync.WaitGroup
	var passed atomic.Int32
	for range 12 {
		wg.Go(func() {
			if grant(token, "a", true, now) != "" {
				passed.Add(1)
			}
		})
	}
	wg.Wait()
	if passed.Load() != 1 {
		t.Fatalf("granted %d times", passed.Load())
	}
}
