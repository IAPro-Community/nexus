package web

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// handleProjectsList GET|POST /api/v1/projects
func (h *NexusHandler) handleProjectsList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		list, err := h.projects.List(r.Context())
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	case http.MethodPost:
		// Registering a project exposes that directory tree through the
		// project files endpoint. Behind a tunnel or configured remote origin,
		// allowing arbitrary path registration would be a remote file-read
		// primitive (register /etc, then GET files). Apply the same
		// remote-exposure gate the host-filesystem handlers use; only the
		// owner's direct local browser passes while a tunnel is active.
		if !h.projectRegistrationAllowed(r) {
			writeError(w, http.StatusForbidden, "project registration on arbitrary host paths is available only on loopback without remote exposure")
			return
		}
		var body struct {
			Name string `json:"name"`
			Path string `json:"path"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil || strings.TrimSpace(body.Path) == "" {
			writeError(w, http.StatusBadRequest, "path is required")
			return
		}
		if err := rejectSensitiveProjectPath(body.Path); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		proj, err := h.projects.Create(r.Context(), body.Name, body.Path)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, proj)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleProjectSummaries GET /api/v1/projects/summaries
// Returns lightweight per-project agent counts for the project rail outline.
func (h *NexusHandler) handleProjectSummaries(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	list, err := h.agents.ListSummaries(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleProjectDetail GET/PATCH/DELETE /api/v1/projects/{id}
func (h *NexusHandler) handleProjectDetail(w http.ResponseWriter, r *http.Request) {
	// This is the router's fallback, so it also receives unknown routes under a
	// project. They must not act on the project itself.
	id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/projects/"), "/")
	if id == "" {
		writeError(w, http.StatusNotFound, "missing project id")
		return
	}
	if strings.Contains(id, "/") {
		writeError(w, http.StatusNotFound, "unknown project route")
		return
	}

	switch r.Method {
	case http.MethodGet:
		proj, record, err := h.projects.Get(r.Context(), id)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"project": proj, "layout": record.Layout, "revision": record.Revision, "record": record})

	case http.MethodPatch:
		var body struct {
			Name             *string `json:"name"`
			MaestroMode      *string `json:"maestro_mode"`
			DefaultIsolation *string `json:"default_isolation"`
			DefaultBranch    *string `json:"default_branch"`
			ResourcePolicy   *string `json:"resource_policy"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid body")
			return
		}
		proj, err := h.projects.Update(r.Context(), id, nexus.ProjectPatch{
			Name: body.Name, MaestroMode: body.MaestroMode, DefaultIsolation: body.DefaultIsolation,
			DefaultBranch: body.DefaultBranch, ResourcePolicy: body.ResourcePolicy,
		})
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, proj)

	case http.MethodDelete:
		deleteMode := nexus.ProjectDeleteRefuseLive
		rawMode := strings.TrimSpace(r.URL.Query().Get("mode"))
		switch rawMode {
		case "":
			switch {
			case r.URL.Query().Get("stop_agents") == "true":
				deleteMode = nexus.ProjectDeleteStopAgents
			case r.URL.Query().Get("detach_agents") == "true":
				deleteMode = nexus.ProjectDeleteDetachOnly
			}
		case string(nexus.ProjectDeleteDetachOnly):
			deleteMode = nexus.ProjectDeleteDetachOnly
		case string(nexus.ProjectDeleteStopAgents):
			deleteMode = nexus.ProjectDeleteStopAgents
		default:
			writeError(w, http.StatusBadRequest, "invalid project delete mode")
			return
		}

		res, err := h.projects.DeleteWithOptions(r.Context(), id, nexus.ProjectDeleteOptions{
			Mode: deleteMode,
		})
		if err != nil {
			var blocked *nexus.ProjectDeleteBlockedError
			if errors.As(err, &blocked) {
				writeJSON(w, http.StatusConflict, map[string]any{
					"error":       blocked.Error(),
					"code":        "project_has_live_agents",
					"project_id":  id,
					"live_agents": blocked.LiveAgents,
				})
				return
			}
			writeError(w, http.StatusConflict, err.Error())
			return
		}
		if st, storeErr := h.nexus.OpenProject(); storeErr == nil {
			sweepChatAttachments(st)
		}
		writeJSON(w, http.StatusOK, res)

	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleProjectEvents GET /api/v1/projects/{id}/events returns recorded activity events.
func (h *NexusHandler) handleProjectEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	id := projectIDFromPath(r.URL.Path)
	if id == "" {
		writeError(w, http.StatusNotFound, "missing project id")
		return
	}

	limit := 50
	if lStr := r.URL.Query().Get("limit"); lStr != "" {
		if parsed, err := strconv.Atoi(lStr); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	agentID := r.URL.Query().Get("agent_id")

	eventsList, err := h.projects.Events(r.Context(), id, agentID, limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	for i := range eventsList {
		eventsList[i].Summary = security.Redact(eventsList[i].Summary)
	}
	writeJSON(w, http.StatusOK, eventsList)
}

// handleProjectContext GET /api/v1/projects/{id}/context returns the persisted
// five-state readiness contract with live source-drift observation.
func (h *NexusHandler) handleProjectContext(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	readiness, err := h.nexus.ObserveContextReadiness(projectIDFromPath(r.URL.Path))
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, readiness)
}

// handleProjectContextPrepare POST /api/v1/projects/{id}/context/prepare checks
// durable context artifacts; semantic hydration itself remains owned by Maestro.
func (h *NexusHandler) handleProjectContextPrepare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var body struct {
		CreateContext bool `json:"create_context"`
	}
	_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body)
	var readiness *nexus.ContextReadiness
	var err error
	if body.CreateContext {
		readiness, err = h.nexus.PrepareContextWithBootstrap(projectIDFromPath(r.URL.Path))
	} else {
		readiness, err = h.nexus.PrepareContext(projectIDFromPath(r.URL.Path))
	}
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, readiness)
}

// handleProjectShell POST /api/v1/projects/{id}/shell launches a normal
// supervised project shell without creating an Agent.
func (h *NexusHandler) handleProjectShell(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	projectID := projectIDFromPath(r.URL.Path)
	if projectID == "" {
		writeError(w, http.StatusNotFound, "missing project id")
		return
	}
	var body struct {
		SlotID          string `json:"slot_id"`
		Title           string `json:"title"`
		Cwd             string `json:"cwd"`
		StartupCommand  string `json:"startup_command"`
		RestoreSnapshot bool   `json:"restore_snapshot"`
	}
	if r.Body != nil {
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil && !errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "invalid shell launch body")
			return
		}
	}
	startupCmd := strings.TrimSpace(body.StartupCommand)
	if len(startupCmd) > 1024 || strings.ContainsAny(startupCmd, "\r\n\x00") {
		writeError(w, http.StatusBadRequest, "invalid startup_command")
		return
	}
	sess, restoredCwd, err := h.nexus.StartProjectShellWithOptions(r.Context(), projectID, nexus.ProjectShellOptions{
		SlotID:          strings.TrimSpace(body.SlotID),
		Title:           strings.TrimSpace(body.Title),
		Cwd:             strings.TrimSpace(body.Cwd),
		StartupCommand:  startupCmd,
		RestoreSnapshot: body.RestoreSnapshot,
	})
	if err != nil {
		// A shell launch failure is an unavailable local runtime, not a
		// resource conflict. Preserve the concrete error for the UI while
		// allowing clients to distinguish it from optimistic-concurrency 409s.
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"runtime": sess, "restored_cwd": restoredCwd})
}

// handleProjectLayout GET/PUT /api/v1/projects/{id}/layout
func (h *NexusHandler) handleProjectLayout(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/projects/"), "/")
	if len(parts) < 2 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "missing project id")
		return
	}
	id := parts[0]
	switch r.Method {
	case http.MethodGet:
		rec, err := h.projects.Layout(r.Context(), id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"layout":   rec.Layout,
			"revision": rec.Revision,
			"record":   rec,
		})
	case http.MethodPut:
		var body struct {
			Layout   string `json:"layout"`
			Revision *int64 `json:"revision"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid body")
			return
		}
		var expectedRev int64
		if body.Revision != nil {
			expectedRev = *body.Revision
		}
		newRec, err := h.projects.SaveLayout(r.Context(), id, body.Layout, expectedRev)
		if errors.Is(err, store.ErrRevisionConflict) {
			cur, _ := h.projects.Layout(r.Context(), id)
			writeJSON(w, http.StatusConflict, map[string]any{
				"error":            "layout revision conflict",
				"code":             "REVISION_CONFLICT",
				"current_revision": cur.Revision,
			})
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"status":   "saved",
			"revision": newRec.Revision,
			"layout":   newRec.Layout,
		})
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// sensitiveProjectPathPrefixes are host-wide system trees that must never be
// registered as projects even on loopback: serving them through the project
// files endpoint turns a mis-click (or a compromised local CLI) into a reader
// for credentials, SSH keys and kernel state. Project work belongs in the
// user's own trees.
var sensitiveProjectPathPrefixes = []string{
	"/etc", "/boot", "/proc", "/sys", "/dev",
	"/root", "/var/run", "/run",
	"/usr", "/bin", "/sbin", "/lib", "/lib64", "/opt",
}

func rejectSensitiveProjectPath(raw string) error {
	candidate, err := store.CanonicalPath(strings.TrimSpace(raw))
	if err != nil {
		return fmt.Errorf("invalid project path: %w", err)
	}
	for _, prefix := range sensitiveProjectPathPrefixes {
		// The candidate has its links resolved, so compare with the resolved
		// prefix too: on macOS /etc is a link to /private/etc.
		forms := []string{prefix}
		if resolved, err := filepath.EvalSymlinks(prefix); err == nil && resolved != prefix {
			forms = append(forms, resolved)
		}
		for _, form := range forms {
			if candidate == form || strings.HasPrefix(candidate, form+"/") {
				return fmt.Errorf("path %s is a system directory and cannot be registered as a project", prefix)
			}
		}
	}
	return nil
}
