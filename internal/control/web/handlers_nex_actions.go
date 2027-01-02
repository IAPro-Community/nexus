package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/desktopcmd"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func (h *NexusHandler) handleNexActions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if h == nil || h.nexActions == nil {
		writeError(w, http.StatusServiceUnavailable, "Nex actions unavailable")
		return
	}
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"catalog":  h.nexActions.Catalog(),
		"receipts": h.nexActions.ReceiptsForSession(h.nexLocalControllerSession(r)),
	})
}

func (h *NexusHandler) handleNexActionPropose(w http.ResponseWriter, r *http.Request) {
	h.proposeNexAction(w, r, canonicalNexMaestro())
}

func (h *NexusHandler) proposeNexAction(w http.ResponseWriter, r *http.Request, bridge nexMaestroActions) {
	w.Header().Set("Cache-Control", "no-store")
	if h == nil || h.nexActions == nil {
		writeError(w, http.StatusServiceUnavailable, "Nex actions unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		ActionID string            `json:"action_id"`
		Params   map[string]string `json:"params"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	if err := decoder.Decode(&body); err != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeError(w, http.StatusBadRequest, "invalid action payload")
		return
	}
	body.ActionID = strings.ToLower(strings.TrimSpace(body.ActionID))
	var sessionID string
	if body.ActionID == nexus.NexReadMaestroSubmission || body.ActionID == nexus.NexCancelMaestroSubmission {
		body.Params = h.reviewNexMaestroAction(w, r, bridge, body.ActionID, body.Params)
		if body.Params == nil {
			return
		}
		sessionID = h.nexLocalControllerSession(r)
	}
	receipt, err := h.nexActions.ProposeForSession(body.ActionID, body.Params, time.Now().UTC(), sessionID)
	switch {
	case errors.Is(err, nexus.ErrNexActionForbidden):
		writeError(w, http.StatusForbidden, "action forbidden")
		return
	case errors.Is(err, nexus.ErrNexActionUnknown):
		writeError(w, http.StatusBadRequest, "unknown action")
		return
	case err != nil:
		writeError(w, http.StatusInternalServerError, "could not record action")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"receipt": receipt})
}

func (h *NexusHandler) handleNexActionConfirm(w http.ResponseWriter, r *http.Request) {
	h.confirmNexAction(w, r, canonicalNexMaestro())
}

func (h *NexusHandler) confirmNexAction(w http.ResponseWriter, r *http.Request, bridge nexMaestroActions) {
	w.Header().Set("Cache-Control", "no-store")
	if h == nil || h.nexActions == nil {
		writeError(w, http.StatusServiceUnavailable, "Nex actions unavailable")
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	receiptID, approved, submissionID, valid := readNexActionDecision(http.MaxBytesReader(w, r.Body, 1<<16))
	if !valid {
		writeError(w, http.StatusBadRequest, "invalid confirmation payload")
		return
	}
	auth := nexus.NexActionAuthorization{SessionID: h.nexLocalControllerSession(r), ConfirmSubmissionID: submissionID}
	receipt, err := h.nexActions.ConfirmAuthorized(receiptID, approved, h.nexActionExecutor(r, bridge), time.Now().UTC(), auth)
	if errors.Is(err, nexus.ErrNexActionForbidden) {
		writeError(w, http.StatusForbidden, "explicit confirmation of the reviewed submission required")
		return
	}
	if errors.Is(err, nexus.ErrNexReceiptUnknown) {
		writeError(w, http.StatusNotFound, "receipt not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not complete action")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"receipt": receipt})
}

// A decision is single-use. Missing, null or conflicting fields must not
// consume the proposal, and no second JSON value may follow the decision.
func readNexActionDecision(body io.Reader) (receiptID string, approved bool, submissionID string, valid bool) {
	decoder := json.NewDecoder(body)
	if start, err := decoder.Token(); err != nil || start != json.Delim('{') {
		return "", false, "", false
	}
	var id *string
	var decision *bool
	for decoder.More() {
		field, err := decoder.Token()
		if err != nil {
			return "", false, "", false
		}
		switch field {
		case "receipt_id":
			if id != nil || decoder.Decode(&id) != nil || id == nil || strings.TrimSpace(*id) == "" {
				return "", false, "", false
			}
		case "confirm_submission_id":
			if submissionID != "" || decoder.Decode(&submissionID) != nil || !nexSubmissionID.MatchString(submissionID) {
				return "", false, "", false
			}
		case "approved":
			if decision != nil || decoder.Decode(&decision) != nil || decision == nil {
				return "", false, "", false
			}
		default:
			return "", false, "", false
		}
	}
	if end, err := decoder.Token(); err != nil || end != json.Delim('}') || id == nil || decision == nil || decoder.Decode(&struct{}{}) != io.EOF {
		return "", false, "", false
	}
	return *id, *decision, submissionID, true
}

// nexActionExecutor routes every allowlisted action to its canonical owner.
// It never shells out, starts runners, or falls back to a paid provider.
func (h *NexusHandler) nexActionExecutor(r *http.Request, bridge nexMaestroActions) nexus.NexActionExecutor {
	return func(spec nexus.NexActionSpec, params map[string]string) (string, string) {
		ctx := r.Context()
		switch spec.ID {
		case nexus.NexReadMaestroSubmission, nexus.NexCancelMaestroSubmission:
			return h.executeNexMaestroAction(r, bridge, spec.ID, params)
		case "read_hud_summary":
			if h.hud == nil {
				return nexus.NexActionStatusUnavailable, "HUD projection unavailable"
			}
			state, err := h.hud.State(ctx, strings.TrimSpace(params["project_id"]))
			if err != nil {
				return nexus.NexActionStatusFailed, "HUD projection failed"
			}
			return nexus.NexActionStatusExecuted, nexus.BuildNexContextSummary(state, "", 400)
		case "read_model_catalog":
			if h.modelWatch == nil {
				return nexus.NexActionStatusUnavailable, "model watch unavailable"
			}
			snap := h.modelWatch.Snapshot(time.Now().UTC())
			return nexus.NexActionStatusExecuted, "freshness=" + snap.Freshness
		case "ack_capacity_alert", "snooze_capacity_alert":
			svc, ok := h.capacityService()
			if !ok {
				return nexus.NexActionStatusUnavailable, "capacity store unavailable"
			}
			fp := strings.TrimSpace(params["fingerprint"])
			if fp == "" {
				return nexus.NexActionStatusFailed, "fingerprint required"
			}
			if spec.ID == "ack_capacity_alert" {
				if _, err := svc.Ack(ctx, fp); err != nil {
					return nexus.NexActionStatusFailed, "ack failed"
				}
				return nexus.NexActionStatusExecuted, "alert acknowledged"
			}
			if _, err := svc.Snooze(ctx, fp, time.Now().UTC().Add(30*time.Minute)); err != nil {
				return nexus.NexActionStatusFailed, "snooze failed"
			}
			return nexus.NexActionStatusExecuted, "alert snoozed 30m"
		case "open_nexus_surface":
			target := strings.TrimSpace(params["target"])
			switch target {
			case "usage", "settings", "missions":
				// The HUD owns these tabs. Its render is not observed here.
				return nexus.NexActionStatusApproved, "navigation approved: " + target
			case "agents", "new-agent", "nexus":
				if target == "nexus" {
					target = desktopcmd.ActionOverview
				}
				if desktopcmd.Dispatch(desktopcmd.Command{Action: target}) {
					return nexus.NexActionStatusApproved, "desktop accepted: " + target
				}
				if h.nexLocalControllerSession(r) == "" {
					return nexus.NexActionStatusUnavailable, "desktop unavailable"
				}
				accepted, err := h.desktopBridge.Navigate(ctx, desktopcmd.Command{Action: target})
				if err != nil {
					return nexus.NexActionStatusUnavailable, "desktop navigation outcome unknown"
				}
				if !accepted {
					return nexus.NexActionStatusUnavailable, "desktop unavailable"
				}
				return nexus.NexActionStatusApproved, "desktop accepted: " + target
			default:
				return nexus.NexActionStatusFailed, "unsupported navigation target"
			}
		case "delegate_agent_task":
			return nexus.NexActionStatusUnavailable,
				"delegation must be dispatched from the Agents surface; Nex does not start runners"
		}
		return nexus.NexActionStatusFailed, "unsupported action"
	}
}
