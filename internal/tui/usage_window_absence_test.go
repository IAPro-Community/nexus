package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
)

func TestUsageMissingPercentDoesNotBecomeZero(t *testing.T) {
	view := quota.BuildQuotaView(model.UsageSnapshot{ProviderID: "codex", ProfileID: "synthetic", Status: model.UsageLive, Source: model.SourceOfficialAPI, FetchedAt: time.Now(), Windows: []model.UsageWindow{{Kind: "weekly", Group: "claude_gpt"}}}, "", "")
	rows := BuildUsageRowsForTest("codex", "synthetic", view, model.AccountInfo{Authenticated: true}, nil)
	if len(rows) != 1 || len(rows[0].Windows) != 1 {
		t.Fatalf("missing observed window: %+v", rows)
	}
	cell := rows[0].Windows[0]
	if cell.Percent != nil || strings.Contains(cell.Value, "0%") {
		t.Fatalf("missing percentage fabricated zero: %+v", cell)
	}
}
