package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestAgentAskAdmissionDispatchesEachRequestIDOnce(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())
	h := &NexusHandler{nexus: nexus.Default()}
	agentID := "agent-" + t.Name()
	const id = "request-0001"

	ask := func(requestID, prompt string) (askAdmission, *httptest.ResponseRecorder) {
		rec := httptest.NewRecorder()
		admission, _ := h.admitAsk(rec, agentID, requestID, map[string]string{"prompt": prompt})
		return admission, rec
	}
	expect := func(rec *httptest.ResponseRecorder, status int, fragment string) {
		t.Helper()
		if rec.Code != status || !strings.Contains(rec.Body.String(), fragment) {
			t.Fatalf("status=%d body=%s, want %d containing %q", rec.Code, rec.Body, status, fragment)
		}
	}

	var admitted atomic.Int32
	var owner askAdmission
	var wait sync.WaitGroup
	for range 100 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			if admission, _ := ask(id, "change the tax"); admission.handler != nil {
				admitted.Add(1)
				owner = admission
			}
		}()
	}
	wait.Wait()
	if got := admitted.Load(); got != 1 {
		t.Fatalf("admitted %d times, want 1", got)
	}

	// While the first is still running, a repeat keeps its ID and waits.
	_, rec := ask(id, "change the tax")
	expect(rec, http.StatusConflict, "REQUEST_IN_PROGRESS")
	// A write that may have reached the terminal keeps the ID taken.
	owner.failed(fmt.Errorf("%w: broken pipe", nexus.ErrPromptSubmit))
	_, rec = ask(id, "change the tax")
	expect(rec, http.StatusConflict, "DELIVERY_UNKNOWN")
	_, rec = ask(id, "another text")
	expect(rec, http.StatusConflict, "REQUEST_ID_REUSED")

	// A failure before the write frees it for another attempt.
	owner.failed(errors.New("agent has no active runtime"))
	again, _ := ask(id, "change the tax")
	if again.handler == nil {
		t.Fatal("a request that never left must be admitted again")
	}
	again.delivered(map[string]any{"accepted": true})
	_, rec = ask(id, "change the tax")
	expect(rec, http.StatusOK, `"accepted":true`)
	// The screen has to know that nothing new was sent.
	expect(rec, http.StatusOK, `"replayed":true`)

	_, rec = ask("short", "x")
	expect(rec, http.StatusBadRequest, "request_id")
	legacy := httptest.NewRecorder()
	if _, ok := h.admitAsk(legacy, agentID, "", nil); !ok {
		t.Fatal("callers without request_id keep the previous behavior")
	}
}
