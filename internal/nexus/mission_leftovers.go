package nexus

import (
	"context"
	"log/slog"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const leftoverMissionReason = "left from before missions were turned on; resume it to continue"

// holdLeftoverMissions runs once per installation, the first time missions are
// on without anyone having chosen it. Work that was waiting since then is
// paused for the user to decide. The choice is then saved, so later restarts
// recover running missions as usual.
func (n *Nexus) holdLeftoverMissions(ctx context.Context) {
	saved, err := readFeatureSettings()
	if enabled, source := resolveFeature(FeatureMissions, saved, err); !enabled || source != FeatureFromDefault {
		return
	}
	st, err := n.OpenProject()
	if err != nil {
		return
	}
	runs, err := n.Runner().ListRuns(ctx)
	if err != nil {
		slog.Warn("leftover missions could not be checked", "error", err)
		return
	}
	for _, run := range runs {
		if run == nil || runner.IsTerminalState(run.State) || run.State == runner.StatePaused || run.State == runner.StateBlockedNeedsUser {
			continue
		}
		if _, err := n.Runner().PauseRun(ctx, run.ID, leftoverMissionReason); err != nil {
			slog.Warn("leftover mission could not be paused", "run", run.ID, "error", err)
		}
	}
	schedules, err := st.ListMissionSchedules("")
	if err != nil {
		slog.Warn("leftover schedules could not be checked", "error", err)
		return
	}
	for _, schedule := range schedules {
		if schedule.Status == store.SchedulePending {
			_ = st.FailMissionSchedule(schedule.ID, "left from before missions were turned on; schedule it again")
		}
	}
	if err := SetAdvancedFeature(FeatureMissions, true); err != nil {
		slog.Warn("missions setting could not be saved", "error", err)
	}
}
