package intelligence

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNexChatUsesConfiguredEndpointWithoutTools(t *testing.T) {
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"Posso ajudar."}}]}`))
	}))
	defer server.Close()

	p := NewOpenAIProvider(server.URL, "test-key", "test-model")
	answer, err := p.NexReply(context.Background(), "persona Nex", "status factual")
	if err != nil || answer != "Posso ajudar." {
		t.Fatalf("NexReply = %q, %v", answer, err)
	}
	if _, ok := captured["tools"]; ok {
		t.Fatal("Nex conversation must not grant model tools")
	}
	if captured["model"] != "test-model" {
		t.Fatalf("unexpected model: %+v", captured)
	}
}

func TestCLIProviderNexChatRequiresVerifiedReadOnlyRunner(t *testing.T) {
	regularCalled := false
	withoutReadOnly := NewCLIProvider("claude", "default", true, func(context.Context, string) (string, error) {
		regularCalled = true
		return "should-not-run", nil
	})
	if withoutReadOnly.SupportsNexReadOnly() {
		t.Fatal("expected CLIProvider without read-only runner not to advertise Nex read-only support")
	}
	_, err := withoutReadOnly.NexReply(context.Background(), "system", "status")
	if !errors.Is(err, ErrNexChatRequiresReadOnly) {
		t.Fatalf("expected ErrNexChatRequiresReadOnly, got %v", err)
	}
	if regularCalled {
		t.Fatal("regular headless runner must not execute for NexReply without read-only sandbox")
	}

	readOnlyCalled := false
	withReadOnly := NewCLIProviderWithReadOnly("codex", "work", true,
		func(context.Context, string) (string, error) {
			regularCalled = true
			return "mutating-runner", nil
		},
		func(ctx context.Context, prompt string) (string, error) {
			readOnlyCalled = true
			return "Resumo factual pronto.", nil
		},
	)
	if !withReadOnly.SupportsNexReadOnly() {
		t.Fatal("expected CLIProvider with read-only runner to advertise Nex read-only support")
	}
	answer, err := withReadOnly.NexReply(context.Background(), "persona Nex", "como estao minhas cotas?")
	if err != nil {
		t.Fatalf("unexpected NexReply error: %v", err)
	}
	if answer != "Resumo factual pronto." {
		t.Fatalf("unexpected answer: %q", answer)
	}
	if !readOnlyCalled || regularCalled {
		t.Fatalf("expected only readOnlyCalled=true regularCalled=false, got readOnly=%v regular=%v", readOnlyCalled, regularCalled)
	}
}

func TestNexStreamCompletionAndDisconnect(t *testing.T) {
	for _, complete := range []bool{false, true} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Stream bool `json:"stream"`
			}
			if json.NewDecoder(r.Body).Decode(&req) != nil || !req.Stream {
				t.Error("missing stream")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"olá\"}}]}\n\n"))
			w.(http.Flusher).Flush()
			if complete {
				_, _ = w.Write([]byte("data: [DONE]\n\n"))
			}
		}))
		var seen string
		answer, err := NewOpenAIProvider(srv.URL, "fake", "test").StreamNexReply(context.Background(), "test", "test", func(text string) error { seen += text; return nil })
		srv.Close()
		if seen != "olá" || (complete && (err != nil || answer != seen)) || (!complete && (err == nil || answer != "")) {
			t.Fatal(complete, seen, answer, err)
		}
	}
}

func TestNexStreamCancellationReachesProvider(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	disconnected := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"first\"}}]}\n\n"))
		w.(http.Flusher).Flush()
		select {
		case <-r.Context().Done():
			close(disconnected)
		case <-time.After(3 * time.Second):
		}
	}))
	defer srv.Close()
	_, err := NewOpenAIProvider(srv.URL, "fake", "test").StreamNexReply(ctx, "test", "test", func(string) error { cancel(); return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	select {
	case <-disconnected:
	case <-time.After(4 * time.Second):
		t.Fatal("upstream did not see cancellation")
	}
}

func TestNexStreamAcceptsNullErrorButStopsOnProviderError(t *testing.T) {
	for _, tc := range []struct {
		name, event string
		wantError   bool
	}{
		{"null error", `{"error":null,"choices":[{"delta":{"content":"olá"}}]}`, false},
		{"provider error", `{"error":{"message":"provider failure"},"choices":[]}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls++
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: " + tc.event + "\n\ndata: [DONE]\n\n"))
			}))
			defer server.Close()
			var seen string
			answer, err := NewOpenAIProvider(server.URL, "fake", "test").StreamNexReply(context.Background(), "test", "test", func(s string) error { seen += s; return nil })
			if (err != nil) != tc.wantError || (!tc.wantError && (answer != "olá" || seen != "olá")) || (tc.wantError && (answer != "" || seen != "")) || calls != 1 {
				t.Fatalf("answer=%q seen=%q err=%v calls=%d", answer, seen, err, calls)
			}
		})
	}
}
