package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
)

// handleMissionSchedules creates/lists/cancels durable Mission schedules.
func (h *NexusHandler) handleMissionSchedules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		items, err := h.nexus.ListMissionSchedules(r.Context(), strings.TrimSpace(r.URL.Query().Get("project_id")))
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		for i := range items {
			items[i].ContractJSON = publicScheduleContract(items[i].ContractJSON)
		}
		writeJSON(w, http.StatusOK, items)
	case http.MethodPost:
		var body struct {
			PlanID                string          `json:"plan_id"`
			PlanRevision          int             `json:"plan_revision"`
			Mode                  string          `json:"mode"`
			ScheduledFor          string          `json:"scheduled_for"`
			AfterRunID            string          `json:"after_run_id"`
			AgentID               string          `json:"agent_id"`
			CancelID              string          `json:"cancel_id"`
			CostConfirmationToken string          `json:"cost_confirmation_token"`
			Contract              json.RawMessage `json:"contract"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid body")
			return
		}
		contract, err := decodeScheduleContract(body.Contract)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid contract")
			return
		}
		if body.CancelID != "" {
			if err := h.nexus.CancelMissionSchedule(r.Context(), body.CancelID); err != nil {
				writeError(w, http.StatusConflict, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, map[string]bool{"canceled": true})
			return
		}
		// Allow cancellation of an existing schedule even with Missions off.
		if !optionalFeatureEnabled(featureMissions) {
			optionalFeatureUnavailable(w, featureMissions)
			return
		}
		var when *time.Time
		if strings.TrimSpace(body.ScheduledFor) != "" {
			parsed, err := time.Parse(time.RFC3339, body.ScheduledFor)
			if err != nil {
				writeError(w, http.StatusBadRequest, "scheduled_for must be RFC3339")
				return
			}
			when = &parsed
		}
		item, err := h.nexus.ScheduleMissionWithOptions(
			r.Context(),
			body.PlanID,
			body.PlanRevision,
			body.Mode,
			when,
			body.AfterRunID,
			body.AgentID,
			contract,
			nexus.MissionAdmissionOptions{CostConfirmationToken: body.CostConfirmationToken},
		)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		item.ContractJSON = publicScheduleContract(item.ContractJSON)
		writeJSON(w, http.StatusCreated, item)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// Existing callers with nonzero retries submit a complete policy. Do not
// silently enable auto-approval or remediation when those fields are absent.
// Otherwise overlay the supplied limits on the historical defaults.
func decodeScheduleContract(raw json.RawMessage) (runner.AutonomyContract, error) {
	if len(raw) == 0 {
		return runner.DefaultAutonomyContract(), nil
	}
	var contract runner.AutonomyContract
	if err := json.Unmarshal(raw, &contract); err != nil || contract.MaxRetries != 0 {
		return contract, err
	}
	contract = runner.DefaultAutonomyContract()
	err := json.Unmarshal(raw, &contract)
	return contract, err
}

// The scheduler needs its persisted budget confirmation at admission.
// Only return the public fields of the envelope, keeping the JSON string wire format.
func publicScheduleContract(raw string) string {
	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &payload); err != nil || payload == nil {
		return "{}"
	}
	for key := range payload {
		if key != "agent_id" && key != "plan_revision" && key != "contract" {
			delete(payload, key)
		}
	}
	public, err := json.Marshal(payload)
	if err != nil {
		return "{}"
	}
	return string(public)
}
