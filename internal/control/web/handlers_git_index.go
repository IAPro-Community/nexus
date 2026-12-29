package web

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/gitops"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/executil"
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
		Action              string   `json:"action"`
		Paths               []string `json:"paths"`
		Message             string   `json:"message"`
		Directory           string   `json:"worktree"`
		ExpectedHead        string   `json:"expected_head"`
		ExpectedFingerprint string   `json:"expected_fingerprint"`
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
	if action == gitops.Commit && (strings.TrimSpace(body.ExpectedHead) == "" || strings.TrimSpace(body.ExpectedFingerprint) == "") {
		writeError(w, http.StatusConflict, "staged changes were not reviewed; reload the diff before committing")
		return
	}
	if action != gitops.Commit && message != "" {
		message = ""
	}

	ctx, cancel := context.WithTimeout(r.Context(), gitIndexTimeout)
	defer cancel()
	targetDir, err := resolveAllowedGitDiffDir(ctx, proj.CanonicalPath, body.Directory)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Checkout parity: an actively running agent owns its workspace; a
	// concurrent index mutation would race the provider's own git operations.
	// The canonical workspace and each registered worktree are separate
	// ownership domains: a canonical agent must not block a worktree index
	// operation, and vice versa.
	if !h.allowGitWorkspaceMutation(w, ctx, st, proj, targetDir) {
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
	if action == gitops.Commit && (preview.Head != body.ExpectedHead || preview.Fingerprint != body.ExpectedFingerprint) {
		writeError(w, http.StatusConflict, "staged changes changed after review; reload the diff before committing")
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

// Checkout and index changes affect the whole worktree, including agents
// rooted in subdirectories. A configured isolation mode alone proves nothing.
func (h *NexusHandler) allowGitWorkspaceMutation(w http.ResponseWriter, ctx context.Context, st *store.Store, project store.Project, dir string) bool {
	var target os.FileInfo
	for _, kind := range []string{"", "EPHEMERAL_WORKER"} {
		agents, err := st.ListAgentsFiltered(project.ID, kind)
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "project agents unavailable")
			return false
		}
		for _, a := range agents {
			state, err := h.nexus.EffectiveAgentState(a.ID)
			if err != nil {
				writeError(w, http.StatusServiceUnavailable, "agent state unavailable")
				return false
			}
			switch state {
			case store.AgentWorking, store.AgentStarting, store.AgentRecovering, store.AgentHandoff:
			default:
				continue
			}
			if target == nil {
				target = gitWorktreeIdentity(ctx, dir)
			}
			workspace := h.agentGitWorkspace(ctx, st, project, a)
			owner := gitWorktreeIdentity(ctx, workspace)
			if target == nil || owner == nil {
				writeError(w, http.StatusConflict, fmt.Sprintf("cannot confirm workspace isolation for agent %q (%s)", a.Name, a.ID))
				return false
			}
			if os.SameFile(target, owner) {
				writeError(w, http.StatusConflict, fmt.Sprintf("agent %q (%s) is actively running in this workspace; stop it or wait for the turn to finish", a.Name, a.ID))
				return false
			}
		}
	}
	return true
}

// Git's per-worktree directory owns HEAD and the index. Comparing its file
// identity also handles subfolders, symlinks and case-insensitive filesystems.
func gitWorktreeIdentity(ctx context.Context, dir string) os.FileInfo {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	out, err := executil.GitCommandContext(ctx, "git", "-C", dir, "rev-parse", "--absolute-git-dir").Output()
	if err != nil {
		return nil
	}
	info, err := os.Stat(strings.TrimRight(string(out), "\r\n"))
	if err != nil || !info.IsDir() {
		return nil
	}
	return info
}

// Prefer the live execution path over configuration edited after launch.
// Before registration, mirror resolveExecutionWorkspaceWithMode without
// provisioning a worktree or changing the repository to check ownership.
func (h *NexusHandler) agentGitWorkspace(ctx context.Context, st *store.Store, project store.Project, a store.Agent) string {
	gen, err := st.CurrentGeneration(a.ID)
	if err == nil {
		if session, ok := h.nexus.RuntimeRegistry().Get(gen.RuntimeID); ok && session.IsActive() {
			return session.Workspace
		}
		return ""
	}
	if err != store.ErrNotFound {
		return ""
	}
	rev, err := st.GetRevision(a.CurrentRevisionID)
	if err != nil || rev.AgentID != a.ID {
		return ""
	}
	cfg, err := nexus.ParseAgentConfig(rev.Config)
	if err != nil {
		return ""
	}
	if strings.TrimSpace(cfg.Workspace) != "" {
		path, err := store.CanonicalPath(cfg.Workspace)
		if err != nil {
			return ""
		}
		return path
	}
	isolation := strings.TrimSpace(cfg.Isolation)
	if isolation == "" {
		isolation = strings.TrimSpace(project.DefaultIsolation)
	}
	switch strings.ToLower(isolation) {
	case "", "project", "branch", "none", "developer", "strict", "compat":
		return project.CanonicalPath
	case "worktree":
		data, err := config.DataDir()
		if err != nil {
			return ""
		}
		path := filepath.Join(data, "worktrees", project.ID, a.ID)
		path, err = store.CanonicalPath(path)
		if err != nil {
			return ""
		}
		trees, err := listProjectGitWorktrees(ctx, project.CanonicalPath)
		if err != nil {
			return ""
		}
		for _, tree := range trees {
			if !tree.IsPrimary && !tree.Prunable && tree.Path == path {
				return path
			}
		}
	}
	return ""
}
