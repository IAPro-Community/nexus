package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

func getSummary(t *testing.T, srv *Server) (int, agentSummaryView, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.handleAgentSummary(rec, httptest.NewRequest(http.MethodGet, "/api/v1/agents/summary", nil))
	var view agentSummaryView
	_ = json.Unmarshal(rec.Body.Bytes(), &view)
	return rec.Code, view, rec.Body.String()
}

func measured(profile string, left float64, reset time.Duration) nexus.HUDProvider {
	at := time.Now().Add(reset)
	return nexus.HUDProvider{
		Provider: "claude", Profile: profile, Freshness: "LIVE",
		LimitingWindow: &nexus.HUDWindow{Status: "OK", RemainingPercent: &left, ResetAt: &at},
	}
}

func TestAgentSummaryTellsWhoNeedsALook(t *testing.T) {
	asks := asking("r1")
	asks.Env, asks.Binary = []string{"TOKEN=secret"}, "/secret/bin"
	srv := waitingServer([]registry.RuntimeSession{asks}, nil)
	srv.runtimeEnded = func(context.Context) ([]nexus.FinishedRuntime, error) {
		return []nexus.FinishedRuntime{{Session: withAgentName(finishedSession("error", "ERROR")), Reason: nexus.FinishReasonError, Key: "k", RuntimeOpen: true}}, nil
	}
	srv.accountsInUse = func(context.Context) ([]nexus.HUDProvider, error) {
		return []nexus.HUDProvider{measured("a", 40, time.Hour), measured("b", 12, time.Hour)}, nil
	}
	code, view, raw := getSummary(t, srv)
	if code != http.StatusOK || len(view.Waiting) != 1 || view.Missions != 1 || len(view.Finished) != 1 {
		t.Fatalf("unexpected summary: %d %s", code, raw)
	}
	if got := view.Finished[0]; !got.Failed || !got.RuntimeOpen || got.ProviderID != "claude" || got.Title != "Claude" || got.ProjectName != "loja" {
		t.Fatalf("unexpected end: %+v", got)
	}
	if view.Account == nil || view.Account.Profile != "b" {
		t.Fatalf("want the tightest account: %s", raw)
	}
	if strings.Contains(raw, "secret") || strings.Contains(raw, "segredo") {
		t.Fatalf("summary leaks what it must not: %s", raw)
	}
}

func TestAgentSummaryNeverSaysNobodyWaitsWhenItDoesNotKnow(t *testing.T) {
	if code, _, raw := getSummary(t, waitingServer(nil, errors.New("registry"))); code != http.StatusServiceUnavailable {
		t.Fatalf("got %d %s", code, raw)
	}
	srv := waitingServer(nil, nil)
	srv.accountsInUse = func(context.Context) ([]nexus.HUDProvider, error) { return nil, errors.New("store") }
	if code, view, raw := getSummary(t, srv); code != http.StatusOK || view.Account != nil {
		t.Fatalf("accounts must not break the summary: %d %s", code, raw)
	}
}

func TestAgentSummaryIncludesMissionTargetsAcrossProjects(t *testing.T) {
	srv := waitingServer(nil, nil)
	srv.attentionSource = func(context.Context) (*runner.AttentionGroup, error) {
		return &runner.AttentionGroup{NeedsYou: []*runner.AttentionItem{
			{MissionID: "mission-a", ProjectID: "project-a"},
			{MissionID: "mission-b", ProjectID: "project-b"},
			{MissionID: "mission-a", ProjectID: "project-a"},
		}}, nil
	}
	code, view, raw := getSummary(t, srv)
	if code != http.StatusOK || view.Missions != 2 || len(view.MissionTargets) != 2 {
		t.Fatalf("expected two unique cross-project mission targets: %d %s", code, raw)
	}
	if view.MissionTargets[0] != (missionTargetView{MissionID: "mission-a", ProjectID: "project-a"}) ||
		view.MissionTargets[1] != (missionTargetView{MissionID: "mission-b", ProjectID: "project-b"}) {
		t.Fatalf("mission targets lost their project identity: %+v", view.MissionTargets)
	}
}

func TestAgentSummaryKeepsFinishedItemsVisibleDuringQuietHours(t *testing.T) {
	now := time.Now().UTC()
	notify.SetCategoryPolicy(notify.Policy{
		Categories: map[notify.Category]bool{
			notify.CategoryCompletionRecovery: true,
			notify.CategoryCriticalFailure:    true,
		},
		QuietHoursEnabled:  true,
		QuietHoursStartUTC: now.Add(-time.Minute).Format("15:04"),
		QuietHoursEndUTC:   now.Add(time.Minute).Format("15:04"),
	})
	t.Cleanup(func() {
		notify.SetCategoryPolicy(notify.Policy{
			Categories: map[notify.Category]bool{
				notify.CategoryActionRequired:     true,
				notify.CategoryAuthPermission:     true,
				notify.CategoryCriticalFailure:    true,
				notify.CategoryQuotaExhausted:     true,
				notify.CategoryQuotaLow:           false,
				notify.CategoryCompletionRecovery: true,
				notify.CategoryRuntimeConnection:  false,
			},
			QuietHoursStartUTC:        "22:00",
			QuietHoursEndUTC:          "08:00",
			ExhaustedBypassQuietHours: true,
		})
	})

	srv := waitingServer(nil, nil)
	srv.runtimeEnded = srv.runtimeFinished
	code, view, raw := getSummary(t, srv)
	if code != http.StatusOK || len(view.Finished) != 1 {
		t.Fatalf("quiet hours must suppress popups without hiding completed work from the phone: %d %s", code, raw)
	}
}

func TestLowestAccount(t *testing.T) {
	unmeasured := measured("unknown", 1, time.Hour)
	unmeasured.Freshness = "UNKNOWN"
	blocked := nexus.HUDProvider{Provider: "claude", Profile: "blocked", Freshness: "UNKNOWN", RateLimited: true}
	for name, tc := range map[string]struct {
		accounts []nexus.HUDProvider
		want     string
	}{
		"room everywhere":     {[]nexus.HUDProvider{measured("a", 25, time.Hour)}, ""},
		"already reset":       {[]nexus.HUDProvider{measured("a", 3, -time.Minute)}, ""},
		"never measured":      {[]nexus.HUDProvider{unmeasured}, ""},
		"blocked comes first": {[]nexus.HUDProvider{measured("a", 3, time.Hour), blocked}, "blocked"},
	} {
		got := ""
		if low := lowestAccount(tc.accounts, time.Now()); low != nil {
			got = low.Profile
		}
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

func TestAccountsOfActiveAgentsOnly(t *testing.T) {
	sess := finishedSession("working", "WORKING")
	sess.ProfileID = "A"
	got := accountsOf([]registry.RuntimeSession{sess}, []nexus.HUDProvider{measured("a", 3, time.Hour), measured("idle", 1, time.Hour)})
	if len(got) != 1 || got[0].Profile != "a" {
		t.Fatalf("got %+v", got)
	}
}
