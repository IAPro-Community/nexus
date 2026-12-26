package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func finishedSession(kind, reason string) registry.RuntimeSession {
	return registry.RuntimeSession{
		RuntimeID: "01FINISH", ProviderID: "claude", Workspace: "/home/someone/loja", Transport: "mock",
		State: registry.StateRunning, AttentionKind: kind, AttentionReason: reason, AttentionSource: "SIGNALLED", //nolint:misspell // Canonical Registry protocol enum.
		AttentionContext: "segredo da conversa", Title: "segredo da conversa", DynamicTitle: "segredo da conversa",
		ProjectID: "p1",
	}
}

func TestPhoneHearsOnceThatAnAgentFinished(t *testing.T) {
	var delivered atomic.Int32
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		delivered.Add(1)
		w.WriteHeader(http.StatusCreated)
	}))
	defer relay.Close()
	svc := testPushService(t)
	svc.client = relay.Client()
	svc.remoteClient = relay.Client()
	if err := svc.SubscribeDevice(testSubscription(t, relay.URL)); err != nil {
		t.Fatal(err)
	}
	sess, now := finishedSession("working", "WORKING"), time.Unix(1000, 0)
	watcher := nexus.NewAgentFinishWatcher()
	srv := &Server{push: svc, runtimeFinished: func(context.Context) ([]nexus.FinishedRuntime, error) {
		return watcher.Observe([]registry.RuntimeSession{sess}, now), nil
	}}
	tracker := newAttentionTracker()
	poll := func(after time.Duration) { now = now.Add(after); srv.pollAttention(context.Background(), tracker) }
	poll(0)
	sess = finishedSession("completed", "TASK_COMPLETED")
	poll(40 * time.Second)
	poll(5 * time.Second)
	poll(5 * time.Second)
	if got := delivered.Load(); got != 1 {
		t.Fatalf("%d notifications, want 1", got)
	}
}

func TestFinishedNoticeNamesOnlyAgentAndFolder(t *testing.T) {
	item := snapshotFromFinished(nexus.FinishedRuntime{Session: withAgentName(finishedSession("completed", "TASK_COMPLETED")), Reason: nexus.FinishReasonDone, Key: "k"})
	raw := attentionPushPayload(item, PushSubscription{Language: "pt-BR", IncludeQuestion: true})
	var got map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["title"] != "Claude" || got["body"] != "loja · Terminou a atividade" || strings.Contains(string(raw), "segredo") || strings.Contains(string(raw), "someone") {
		t.Fatalf("unexpected notice: %s", raw)
	}
}

func TestDesktopNoticeOfAFinishedAgent(t *testing.T) {
	previous := localization.Current()
	localization.Set("pt-BR")
	t.Cleanup(func() { localization.Set(previous) })
	recorder := &notify.Recorder{}
	notify.SetDefault(notify.NewThrottled(recorder, 0))
	defer notify.SetDefault(nil)
	srv := &Server{runtimeFinished: func(context.Context) ([]nexus.FinishedRuntime, error) {
		return []nexus.FinishedRuntime{{Session: withAgentName(finishedSession("completed", "")), Reason: nexus.FinishReasonDone, Key: "desktop-notice"}}, nil
	}}
	srv.announceFinished(context.Background())
	srv.announceFinished(context.Background())
	if len(recorder.Payloads) != 1 || recorder.Payloads[0].Title != "Nexus · Claude concluiu a tarefa" || recorder.Payloads[0].Body != "loja" {
		t.Fatalf("unexpected desktop notices: %+v", recorder.Payloads)
	}
}
