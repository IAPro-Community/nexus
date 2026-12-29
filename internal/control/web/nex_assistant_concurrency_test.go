package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	coreconfig "github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestNexConcurrentRegenerationReservesOnlyItsThread(t *testing.T) {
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
	h := &NexusHandler{nexus: n, hud: nexus.NewHUDApplicationService(n)}
	entered, release := make(chan struct{}), make(chan struct{})
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload struct {
			Messages []struct{ Content string }
		}
		var context struct{ History []nexAssistantTurn }
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil || len(payload.Messages) != 2 ||
			json.Unmarshal([]byte(payload.Messages[1].Content), &context) != nil || len(context.History) != 0 {
			t.Error("regeneration sent history outside the current one-exchange limit")
		}
		if calls.Add(1) == 1 {
			close(entered)
			select {
			case <-release:
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"choices":[{"message":{"content":"new answer"}}]}`)
	}))
	defer server.Close()
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	cfg := coreconfig.NewDefaultConfig()
	cfg.NexHistoryExchanges = 1
	cfg.Intelligence = coreconfig.IntelligenceConfig{Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: server.URL, Model: "fixture"}
	if err := coreconfig.SaveConfig(cfg); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"history-1", "history-2"} {
		if _, err := st.StoreNexConversationExchange("", id, "explain", "before", "configured_model"); err != nil {
			t.Fatal(err)
		}
	}
	history := httptest.NewRecorder()
	h.handleNexConversation(history, httptest.NewRequest(http.MethodGet, "/api/v1/nex/conversation", nil))
	if history.Header().Get("X-Nex-History-Exchanges") != "1" || strings.Count(history.Body.String(), "before") != 1 {
		t.Fatal("HUD did not receive the current retention policy", history.Body.String())
	}
	seq, _, err := st.NexConversationExchangeSequences("", "history-2")
	if err != nil {
		t.Fatal(err)
	}
	ask := func(id, thread string, replace int64) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"message":"Explain this concept","persist":true,"request_id":%q,"conversation_id":%q,"replace_user_sequence":%d}`, id, thread, replace)
		if thread != "" {
			body = fmt.Sprintf(`{"message":"status","persist":true,"request_id":%q,"conversation_id":%q}`, id, thread)
		}
		w := httptest.NewRecorder()
		h.handleNexAssistant(w, httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(body)))
		return w
	}
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- ask("regenerate-1", "", seq) }()
	select {
	case <-entered:
	case w := <-done:
		t.Fatalf("request never reached provider: %d %s", w.Code, w.Body.String())
	case <-time.After(10 * time.Second):
		t.Fatal("provider did not receive request")
	}
	for _, id := range []string{"regenerate-1", "regenerate-2"} {
		if w := ask(id, "", seq); w.Code != http.StatusConflict {
			t.Fatalf("second write reached provider: %d %s", w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct {
		method, path string
		code         int
	}{
		{http.MethodGet, "?request_id=regenerate-1", http.StatusAccepted},
		{http.MethodGet, "?request_id=history-2", http.StatusOK},
		{http.MethodDelete, "", http.StatusConflict},
	} {
		w := httptest.NewRecorder()
		h.handleNexConversation(w, httptest.NewRequest(tc.method, "/api/v1/nex/conversation"+tc.path, nil))
		if w.Code != tc.code {
			t.Fatalf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
	other, err := st.ChangeNexThread("", "create", "", "other")
	if err != nil {
		t.Fatal(err)
	}
	if w := ask("regenerate-1", other, 0); w.Code != http.StatusOK {
		t.Fatal(w.Code, w.Body.String())
	}
	close(release)
	if w := <-done; w.Code != http.StatusOK || w.Header().Get("X-Nex-History-Exchanges") != "1" || !strings.Contains(w.Body.String(), "new answer") {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := ask("regenerate-2", "", seq); w.Code != http.StatusConflict || calls.Load() != 1 {
		t.Fatal(w.Code, w.Body.String(), calls.Load())
	}
	if turns, err := st.ListNexConversation(""); err != nil || len(turns) != 2 || turns[1].Content != "new answer" {
		t.Fatal(turns, err)
	}
	if err := st.DeleteNexConversation(""); err != nil {
		t.Fatal(err)
	}
	if w := ask("regenerate-1", "", 0); w.Code != http.StatusConflict || calls.Load() != 1 {
		t.Fatalf("clearing history allowed a duplicate model call: %d %d", w.Code, calls.Load())
	}
}

func TestNexPersistedRedactionRespectsLimitsBeforeAndAfterDispatch(t *testing.T) {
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
	h := &NexusHandler{nexus: n, hud: nexus.NewHUDApplicationService(n)}
	var calls atomic.Int32
	const sample = "token=abcde "
	const suffix = "fim válido"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"choices":[{"message":{"content":%q}}]}`, strings.Repeat(sample, 490)+suffix)
	}))
	defer server.Close()
	if err := n.SetIntelligenceConfig(coreconfig.IntelligenceConfig{
		Mode: coreconfig.IntelligenceOpenAICompatible, BaseURL: server.URL, Model: "fixture",
	}); err != nil {
		t.Fatal(err)
	}
	ask := func(message string) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"persist":true,"message":%q,"request_id":"redacted-test"}`, message)
		request := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant", strings.NewReader(body))
		request.Header.Set("Accept", "application/x-ndjson")
		w := httptest.NewRecorder()
		h.handleNexAssistant(w, request)
		return w
	}
	if w := ask(strings.Repeat(sample, 500)); w.Code != http.StatusBadRequest || calls.Load() != 0 {
		t.Fatalf("oversize redacted prompt must be rejected before dispatch: status=%d calls=%d", w.Code, calls.Load())
	}
	// Reuse the rejected request ID to prove the previous request did not
	// consume the claim. With regular markers the answer would exceed 8 KB.
	const question = "Explain this concept"
	w := ask(question)
	var event struct{ Type, Answer string }
	decoder := json.NewDecoder(w.Body)
	if w.Code != http.StatusOK || decoder.Decode(&event) != nil || event.Type != "start" ||
		decoder.Decode(&event) != nil || event.Type != "done" || calls.Load() != 1 {
		t.Fatalf("expanded reply must commit once: status=%d event=%q calls=%d", w.Code, event.Type, calls.Load())
	}
	if len(event.Answer) > 6000 || strings.Contains(event.Answer, "abcde") ||
		strings.Count(event.Answer, "token=") != 490 || !strings.HasSuffix(event.Answer, suffix) {
		t.Fatal("redaction must preserve safe reply text and fit the terminal stream record")
	}
	turns, err := st.ListNexConversation("")
	if err != nil || len(turns) != 2 || turns[0].Content != question || turns[1].Content != event.Answer {
		t.Fatal("saved exchange differs from the completed stream", err)
	}
	if replay := ask(question); replay.Code != http.StatusOK || calls.Load() != 1 || !strings.Contains(replay.Body.String(), suffix) {
		t.Fatal("replaying the saved exchange reached the provider again or lost its answer")
	}
}
