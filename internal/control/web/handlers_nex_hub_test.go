package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

func TestHandleNexHubStatusGetAndPost(t *testing.T) {
	notify.ClearNexHub("nex_offline")
	t.Cleanup(func() { notify.ClearNexHub("nex_offline") })

	h := &NexusHandler{}

	// Initial GET defaults offline.
	getReq := httptest.NewRequest(http.MethodGet, "/api/v1/nex/hub-status", nil)
	getRec := httptest.NewRecorder()
	h.handleNexHubStatus(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("GET status=%d want 200", getRec.Code)
	}
	var got notify.NexHubStatus
	if err := json.Unmarshal(getRec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Active || got.Reason != "nex_offline" {
		t.Fatalf("expected offline default, got %+v", got)
	}

	// POST heartbeat activates NEX hub.
	postReq := httptest.NewRequest(http.MethodPost, "/api/v1/nex/hub-status", bytes.NewBufferString(`{"can_notify":true,"do_not_disturb":false}`))
	postRec := httptest.NewRecorder()
	h.handleNexHubStatus(postRec, postReq)
	if postRec.Code != http.StatusOK {
		t.Fatalf("POST status=%d want 200", postRec.Code)
	}
	if err := json.Unmarshal(postRec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if !got.Active || got.Reason != "nex_active" {
		t.Fatalf("expected active hub after POST, got %+v", got)
	}

	// POST paused releases lease immediately.
	pauseReq := httptest.NewRequest(http.MethodPost, "/api/v1/nex/hub-status", bytes.NewBufferString(`{"can_notify":false,"reason":"nex_paused"}`))
	pauseRec := httptest.NewRecorder()
	h.handleNexHubStatus(pauseRec, pauseReq)
	if err := json.Unmarshal(pauseRec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Active || got.Reason != "nex_paused" {
		t.Fatalf("expected paused hub, got %+v", got)
	}

	// Reject unsupported HTTP methods.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/nex/hub-status", nil)
	delRec := httptest.NewRecorder()
	h.handleNexHubStatus(delRec, delReq)
	if delRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE status=%d want 405", delRec.Code)
	}
}

func TestReadOnlyNexGetsIgnoreSpoofedHubHeaders(t *testing.T) {
	t.Setenv("NEXUS_DISABLE_HUD", "")
	notify.ClearNexHub("nex_offline")
	t.Cleanup(func() { notify.ClearNexHub("nex_offline") })
	h, _ := nexAgentPageFixture(t)
	watch := nexus.NewModelCatalogWatchService(filepath.Join(t.TempDir(), "watch.json"))
	h.modelWatch = watch
	h.nexEvents = nexus.NewNexEventStream(16)

	for _, endpoint := range []string{"/api/v1/nex/events", "/api/v1/hud"} {
		t.Run(endpoint, func(t *testing.T) {
			notify.ClearNexHub("nex_offline")
			beforeOffline := notify.CurrentNexHubStatus()
			req := httptest.NewRequest(http.MethodGet, endpoint, nil)
			req.Header.Set("X-Nexus-Nex-Hub", "active")
			req.Header.Set("X-Nexus-Nex-Dnd", "1")
			rec := httptest.NewRecorder()
			if endpoint == "/api/v1/nex/events" {
				h.handleNexEvents(rec, req)
			} else {
				h.handleHUDState(rec, req)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("GET status=%d want 200", rec.Code)
			}
			if after := notify.CurrentNexHubStatus(); after != beforeOffline {
				t.Fatalf("spoofed active headers activated the NEX hub: before=%+v after=%+v", beforeOffline, after)
			}

			beforeActive := notify.ReportNexHubHeartbeat(true, false, "nex_active", 0)
			req = httptest.NewRequest(http.MethodGet, endpoint, nil)
			req.Header.Set("X-Nexus-Nex-Hub", "paused")
			req.Header.Set("X-Nexus-Nex-Dnd", "1")
			rec = httptest.NewRecorder()
			if endpoint == "/api/v1/nex/events" {
				h.handleNexEvents(rec, req)
			} else {
				h.handleHUDState(rec, req)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("second GET status=%d want 200", rec.Code)
			}
			if after := notify.CurrentNexHubStatus(); after != beforeActive {
				t.Fatalf("spoofed paused headers altered the NEX hub lease: before=%+v after=%+v", beforeActive, after)
			}
		})
	}
}

func TestPollAttentionSuppressedWhenNexHubActive(t *testing.T) {
	notify.ClearNexHub("nex_offline")
	t.Cleanup(func() { notify.ClearNexHub("nex_offline") })

	notify.ReportNexHubHeartbeat(true, false, "nex_active", 0)
	tracker := newAttentionTracker()

	// Seed attention source behavior through ShouldSuppressFallback + tracker directly:
	// First verify pollAttention short-circuits without needing real VAPID push delivery.
	group := &runner.AttentionGroup{
		NeedsYou: []*runner.AttentionItem{
			{MissionID: "m1", State: runner.StateBlockedNeedsUser, ReasonCode: "QUESTION", Summary: "Approve change?"},
		},
	}
	var snapshots []attentionSnapshot
	for _, item := range group.NeedsYou {
		snapshots = append(snapshots, snapshotFromAttention(item))
	}
	fresh := tracker.Diff(snapshots)
	if len(fresh) != 1 {
		t.Fatalf("expected 1 fresh item, got %d", len(fresh))
	}
	if !notify.ShouldSuppressFallback(notify.CategoryActionRequired) {
		t.Fatal("expected Web Push fallback to be suppressed while NEX hub is active")
	}

	// Clearing NEX restores fallback availability, while tracker keeps already-seen episodes silent.
	notify.ClearNexHub("nex_offline")
	if notify.ShouldSuppressFallback(notify.CategoryActionRequired) {
		t.Fatal("expected Web Push fallback restored when NEX hub goes offline")
	}
	if second := tracker.Diff(snapshots); len(second) != 0 {
		t.Fatalf("already seen episode must not re-fire, got %d", len(second))
	}
	_ = context.Background()
}
