package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// buildCellFromSDK projects one snapshot window through the shared SDK builder
// and returns the table cell the modal and the table would show.
func buildCellFromSDK(t *testing.T, status model.UsageStatus, window model.UsageWindow) UsageWindowCell {
	t.Helper()
	view := quota.BuildQuotaView(model.UsageSnapshot{
		ProviderID: "codex", ProfileID: "synthetic", Status: status,
		Source: model.SourceOfficialAPI, FetchedAt: time.Now(),
		Windows: []model.UsageWindow{window},
	}, "", "")
	rows := BuildUsageRowsForTest("codex", "synthetic", view, model.AccountInfo{Authenticated: true}, nil)
	if len(rows) != 1 || len(rows[0].Windows) != 1 {
		t.Fatalf("expected one observed window, got %+v", rows)
	}
	return rows[0].Windows[0]
}

// TestUsageUnmeasuredRateLimitedWindowKeepsNoPercent covers the second half of
// the absence rule: a rate-limited window the provider blocked without numbers
// is a state, not a measured zero.
func TestUsageUnmeasuredRateLimitedWindowKeepsNoPercent(t *testing.T) {
	cell := buildCellFromSDK(t, model.UsageRateLimited, model.UsageWindow{Kind: "5h", Group: "claude_gpt"})
	if cell.Percent != nil {
		t.Fatalf("rate-limited window without a percentage fabricated one: %+v", cell)
	}
	if strings.Contains(cell.Value, "0%") {
		t.Fatalf("rate-limited window without a percentage displayed 0%%: %q", cell.Value)
	}
	if got := windowState(cell, time.Now()); got != windowLimited {
		t.Fatalf("state=%v want windowLimited", got)
	}
	if cell.Value != localization.T("tui.usage.windowStateLimited") {
		t.Fatalf("value=%q want the explicit limited label", cell.Value)
	}
}

// TestUsageMeasuredZeroStaysMeasured keeps the counter-case alive: a provider
// that really reported 0% must keep a measured zero and its numbers.
func TestUsageMeasuredZeroStaysMeasured(t *testing.T) {
	zero := 0.0
	cell := buildCellFromSDK(t, model.UsageLive, model.UsageWindow{Kind: "weekly", Group: "claude_gpt", RemainingPercent: &zero})
	if cell.Percent == nil || *cell.Percent != 0 {
		t.Fatalf("measured zero must survive: %+v", cell)
	}
	if !strings.Contains(cell.Value, "0%") {
		t.Fatalf("measured zero must be displayed as capacity: %q", cell.Value)
	}
	if got := windowState(cell, time.Now()); got != windowMeasured {
		t.Fatalf("state=%v want windowMeasured", got)
	}
}

// TestUsageWindowDetailLabelNeverLeaksTechnicalKind proves the detail modal
// names a duration or falls back to a translated generic label; a provider's
// internal kind must never reach the operator.
func TestUsageWindowDetailLabelNeverLeaksTechnicalKind(t *testing.T) {
	generic := localization.T("tui.usage.windowDetailUnknown")
	for _, kind := range []string{"vendor_primary_pool", "quota_bucket_7", "legacy_window_b"} {
		cell := newWindowCell(quota.Window{Kind: kind, Remaining: 40}, string(model.UsageLive), time.Now())
		got := windowDetailLabel(cell.Kind)
		if strings.Contains(got, kind) {
			t.Fatalf("detail label leaked the technical kind: %q", got)
		}
		if got != generic {
			t.Fatalf("detail label=%q want generic %q", got, generic)
		}
	}
	// A provider-reported duration still gets its explicit label.
	if got := windowDetailLabel("window_90m"); got != localization.T("tui.usage.windowDetailMinutes", map[string]any{"Count": 90}) {
		t.Fatalf("90-minute window must keep its explicit label, got %q", got)
	}
}

// TestUsageRefreshSummaryIsLocalized guards the status line shown after a
// refresh: an unresolved key reached the operator verbatim in every locale.
func TestUsageRefreshSummaryIsLocalized(t *testing.T) {
	previous := localization.Current()
	t.Cleanup(func() { localization.Set(previous) })
	for _, locale := range localization.Supported {
		localization.Set(locale)
		for _, key := range []string{"tui.usage.refreshed.updated", "tui.usage.quotaScrollHelp"} {
			got := localization.T(key, map[string]any{
				"Updated": 1, "Cached": 2, "Limited": 3, "Auth": 4,
				"Unsupported": 5, "Failed": 6,
			})
			if got == key {
				t.Fatalf("%s: %s is missing from the catalog", locale, key)
			}
			if strings.TrimSpace(got) == "" {
				t.Fatalf("%s: %s renders empty", locale, key)
			}
		}
	}
}
