package app

import (
	"errors"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/web"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// usageHistorySource feeds the terminal with the recorded history of the
// observation it is showing.
type usageHistorySource struct{ history *nexus.UsageHistory }

func (s usageHistorySource) Forecasts(provider, name string, now time.Time) map[string]quota.WindowForecast {
	return s.history.Forecasts(profile.GetUsageSnapshot(provider, name), now)
}

func (s usageHistorySource) Trend(provider, name string, now time.Time) map[string][]float64 {
	return s.history.Trend(profile.GetUsageSnapshot(provider, name), now)
}

// managerURL points at the Manager of the running Nexus, keeping the sign-in
// fragment that `nexus web open` uses.
func managerURL(state web.ListenState) string {
	target := strings.TrimRight(state.URL, "/") + "/manager"
	if !state.ManagerInternal && state.BootstrapToken != "" {
		target += "#nexus_bootstrap=" + state.BootstrapToken
	}
	return target
}

func openManager() error {
	state, err := web.ReadListenState()
	if err != nil {
		return errors.New(localization.T("web.reopenNotRunning", map[string]any{
			"Start": progName() + " web", "Open": progName() + " web open",
		}))
	}
	return web.OpenBrowser(managerURL(state))
}
