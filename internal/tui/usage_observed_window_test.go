package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestUsageObservedWindowsAcrossWidths(t *testing.T) {
	remaining := 75.0
	view := quota.BuildQuotaView(model.UsageSnapshot{ProviderID: "codex", ProfileID: "synthetic", Status: model.UsageLive, Source: model.SourceOfficialAPI, FetchedAt: time.Now(), Windows: []model.UsageWindow{{Kind: "window_90m", Group: "claude_gpt", RemainingPercent: &remaining}}}, "", "")
	rows := BuildUsageRowsForTest("codex", "synthetic", view, model.AccountInfo{Authenticated: true, Health: model.HealthHealthy}, nil)
	for _, width := range []int{60, 90, 140} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			m := newUnifiedUsageModel(UnifiedUsageOptions{Rows: rows})
			updated, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
			m = updated.(usageTableModel)
			output := m.View()
			if !strings.Contains(output, "90") || !strings.Contains(output, "75%") {
				t.Fatalf("observed 90-minute window must be visible at width %d: %s", width, output)
			}
			for _, line := range strings.Split(output, "\n") {
				if lipgloss.Width(line) > width {
					t.Fatalf("line exceeds width %d: %q", width, line)
				}
			}
		})
	}
}
