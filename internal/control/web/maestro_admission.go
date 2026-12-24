package web

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/handoff"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// The opaque review handle is not an approval. It is only usable with the
// original controller session and an explicit confirmation of the same terms.
// Restarting Nexus or opening another review for this plan invalidates it.
type maestroReviews struct {
	mu      sync.Mutex
	pending map[string]maestroReview
}

type maestroReview struct {
	token     string
	digest    [32]byte
	expires   time.Time
	worktrees [32]byte
}

type maestroTerms struct {
	PlanID     string   `json:"plan_id"`
	Revision   int      `json:"revision"`
	MaxCostUSD *float64 `json:"max_cost_usd"`
}

func (m *maestroReviews) issue(key string, digest [32]byte, rows []handoff.MaestroRouteAssignment) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending == nil {
		m.pending = make(map[string]maestroReview)
	}
	now := time.Now()
	for k, v := range m.pending {
		if !now.Before(v.expires) {
			delete(m.pending, k)
		}
	}
	token := rand.Text()
	m.pending[key] = maestroReview{token, digest, now.Add(5 * time.Minute), routeDigest(rows)}
	return token
}

func (m *maestroReviews) claim(key, token string, digest [32]byte) ([32]byte, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.pending[key]
	if !ok || v.token != token || v.digest != digest || !time.Now().Before(v.expires) {
		return [32]byte{}, false
	}
	delete(m.pending, key)
	return v.worktrees, true
}

func routeDigest(rows []handoff.MaestroRouteAssignment) [32]byte {
	data, _ := json.Marshal(rows)
	return sha256.Sum256(data)
}

func (h *NexusHandler) maestroController(r *http.Request) string {
	if h.auth == nil {
		return ""
	}
	session := h.auth.AuthenticateRequest(r)
	if !session.CanControl() || session.ID == "" || session.CSRFToken == "" || r.Header.Get(csrfHeaderName) != session.CSRFToken {
		return ""
	}
	return fmt.Sprintf("nexus-%x", sha256.Sum256([]byte(session.ID)))[:31]
}

func (terms maestroTerms) projection(st *store.Store, projectID string, artifact *store.PromptArtifact, choices []handoff.MaestroWorkAssignment) (*store.WorkPlan, json.RawMessage, error) {
	if terms.MaxCostUSD == nil || *terms.MaxCostUSD < 0 || *terms.MaxCostUSD > 100 || terms.Revision < 1 {
		return nil, nil, errors.New("revision and explicit Maestro budget required")
	}
	plan, err := st.GetWorkPlan(terms.PlanID)
	if err != nil || plan.ProjectID != projectID || plan.CurrentRevision != terms.Revision {
		return nil, nil, errors.New("review the current plan revision in this project")
	}
	if plan.ExecutionOwner != model.ExecutionOwnerMaestro || plan.Status != "READY" {
		return nil, nil, errors.New("a ready Maestro-owned plan is required")
	}
	if err := nexus.ValidateMaestroHandoff(plan); err != nil {
		return nil, nil, err
	}
	facts := plan.StructuredFacts
	if facts["nexus.source_artifact_id"] != artifact.ID || facts["nexus.source_artifact_revision"] != strconv.Itoa(artifact.Version) ||
		facts["nexus.source_artifact_hash"] != artifact.Hash || facts["nexus.source_composer_session_id"] != artifact.SessionID ||
		fmt.Sprintf("%x", sha256.Sum256([]byte(artifact.Content))) != artifact.Hash {
		return nil, nil, errors.New("plan source does not match the finalized Composer artifact")
	}
	tasks, err := maestroPlanTasksFromWorkPlan(plan)
	if err != nil {
		return nil, nil, err
	}
	if err := validateMaestroAssignments(tasks, choices); err != nil {
		return nil, nil, err
	}
	payload, err := json.Marshal(map[string][]maestroPlanTask{"tasks": tasks})
	return plan, payload, err
}

func validateMaestroAssignments(tasks []maestroPlanTask, assignments []handoff.MaestroWorkAssignment) error {
	if len(tasks) != len(assignments) || len(tasks) < 1 || len(tasks) > 32 {
		return errors.New("each plan task requires one assignment (1-32)")
	}
	pending := make(map[string]bool, len(tasks))
	for _, task := range tasks {
		if pending[task.ID] {
			return errors.New("duplicate plan task")
		}
		pending[task.ID] = true
	}
	for _, row := range assignments {
		if !pending[row.TaskID] {
			return errors.New("unknown or duplicate Maestro assignment")
		}
		delete(pending, row.TaskID)
	}
	return nil
}

func (terms maestroTerms) digest(workspace string, plan *store.WorkPlan, assignments []handoff.MaestroWorkAssignment) [32]byte {
	// All values are typed store fields, strings or finite JSON numbers.
	data, _ := json.Marshal([]any{workspace, plan, terms, assignments})
	return sha256.Sum256(data)
}
