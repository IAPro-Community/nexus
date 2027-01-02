package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/control/ids"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// Workspace chat team collaboration (review step 4: "faça do chat o ponto de
// controle da equipe").
//
// The chat does not own a scheduler, ledger or execution engine. The Mission
// spine was discontinued; a team request is therefore a bounded, sequential
// chain of single-turn delegations through the canonical DelegateSingleTurn
// path (each step reuses a dedicated ephemeral specialist Agent). The chat
// only adds the proposal/consent record and the honest per-step outcome:
//
//   - propose is side-effect free: it projects the goal onto a small team
//     plan (roles, dependencies, permissions, limits, known/unknown cost);
//   - nothing runs until the user approves (human consent boundary);
//   - approval starts one background chain (step A → step B → synthesis),
//     idempotent per promotion; a second approval returns the same record;
//   - cancel stops the chain at the next safe boundary and records the
//     confirmed state; no success is inferred from time or silence;
//   - every step's real output is persisted and a final synthesis turn is
//     appended to the thread, with failures preserved as pending steps.

const (
	workspaceChatPromotionKeyPrefix = "workspace_chat_promotion:"
)

// errPromotionCanceled reports that an approval raced a durable cancel: the
// canceled state wins and the caller must answer 409 instead of starting the
// chain.
var errPromotionCanceled = errors.New("workspace chat promotion was canceled")

// errTeamExecutionDisabled reports that a NEW approval was attempted while the
// Composer+Flow capability is off. It never applies to a replay of an approval
// that already happened: replaying a durable record is not a new execution.
var errTeamExecutionDisabled = errors.New("team execution is turned off: turn on Composer, Flow and Missions in Settings > Features")

// WorkspaceChatPromotionStep is one team step and its honest state.
type WorkspaceChatPromotionStep struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Goal         string   `json:"goal"`
	Role         string   `json:"role,omitempty"`
	Dependencies []string `json:"dependencies,omitempty"`
	Status       string   `json:"status"` // PENDING | RUNNING | DONE | FAILED | SKIPPED
	Provider     string   `json:"provider,omitempty"`
	Profile      string   `json:"profile,omitempty"`
	AgentID      string   `json:"agent_id,omitempty"`
	RuntimeID    string   `json:"runtime_id,omitempty"`
	Output       string   `json:"output,omitempty"`
	Error        string   `json:"error,omitempty"`
}

// WorkspaceChatPromotion is the durable record of one team request.
type WorkspaceChatPromotion struct {
	ID             string                       `json:"id"`
	SessionID      string                       `json:"session_id"`
	ProjectID      string                       `json:"project_id"`
	Goal           string                       `json:"goal"`
	PreferProvider string                       `json:"prefer_provider,omitempty"`
	Steps          []WorkspaceChatPromotionStep `json:"steps"`
	Status         string                       `json:"status"` // PREPARED | RUNNING | COMPLETED | PARTIAL | FAILED | CANCELED
	Error          string                       `json:"error,omitempty"`
	Synthesis      string                       `json:"synthesis,omitempty"`
	CreatedAt      time.Time                    `json:"created_at"`
	UpdatedAt      time.Time                    `json:"updated_at"`
	Idempotency    string                       `json:"idempotency_key,omitempty"`
}

// promotionProposal builds the side-effect-free team plan for one goal. It
// uses the same decomposition classifier the Conductor uses to project a
// WorkPlan draft, but stores nothing and allocates nobody. When the goal is
// simple, the proposal is a single direct step (no artificial team).
func (h *NexusHandler) promotionProposal(ctx context.Context, projectID, goal string) (map[string]any, error) {
	goal = strings.TrimSpace(goal)
	if goal == "" {
		return nil, fmt.Errorf("goal is required")
	}
	proposals, err := h.nexus.DecomposePromptIntoFlowProposal(ctx, nexus.FlowDecompositionRequest{
		ProjectID:      projectID,
		Goal:           goal,
		SourcePrompt:   goal,
		DelegationMode: nexus.DelegationAuto,
	})
	if err != nil {
		return nil, err
	}
	flow := proposals.Flow
	steps := make([]map[string]any, 0, len(flow.Steps))
	for _, step := range flow.Steps {
		steps = append(steps, map[string]any{
			"id":           step.ID,
			"title":        step.Title,
			"goal":         step.Goal,
			"role":         step.Role,
			"dependencies": step.Dependencies,
			"phase_type":   step.PhaseType,
			"review":       step.ReviewRequired,
			// Permissions: a delegated single turn runs inside the project
			// workspace; the autonomy contract blocks push/deploy/network.
			"permissions": "arquivos dentro do projeto; sem push, deploy ou rede externa",
		})
	}
	phases := make([]map[string]any, 0, len(flow.Phases))
	for _, phase := range flow.Phases {
		phases = append(phases, map[string]any{
			"id":             phase.ID,
			"title":          phase.Title,
			"type":           phase.Type,
			"required_role":  phase.RequiredRole,
			"failure_policy": phase.FailurePolicy,
		})
	}
	return map[string]any{
		"title":       proposals.Title,
		"description": proposals.Description,
		"archetype":   proposals.Archetype,
		"reasoning":   proposals.Reasoning,
		"steps":       steps,
		"phases":      phases,
		"limits": map[string]any{
			"execution": "delegação sequencial de turno único (sem Mission); cada passo é uma chamada do agente especialista",
			"budget":    "custo conhecido quando disponível; desconhecido permanece desconhecido",
			"parallel":  "os passos executam em ordem; dependências definem a sequência",
			"scope":     "mudar o objetivo exige nova proposta e novo consentimento",
		},
		"cost": map[string]any{
			"known": false,
			"note":  "o custo é medido pela observação de uso do provider; não há estimativa confiável antes de executar",
		},
	}, nil
}

// writeChatPromotion inserts the proposal row. Only propose uses it: every
// later state change goes through transitionChatPromotion so a stale read can
// never resurrect an older status.
func writeChatPromotion(st *store.Store, record *WorkspaceChatPromotion) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return st.PutSetting(workspaceChatPromotionKeyPrefix+record.ID, string(raw))
}

// readChatPromotionRaw returns the stored value together with its decoded
// record, so a caller can compare-and-swap against exactly the bytes it read.
func readChatPromotionRaw(st *store.Store, id string) (string, *WorkspaceChatPromotion, error) {
	raw, err := st.GetSetting(workspaceChatPromotionKeyPrefix + id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return "", nil, nil
		}
		return "", nil, err
	}
	var out WorkspaceChatPromotion
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return "", nil, fmt.Errorf("decode workspace chat promotion %s: %w", id, err)
	}
	return raw, &out, nil
}

func readChatPromotion(st *store.Store, id string) (*WorkspaceChatPromotion, error) {
	_, record, err := readChatPromotionRaw(st, id)
	return record, err
}

// chatPromotionTerminal reports whether a status is a final outcome that no
// later transition may overwrite.
func chatPromotionTerminal(status string) bool {
	switch status {
	case "CANCELED", "COMPLETED", "PARTIAL", "FAILED":
		return true
	}
	return false
}

// transitionChatPromotion applies one state change to a durable promotion
// record with a compare-and-swap on the stored value. The mutate callback
// receives the newly read record and returns whether it wants to write it;
// reporting false means "this transition does not apply to the current state".
//
// The primitive is the consent boundary's only writer, so concurrent
// approvals/worker writes/journaled cancels can never both win: SQLite
// serializes the conditional UPDATE, the loser re-reads, observes the
// winner's state, and only writes again if its callback still applies. A
// canceled record is therefore never revived by a late approval, and a
// background chain never overwrites the human's cancel.
func transitionChatPromotion(st *store.Store, id string, mutate func(*WorkspaceChatPromotion) (bool, error)) (*WorkspaceChatPromotion, bool, error) {
	return transitionChatPromotionWithTurn(st, id, nil, mutate)
}

func transitionChatPromotionWithTurn(st *store.Store, id string, turn *store.WorkspaceChatTurn, mutate func(*WorkspaceChatPromotion) (bool, error)) (*WorkspaceChatPromotion, bool, error) {
	if st == nil {
		return nil, false, errors.New("workspace chat promotion store unavailable")
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, false, errors.New("workspace chat promotion id is required")
	}
	key := workspaceChatPromotionKeyPrefix + id
	// A bounded retry loop instead of an unbounded one: each iteration is a
	// real write contention round, and a pathological store must surface an
	// honest error rather than spin forever inside an HTTP request.
	const maxAttempts = 8
	for range maxAttempts {
		expected, current, err := readChatPromotionRaw(st, id)
		if err != nil {
			return nil, false, err
		}
		if current == nil {
			return nil, false, nil
		}
		applies, err := mutate(current)
		if err != nil {
			return current, false, err
		}
		if !applies {
			return current, false, nil
		}
		current.UpdatedAt = time.Now().UTC()
		encoded, err := json.Marshal(current)
		if err != nil {
			return current, false, fmt.Errorf("encode workspace chat promotion %s: %w", id, err)
		}
		var won bool
		if turn != nil {
			won, err = st.CompleteChatPromotion(key, expected, string(encoded), *turn)
		} else {
			won, err = st.CompareAndSwapSetting(key, expected, string(encoded))
		}
		if err != nil {
			return current, false, err
		}
		if won {
			return current, true, nil
		}
	}
	return nil, false, fmt.Errorf("workspace chat promotion %s: state changed concurrently %d times; retry the request", id, maxAttempts)
}

// chatTeamPersist is the background chain's writer. The chain owns step-level
// facts but never the durable outcome of a terminal record: once the promotion
// is CANCELED/COMPLETED/PARTIAL/FAILED the status is preserved, and a step that
// was interrupted is never promoted to DONE — its success is not claimed.
// A step that was already RUNNING when the record became terminal is finalized
// as FAILED with an honest reason instead of being left RUNNING forever; a
// failure annotation on an interrupted step is recorded as well. It reports
// whether the write changed anything.
func chatTeamPersist(st *store.Store, id string, mutate func(*WorkspaceChatPromotion) bool) (*WorkspaceChatPromotion, bool, error) {
	return transitionChatPromotion(st, id, func(current *WorkspaceChatPromotion) (bool, error) {
		beforeStatus := current.Status
		beforeSteps := append([]WorkspaceChatPromotionStep(nil), current.Steps...)
		if !mutate(current) {
			return false, nil
		}
		if chatPromotionTerminal(beforeStatus) {
			current.Status = beforeStatus
			for i := range current.Steps {
				if i >= len(beforeSteps) {
					continue
				}
				// The terminal record owns the outcome: a late DONE is refused
				// and the step keeps the state it had before the write.
				if current.Steps[i].Status == "DONE" && beforeSteps[i].Status != "DONE" {
					current.Steps[i] = beforeSteps[i]
				}
				// A step that was in flight when the record ended is finalized
				// with a failure instead of being left RUNNING forever. This
				// holds even when this write did not touch the step, so a
				// terminal row produced by another path is repaired honestly.
				if current.Steps[i].Status == "RUNNING" {
					current.Steps[i].Status = "FAILED"
					if current.Steps[i].Error == "" {
						current.Steps[i].Error = "passo interrompido: promoção encerrada antes da conclusão"
					}
				}
			}
		}
		if current.Status == beforeStatus && chatPromotionStepsEqual(current.Steps, beforeSteps) {
			return false, nil
		}
		return true, nil
	})
}

// claimChatPromotionStep is the dispatch gate in front of DelegateSingleTurn.
// It claims one PENDING step only while the promotion is still RUNNING, so a
// cancel that landed after the chain read the record wins and no provider turn
// starts for a withdrawn request. Exactly one caller can apply a claim for a
// given step: the compare-and-swap serializes the write across goroutines and
// processes, and a second claim sees the step already RUNNING (or the record
// already terminal) and reports false. Every false claim returns before the
// delegated turn, so an applied claim is a hard upper bound on the number of
// execution attempts for that step.
func claimChatPromotionStep(st *store.Store, promotionID string, next int) (bool, error) {
	_, applied, err := transitionChatPromotion(st, promotionID, func(current *WorkspaceChatPromotion) (bool, error) {
		if current.Status != "RUNNING" || next < 0 || next >= len(current.Steps) {
			return false, nil
		}
		if current.Steps[next].Status != "PENDING" {
			return false, nil
		}
		current.Steps[next].Status = "RUNNING"
		return true, nil
	})
	return applied, err
}

// cancelChatPromotion moves a non-terminal promotion to CANCELED and finalizes
// the step that was in flight in the same write. The human cancel owns the
// outcome: the status stays CANCELED, no success is claimed, and a step cannot
// be left RUNNING forever because the chain is interrupted, lost its runtime or
// belongs to a dead process. A terminal record is returned unchanged (applied
// false) instead of being downgraded.
func cancelChatPromotion(st *store.Store, promotionID string) (*WorkspaceChatPromotion, bool, error) {
	return transitionChatPromotion(st, promotionID, func(current *WorkspaceChatPromotion) (bool, error) {
		if chatPromotionTerminal(current.Status) {
			return false, nil
		}
		current.Status = "CANCELED"
		for i := range current.Steps {
			if current.Steps[i].Status != "RUNNING" {
				continue
			}
			current.Steps[i].Status = "FAILED"
			if current.Steps[i].Error == "" {
				current.Steps[i].Error = "cancelada pelo usuário durante o passo"
			}
		}
		return true, nil
	})
}

// chatPromotionStepsEqual reports whether two step lists hold the same facts.
func chatPromotionStepsEqual(a, b []WorkspaceChatPromotionStep) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].ID != b[i].ID || a[i].Title != b[i].Title || a[i].Goal != b[i].Goal ||
			a[i].Role != b[i].Role || a[i].Status != b[i].Status || a[i].Provider != b[i].Provider ||
			a[i].Profile != b[i].Profile || a[i].AgentID != b[i].AgentID || a[i].RuntimeID != b[i].RuntimeID || a[i].Output != b[i].Output || a[i].Error != b[i].Error ||
			!slices.Equal(a[i].Dependencies, b[i].Dependencies) {
			return false
		}
	}
	return true
}

// writeChatPromotionReplay answers a propose retry with the proposal that is
// already durable. The caller never rewrites the row: the stored record may
// already be RUNNING or CANCELED because another request approved or refused
// it, and a replay must not reset that state.
func (h *NexusHandler) writeChatPromotionReplay(w http.ResponseWriter, r *http.Request, projectID string, existing *WorkspaceChatPromotion) {
	proposal, err := h.promotionProposal(r.Context(), projectID, existing.Goal)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"promotion": existing,
		"proposal":  proposal,
		"replayed":  true,
	})
}

// handleWorkspaceChatPromote is the single endpoint of the collaboration flow:
//
//	POST   /projects/{id}/workspace-chat/sessions/{sid}/promote  {goal, idempotency_key}  -> proposal (no execution)
//	POST   .../promote/{promotionId}/approve {goal}                                       -> sequential team starts once
//	POST   .../promote/{promotionId}/cancel                                               -> stops/rejects
//	GET    .../promote/{promotionId}                                                      -> live record
//
// Approval is the human consent boundary: nothing runs before it, a repeated
// approval returns the same record, and canceling a proposal never executes.
func (h *NexusHandler) handleWorkspaceChatPromote(w http.ResponseWriter, r *http.Request) {
	parts := workspaceChatParts(r.URL.Path)
	// .../projects/{id}/workspace-chat/sessions/{sid}/promote[/{pid}[/approve|cancel]]
	if len(parts) < 5 || parts[1] != "workspace-chat" || parts[2] != "sessions" || parts[3] == "" || parts[4] != "promote" {
		writeError(w, http.StatusNotFound, "invalid workspace chat promotion route")
		return
	}
	projectID, sessionID := parts[0], parts[3]
	st := h.projectStore(w)
	if st == nil {
		return
	}
	session, err := st.GetWorkspaceChatSession(sessionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if session == nil || session.ProjectID != projectID {
		writeError(w, http.StatusNotFound, "workspace chat session not found")
		return
	}

	// GET detail.
	if r.Method == http.MethodGet && len(parts) == 6 {
		record, err := readChatPromotion(st, parts[5])
		if err != nil || record == nil || record.SessionID != sessionID {
			writeError(w, http.StatusNotFound, "workspace chat promotion not found")
			return
		}
		writeJSON(w, http.StatusOK, record)
		return
	}
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST or GET required")
		return
	}

	// Propose: side-effect-free team plan stored as a PREPARED record.
	if len(parts) == 5 {
		var body struct {
			Goal string `json:"goal"`
			// Content is accepted as an alias of goal so the same chat payload
			// that starts a message can propose a team.
			Content        string `json:"content"`
			IdempotencyKey string `json:"idempotency_key"`
			PreferProvider string `json:"prefer_provider"`
		}
		if err := decodeWorkspaceChatBody(r, &body); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		goal := strings.TrimSpace(body.Goal)
		if goal == "" {
			goal = strings.TrimSpace(body.Content)
		}
		if goal == "" || utf8.RuneCountInString(goal) > workspaceChatMaxPromptRunes {
			writeError(w, http.StatusBadRequest, "goal must be 1..65536 characters")
			return
		}
		if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
			existing, ferr := findChatPromotionByKey(st, sessionID, key)
			if ferr != nil {
				writeError(w, http.StatusInternalServerError, ferr.Error())
				return
			}
			if existing != nil {
				h.writeChatPromotionReplay(w, r, projectID, existing)
				return
			}
		}
		proposal, err := h.promotionProposal(r.Context(), projectID, goal)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		now := time.Now().UTC()
		promotionID := "wprom_" + ids.NewULID()
		if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
			promotionID = promotionIDForKey(sessionID, key)
		}
		steps := make([]WorkspaceChatPromotionStep, 0)
		if rawSteps, ok := proposal["steps"].([]map[string]any); ok {
			for _, raw := range rawSteps {
				step := WorkspaceChatPromotionStep{Status: "PENDING"}
				step.ID, _ = raw["id"].(string)
				step.Title, _ = raw["title"].(string)
				step.Goal, _ = raw["goal"].(string)
				step.Role, _ = raw["role"].(string)
				if deps, ok := raw["dependencies"].([]string); ok {
					step.Dependencies = append([]string(nil), deps...)
				}
				steps = append(steps, step)
			}
		}
		record := &WorkspaceChatPromotion{
			ID:             promotionID,
			SessionID:      sessionID,
			ProjectID:      projectID,
			Goal:           goal,
			PreferProvider: strings.ToLower(strings.TrimSpace(body.PreferProvider)),
			Steps:          steps,
			Status:         "PREPARED",
			CreatedAt:      now,
			UpdatedAt:      now,
			Idempotency:    strings.TrimSpace(body.IdempotencyKey),
		}
		// A keyed proposal has a deterministic id, so two concurrent propose
		// retries race for the same row. Insert-if-absent makes the first
		// writer the only creator: a loser must not overwrite a record an
		// approval may already own. An unkeyed proposal gets a fresh id.
		if record.Idempotency != "" {
			raw, err := json.Marshal(record)
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			inserted, err := st.InsertSettingIfAbsent(workspaceChatPromotionKeyPrefix+record.ID, string(raw))
			if err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			if !inserted {
				existing, err := readChatPromotion(st, record.ID)
				if err != nil {
					writeError(w, http.StatusInternalServerError, err.Error())
					return
				}
				if existing == nil {
					writeError(w, http.StatusConflict, "workspace chat promotion was created concurrently; retry the request")
					return
				}
				h.writeChatPromotionReplay(w, r, projectID, existing)
				return
			}
		} else if err := writeChatPromotion(st, record); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"promotion": record, "proposal": proposal})
		return
	}

	// Actions on one promotion.
	if len(parts) != 7 || parts[5] == "" || (parts[6] != "approve" && parts[6] != "cancel") {
		writeError(w, http.StatusNotFound, "invalid workspace chat promotion action")
		return
	}
	record, err := readChatPromotion(st, parts[5])
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if record == nil || record.SessionID != sessionID || record.ProjectID != projectID {
		writeError(w, http.StatusNotFound, "workspace chat promotion not found")
		return
	}
	// Cancel stops the chain at the next step boundary, records the confirmed
	// state and finalizes the step that is in flight. The write is a
	// compare-and-swap, so a cancel that lands while an approval is being
	// written is never lost: either the approval owns RUNNING and this cancel
	// wins afterwards (the chain observes CANCELED before the next step), or
	// this cancel owns CANCELED and the approval refuses. A terminal record is
	// returned unchanged instead of being downgraded.
	if parts[6] == "cancel" {
		updated, _, err := cancelChatPromotion(st, parts[5])
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		if updated == nil {
			writeError(w, http.StatusNotFound, "workspace chat promotion not found")
			return
		}
		if updated.Status == "CANCELED" {
			// Stop the in-flight chain runtime too: the goroutine observes the
			// durable status before each step, and the context cancellation
			// unwinds the turn that is already running. Repeating the request
			// tries again when the stop was not confirmed.
			if execution := h.chatExecution("promotion:" + updated.ID); execution != nil {
				execution.cancel(errChatCanceledByUser)
				if !execution.wait(time.After(workspaceChatStopWait)) {
					writeChatStopUnconfirmed(w)
					return
				}
			}
			if err := h.stopPromotionRuntimes(updated); err != nil {
				writeChatStopUnconfirmed(w)
				return
			}
		}
		writeJSON(w, http.StatusOK, updated)
		return
	}

	// Approve is the human consent boundary. The goal can only be checked on
	// the immutable proposal; every state decision happens inside the
	// compare-and-swap transition below.
	var body struct {
		Goal string `json:"goal"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, workspaceChatMaxBodyBytes)).Decode(&body)
	}
	if goal := strings.TrimSpace(body.Goal); goal != "" && goal != record.Goal {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":     "goal changed after the proposal was shown; propose again so the team/limits reflect the new scope",
			"promotion": record,
		})
		return
	}
	// Freeze the approved plan and start the sequential chain exactly once.
	// Exactly one concurrent approver wins this transition; every loser
	// re-reads and returns the durable record idempotently without touching
	// the frozen steps or starting a second chain.
	//
	// The gradual-rollout gate lives INSIDE the transition so it only refuses a
	// NEW execution: replaying an approval that already happened (RUNNING or
	// terminal) is a read of durable state and must stay 200 even after the
	// Composer+Flow capability is turned off. Proposing and canceling remain
	// available with the capability off.
	approved, started, err := transitionChatPromotion(st, parts[5], func(current *WorkspaceChatPromotion) (bool, error) {
		if current.Status == "CANCELED" {
			return false, errPromotionCanceled
		}
		if current.Status != "PREPARED" && current.Status != "REJECTED" {
			// Replay: this approval already happened, nothing new starts.
			return false, nil
		}
		if !optionalFeatureEnabled(featureComposer) || !optionalFeatureEnabled(featureFlow) {
			return false, errTeamExecutionDisabled
		}
		current.Status = "RUNNING"
		current.Error = ""
		for i := range current.Steps {
			current.Steps[i].Status = "PENDING"
			current.Steps[i].Output = ""
			current.Steps[i].Error = ""
		}
		return true, nil
	})
	if err != nil {
		if errors.Is(err, errPromotionCanceled) {
			writeError(w, http.StatusConflict, "promotion was canceled; create a new proposal")
			return
		}
		if errors.Is(err, errTeamExecutionDisabled) {
			writeError(w, http.StatusConflict, errTeamExecutionDisabled.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if approved == nil {
		writeError(w, http.StatusNotFound, "workspace chat promotion not found")
		return
	}
	if started {
		chainCtx, finish := h.beginChatExecution("promotion:"+approved.ID, sessionID)
		go h.executeChatTeam(chainCtx, finish, projectID, sessionID, approved.ID)
	}
	writeJSON(w, http.StatusOK, approved)
}

// executeChatTeam runs the approved team steps in dependency order through the
// canonical DelegateSingleTurn path. Each step is a real provider turn; the
// previous step's output is carried as bounded context to the next (the
// reviewer checks the analysis against the files). A cancel request flips the
// durable record to CANCELED before the next step and the chain stops.
func (h *NexusHandler) executeChatTeam(ctx context.Context, finish func(), projectID, sessionID, promotionID string) {
	defer finish()
	st := h.projectStoreFor(projectID)
	if st == nil {
		return
	}
	load := func() *WorkspaceChatPromotion {
		record, err := readChatPromotion(st, promotionID)
		if err != nil || record == nil {
			return nil
		}
		return record
	}
	// updateStep applies a step-level fact to the freshly read record. The
	// worker never writes a stale snapshot: chatTeamPersist re-reads and
	// compare-and-swaps, and it refuses to rewrite the durable status of a
	// terminal record (a cancel that landed mid-step stays CANCELED).
	updateStep := func(index int, mutate func(step *WorkspaceChatPromotionStep)) bool {
		_, applied, err := chatTeamPersist(st, promotionID, func(current *WorkspaceChatPromotion) bool {
			if index < 0 || index >= len(current.Steps) {
				return false
			}
			mutate(&current.Steps[index])
			return true
		})
		if err != nil {
			return false
		}
		return applied
	}
	for {
		if errors.Is(context.Cause(ctx), errChatServerStopping) {
			interruptChatTeam(st, promotionID, sessionID, chatTeamStepInterrupted)
			return
		}
		session, sessionErr := st.GetWorkspaceChatSession(sessionID)
		if ctx.Err() != nil || (sessionErr == nil && session == nil) {
			// The runtime was stopped or the conversation was deleted: record
			// the cancel and finalize the step that was in flight, exactly like
			// an explicit cancel request.
			_, _, _ = cancelChatPromotion(st, promotionID)
			return
		}
		record := load()
		if record == nil {
			return
		}
		if record.Status != "RUNNING" {
			return
		}
		next := -1
		for i := range record.Steps {
			if record.Steps[i].Status == "PENDING" {
				next = i
				break
			}
		}
		if next == -1 {
			break
		}
		// If a dependency failed, the dependent step is skipped (preserves the
		// successful steps and reports the pending review honestly).
		blockedBy := ""
		for _, dep := range record.Steps[next].Dependencies {
			for i := range record.Steps {
				if record.Steps[i].ID == dep && (record.Steps[i].Status == "FAILED" || record.Steps[i].Status == "SKIPPED") {
					blockedBy = record.Steps[i].Title
				}
			}
		}
		if blockedBy != "" {
			if !updateStep(next, func(step *WorkspaceChatPromotionStep) {
				if step.Status != "PENDING" {
					return
				}
				step.Status = "SKIPPED"
				step.Error = "depende de passo falho: " + blockedBy
			}) {
				return
			}
			continue
		}
		// Build the prompt: the team goal + the real outputs of prior done steps
		// (bounded), so the reviewer verifies the analysis against the project.
		var b strings.Builder
		b.WriteString("Você é um membro da equipe no projeto. Tarefa: ")
		b.WriteString(record.Goal)
		b.WriteString("\n\nSeu papel: ")
		b.WriteString(record.Steps[next].Title)
		b.WriteString(" (" + record.Steps[next].Role + ").\n")
		b.WriteString(record.Steps[next].Goal)
		for i := range record.Steps {
			if i == next || record.Steps[i].Status != "DONE" || record.Steps[i].Output == "" {
				continue
			}
			output := record.Steps[i].Output
			if len(output) > 6000 {
				output = output[:6000] + "\n…(truncado)"
			}
			b.WriteString("\n\n--- Contexto do passo anterior (")
			b.WriteString(record.Steps[i].Title)
			b.WriteString(") ---\n")
			b.WriteString(output)
		}
		b.WriteString("\n\nResponda de forma concisa, citando arquivos e evidências quando aplicável.")
		// Claim the step only while the chain is still RUNNING: a cancel that
		// landed between the read above and this write wins and no provider
		// turn starts for a canceled chain.
		claimed, claimErr := claimChatPromotionStep(st, promotionID, next)
		if claimErr != nil || !claimed {
			return
		}

		result, err := h.nexus.DelegateSingleTurn(ctx, nexus.SingleTurnDelegateRequest{
			ProjectID: projectID,
			Prompt:    b.String(),
			// YOLO consent: the user approved the team proposal; write tasks
			// require the explicit autonomy mode in the delegated turn.
			ExecutionMode: "YOLO",
			// The provider chosen in the chat selector is an explicit user
			// choice for every team step (opaque quota allowed).
			PreferProvider:       record.PreferProvider,
			ExplicitSelection:    record.PreferProvider != "",
			ObservationSessionID: sessionID,
			// The identities are durable so the agent can be stopped even
			// after this server is gone.
			OnAgentReady: func(agentID string) {
				updateStep(next, func(step *WorkspaceChatPromotionStep) { step.AgentID = agentID })
			},
			OnRuntimeLaunched: func(runtimeID string) {
				updateStep(next, func(step *WorkspaceChatPromotionStep) { step.RuntimeID = runtimeID })
			},
		})
		current := load()
		if current == nil {
			return
		}
		if errors.Is(context.Cause(ctx), errChatServerStopping) && current.Status == "RUNNING" {
			h.endInterruptedChatTeam(st, current)
			return
		}
		if ctx.Err() != nil || current.Status == "CANCELED" {
			if !updateStep(next, func(step *WorkspaceChatPromotionStep) {
				if step.Status != "RUNNING" {
					return
				}
				step.Status = "FAILED"
				if err != nil {
					step.Error = err.Error()
				} else {
					step.Error = "cancelada pelo usuário"
				}
			}) {
				return
			}
			return
		}
		if err != nil {
			if !updateStep(next, func(step *WorkspaceChatPromotionStep) {
				step.Status = "FAILED"
				step.Error = err.Error()
			}) {
				return
			}
			continue
		}
		if !updateStep(next, func(step *WorkspaceChatPromotionStep) {
			step.Status = "DONE"
			step.Provider = result.Provider
			step.Profile = result.Profile
			step.Output = result.Output
			step.Error = ""
		}) {
			return
		}
	}

	// The final synthesis is written only if this chain still owns RUNNING.
	// A cancel that landed while the last step ran wins: the record stays
	// CANCELED and no synthesis turn claims success.
	finishChatTeam(st, promotionID, sessionID)
}

func finishChatTeam(st *store.Store, promotionID, sessionID string) {
	turn := store.WorkspaceChatTurn{SessionID: sessionID, Role: store.WorkspaceChatAssistant, Kind: "team_synthesis"}
	_, _, err := transitionChatPromotionWithTurn(st, promotionID, &turn, func(record *WorkspaceChatPromotion) (bool, error) {
		if record.Status != "RUNNING" || record.SessionID != sessionID {
			return false, nil
		}
		done, failed, skipped := 0, 0, 0
		for i := range record.Steps {
			switch record.Steps[i].Status {
			case "DONE":
				done++
			case "FAILED":
				failed++
			case "SKIPPED":
				skipped++
			}
		}
		switch {
		case failed == 0 && skipped == 0:
			record.Status = "COMPLETED"
		case done > 0:
			record.Status = "PARTIAL"
		default:
			record.Status = "FAILED"
		}
		// Final synthesis from the real outputs (no invented success). A
		// partial chain states which steps failed/skipped.
		var sb strings.Builder
		fmt.Fprintf(&sb, "Resumo da equipe (%d de %d passos concluídos", done, len(record.Steps))
		if failed+skipped > 0 {
			fmt.Fprintf(&sb, ", %d falharam, %d pulados", failed, skipped)
		}
		sb.WriteString("):\n")
		for i := range record.Steps {
			step := record.Steps[i]
			if step.Status != "DONE" {
				continue
			}
			output := strings.TrimSpace(step.Output)
			if len(output) > 4000 {
				output = output[:4000] + "…"
			}
			sb.WriteString("\n### " + step.Title + " (" + step.Provider + ":" + step.Profile + ")\n" + output + "\n")
		}
		for i := range record.Steps {
			if record.Steps[i].Status != "FAILED" && record.Steps[i].Status != "SKIPPED" {
				continue
			}
			sb.WriteString("\n### Pendente: " + record.Steps[i].Title + "\n")
			if record.Steps[i].Error != "" {
				sb.WriteString(record.Steps[i].Error + "\n")
			}
		}
		record.Synthesis = sb.String()
		turn.Content = record.Synthesis
		turn.PayloadJSON = mustJSON(map[string]any{"promotion_id": record.ID, "status": record.Status})
		return true, nil
	})
	if err != nil {
		// Do not rerun the team or overwrite a cancellation after a failed write.
		_, _, _ = transitionChatPromotion(st, promotionID, func(record *WorkspaceChatPromotion) (bool, error) {
			if record.Status != "RUNNING" || record.SessionID != sessionID {
				return false, nil
			}
			record.Status = "FAILED"
			record.Error = "could not store the team synthesis"
			return true, nil
		})
	}
}

// projectStoreFor resolves the Nexus store for the background chain.
func (h *NexusHandler) projectStoreFor(projectID string) *store.Store {
	_ = projectID
	if h == nil || h.nexus == nil {
		return nil
	}
	st, err := h.nexus.OpenProject()
	if err != nil || st == nil {
		return nil
	}
	return st
}

// promotionIDForKey derives a stable promotion record id from the thread and
// the client idempotency key, so a retried propose request reads the same row
// instead of creating a second proposal.
func promotionIDForKey(sessionID, key string) string {
	sum := sha256.Sum256([]byte(sessionID + "\x00" + key))
	return "wprom_" + hex.EncodeToString(sum[:12])
}

// findChatPromotionByKey resolves the deterministic proposal record of one
// (thread, idempotency key) pair.
func findChatPromotionByKey(st *store.Store, sessionID, key string) (*WorkspaceChatPromotion, error) {
	record, err := readChatPromotion(st, promotionIDForKey(sessionID, key))
	if err != nil || record == nil {
		return nil, err
	}
	if record.SessionID != sessionID || record.Idempotency != key {
		return nil, nil
	}
	return record, nil
}
