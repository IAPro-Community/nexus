package web

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func quotaAccount(left float64, resetAt time.Time) []nexus.HUDProvider {
	return []nexus.HUDProvider{{
		Provider: "claude", Profile: "ia2", Freshness: "LIVE",
		LimitingWindow: &nexus.HUDWindow{Status: "OK", RemainingPercent: &left, ResetAt: &resetAt},
	}}
}

func TestQuotaPushTellsEachLevelOnce(t *testing.T) {
	now := time.Now()
	reset := now.Add(time.Hour)
	all := func(notify.Category) bool { return true }
	tracker := newQuotaPushTracker()
	step := func(name string, accounts []nexus.HUDProvider, at time.Time, enabled func(notify.Category) bool, want quotaLevel) {
		t.Helper()
		got := quotaUnknown
		if fresh := tracker.Diff(accounts, at, enabled); len(fresh) > 0 {
			got = fresh[0].level
		}
		if got != want {
			t.Fatalf("%s: level %d, want %d", name, got, want)
		}
	}
	step("starting point", quotaAccount(60, reset), now, all, quotaUnknown)
	step("runs low", quotaAccount(20, reset), now, all, quotaLow)
	step("still low", quotaAccount(8, reset), now, all, quotaUnknown)
	step("moves around the mark", quotaAccount(26, reset), now, all, quotaUnknown)
	step("low again", quotaAccount(24, reset), now, all, quotaUnknown)
	step("agent closed", nil, now, all, quotaUnknown)
	step("agent reopened", quotaAccount(7, reset), now, all, quotaUnknown)
	step("limit, silenced", quotaAccount(0, reset), now, func(notify.Category) bool { return false }, quotaUnknown)
	step("limit, told afterwards", quotaAccount(0, reset), now, all, quotaExhausted)
	step("limit is not low again", quotaAccount(3, reset), now, all, quotaUnknown)
	later := now.Add(2 * time.Hour)
	step("reading from before the renewal", quotaAccount(0, reset), later, all, quotaUnknown)
	step("low in the next cycle", quotaAccount(10, later.Add(time.Hour)), later, all, quotaLow)
	step("room again", quotaAccount(90, later.Add(time.Hour)), later, all, quotaUnknown)
	step("low once more", quotaAccount(10, later.Add(time.Hour)), later, all, quotaLow)

	restarted := newQuotaPushTracker()
	if fresh := restarted.Diff(quotaAccount(0, reset), now, all); len(fresh) != 0 {
		t.Fatalf("a restart repeated old news: %+v", fresh)
	}
	blocked := []nexus.HUDProvider{{Provider: "codex", Profile: "a", Freshness: "UNKNOWN", RateLimited: true}}
	if fresh := restarted.Diff(blocked, now, all); len(fresh) != 1 || fresh[0].level != quotaExhausted {
		t.Fatalf("a blocked account must be told: %+v", fresh)
	}
}

func TestQuotaPushText(t *testing.T) {
	now := time.Date(2026, 3, 4, 10, 0, 0, 0, time.Local)
	today, nextWeek := now.Add(8*time.Hour+30*time.Minute), now.AddDate(0, 0, 7)
	low := quotaNotice{key: "k", provider: "claude", profile: "ia2", level: quotaLow, left: 12.4, resetAt: &today}
	out := quotaNotice{key: "k", provider: "claude", profile: "someone@example.com", level: quotaExhausted, resetAt: &nextWeek}
	for _, tc := range []struct {
		notice     quotaNotice
		lang, body string
	}{
		{low, "pt-BR", "Resta 12% do limite · renova 18:30"},
		{low, "en", "12% of the limit left · renews 18:30"},
		{low, "es", "Queda 12% del límite · se renueva 18:30"},
		{out, "pt-BR", "Chegou ao limite · renova 11/03 10:00"},
		{out, "en", "Reached its limit · renews Mar 11 10:00"},
	} {
		raw := quotaPushPayload(tc.notice, PushSubscription{Language: tc.lang}, now)
		var got map[string]string
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got["body"] != tc.body || got["url"] != pushAgentsRoute || strings.Contains(string(raw), "example.com") {
			t.Errorf("%s: %s", tc.lang, raw)
		}
		if !strings.HasPrefix(got["title"], "Claude · ") {
			t.Errorf("the notice must name the account: %s", raw)
		}
	}
}

func TestPollQuotaRetriesUntilAPhoneReceives(t *testing.T) {
	var status, hits atomic.Int32
	status.Store(http.StatusInternalServerError)
	relay := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(int(status.Load()))
	}))
	defer relay.Close()
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	svc, err := newPushService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Subscribe(relay.URL+"/push/1", base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes()),
		base64.RawURLEncoding.EncodeToString(make([]byte, 16))); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	left := 80.0
	srv := &Server{push: svc, accountsInUse: func(context.Context) ([]nexus.HUDProvider, error) {
		return quotaAccount(left, now.Add(time.Hour)), nil
	}}
	tracker := newQuotaPushTracker()
	poll := func() int { return srv.pollQuota(context.Background(), tracker, now) }
	if poll() != 0 || hits.Load() != 0 {
		t.Fatal("an account with room must stay silent")
	}
	left = 0
	if poll() != 0 || hits.Load() == 0 {
		t.Fatal("the failed delivery must have been attempted")
	}
	status.Store(http.StatusCreated)
	if got := poll(); got != 1 {
		t.Fatalf("delivered %d after the relay came back, want 1", got)
	}
	if got := poll(); got != 0 {
		t.Fatalf("repeated %d times", got)
	}
}
