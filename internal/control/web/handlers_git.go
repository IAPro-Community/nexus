package web

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/gitops"
	"github.com/IAPro-Community/nexus/internal/executil"
)

const maxGitDiffBytes = 256 * 1024

// ProjectGitDiffFile summarizes one changed path in a repository or worktree.
type ProjectGitDiffFile struct {
	Path           string `json:"path"`
	Status         string `json:"status"`
	Additions      int    `json:"additions"`
	Deletions      int    `json:"deletions"`
	IndexStatus    string `json:"index_status"`
	WorktreeStatus string `json:"worktree_status"`
}

// ProjectGitDiffFilePatch carries the per-file unified patch so the UI can
// render side-by-side or per-file views without re-parsing the combined text.
type ProjectGitDiffFilePatch struct {
	Path  string `json:"path"`
	Patch string `json:"patch"`
}

// ProjectGitDiffResponse is returned by GET /api/v1/projects/:id/git/diff.
type ProjectGitDiffResponse struct {
	ProjectID        string                      `json:"project_id"`
	Dir              string                      `json:"dir"`
	Branch           string                      `json:"branch"`
	IndexHead        string                      `json:"index_head,omitempty"`
	IndexFingerprint string                      `json:"index_fingerprint,omitempty"`
	Files            []ProjectGitDiffFile        `json:"files"`
	FilePatches      []ProjectGitDiffFilePatch   `json:"file_patches,omitempty"`
	DiffText         string                      `json:"diff_text"`
	Truncated        bool                        `json:"truncated"`
	IsClean          bool                        `json:"is_clean"`
	CommitDraft      *gitops.CommitDraft         `json:"commit_draft,omitempty"`
	Verification     *ProjectGitDiffVerification `json:"verification,omitempty"`
}

// ProjectGitBranchesResponse is returned by GET /api/v1/projects/:id/git/branches
type ProjectGitBranchesResponse struct {
	ProjectID          string               `json:"project_id"`
	CanonicalPath      string               `json:"canonical_path"`
	CurrentBranch      string               `json:"current_branch"`
	HeadDetached       bool                 `json:"head_detached,omitempty"`
	DefaultBranch      string               `json:"default_branch"`
	Branches           []string             `json:"branches"`
	RemoteBranches     []string             `json:"remote_branches"`
	IsClean            bool                 `json:"is_clean"`
	ModifiedCount      int                  `json:"modified_count"`
	Worktrees          []ProjectGitWorktree `json:"worktrees"`
	WorktreesAvailable bool                 `json:"worktrees_available"`
}

// handleProjectGitBranches GET /api/v1/projects/{projectID}/git/branches
func (h *NexusHandler) handleProjectGitBranches(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodGet) {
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

	dir := proj.CanonicalPath
	current, detached := readGitHead(dir)
	// A configured default cannot establish what is currently checked out.
	observed := []string{}
	if current != "" && !detached {
		observed = append(observed, current)
	}

	if r.URL.Query().Get("summary") == "1" {
		writeJSON(w, http.StatusOK, ProjectGitBranchesResponse{
			ProjectID:          proj.ID,
			CanonicalPath:      proj.CanonicalPath,
			CurrentBranch:      current,
			HeadDetached:       detached,
			DefaultBranch:      proj.DefaultBranch,
			Branches:           observed,
			RemoteBranches:     []string{},
			IsClean:            true,
			ModifiedCount:      0,
			Worktrees:          []ProjectGitWorktree{},
			WorktreesAvailable: false,
		})
		return
	}

	// 1. List local branches
	var branches []string
	cmdList := executil.GitCommandContext(r.Context(), "git", "for-each-ref", "--format=%(refname:strip=2)", "refs/heads/")
	cmdList.Dir = dir
	if out, err := cmdList.Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		for _, l := range lines {
			name := strings.TrimSpace(l)
			if name != "" {
				branches = append(branches, name)
			}
		}
	}
	if len(branches) == 0 {
		branches = observed
	}

	// 2. List remote branches
	var remoteBranches []string
	cmdRemote := executil.GitCommandContext(r.Context(), "git", "branch", "-r", "--no-color")
	cmdRemote.Dir = dir
	if out, err := cmdRemote.Output(); err == nil {
		lines := strings.Split(string(out), "\n")
		for _, l := range lines {
			name := strings.TrimSpace(l)
			if name != "" && !strings.Contains(name, "->") {
				remoteBranches = append(remoteBranches, name)
			}
		}
	}

	// 3. Status check: an unavailable observation is never clean.
	changes, err := projectGitClient().Status(r.Context(), dir)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "git status unavailable")
		return
	}
	modifiedCount := len(changes)
	isClean := modifiedCount == 0

	worktrees, worktreesErr := listProjectGitWorktrees(r.Context(), dir)
	if worktrees == nil {
		worktrees = []ProjectGitWorktree{}
	}

	resp := ProjectGitBranchesResponse{
		ProjectID:          proj.ID,
		CanonicalPath:      proj.CanonicalPath,
		CurrentBranch:      current,
		HeadDetached:       detached,
		DefaultBranch:      proj.DefaultBranch,
		Branches:           branches,
		RemoteBranches:     remoteBranches,
		IsClean:            isClean,
		ModifiedCount:      modifiedCount,
		Worktrees:          worktrees,
		WorktreesAvailable: worktreesErr == nil,
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleProjectGitCheckout POST /api/v1/projects/{projectID}/git/checkout
func (h *NexusHandler) handleProjectGitCheckout(w http.ResponseWriter, r *http.Request) {
	if !requireMethod(w, r, http.MethodPost) {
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
		Branch string `json:"branch"`
		Create bool   `json:"create"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&body); err != nil || strings.TrimSpace(body.Branch) == "" {
		writeError(w, http.StatusBadRequest, "branch is required")
		return
	}
	targetBranch := strings.TrimSpace(body.Branch)
	// Basic sanitization against flags or illegal chars
	if strings.HasPrefix(targetBranch, "-") || strings.ContainsAny(targetBranch, " ~^:?*[\\") {
		writeError(w, http.StatusBadRequest, "invalid branch name")
		return
	}

	dir := proj.CanonicalPath
	ctx, cancel := context.WithTimeout(r.Context(), gitIndexTimeout)
	defer cancel()
	if !h.allowGitWorkspaceMutation(w, ctx, st, proj, dir) {
		return
	}
	git := func(args ...string) *exec.Cmd {
		cmd := executil.GitCommandContext(ctx, "git", args...)
		cmd.Dir = dir
		return cmd
	}
	if git("check-ref-format", "refs/heads/"+targetBranch).Run() != nil {
		writeError(w, http.StatusBadRequest, "invalid branch name")
		return
	}

	// Unlike checkout, switch never treats a missing branch as a path to
	// restore. Keep Git's normal unique-remote guessing for short names.
	expected := targetBranch
	cmd := git("switch", "--", targetBranch)
	if body.Create {
		cmd = git("switch", "--create", targetBranch)
	} else if _, branch, qualified := strings.Cut(targetBranch, "/"); qualified &&
		git("show-ref", "--verify", "--quiet", "refs/remotes/"+targetBranch).Run() == nil &&
		git("show-ref", "--verify", "--quiet", "refs/heads/"+targetBranch).Run() != nil {
		// A qualified remote must produce a tracking branch, not detached HEAD.
		expected = branch
		cmd = git("switch", "--track", "--", targetBranch)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		sanitizedOut := strings.ReplaceAll(strings.TrimSpace(string(out)), "\n", " ")
		writeError(w, http.StatusBadRequest, fmt.Sprintf("git checkout failed: %s", sanitizedOut))
		return
	}

	ref, err := projectGitClient().Branch(ctx, dir)
	writeCheckoutResult(w, expected, ref, err, out)
}

func writeCheckoutResult(w http.ResponseWriter, expected, ref string, err error, out []byte) {
	if err != nil || ref != "refs/heads/"+expected {
		writeError(w, http.StatusConflict, "could not confirm the checked-out branch; refresh Git status")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success":        true,
		"current_branch": strings.TrimPrefix(ref, "refs/heads/"),
		"output":         strings.TrimSpace(string(out)),
	})
}

func resolveAllowedGitDiffDir(ctx context.Context, canonicalPath, requestedWorktree string) (string, error) {
	base := filepath.Clean(canonicalPath)
	raw := strings.TrimSpace(requestedWorktree)
	if raw == "" {
		return base, nil
	}
	candidate, err := filepath.EvalSymlinks(filepath.Clean(raw))
	if err != nil {
		return "", fmt.Errorf("worktree %q is not registered for this project", raw)
	}
	candidate = filepath.Clean(candidate)
	if candidate == base {
		return base, nil
	}
	worktrees, err := listProjectGitWorktrees(ctx, base)
	if err == nil {
		for _, wt := range worktrees {
			if filepath.Clean(wt.Path) == candidate {
				return candidate, nil
			}
		}
	}
	return "", fmt.Errorf("worktree %q is not registered for this project", raw)
}

func classifyGitPorcelainStatus(xy string) string {
	switch {
	case xy == "??":
		return "untracked"
	case strings.Contains(xy, "R"):
		return "renamed"
	case strings.Contains(xy, "A"):
		return "added"
	case strings.Contains(xy, "D"):
		return "deleted"
	default:
		return "modified"
	}
}

func parseGitNumstat(output string) map[string][2]int {
	stats := make(map[string][2]int)
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		add, _ := strconv.Atoi(strings.TrimSpace(parts[0]))
		delCount, _ := strconv.Atoi(strings.TrimSpace(parts[1]))
		path := strings.TrimSpace(parts[2])
		if path != "" {
			stats[path] = [2]int{add, delCount}
		}
	}
	return stats
}

// handleProjectGitDiff GET /api/v1/projects/{projectID}/git/diff
func (h *NexusHandler) handleProjectGitDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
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

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	targetDir, err := resolveAllowedGitDiffDir(ctx, proj.CanonicalPath, r.URL.Query().Get("worktree"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	scope := r.URL.Query().Get("scope")
	if scope == "" {
		scope = "all"
	}
	if scope != "all" && scope != "staged" && scope != "unstaged" {
		writeError(w, http.StatusBadRequest, "invalid git diff scope")
		return
	}

	branch := readGitBranchFast(targetDir)
	if branch == "" {
		branch = getGitBranch(targetDir)
	}
	if branch == "" {
		branch = proj.DefaultBranch
	}
	stagedPreview, stagedPreviewErr := projectGitClient().PreviewStaged(ctx, targetDir)
	indexHead, indexFingerprint := "", ""
	if stagedPreviewErr == nil {
		indexHead, indexFingerprint = stagedPreview.Head, stagedPreview.Fingerprint
	}

	changes, err := projectGitClient().Status(ctx, targetDir)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("git status failed: %v", err))
		return
	}

	diffArgs := []string{"-C", targetDir, "diff", "--no-ext-diff", "--no-textconv"}
	var revisionArgs []string
	switch scope {
	case "staged":
		revisionArgs = []string{"--cached"}
	case "all":
		revisionArgs = []string{"HEAD"}
	}
	runDiff := func(option string) ([]byte, error) {
		args := append(append([]string{}, diffArgs...), option)
		args = append(args, revisionArgs...)
		args = append(args, "--")
		out, err := executil.GitCommandContext(ctx, "git", args...).Output()
		if err != nil && scope == "all" {
			// Preserve the existing unborn-branch fallback.
			out, err = executil.GitCommandContext(ctx, "git", append(append([]string{}, diffArgs...), option, "--")...).Output()
		}
		return out, err
	}
	numstatOut, err := runDiff("--numstat")
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "git diff statistics unavailable")
		return
	}
	numstats := parseGitNumstat(string(numstatOut))

	files := make([]ProjectGitDiffFile, 0)
	seen := make(map[string]struct{})
	for _, change := range changes {
		xy := change.Index + change.Worktree
		if scope == "staged" {
			if change.Index == " " || change.Index == "?" || change.Index == "!" {
				continue
			}
			xy = change.Index + " "
		} else if scope == "unstaged" {
			if change.Worktree == " " {
				continue
			}
			if xy != "??" {
				xy = " " + change.Worktree
			}
		}
		path := change.Path
		if _, dup := seen[path]; dup {
			continue
		}
		seen[path] = struct{}{}
		counts := numstats[path]
		files = append(files, ProjectGitDiffFile{
			Path:           path,
			Status:         classifyGitPorcelainStatus(xy),
			Additions:      counts[0],
			Deletions:      counts[1],
			IndexStatus:    change.Index,
			WorktreeStatus: change.Worktree,
		})
	}

	diffOut, diffErr := runDiff("--no-color")
	if diffErr != nil {
		writeError(w, http.StatusServiceUnavailable, "git diff unavailable")
		return
	}
	truncated := false
	if len(diffOut) > maxGitDiffBytes {
		diffOut = diffOut[:maxGitDiffBytes]
		truncated = true
	}

	// Per-file patches for the side-by-side/per-file view: split the full
	// diff on its "diff --git" headers. Bounded by the same overall cap.
	filePatches := splitGitDiffPerFile(string(diffOut))

	var draft *gitops.CommitDraft
	if proposal, ok := gitops.SuggestStagedCommit(changes); ok && scope != "unstaged" {
		draft = &proposal
	}
	isClean := len(changes) == 0 && len(diffOut) == 0
	currentHead := indexHead
	if currentHead == "" {
		currentHead = readGitHeadSHA(ctx, targetDir)
	}
	verification := resolveProjectGitDiffVerification(st, proj.ID, targetDir, branch, currentHead)
	writeJSON(w, http.StatusOK, ProjectGitDiffResponse{
		ProjectID:        proj.ID,
		Dir:              targetDir,
		Branch:           branch,
		IndexHead:        indexHead,
		IndexFingerprint: indexFingerprint,
		Files:            files,
		FilePatches:      filePatches,
		DiffText:         string(diffOut),
		Truncated:        truncated,
		IsClean:          isClean,
		CommitDraft:      draft,
		Verification:     verification,
	})
}

// splitGitDiffPerFile splits a combined `git diff` output into per-file
// unified patches, keyed by the path in each "diff --git a/X b/X" header.
func splitGitDiffPerFile(diffText string) []ProjectGitDiffFilePatch {
	if strings.TrimSpace(diffText) == "" {
		return nil
	}
	patches := make([]ProjectGitDiffFilePatch, 0, 8)
	var current []string
	currentPath := ""
	flush := func() {
		if currentPath != "" && len(current) > 0 {
			patches = append(patches, ProjectGitDiffFilePatch{
				Path:  currentPath,
				Patch: strings.Join(current, "\n"),
			})
		}
		current = nil
	}
	for _, line := range strings.Split(diffText, "\n") {
		if strings.HasPrefix(line, "diff --git ") {
			flush()
			// "diff --git a/path b/path" — prefer the b/ side (rename target).
			rest := strings.TrimPrefix(line, "diff --git ")
			parts := strings.Split(rest, " ")
			if len(parts) == 2 && strings.HasPrefix(parts[1], "b/") {
				currentPath = strings.TrimPrefix(parts[1], "b/")
			} else if len(parts) > 0 {
				currentPath = strings.TrimPrefix(parts[len(parts)-1], "b/")
			}
		}
		if currentPath != "" {
			current = append(current, line)
		}
	}
	flush()
	return patches
}

// readGitBranchFast resolves the checked-out Git branch (or short detached SHA)
// directly from `.git/HEAD` (including linked worktree `gitdir:` files) without
// spawning a `git` subprocess.
func readGitBranchFast(dir string) string {
	name, _ := readGitHead(dir)
	return name
}

func readGitHead(dir string) (name string, detached bool) {
	dotGit := filepath.Join(dir, ".git")
	info, err := os.Stat(dotGit)
	if os.IsNotExist(err) && dir != "" {
		// Ask Git to resolve subfolders using its repository, ownership and
		// filesystem boundaries. Keep ordinary project roots process-free.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		cmd := executil.GitCommandContext(ctx, "git", "rev-parse", "--absolute-git-dir")
		cmd.Dir = dir
		out, resolveErr := cmd.Output()
		if resolveErr != nil {
			return "", false
		}
		dotGit = strings.TrimRight(string(out), "\r\n")
		if !filepath.IsAbs(dotGit) {
			return "", false
		}
		info, err = os.Stat(dotGit)
	}
	if err != nil {
		return "", false
	}
	gitDir := dotGit
	if !info.IsDir() {
		raw, err := os.ReadFile(dotGit)
		if err != nil {
			return "", false
		}
		line := strings.TrimSpace(string(raw))
		if !strings.HasPrefix(line, "gitdir:") {
			return "", false
		}
		target := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
		if target == "" {
			return "", false
		}
		if !filepath.IsAbs(target) {
			target = filepath.Join(dir, target)
		}
		gitDir = filepath.Clean(target)
	}
	data, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return "", false
	}
	content := strings.TrimSpace(string(data))
	if strings.HasPrefix(content, "ref: refs/heads/") {
		return strings.TrimPrefix(content, "ref: refs/heads/"), false
	}
	if len(content) == 40 || len(content) == 64 {
		if _, err := hex.DecodeString(content); err == nil {
			return content[:7], true
		}
	}
	return "", false
}
