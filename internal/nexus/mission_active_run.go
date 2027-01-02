package nexus

import (
	"fmt"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// ActiveMissionRunError refuses a second run of a plan that is still running or
// waiting for a decision: both would change the same code and spend twice.
type ActiveMissionRunError struct{ RunID string }

func (e *ActiveMissionRunError) Error() string {
	return fmt.Sprintf("this plan already has an unfinished run (%s): open it, or cancel it before starting again", e.RunID)
}

// requireNoActiveMissionRun must be called inside withMissionFeatureAdmission,
// whose lock also covers other Nexus processes, together with the creation.
func requireNoActiveMissionRun(st *store.Store, planID string) error {
	states, err := st.MissionRunStatesForPlan(planID)
	if err != nil {
		return fmt.Errorf("check unfinished runs of the plan: %w", err)
	}
	for id, state := range states {
		if !runner.IsTerminalState(runner.State(state)) {
			return &ActiveMissionRunError{RunID: id}
		}
	}
	return nil
}
