package quota

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestCodexKnownWindowDoesNotHideUnknownConstraint(t *testing.T) {
	remaining := 80.0
	view := BuildQuotaView(model.UsageSnapshot{
		ProviderID: "codex", Status: model.UsageLive, FetchedAt: time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "weekly", RemainingPercent: &remaining},
			{Kind: "unknown", RemainingPercent: &remaining},
		},
	}, "", "")
	got := EvaluateEligibility(EligibilityInput{View: view, Authenticated: true, Health: "healthy"})
	if got.Eligible || got.Reason != ReasonUnknownQuota {
		t.Fatalf("incomplete quota must be ineligible, got %+v", got)
	}
}

// TestCodexUnscoredWindowDoesNotHideMeasuredCapacity keeps a current partial
// observation routable: a slot with no percentage has no capacity claim and
// must not veto the measured window, while a duration-unknown window with a
// measurement still does (TestCodexKnownWindowDoesNotHideUnknownConstraint).
func TestCodexUnscoredWindowDoesNotHideMeasuredCapacity(t *testing.T) {
	remaining := 80.0
	view := BuildQuotaView(model.UsageSnapshot{
		ProviderID: "codex", Status: model.UsageLive, Source: model.SourceObservation,
		FetchedAt: time.Now(),
		Windows: []model.UsageWindow{
			{Kind: "5h"},
			{Kind: "weekly", RemainingPercent: &remaining},
		},
	}, "", "")
	got := EvaluateEligibility(EligibilityInput{View: view, Authenticated: true, Health: "healthy"})
	if !got.Eligible {
		t.Fatalf("measured capacity must stay routable beside an unscored slot, got %+v", got)
	}
}

func TestEvaluateEligibilityGates(t *testing.T) {
	live := QuotaView{Status: "LIVE", Source: string(model.SourceOfficialAPI), FetchedAt: time.Now(), Available: true}

	cases := []struct {
		name string
		in   EligibilityInput
		want EligibilityReason
		ok   bool
	}{
		{
			name: "live ok",
			in:   EligibilityInput{View: live, Authenticated: true, Health: "healthy"},
			want: ReasonOK,
			ok:   true,
		},
		{
			name: "outdated estimated capacity cannot steer automatic routing",
			in: EligibilityInput{
				View:          QuotaView{Status: "ESTIMATED", Available: true, FetchedAt: time.Now().Add(-25 * 24 * time.Hour)},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonUnknownQuota,
			ok:   false,
		},
		{
			name: "current authentication gate takes precedence over stale quota",
			in: EligibilityInput{
				View:          QuotaView{Status: "LIVE", Available: true, FetchedAt: time.Now().Add(-25 * 24 * time.Hour)},
				Authenticated: false,
				Health:        "healthy",
			},
			want: ReasonNotAuthenticated,
			ok:   false,
		},
		{
			name: "outdated official rate limit is no longer a current block",
			in: EligibilityInput{
				View:          QuotaView{Status: "RATE_LIMITED", Available: false, FetchedAt: time.Now().Add(-25 * 24 * time.Hour), AvailReasons: AvailReasons{RateLimited: true}},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonUnknownQuota,
			ok:   false,
		},
		{
			name: "fresh estimate does not authorize automatic routing",
			in: EligibilityInput{
				View:          QuotaView{Status: "ESTIMATED", Available: true, FetchedAt: time.Now().Add(-1 * time.Minute)},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonUnknownQuota,
			ok:   false,
		},
		{
			name: "unknown auto",
			in: EligibilityInput{
				View:          QuotaView{Status: "UNKNOWN", Available: false, AvailReasons: AvailReasons{UnknownQuota: true}},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonUnknownQuota,
			ok:   false,
		},
		{
			name: "unknown explicit available",
			in: EligibilityInput{
				View:              QuotaView{Status: "UNKNOWN", Available: true, AvailReasons: AvailReasons{UnknownQuota: true}},
				Authenticated:     true,
				Health:            "healthy",
				ExplicitSelection: true,
			},
			want: ReasonUnknownQuota,
			ok:   true,
		},
		{
			name: "exhausted unavailable",
			in: EligibilityInput{
				View: QuotaView{
					Status:       "LIVE",
					Source:       string(model.SourceOfficialAPI),
					FetchedAt:    time.Now(),
					Available:    false,
					AvailReasons: AvailReasons{ExhaustedWindows: []string{"weekly", "claude_weekly"}},
				},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonExhausted,
			ok:   false,
		},
		{
			name: "partial exhaustion remains eligible",
			in: EligibilityInput{
				View: QuotaView{
					Status:       "CACHED",
					Source:       string(model.SourceOfficialAPI),
					FetchedAt:    time.Now(),
					Available:    true,
					AvailReasons: AvailReasons{ExhaustedWindows: []string{"5h"}},
				},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonOK,
			ok:   true,
		},
		{
			name: "unsupported quota cannot authorize automatic routing",
			in: EligibilityInput{
				View:          QuotaView{Status: "UNSUPPORTED", Available: false, AvailReasons: AvailReasons{UnknownQuota: true}},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonUnsupportedQuota,
			ok:   false,
		},
		{
			name: "unsupported quota allows explicit selection",
			in: EligibilityInput{
				View:              QuotaView{Status: "UNSUPPORTED", Available: false, AvailReasons: AvailReasons{UnknownQuota: true}},
				Authenticated:     true,
				Health:            "healthy",
				ExplicitSelection: true,
			},
			want: ReasonUnsupportedQuota,
			ok:   true,
		},
		{
			name: "auth-required reason overrides unsupported quota",
			in: EligibilityInput{
				View:          QuotaView{Status: "UNSUPPORTED", Available: false, AvailReasons: AvailReasons{AuthRequired: true, UnknownQuota: true}},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonUnavailable,
			ok:   false,
		},
		{
			name: "unavailable",
			in:   EligibilityInput{View: live, Authenticated: true, Health: "unavailable"},
			want: ReasonUnavailable,
			ok:   false,
		},
		{
			name: "rate limited",
			in: EligibilityInput{
				View:          QuotaView{Status: "RATE_LIMITED", Available: false, AvailReasons: AvailReasons{RateLimited: true}},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonRateLimited,
			ok:   false,
		},
		{
			name: "rate-limited health blocks measured quota",
			in:   EligibilityInput{View: live, Authenticated: true, Health: "rate_limited"},
			want: ReasonRateLimited,
			ok:   false,
		},
		{
			name: "error status cannot be routed despite cached availability",
			in: EligibilityInput{
				View:          QuotaView{Status: "ERROR", Available: true, FetchedAt: time.Now()},
				Authenticated: true,
				Health:        "healthy",
			},
			want: ReasonUnavailable,
			ok:   false,
		},
		{
			name: "degraded still eligible",
			in:   EligibilityInput{View: live, Authenticated: true, Health: "degraded"},
			want: ReasonOK,
			ok:   true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := EvaluateEligibility(tc.in)
			if got.Reason != tc.want || got.Eligible != tc.ok {
				t.Fatalf("got eligible=%v reason=%s want eligible=%v reason=%s", got.Eligible, got.Reason, tc.ok, tc.want)
			}
			if strings.Contains(tc.name, "unsupported quota") && got.CapacityEvidence != "OPAQUE" {
				t.Fatalf("unsupported capacity evidence=%q want OPAQUE", got.CapacityEvidence)
			}
			if strings.Contains(tc.name, "fresh estimate") && got.CapacityEvidence != "UNKNOWN" {
				t.Fatalf("estimated capacity evidence=%q want UNKNOWN", got.CapacityEvidence)
			}
			if tc.name == "unknown auto" && got.CapacityEvidence != "UNKNOWN" {
				t.Fatalf("unknown capacity evidence=%q want UNKNOWN", got.CapacityEvidence)
			}
		})
	}
}

func TestManualSelectionWithAnOldReading(t *testing.T) {
	old, later, past := time.Now().Add(-2*DefaultTTL), time.Now().Add(time.Hour), time.Now().Add(-time.Minute)
	view := func(status string, remaining float64, reset time.Time) QuotaView {
		return QuotaView{
			Provider: "claude", Status: status, Source: string(model.SourceOfficialAPI), FetchedAt: old, Available: remaining > 0,
			ModelGroups: []ModelGroup{{Key: "claude", Windows: []Window{{Kind: "weekly", Status: "LIVE", Remaining: remaining, ResetTime: &reset}}}},
		}
	}
	for name, tc := range map[string]struct {
		view           QuotaView
		manual, chosen bool
	}{
		"with capacity":         {view("CACHED", 60, later), true, true},
		"automatic":             {view("CACHED", 60, later), false, false},
		"exhausted until later": {view("CACHED", 0, later), true, false},
		"exhausted but renewed": {view("CACHED", 0, past), true, true},
		"old block":             {view("RATE_LIMITED", 30, later), true, true},
	} {
		got := EvaluateEligibility(EligibilityInput{View: tc.view, Authenticated: true, Health: "healthy", ExplicitSelection: tc.manual})
		if got.Eligible != tc.chosen {
			t.Errorf("%s: %+v", name, got)
		}
	}
}

func TestBuildQuotaViewAndEligibilityPropagateAuthRequired(t *testing.T) {
	view := BuildQuotaView(model.UsageSnapshot{
		ProviderID:     "codex",
		ProfileID:      "codex",
		Status:         model.UsageError,
		Source:         model.SourceOfficialAPI,
		FetchedAt:      time.Now(),
		DiagnosticCode: "AUTH_REQUIRED",
		Error:          "sessão expirada — faça login novamente",
	}, "user@example.com", "ChatGPT Plus")

	if view.Available {
		t.Fatal("expected view.Available=false when DiagnosticCode=AUTH_REQUIRED")
	}
	if !view.AvailReasons.AuthRequired {
		t.Fatal("expected AvailReasons.AuthRequired=true")
	}
	if view.AvailReasons.UnknownQuota {
		t.Fatal("expected AvailReasons.UnknownQuota=false when DiagnosticCode=AUTH_REQUIRED")
	}

	elig := EvaluateEligibility(EligibilityInput{
		View:          view,
		Authenticated: true,
		Health:        string(model.HealthHealthy),
	})
	if elig.Eligible {
		t.Fatal("expected eligible=false for AUTH_REQUIRED snapshot")
	}
	if elig.Reason != ReasonAuthRequired {
		t.Fatalf("reason=%s want %s", elig.Reason, ReasonAuthRequired)
	}
}
