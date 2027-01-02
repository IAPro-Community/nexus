package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// handleTypedAgent offers, and after the person confirms makes, the change of
// account of an agent typed into a terminal.
func (h *APIHandler) handleTypedAgent(w http.ResponseWriter, r *http.Request) {
	runtimeID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/runtimes/"), "/typed-agent")
	if runtimeID == "" || strings.Contains(runtimeID, "/") {
		writeError(w, http.StatusBadRequest, "missing runtime ID")
		return
	}
	var result any
	var err error
	switch r.Method {
	case http.MethodGet:
		result, err = h.runtimes.TypedAgent(r.Context(), runtimeID)
	case http.MethodPost:
		var wanted protocol.TypedAgentPayload
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&wanted) != nil ||
			wanted.ProfileID == "" || wanted.ProviderSessionID == "" || wanted.StartedAt.IsZero() {
			writeError(w, http.StatusBadRequest, "account, conversation and start time are required")
			return
		}
		result, err = h.runtimes.SwitchTypedAgent(r.Context(), runtimeID, wanted)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var refused nexus.TypedAgentError
	switch {
	case errors.As(err, &refused):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "the agent keeps its login", "code": refused.Code})
	case err != nil:
		writeError(w, http.StatusBadGateway, "the terminal did not answer")
	default:
		writeJSON(w, http.StatusOK, result)
	}
}
