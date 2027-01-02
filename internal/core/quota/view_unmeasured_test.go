package quota

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func TestUnmeasuredLimitedWindowDoesNotInventBar(t *testing.T) {
	zero := 0.0
	for _, tc := range []struct {
		name         string
		windows      []model.UsageWindow
		wantMeasured bool
	}{
		{name: "no windows"},
		{name: "missing percentage", windows: []model.UsageWindow{{Kind: "weekly"}}},
		{name: "measured zero", windows: []model.UsageWindow{{Kind: "weekly", RemainingPercent: &zero}}, wantMeasured: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := BuildQuotaView(model.UsageSnapshot{ProviderID: "codex", Status: model.UsageRateLimited, FetchedAt: time.Now(), Windows: tc.windows}, "", "")
			if len(view.ModelGroups) != 1 || len(view.ModelGroups[0].Windows) != 1 {
				t.Fatalf("unexpected view: %+v", view)
			}
			window := view.ModelGroups[0].Windows[0]
			if strings.Contains(window.Bar, "0%") != tc.wantMeasured {
				t.Fatalf("bar %q misrepresents measured=%t", window.Bar, tc.wantMeasured)
			}
		})
	}
}

func TestUnmeasuredStatusIsPreservedWithoutWindows(t *testing.T) {
	for _, tc := range []struct {
		status model.UsageStatus
		label  string
	}{
		{model.UsageRateLimited, "LIMITED"},
		{model.UsageError, "ERROR"},
		{model.UsageUnsupported, "UNSUPPORT"},
	} {
		t.Run(string(tc.status), func(t *testing.T) {
			view := BuildQuotaView(model.UsageSnapshot{ProviderID: "agy", Status: tc.status, FetchedAt: time.Now()}, "", "")
			if len(view.ModelGroups) != 1 || len(view.ModelGroups[0].Windows) != 1 {
				t.Fatalf("unexpected view: %+v", view)
			}
			if bar := view.ModelGroups[0].Windows[0].Bar; !strings.Contains(bar, tc.label) || strings.Contains(bar, "0%") {
				t.Fatalf("status %s without measurement must remain visible without zero: %q", tc.status, bar)
			}
		})
	}
}

func TestUnmeasuredBarsFollowTheirOwnGroup(t *testing.T) {
	zero := 0.0
	windows := []model.UsageWindow{
		{Group: "second", Kind: "5h", RemainingPercent: &zero},
		{Group: "first", Kind: "weekly"},
		{Group: "second", Kind: "weekly"},
	}
	view := BuildQuotaView(model.UsageSnapshot{ProviderID: "codex", Status: model.UsageRateLimited, FetchedAt: time.Now(), Windows: windows}, "", "")
	for _, group := range view.ModelGroups {
		for _, window := range group.Windows {
			wantMeasured := group.Key == "second" && window.Kind == "5h"
			if strings.Contains(window.Bar, "0%") != wantMeasured {
				t.Errorf("group %q window %q bar %q misrepresents measured=%t", group.Key, window.Kind, window.Bar, wantMeasured)
			}
		}
	}
}
