package web

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// askAdmission is the claim a request with a request_id holds until it is
// answered. The zero value belongs to callers that sent none.
type askAdmission struct {
	handler            *NexusHandler
	agentID, requestID string
}

// admitAsk returns false after answering the request itself: a repeat gets the
// first answer, or is told that the delivery cannot be confirmed. The first
// argument scopes the ID: an agent, or a kind of creation in a project.
func (h *NexusHandler) admitAsk(w http.ResponseWriter, agentID, requestID string, request any) (askAdmission, bool) {
	if requestID == "" {
		return askAdmission{}, true
	}
	if len(requestID) < 8 || len(requestID) > 128 || strings.TrimSpace(requestID) != requestID {
		writeError(w, http.StatusBadRequest, "invalid request_id")
		return askAdmission{}, false
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return askAdmission{}, false
	}
	sum := sha256.Sum256(encoded)
	hash := hex.EncodeToString(sum[:])
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return askAdmission{}, false
	}
	known, err := st.AdmitAgentAsk(agentID, requestID, hash)
	switch {
	case err != nil:
		writeError(w, http.StatusServiceUnavailable, "unable to register the request")
	case known.Admitted:
		return askAdmission{handler: h, agentID: agentID, requestID: requestID}, true
	case known.RequestHash != hash:
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "request_id was already used for another request", "code": "REQUEST_ID_REUSED",
		})
	case known.ResultJSON == "":
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": "delivery of this request is not confirmed; check the agent before sending again",
			"code":  "DELIVERY_UNKNOWN",
		})
	default:
		writeJSON(w, http.StatusOK, json.RawMessage(known.ResultJSON))
	}
	return askAdmission{}, false
}

// failed frees the ID unless the text may already be in the terminal.
func (a askAdmission) failed(cause error) {
	if a.handler == nil || errors.Is(cause, nexus.ErrPromptSubmit) {
		return
	}
	if st, err := a.handler.nexus.OpenProject(); err == nil {
		_ = st.ReleaseAgentAsk(a.agentID, a.requestID)
	}
}

func (a askAdmission) delivered(result any) {
	if a.handler == nil {
		return
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return
	}
	// On failure the request stays unconfirmed, which never dispatches again.
	if st, err := a.handler.nexus.OpenProject(); err == nil {
		_ = st.CompleteAgentAsk(a.agentID, a.requestID, string(encoded))
	}
}
