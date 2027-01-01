package web

import (
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// What a person with a share link receives. It names who is working and what it
// cost, never an account, a provider, a session, a task or a folder.
type sharedView struct {
	ProjectID    string                  `json:"project_id"`
	ProjectName  string                  `json:"project_name"`
	Role         string                  `json:"role"`
	Agents       []sharedAgent           `json:"agents"`
	Observations []sharedCostObservation `json:"observations"`
	// Truncated: older records exist, so a total of these is not the total.
	Truncated bool `json:"truncated,omitempty"`
}

type sharedAgent struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	State      string `json:"state"`
	ObservedAt string `json:"observed_at,omitempty"`
}

type sharedCostObservation struct {
	ID           string    `json:"id"`
	AgentID      string    `json:"agent_id,omitempty"`
	InputTokens  *int64    `json:"input_tokens,omitempty"`
	OutputTokens *int64    `json:"output_tokens,omitempty"`
	DurationMS   int64     `json:"duration_ms"`
	CostMicroUSD *int64    `json:"cost_microusd,omitempty"`
	CostKind     string    `json:"cost_kind"`
	Status       string    `json:"status,omitempty"`
	ObservedAt   time.Time `json:"observed_at"`
}

// sharedAgents lists the agents a grant covers, with their observed state.
func (h *NexusHandler) sharedAgents(st *store.Store, projectID, onlyAgent string) ([]sharedAgent, error) {
	agents, err := st.ListAgents(projectID)
	if err != nil {
		return nil, err
	}
	shared := []sharedAgent{}
	for _, agent := range agents {
		if onlyAgent != "" && agent.ID != onlyAgent {
			continue
		}
		view := sharedAgent{ID: agent.ID, Name: agent.Name, Role: agent.Role, State: "unknown"}
		if observed, _, err := h.observeAgent(agent.ID, projectID); err == nil {
			view.ObservedAt = observed.ObservedAt
			switch observed.ProcessState {
			case "LIVE":
				view.State = observed.AgentState
			case "NOT_LIVE":
				view.State = "stopped"
			}
		}
		shared = append(shared, view)
	}
	return shared, nil
}

func sharedCosts(observations []store.CostObservation) []sharedCostObservation {
	costs := make([]sharedCostObservation, 0, len(observations))
	for _, item := range observations {
		costs = append(costs, sharedCostObservation{
			ID: item.ID, AgentID: item.AgentID,
			InputTokens: item.InputTokens, OutputTokens: item.OutputTokens,
			DurationMS: item.DurationMS, CostMicroUSD: item.CostMicroUSD, CostKind: item.CostKind,
			Status: item.Status, ObservedAt: item.ObservedAt,
		})
	}
	return costs
}
