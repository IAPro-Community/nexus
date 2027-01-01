package web

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

const (
	consultationDiffBytes     = 24 * 1024
	consultationQuestionRunes = 4000
	consultationDefaultAsk    = "Review these changes: point out defects and risks."
)

// handleProjectConsultation POST /api/v1/projects/{id}/consultations
//
// A second opinion: another agent's account answers a question about the
// uncommitted changes. The turn is read-only, runs once and cannot start
// anything else, so a consultation never leads to another one.
func (h *NexusHandler) handleProjectConsultation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var body struct {
		RequestID string `json:"request_id"`
		Requester string `json:"requester_agent_id"`
		Target    string `json:"target_agent_id"`
		Question  string `json:"question"`
		Worktree  string `json:"worktree"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64*1024)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	question := strings.TrimSpace(body.Question)
	if utf8.RuneCountInString(question) > consultationQuestionRunes || strings.TrimSpace(body.RequestID) == "" {
		writeError(w, http.StatusBadRequest, "request_id is required and the question has a size limit")
		return
	}
	if question == "" {
		question = consultationDefaultAsk
	}
	st := h.projectStore(w)
	if st == nil {
		return
	}
	project, err := st.GetProject(projectIDFromPath(r.URL.Path))
	if err != nil {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}
	if _, err := st.GetAgent(body.Requester, project.ID); err != nil {
		writeError(w, http.StatusNotFound, "agent not found in project")
		return
	}
	target, err := st.GetAgent(body.Target, project.ID)
	if err != nil {
		writeError(w, http.StatusNotFound, "agent not found in project")
		return
	}
	if target.ID == body.Requester {
		writeError(w, http.StatusBadRequest, "the consulted agent must be another one")
		return
	}

	// A repeated request answers with the consultation it already opened.
	sessionID := consultationSessionID(project.ID, body.RequestID)
	if run, err := st.WorkspaceChatRunByKey(sessionID, body.RequestID); err == nil && run != nil {
		writeJSON(w, http.StatusOK, workspaceRunView(run))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	dir, err := resolveAllowedGitDiffDir(ctx, project.CanonicalPath, body.Worktree)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	scope, patch, err := consultationChanges(ctx, dir)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "the changes could not be read")
		return
	}
	if len(scope) == 0 {
		writeError(w, http.StatusConflict, "there are no uncommitted changes to consult about")
		return
	}
	digest := sha256.Sum256([]byte(patch))
	step, err := nexus.BuildConsultationStep(&nexus.FlowDefinition{}, nexus.ConsultationRequest{
		RequestID: body.RequestID, RequesterAgentID: body.Requester, TargetAgentID: target.ID,
		Scope: scope, Context: []string{"Question: " + question, patch},
		DiffRevision: hex.EncodeToString(digest[:6]), TimeoutSeconds: 300, Hop: 1,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.startConsultation(w, r, st, project.ID, sessionID, body.RequestID, target, step.CompiledPrompt)
}

// startConsultation opens the conversation that holds the answer and runs the
// read-only turn on the consulted agent's account.
func (h *NexusHandler) startConsultation(w http.ResponseWriter, r *http.Request, st *store.Store, projectID, sessionID, requestID string, target store.Agent, prompt string) {
	if h.workspaceChatStopping.Load() {
		writeError(w, http.StatusServiceUnavailable, "Nexus is shutting down")
		return
	}
	provider, profile := agentAccount(st, target)
	model := ""
	viaMaestro := chatMaestroProblem() == nil
	if resolved, err := h.nexus.ResolveSingleTurnResource(r.Context(), nexus.SingleTurnDelegateRequest{
		ProjectID: projectID, Prompt: prompt, PreferProvider: provider, PreferProfile: profile,
		ExplicitSelection: provider != "" || profile != "", ExecutionMode: "SAFE", Consult: true,
	}); err == nil && resolved != nil && resolved.Eligible {
		provider, profile, model = resolved.Provider, resolved.Profile, resolved.Model
	}
	if existing, err := st.GetWorkspaceChatSession(sessionID); err != nil {
		writeError(w, http.StatusInternalServerError, "could not store the consultation")
		return
	} else if existing == nil {
		// Through Maestro when the person has it ready: its route is the context
		// the consulted agent receives besides the changes.
		if _, err := st.CreateWorkspaceChatSession(store.WorkspaceChatSession{
			ID: sessionID, ProjectID: projectID, Title: "2ª opinião · " + target.Name,
			Provider: provider, Profile: profile, Model: model, ExecutionMode: "SAFE",
			ViaMaestro: viaMaestro,
		}); err != nil {
			writeError(w, http.StatusInternalServerError, "could not store the consultation")
			return
		}
	}
	run, replay, err := st.AdmitWorkspaceChatRunWithControls(sessionID, requestID, prompt, provider, profile, model, "SAFE", "")
	if errors.Is(err, store.ErrWorkspaceChatRunActive) {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not store the consultation")
		return
	}
	if replay {
		writeJSON(w, http.StatusOK, workspaceRunView(run))
		return
	}
	runCtx, finish := h.beginChatExecution(run.ID, run.SessionID)
	go h.executeWorkspaceChatRun(runCtx, finish, st, *run, prompt, chatTurnFiles{}, provider, profile, model, "SAFE", viaMaestro)
	writeJSON(w, http.StatusAccepted, workspaceRunView(run))
}

func consultationSessionID(projectID, requestID string) string {
	sum := sha256.Sum256([]byte(projectID + "\x00" + requestID))
	return "wchat_consult_" + hex.EncodeToString(sum[:12])
}

// agentAccount is the provider and profile the agent is configured with.
func agentAccount(st *store.Store, agent store.Agent) (string, string) {
	rev, err := st.GetRevision(agent.CurrentRevisionID)
	if err != nil || rev.AgentID != agent.ID {
		return "", ""
	}
	cfg, err := nexus.ParseAgentConfig(rev.Config)
	if err != nil {
		return "", ""
	}
	return strings.TrimSpace(cfg.Provider), strings.TrimSpace(cfg.Profile)
}

// consultationChanges lists the changed files and the patch of the tracked ones,
// cut to a size a question can carry. New files are listed for the agent to read.
func consultationChanges(ctx context.Context, dir string) ([]string, string, error) {
	changes, err := projectGitClient().Status(ctx, dir)
	if err != nil {
		return nil, "", err
	}
	scope := make([]string, 0, len(changes))
	for _, change := range changes {
		if change.Index != "!" {
			scope = append(scope, change.Path)
		}
	}
	out, err := executil.GitCommandContext(ctx, "git", "-C", dir, "diff", "--no-ext-diff", "--no-textconv", "HEAD", "--").Output()
	if err != nil {
		// A repository without a first commit has no HEAD to compare with.
		out, err = executil.GitCommandContext(ctx, "git", "-C", dir, "diff", "--no-ext-diff", "--no-textconv", "--cached", "--").Output()
		if err != nil {
			return nil, "", err
		}
	}
	patch := string(out)
	if len(patch) > consultationDiffBytes {
		cut := consultationDiffBytes
		for cut > 0 && !utf8.RuneStart(patch[cut]) {
			cut--
		}
		patch = patch[:cut] + "\n[the rest of the diff was left out; read the files]"
	}
	return scope, "Folder: " + dir + "\n" + patch, nil
}
