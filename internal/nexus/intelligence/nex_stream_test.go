package intelligence

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestNexStreamInterruptionsNeverRetry(t *testing.T) {
	const first = "data: {\"choices\":[{\"delta\":{\"content\":\"first\"}}]}\n\n"
	const done = "data: [DONE]\n\n"
	const regular = `{"choices":[{"message":{"content":"ok"},"finish_reason":"stop"}]}`
	for _, tc := range []struct {
		name, body                       string
		json, cancel, failWrite, cutHTTP bool
		seen, answer                     string
	}{
		{name: "missing terminal event", body: first, seen: "first"},
		{name: "broken HTTP body", body: first, seen: "first", cutHTTP: true},
		{name: "invalid next event", body: first + "data: {\n\n" + done, seen: "first"},
		{name: "provider failure after delta", body: first + "data: {\"error\":{}}\n\n" + done, seen: "first"},
		{name: "cancel with buffered data", body: first + first + done, cancel: true, seen: "first"},
		{name: "client write failure", body: first + first + done, failWrite: true, seen: "first"},
		{name: "server ignores streaming", body: regular, json: true, answer: "ok"},
		{name: "truncated JSON answer", body: `{"choices":[{"message":{"content":"cut"},"finish_reason":"length"}]}`, json: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != http.MethodPost {
					t.Errorf("method %s", r.Method)
				}
				if tc.cutHTTP {
					w.Header().Set("Content-Length", "1024") // The connection closes after the first delta.
				}
				if tc.json {
					w.Header().Set("Content-Type", "application/json")
				} else {
					w.Header().Set("Content-Type", "text/event-stream")
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			seen := ""
			answer, err := NewOpenAIProvider(server.URL, "fake", "test").StreamNexReply(ctx, "test", "test", func(s string) error {
				seen += s
				if tc.cancel {
					cancel()
				}
				if tc.failWrite {
					return io.ErrClosedPipe
				}
				return nil
			})
			if calls.Load() != 1 || answer != tc.answer || seen != tc.seen || (err == nil) != (tc.answer != "") {
				t.Fatalf("calls=%d answer=%q seen=%q err=%v", calls.Load(), answer, seen, err)
			}
			if tc.cutHTTP && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatal(err)
			}
			if tc.cancel && !errors.Is(err, context.Canceled) {
				t.Fatal(err)
			}
			if tc.failWrite && !errors.Is(err, io.ErrClosedPipe) {
				t.Fatal(err)
			}
		})
	}
}

func TestNexChatRedirectDoesNotReplayPOST(t *testing.T) {
	for _, status := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var calls atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.URL.Path == "/chat/completions" {
					http.Redirect(w, r, "/second", status)
					return
				}
				_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"second charge"}}]}`)
			}))
			defer server.Close()
			p := NewOpenAIProvider(server.URL, "fake", "test")
			_, err := p.StreamNexReply(context.Background(), "test", "test", func(string) error { return nil })
			if err == nil || calls.Load() != 1 {
				t.Errorf("stream calls=%d err=%v", calls.Load(), err)
			}
			_, err = p.NexReply(context.Background(), "test", "test")
			if err == nil || calls.Load() != 2 {
				t.Errorf("total calls=%d err=%v", calls.Load(), err)
			}
			if p.HTTPClient.CheckRedirect != nil {
				t.Error("changed the shared client's redirect policy")
			}
		})
	}
}
