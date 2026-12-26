package nexus

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/IAPro-Community/IAPro-SDK/gitops"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

var unsafeBranchChars = regexp.MustCompile(`[^A-Za-z0-9._/-]+`)

// Serializes managed provisioning within this process. Git still owns its
// repository locks; external processes do not participate in this mutex.
var managedWorktreeProvision sync.Mutex

// resolveExecutionWorkspace returns the concrete working directory for an
// Agent. "project" uses the canonical checkout; "worktree" creates/reuses a
// stable Agent-owned git worktree outside the source repository. Historical
// credential-isolation values (developer/strict/compat) are treated as project
// workspace isolation because provider credential sandboxing remains owned by
// the ai-cli profile layer.
func (n *Nexus) resolveExecutionWorkspace(ctx context.Context, project store.Project, agent store.Agent, cfg AgentConfig) (string, error) {
	return n.resolveExecutionWorkspaceWithMode(ctx, project, agent, cfg, false)
}

func autonomousAgentUsesWorktree(project store.Project, cfg AgentConfig) bool {
	if strings.TrimSpace(cfg.Workspace) != "" {
		return false
	}
	isolation := strings.ToLower(strings.TrimSpace(cfg.Isolation))
	if isolation == "" {
		isolation = strings.ToLower(strings.TrimSpace(project.DefaultIsolation))
	}
	return isolation == "worktree"
}

func (n *Nexus) resolveAutonomousExecutionWorkspace(ctx context.Context, project store.Project, agent store.Agent, cfg AgentConfig) (string, error) {
	if !autonomousAgentUsesWorktree(project, cfg) {
		effectiveIsolation := strings.ToLower(strings.TrimSpace(cfg.Isolation))
		if effectiveIsolation == "" {
			effectiveIsolation = strings.ToLower(strings.TrimSpace(project.DefaultIsolation))
		}
		if effectiveIsolation == "" {
			effectiveIsolation = "project"
		}
		return "", fmt.Errorf("autonomous execution requires effective Isolation=worktree; got %q", effectiveIsolation)
	}
	return n.resolveExecutionWorkspaceWithMode(ctx, project, agent, cfg, true)
}

func (n *Nexus) resolveExecutionWorkspaceWithMode(ctx context.Context, project store.Project, agent store.Agent, cfg AgentConfig, autonomous bool) (string, error) {
	if strings.TrimSpace(cfg.Workspace) != "" {
		return store.CanonicalPath(cfg.Workspace)
	}
	isolation := strings.ToLower(strings.TrimSpace(cfg.Isolation))
	if isolation == "" {
		isolation = strings.ToLower(strings.TrimSpace(project.DefaultIsolation))
	}
	switch isolation {
	case "", "project", "branch", "none", "developer", "strict", "compat":
		return project.CanonicalPath, nil
	case "worktree":
		return ensureAgentWorktree(ctx, project, agent)
	default:
		if autonomous {
			return "", fmt.Errorf("autonomous execution requires AgentConfig Isolation=worktree; got %q", isolation)
		}
		return "", fmt.Errorf("unsupported agent isolation %q", isolation)
	}
}

func validateWorktreeBase(ctx context.Context, project store.Project) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("worktree isolation requires git: %w", err)
	}
	if out, err := executil.GitCommandContext(ctx, "git", "-C", project.CanonicalPath, "rev-parse", "--is-inside-work-tree").CombinedOutput(); err != nil || strings.TrimSpace(string(out)) != "true" {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("validate worktree base: %w", ctxErr)
		}
		return fmt.Errorf("worktree isolation requires a git repository at %s", project.CanonicalPath)
	}
	return nil
}

func ensureAgentWorktree(ctx context.Context, project store.Project, agent store.Agent) (string, error) {
	managedWorktreeProvision.Lock()
	defer managedWorktreeProvision.Unlock()
	if err := ctx.Err(); err != nil {
		return "", err
	}
	client := gitops.Client{Command: executil.GitCommandContext}
	if err := validateWorktreeBase(ctx, project); err != nil {
		return "", err
	}
	dataDir, err := config.DataDir()
	if err != nil {
		return "", err
	}
	if err := validateManagedPathSegment("project id", project.ID); err != nil {
		return "", err
	}
	if err := validateManagedPathSegment("agent id", agent.ID); err != nil {
		return "", err
	}

	worktreeRoot := filepath.Join(dataDir, "worktrees")
	if err := os.MkdirAll(worktreeRoot, 0o700); err != nil {
		return "", fmt.Errorf("create worktree root: %w", err)
	}
	canonicalRoot, err := canonicalExistingManagedDir(worktreeRoot)
	if err != nil {
		return "", fmt.Errorf("resolve worktree root: %w", err)
	}

	root := filepath.Join(worktreeRoot, project.ID)
	if err := rejectManagedSymlink(root, "project worktree root"); err != nil {
		return "", err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", fmt.Errorf("create project worktree root: %w", err)
	}
	canonicalProjectRoot, err := canonicalExistingManagedDir(root)
	if err != nil {
		return "", fmt.Errorf("resolve project worktree root: %w", err)
	}
	if !pathWithinRoot(canonicalProjectRoot, canonicalRoot) {
		return "", fmt.Errorf("project worktree root escapes Nexus managed worktree root")
	}

	path := filepath.Join(root, agent.ID)
	if err := rejectManagedSymlink(path, "agent worktree"); err != nil {
		return "", err
	}
	if info, statErr := os.Lstat(path); statErr == nil {
		if !info.IsDir() {
			return "", fmt.Errorf("existing worktree path is not a directory: %s", path)
		}
		resolved, err := config.CanonicalWorkspacePath(path)
		if err != nil || !pathWithinRoot(resolved, canonicalProjectRoot) {
			return "", fmt.Errorf("existing agent worktree escapes Nexus managed project root")
		}
		trees, err := client.Worktrees(ctx, project.CanonicalPath)
		if err != nil {
			return "", fmt.Errorf("verify registered agent worktree: %w", err)
		}
		for i, tree := range trees {
			if i == 0 || tree.Bare || tree.Prunable {
				continue
			}
			candidate, err := config.CanonicalWorkspacePath(tree.Path)
			if err == nil && candidate == resolved {
				return resolved, nil
			}
		}
		return "", fmt.Errorf("existing path is not a registered worktree of this project: %s", path)
	} else if statErr != nil && !os.IsNotExist(statErr) {
		return "", statErr
	}

	branchSuffix := unsafeBranchChars.ReplaceAllString(agent.ID, "-")
	branchSuffix = strings.Trim(branchSuffix, "-./")
	if branchSuffix == "" {
		branchSuffix = "agent"
	}
	branch := "iapro/agent/" + branchSuffix

	branchExists := executil.GitCommandContext(ctx, "git", "-C", project.CanonicalPath, "show-ref", "--verify", "--quiet", "refs/heads/"+branch).Run() == nil
	if branchExists {
		// Preserve the established branch-reuse behavior. No force or checkout
		// of an already occupied branch is allowed.
		cmd := executil.GitCommandContext(ctx, "git", "-C", project.CanonicalPath, "worktree", "add", "--", path, branch)
		if err := cmd.Run(); err != nil {
			return "", fmt.Errorf("attach existing agent branch: %w", err)
		}
	} else {
		base, err := client.Head(ctx, project.CanonicalPath)
		if err != nil {
			return "", fmt.Errorf("resolve agent worktree base: %w", err)
		}
		plan := gitops.WorktreeCreatePlan{Source: project.CanonicalPath, Destination: path, Branch: branch, Base: base}
		err = client.CreateWorktree(ctx, plan, func(ctx context.Context, approved gitops.WorktreeCreatePlan, effect func() error) error {
			if approved != plan || ctx.Err() != nil {
				return gitops.ErrInvalidPlan
			}
			currentRoot, err := canonicalExistingManagedDir(root)
			if err != nil || currentRoot != canonicalProjectRoot {
				return gitops.ErrInvalidPlan
			}
			if err := rejectManagedSymlink(path, "agent worktree"); err != nil {
				return err
			}
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				return gitops.ErrInvalidPlan
			}
			// This is the existing host-authorized managed provisioning path,
			// not a remote mutation endpoint. The mutex is held throughout.
			return effect()
		})
		if err != nil {
			return "", fmt.Errorf("create agent worktree: %w", err)
		}
	}
	resolved, err := config.CanonicalWorkspacePath(path)
	if err != nil {
		return "", err
	}
	if !pathWithinRoot(resolved, canonicalProjectRoot) {
		return "", fmt.Errorf("created agent worktree escapes Nexus managed project root")
	}
	return resolved, nil
}
