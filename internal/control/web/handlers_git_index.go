package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/gitops"
	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// gitIndexTimeout bounds the whole admitted index effect.
const gitIndexTimeout = 30 * time.Second

// handleProjectGitIndex is the single mutating git-index endpoint:
// POST /api/v1/projects/{id}/git/index with { action: stage|unstage|commit,
// paths?, message?, worktree? }. It closes the review loop the agy review
// flagged: agents produce work in worktrees, but there was no in-app way to
// stage, unstage or commit it.
//
// Authority chain (fail closed at every step):
//  1. session must CanControl (route gate);
//  2. the target directory must be the canonical path or a registered
//     worktree of this project (resolveAllowedGitDiffDir);
//  3. a running agent in this project blocks the mutation (checkout parity:
//     never reorganize the index under a live provider);
//  4. the IndexPlan carries branch + expected HEAD; the SDK refuses on drift,
//     and the admission callback re-verifies the plan identity before the
//     effect runs - approval, not assumption, authorizes the mutation.
func (h *NexusHandler) handleProjectGitIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	st, err := h.nexus.OpenProject()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	projectID := projectIDFromPath(r.URL.Path)
	if projectID == "" {
		writeError(w, http.StatusNotFound, "missing project id")
		return
	}
	proj, err := st.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, "project not found")
		return
	}

	var body struct {
		Action    string   `json:"action"`
		Paths     []string `json:"paths"`
		Message   string   `json:"message"`
		Directory string   `json:"worktree"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	var action gitops.IndexAction
	switch strings.ToLower(strings.TrimSpace(body.Action)) {
	case "stage":
		action = gitops.Stage
	case "unstage":
		action = gitops.Unstage
	case "commit":
		action = gitops.Commit
	default:
		writeError(w, http.StatusBadRequest, "action must be stage, unstage or commit")
		return
	}

	message := strings.TrimSpace(body.Message)
	if action == gitops.Commit && message == "" {
		writeError(w, http.StatusBadRequest, "message is required to commit")
		return
	}
	if action != gitops.Commit && message != "" {
		message = ""
	}

	targetDir, err := resolveAllowedGitDiffDir(r.Context(), proj.CanonicalPath, body.Directory)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Checkout parity: an actively running agent owns its workspace; a
	// concurrent index mutation would race the provider's own git operations.
	// The canonical workspace and each registered worktree are separate
	// ownership domains: a canonical agent must not block a worktree index
	// operation, and vice versa.
	if err := h.rejectRunningAgentInWorkspace(st, projectID, targetDir, proj.CanonicalPath); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	paths := make([]string, 0, len(body.Paths))
	for _, raw := range body.Paths {
		p := strings.TrimSpace(raw)
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, "-") || strings.ContainsAny(p, "\x00") {
			writeError(w, http.StatusBadRequest, "invalid path")
			return
		}
		paths = append(paths, p)
	}
	if action != gitops.Commit && len(paths) == 0 {
		writeError(w, http.StatusBadRequest, "paths is required for stage/unstage")
		return
	}

	client := projectGitClient()
	ctx, cancel := context.WithTimeout(r.Context(), gitIndexTimeout)
	defer cancel()

	branch, err := client.Branch(ctx, targetDir)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "git branch unavailable")
		return
	}

	// The SDK computes its own authoritative observation (head + index +
	// patch sha). Building the plan from the same preview guarantees the
	// plan is exactly what ApplyIndex validates, and a mutation between
	// observation and effect fails closed as ErrStalePlan.
	preview, err := client.PreviewStaged(ctx, targetDir)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "git preview unavailable")
		return
	}

	plan := gitops.IndexPlan{
		Directory:           targetDir,
		Branch:              branch,
		ExpectedHead:        preview.Head,
		ExpectedFingerprint: preview.Fingerprint,
		Action:              action,
		Paths:               paths,
		Message:             message,
	}

	err = client.ApplyIndex(ctx, plan, func(admitCtx context.Context, approved gitops.IndexPlan, effect func() error) error {
		if approved.Action != plan.Action || approved.Directory != plan.Directory ||
			approved.Branch != plan.Branch || approved.ExpectedHead != plan.ExpectedHead ||
			approved.ExpectedFingerprint != plan.ExpectedFingerprint ||
			approved.Message != plan.Message || len(approved.Paths) != len(plan.Paths) ||
			admitCtx.Err() != nil {
			return gitops.ErrInvalidPlan
		}
		for i, p := range approved.Paths {
			if plan.Paths[i] != p {
				return gitops.ErrInvalidPlan
			}
		}
		return effect()
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, "git index operation failed: "+err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"action":  string(action),
		"dir":     targetDir,
		"branch":  branch,
		"message": message,
	})
}

// rejectRunningAgentInWorkspace blocks index mutations while an agent is
// actively working in this project's canonical workspace. Worktree-isolated
// agents are unaffected: the mutation targets a different directory.
func (h *NexusHandler) rejectRunningAgentInWorkspace(st *store.Store, projectID, dir, canonicalPath string) error {
	agents, err := st.ListAgents(projectID)
	if err != nil {
		return nil // agent enumeration failing must not block user work
	}
	for _, a := range agents {
		eff, _ := h.nexus.EffectiveAgentState(a.ID)
		if eff != store.AgentWorking && eff != store.AgentStarting && eff != store.AgentRecovering {
			continue
		}
		if filepath.Clean(dir) != filepath.Clean(canonicalPath) {
			// Worktree mutation: only an agent working in THIS worktree races it.
			if agentWorktreePath(st, a) != filepath.Clean(dir) {
				continue
			}
			return fmt.Errorf("agent %q (%s) is actively running in this worktree; stop it or wait for the turn to finish", a.Name, a.ID)
		}
		if !agentIsWorktreeIsolated(st, a) {
			return fmt.Errorf("agent %q (%s) is actively running in this workspace; stop it or wait for the turn to finish", a.Name, a.ID)
		}
	}
	return nil
}

// agentWorktreePath resolves the worktree directory of a worktree-isolated
// agent, or "" when the agent is not worktree-isolated.
func agentWorktreePath(st *store.Store, a store.Agent) string {
	if a.CurrentRevisionID == "" {
		return ""
	}
	rev, err := st.GetRevision(a.CurrentRevisionID)
	if err != nil {
		return ""
	}
	cfg, err := nexus.ParseAgentConfig(rev.Config)
	if err != nil {
		return ""
	}
	if !strings.EqualFold(strings.TrimSpace(cfg.Isolation), "worktree") {
		return ""
	}
	if cfg.Workspace == "" {
		return ""
	}
	clean, err := filepath.Abs(cfg.Workspace)
	if err != nil {
		return ""
	}
	return filepath.Clean(clean)
}

// agentIsWorktreeIsolated reports whether the agent runs in its own worktree
// (and therefore does not fight the index of the canonical workspace).
func agentIsWorktreeIsolated(st *store.Store, a store.Agent) bool {
	if a.CurrentRevisionID == "" {
		return false
	}
	rev, err := st.GetRevision(a.CurrentRevisionID)
	if err != nil {
		return false
	}
	cfg, err := nexus.ParseAgentConfig(rev.Config)
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(cfg.Isolation), "worktree")
}
