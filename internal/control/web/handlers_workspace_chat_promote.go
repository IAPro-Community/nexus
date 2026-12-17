package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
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

func readChatPromotion(st *store.Store, id string) (*WorkspaceChatPromotion, error) {
	raw, err := st.GetSetting(workspaceChatPromotionKeyPrefix + id)
	if err != nil {
		return nil, nil
	}
	var out WorkspaceChatPromotion
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func writeChatPromotion(st *store.Store, record *WorkspaceChatPromotion) error {
	raw, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return st.PutSetting(workspaceChatPromotionKeyPrefix+record.ID, string(raw))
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
				proposal, perr := h.promotionProposal(r.Context(), projectID, existing.Goal)
				if perr != nil {
					writeError(w, http.StatusBadRequest, perr.Error())
					return
				}
				writeJSON(w, http.StatusOK, map[string]any{
					"promotion": existing,
					"proposal":  proposal,
					"replayed":  true,
				})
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
		if err := writeChatPromotion(st, record); err != nil {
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
	switch parts[6] {
	case "cancel":
		if record.Status == "RUNNING" {
			// Stop the in-flight chain at the next step boundary. The chain
			// goroutine observes the record status before each step, so
			// canceling is race-safe and honest: the current step finishes or
			// is interrupted on its own runtime, no new step starts.
			record.Status = "CANCELED"
			record.UpdatedAt = time.Now().UTC()
			if err := writeChatPromotion(st, record); err != nil {
				writeError(w, http.StatusInternalServerError, err.Error())
				return
			}
			writeJSON(w, http.StatusOK, record)
			return
		}
		record.Status = "CANCELED"
		record.UpdatedAt = time.Now().UTC()
		if err := writeChatPromotion(st, record); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, record)
	case "approve":
		if record.Status == "CANCELED" {
			writeError(w, http.StatusConflict, "promotion was canceled; create a new proposal")
			return
		}
		var body struct {
			Goal string `json:"goal"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, workspaceChatMaxBodyBytes)).Decode(&body)
		}
		goal := strings.TrimSpace(body.Goal)
		if goal != "" && goal != record.Goal {
			writeJSON(w, http.StatusConflict, map[string]any{
				"error":     "goal changed after the proposal was shown; propose again so the team/limits reflect the new scope",
				"promotion": record,
			})
			return
		}
		// Idempotent approval: a team that already started (or finished) is
		// returned unchanged, never duplicated.
		if record.Status != "PREPARED" && record.Status != "REJECTED" {
			writeJSON(w, http.StatusOK, record)
			return
		}
		// Gradual rollout: the team chain is only available when the
		// Composer+Flow optional capability is enabled. Mission is
		// discontinued and is not part of this path.
		if !optionalFeatureEnabled(featureComposer) || !optionalFeatureEnabled(featureFlow) {
			writeError(w, http.StatusConflict, "team execution is disabled: enable NEXUS_FEATURES_ENABLED=true with NEXUS_FEATURE_COMPOSER=true and NEXUS_FEATURE_FLOW=true")
			return
		}
		// Freeze the approved plan and start the sequential chain once.
		record.Status = "RUNNING"
		record.Error = ""
		record.UpdatedAt = time.Now().UTC()
		for i := range record.Steps {
			record.Steps[i].Status = "PENDING"
			record.Steps[i].Output = ""
			record.Steps[i].Error = ""
		}
		if err := writeChatPromotion(st, record); err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		chainCtx, cancel := context.WithCancel(context.Background())
		h.workspaceChatCancels.Store("promotion:"+record.ID, cancel)
		go h.executeChatTeam(chainCtx, cancel, projectID, sessionID, record.ID)
		writeJSON(w, http.StatusOK, record)
	}
}

// executeChatTeam runs the approved team steps in dependency order through the
// canonical DelegateSingleTurn path. Each step is a real provider turn; the
// previous step's output is carried as bounded context to the next (the
// reviewer checks the analysis against the files). A cancel request flips the
// durable record to CANCELED before the next step and the chain stops.
func (h *NexusHandler) executeChatTeam(ctx context.Context, cancel context.CancelFunc, projectID, sessionID, promotionID string) {
	defer func() {
		h.workspaceChatCancels.Delete("promotion:" + promotionID)
		cancel()
	}()
	st := h.projectStoreFor(projectID)
	if st == nil {
		return
	}
	persist := func(record *WorkspaceChatPromotion) {
		record.UpdatedAt = time.Now().UTC()
		_ = writeChatPromotion(st, record)
	}
	load := func() *WorkspaceChatPromotion {
		record, err := readChatPromotion(st, promotionID)
		if err != nil || record == nil {
			return nil
		}
		return record
	}
	startedAt := time.Now()
	for {
		if ctx.Err() != nil {
			if record := load(); record != nil && record.Status == "RUNNING" {
				record.Status = "CANCELED"
				persist(record)
			}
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
			record.Steps[next].Status = "SKIPPED"
			record.Steps[next].Error = "depende de passo falho: " + blockedBy
			persist(record)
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
		step := &record.Steps[next]
		step.Status = "RUNNING"
		persist(record)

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
		})
		record = load()
		if record == nil {
			return
		}
		if ctx.Err() != nil || record.Status == "CANCELED" {
			if record.Status != "CANCELED" {
				record.Status = "CANCELED"
			}
			if err != nil {
				record.Steps[next].Status = "FAILED"
				record.Steps[next].Error = err.Error()
			}
			persist(record)
			return
		}
		if err != nil {
			record.Steps[next].Status = "FAILED"
			record.Steps[next].Error = err.Error()
			persist(record)
			continue
		}
		record.Steps[next].Status = "DONE"
		record.Steps[next].Provider = result.Provider
		record.Steps[next].Profile = result.Profile
		record.Steps[next].Output = result.Output
		record.Steps[next].Error = ""
		persist(record)
	}

	record := load()
	if record == nil || record.Status != "RUNNING" {
		return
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
	// Final synthesis from the real outputs (no invented success). A partial
	// chain states which steps failed/skipped.
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Resumo da equipe (%d de %d passos concluídos", done, len(record.Steps)))
	if failed+skipped > 0 {
		sb.WriteString(fmt.Sprintf(", %d falharam, %d pulados", failed, skipped))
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
	_ = startedAt
	record.UpdatedAt = time.Now().UTC()
	_ = writeChatPromotion(st, record)
	_, _ = st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{
		SessionID: sessionID,
		Role:      store.WorkspaceChatAssistant,
		Content:   record.Synthesis,
		Kind:      "team_synthesis",
		PayloadJSON: mustJSON(map[string]any{
			"promotion_id": record.ID,
			"status":       record.Status,
		}),
	})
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
