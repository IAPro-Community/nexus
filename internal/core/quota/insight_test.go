package quota

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

var insightNow = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

func insightWindow(kind, group string, remaining float64, reset *time.Time) model.UsageWindow {
	used := 100 - remaining
	return model.UsageWindow{Kind: kind, Group: group, RemainingPercent: &remaining, UsedPercent: &used, ResetTime: reset}
}

func in(d time.Duration) *time.Time { at := insightNow.Add(d); return &at }

func insightFor(status model.UsageStatus, code string, age time.Duration, forecasts map[string]WindowForecast, windows ...model.UsageWindow) AccountInsight {
	view := BuildQuotaView(model.UsageSnapshot{
		ProviderID: "claude", ProfileID: "p", Status: status, Source: model.SourceOfficialAPI,
		DiagnosticCode: code, FetchedAt: insightNow.Add(-age), Windows: windows,
	}, "a@example.com", "max")
	return BuildInsight(view, InsightInput{Authenticated: true, Now: insightNow, Forecasts: forecasts})
}

func TestInsightAccountStates(t *testing.T) {
	healthy := []model.UsageWindow{insightWindow("5h", "", 80, in(2*time.Hour)), insightWindow("weekly", "", 90, in(72*time.Hour))}
	cases := []struct {
		name   string
		got    AccountInsight
		state  AccountState
		action string
	}{
		{"fresh", insightFor(model.UsageLive, "", time.Minute, nil, healthy...), StateReady, ActionUse},
		{"last known but recent", insightFor(model.UsageEstimated, "", 10*time.Minute, nil, healthy...), StateReady, ActionUse},
		{"old reading", insightFor(model.UsageEstimated, "RENEWAL_FAILED", 2*time.Hour-time.Minute, nil, healthy...), StateStale, ActionRefresh},
		{"old reading, session open", insightFor(model.UsageEstimated, "PROFILE_LOCKED", time.Hour, nil, healthy...), StateStale, ActionWaitSession},
		{"low", insightFor(model.UsageLive, "", time.Minute, nil, insightWindow("5h", "", 12, in(time.Hour))), StateAttention, ActionUse},
		{"will run out", insightFor(model.UsageLive, "", time.Minute, map[string]WindowForecast{"/5h": {Status: ForecastExhausts}}, healthy...), StateAttention, ActionUse},
		{"exhausted", insightFor(model.UsageLive, "", time.Minute, nil, insightWindow("5h", "", 0, in(time.Hour))), StateExhausted, ActionWaitReset},
		{"rate limited", insightFor(model.UsageRateLimited, "", time.Minute, nil, healthy...), StateLimited, ActionWaitReset},
		{"login", insightFor(model.UsageError, "AUTH_REQUIRED", time.Minute, nil), StateLoginRequired, ActionLogin},
		{"nothing read", insightFor(model.UsageUnknown, "", 0, nil), StateNoData, ActionRefresh},
	}
	for _, tc := range cases {
		if tc.got.State != tc.state || tc.got.NextAction != tc.action {
			t.Errorf("%s: %s/%s want %s/%s", tc.name, tc.got.State, tc.got.NextAction, tc.state, tc.action)
		}
	}
	if StateStale.Rank() <= StateAttention.Rank() {
		t.Error("a stale reading must rank below every usable account")
	}
}

func TestInsightWindowPastItsLengthIsExpiredNotFull(t *testing.T) {
	got := insightFor(model.UsageEstimated, "", 17*time.Hour, nil, insightWindow("5h", "", 100, nil), insightWindow("weekly", "", 95, in(72*time.Hour)))
	if got.Windows[0].State != WindowExpired || got.Windows[0].Remaining != nil {
		t.Fatalf("5h window = %+v", got.Windows[0])
	}
	if got.State != StateStale {
		t.Fatalf("state=%s", got.State)
	}
}

func TestInsightUnusedWindowHasNotStarted(t *testing.T) {
	got := insightFor(model.UsageLive, "", time.Minute, nil, insightWindow("5h", "", 100, nil))
	if got.Windows[0].State != WindowNotStarted || got.State != StateReady {
		t.Fatalf("window=%s state=%s", got.Windows[0].State, got.State)
	}
}

func TestInsightPace(t *testing.T) {
	// 60% used with half of the window gone: 10 points above sustainable.
	fast := insightFor(model.UsageLive, "", 0, nil, insightWindow("5h", "", 40, in(150*time.Minute)))
	if fast.Windows[0].Pace == nil || *fast.Windows[0].Pace != 10 {
		t.Fatalf("pace=%v want 10", fast.Windows[0].Pace)
	}
	early := insightFor(model.UsageLive, "", 0, nil, insightWindow("5h", "", 99, in(5*time.Hour-5*time.Minute)))
	if early.Windows[0].Pace != nil {
		t.Fatalf("pace must stay hidden at the start of a window, got %v", *early.Windows[0].Pace)
	}
}

func TestInsightIndependentGroupsDoNotCancelEachOther(t *testing.T) {
	got := insightFor(model.UsageLive, "", 0, nil,
		insightWindow("5h", "gemini", 5, in(time.Hour)), insightWindow("claude_5h", "claude_gpt", 90, in(time.Hour)))
	if got.State != StateReady {
		t.Fatalf("state=%s", got.State)
	}
}

func TestInsightWeeklyForecastNeedsUseAheadOfTime(t *testing.T) {
	week := 7 * 24 * time.Hour
	weekly := func(used, elapsed float64) AccountInsight {
		left := time.Duration(float64(week) * (100 - elapsed) / 100)
		return insightFor(model.UsageLive, "", time.Minute,
			map[string]WindowForecast{"/weekly": {Status: ForecastExhausts}},
			insightWindow("weekly", "", 100-used, in(left)))
	}
	cases := []struct {
		name          string
		used, elapsed float64
		want          AccountState
	}{
		{"short burst with plenty left", 17, 79, StateReady},
		{"ahead of time", 60, 47, StateAttention},
		{"little left", 82, 95, StateAttention},
	}
	for _, tc := range cases {
		if got := weekly(tc.used, tc.elapsed); got.State != tc.want {
			t.Errorf("%s: %s want %s", tc.name, got.State, tc.want)
		}
	}
}
