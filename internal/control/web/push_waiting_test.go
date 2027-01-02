package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

func waitingServer(runtimes []registry.RuntimeSession, err error) *Server {
	return &Server{
		attentionSource: func(context.Context) (*runner.AttentionGroup, error) {
			return &runner.AttentionGroup{NeedsYou: []*runner.AttentionItem{{MissionID: "m1"}}}, nil
		},
		runtimeAttention: func(context.Context) ([]registry.RuntimeSession, error) { return runtimes, err },
		runtimeFinished: func(context.Context) ([]nexus.FinishedRuntime, error) {
			return []nexus.FinishedRuntime{{Session: finishedSession("completed", ""), Reason: nexus.FinishReasonDone, Key: "k"}}, nil
		},
	}
}

func asking(id string) registry.RuntimeSession {
	return registry.RuntimeSession{
		RuntimeID: id, State: registry.StateRunning, AttentionKind: "needs_user", PromptKind: "yn",
		AttentionContext: "Seguir?", AttentionRevision: 1,
	}
}

func getWaiting(srv *Server) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	srv.handlePushWaiting(rec, httptest.NewRequest(http.MethodGet, "/api/v1/push/waiting", nil))
	return rec
}

func TestIconNumberCountsOnlyWhatWaitsForTheUser(t *testing.T) {
	answered := asking("r2")
	answered.AttentionSubmittedRevision = 1
	srv := waitingServer([]registry.RuntimeSession{asking("r1"), answered}, nil)
	rec := getWaiting(srv)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"waiting":2}` {
		t.Fatalf("one mission and one question wait: %d %s", rec.Code, rec.Body)
	}
	pending, ok := srv.pendingAttention(context.Background())
	if !ok || len(pending) != 3 || countWaiting(pending) != 2 {
		t.Fatalf("notices must carry the same number: %v %+v", ok, pending)
	}
}

func TestIconNumberIsNotZeroWhenUnknown(t *testing.T) {
	if rec := getWaiting(waitingServer(nil, errors.New("registry"))); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d %s", rec.Code, rec.Body)
	}
}

func TestNoticeCarriesTheIconNumber(t *testing.T) {
	notice := encodePushPayload("Claude", "loja · Fez uma pergunta", "/agents", "t", "r1")
	var got map[string]any
	if err := json.Unmarshal(withWaiting(notice, 0), &got); err != nil {
		t.Fatal(err)
	}
	if got["waiting"] != float64(0) || got["title"] != "Claude" || got["url"] != "/agents" {
		t.Fatalf("unexpected notice: %v", got)
	}
	if withWaiting(nil, 3) != nil {
		t.Fatal("a skipped device must stay skipped")
	}
}
