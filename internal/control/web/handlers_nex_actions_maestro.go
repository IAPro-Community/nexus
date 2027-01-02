package web

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Both operations go through Maestro's capability-negotiated Bridge. There is
// no local runner fallback, worker creation or submission of new work here.
type nexMaestroActions struct {
	poll   func(context.Context, string, string, int, int) (handoff.MaestroSubmissionSnapshot, error)
	cancel func(context.Context, string, string) (handoff.MaestroSubmissionStatus, error)
}

func canonicalNexMaestro() nexMaestroActions {
	return nexMaestroActions{poll: handoff.FetchMaestroSubmissionSnapshot, cancel: handoff.CancelMaestroSubmission}
}

var (
	nexSubmissionID          = regexp.MustCompile(`^[A-Za-z0-9._:-]{8,128}$`)
	errNexMaestroUnavailable = errors.New("maestro submission unavailable")
	errNexMaestroChanged     = errors.New("maestro submission requires a new review")
)

func (h *NexusHandler) nexLocalControllerSession(r *http.Request) string {
	if h.auth == nil || !h.auth.directLocalRequest(r) {
		return ""
	}
	s := h.auth.AuthenticateRequest(r)
	if s == nil || s.Remote || !s.CanControl() || (r.Method == http.MethodPost && h.maestroController(r) == "") {
		return ""
	}
	return s.ID
}

func (h *NexusHandler) nexMaestroProject(id string, cancel bool) (store.Project, error) {
	if h.nexus == nil || id == "" || len(id) > 128 {
		return store.Project{}, errNexMaestroUnavailable
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		return store.Project{}, errNexMaestroUnavailable
	}
	project, err := st.GetProject(id)
	if err != nil || project.ID != id || !filepath.IsAbs(project.CanonicalPath) {
		return store.Project{}, errNexMaestroUnavailable
	}
	if project.MaestroMode != store.MaestroOrchestrate && (cancel || project.MaestroMode != store.MaestroAssist) {
		return store.Project{}, nexus.ErrNexActionForbidden
	}
	return project, nil
}

type nexSubmissionReview struct {
	Project        string
	Workspace      string
	Identity       string
	MaestroProject string
	Row            handoff.MaestroSubmissionStatus
}

func (review nexSubmissionReview) params() map[string]string {
	// The version covers the canonical workspace and the observed row. Neither
	// the host path nor provider details are copied into a public receipt.
	data, _ := json.Marshal(review)
	return map[string]string{
		"project_id": review.Project, "submission_id": review.Row.SubmissionID,
		"status": review.Row.Status, "revision": fmt.Sprintf("%x", sha256.Sum256(data)),
	}
}

func (m nexMaestroActions) review(ctx context.Context, project store.Project, id string) (nexSubmissionReview, error) {
	ctx, stop := context.WithTimeout(ctx, 8*time.Second)
	defer stop()
	const limit = 100
	var projectID string
	offset := 0
	// Bound polling latency. An omitted or older submission cannot authorize
	// an operation. A fresh poll at each offset always requests the page body.
	for page := 0; page < 4; page++ {
		snapshot, err := m.poll(ctx, project.CanonicalPath, "", limit, offset)
		if err != nil || snapshot.ProjectID == "" || (projectID != "" && projectID != snapshot.ProjectID) {
			return nexSubmissionReview{}, errNexMaestroUnavailable
		}
		projectID = snapshot.ProjectID
		for _, row := range snapshot.Submissions {
			if row.SubmissionID == id {
				return nexSubmissionReview{Project: project.ID, Workspace: project.CanonicalPath,
					Identity: project.IdentityKey, MaestroProject: projectID, Row: row}, nil
			}
		}
		if snapshot.NextOffset == nil {
			break
		}
		offset = *snapshot.NextOffset
	}
	return nexSubmissionReview{}, errNexMaestroUnavailable
}

func canCancelNexSubmission(status string) bool {
	switch status {
	case "PENDING_WORKER", "CLAIMED", "DISPATCHED":
		return true
	default:
		return false
	}
}

func (h *NexusHandler) reviewNexMaestroAction(w http.ResponseWriter, r *http.Request, bridge nexMaestroActions, action string, params map[string]string) map[string]string {
	if h.nexLocalControllerSession(r) == "" {
		writeError(w, http.StatusForbidden, "local controller required")
		return nil
	}
	if len(params) != 2 || params["project_id"] == "" || !nexSubmissionID.MatchString(params["submission_id"]) {
		writeError(w, http.StatusBadRequest, "project_id and submission_id required")
		return nil
	}
	cancel := action == nexus.NexCancelMaestroSubmission
	project, err := h.nexMaestroProject(params["project_id"], cancel)
	if err != nil {
		writeError(w, http.StatusForbidden, "Maestro operation not authorized for this project")
		return nil
	}
	review, err := bridge.review(r.Context(), project, params["submission_id"])
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, errNexMaestroUnavailable.Error())
		return nil
	}
	if cancel && !canCancelNexSubmission(review.Row.Status) {
		writeError(w, http.StatusConflict, "Maestro submission is not cancelable")
		return nil
	}
	return review.params()
}

func (h *NexusHandler) executeNexMaestroAction(r *http.Request, bridge nexMaestroActions, action string, params map[string]string) (string, string) {
	cancel := action == nexus.NexCancelMaestroSubmission
	project, err := h.nexMaestroProject(params["project_id"], cancel)
	if err != nil || h.nexLocalControllerSession(r) == "" {
		return nexus.NexActionStatusUnavailable, "Maestro permission or project unavailable"
	}
	id := params["submission_id"]
	review, err := bridge.review(r.Context(), project, id)
	if err != nil {
		return nexus.NexActionStatusUnavailable, errNexMaestroUnavailable.Error()
	}
	if !cancel {
		return nexus.NexActionStatusExecuted, "Maestro submission: " + review.Row.Status
	}
	current, err := h.nexMaestroProject(project.ID, true)
	if err != nil || current.CanonicalPath != project.CanonicalPath || current.IdentityKey != project.IdentityKey ||
		review.params()["revision"] != params["revision"] || !canCancelNexSubmission(review.Row.Status) ||
		r.Context().Err() != nil || h.nexLocalControllerSession(r) == "" {
		return nexus.NexActionStatusUnavailable, errNexMaestroChanged.Error()
	}
	row, cancelErr := bridge.cancel(r.Context(), project.CanonicalPath, id)
	if cancelErr != nil {
		if handoff.MaestroDomainCode(cancelErr) != "" {
			return nexus.NexActionStatusFailed, "Maestro rejected cancellation"
		}
		// A missing ACK may follow an accepted command. Reconcile through
		// a read only, never by sending a second cancellation.
		observed, pollErr := bridge.review(r.Context(), project, id)
		if pollErr != nil || observed.MaestroProject != review.MaestroProject {
			return nexus.NexActionStatusUnavailable, "Maestro cancellation outcome unknown"
		}
		row = observed.Row
	}
	if row.SubmissionID == id {
		switch row.Status {
		case "CANCELLED": //nolint:misspell // Canonical Maestro Bridge status.
			return nexus.NexActionStatusExecuted, "Maestro confirmed cancellation"
		case "CANCEL_REQUESTED":
			return nexus.NexActionStatusApproved, "Maestro cancellation requested"
		}
	}
	return nexus.NexActionStatusUnavailable, "Maestro cancellation outcome unknown"
}
