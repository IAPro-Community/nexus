package web

import "net/http"

const searchDirectoryLimit = 1000

// handleSearchDirectory GET /api/v1/search/directory names the agents and
// conversations of every project. A list that shows more than one project needs
// the names; the runtime list only knows terminal titles.
func (h *NexusHandler) handleSearchDirectory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	st := h.projectStore(w)
	if st == nil {
		return
	}
	agents, err := st.ListAgentDirectory(searchDirectoryLimit)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	conversations, err := st.ListConversationDirectory(searchDirectoryLimit)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": agents, "conversations": conversations})
}
