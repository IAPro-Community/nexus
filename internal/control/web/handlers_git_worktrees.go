package web

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/gitops"
	"github.com/IAPro-Community/nexus/internal/executil"
)

// ProjectGitWorktree is the read-only Git view of a checkout. It does not
// imply ownership by Nexus or authorization to remove that worktree.
type ProjectGitWorktree struct {
	Path      string `json:"path"`
	Head      string `json:"head"`
	Branch    string `json:"branch"`
	IsPrimary bool   `json:"is_primary"`
	Detached  bool   `json:"detached"`
	Locked    bool   `json:"locked"`
	Prunable  bool   `json:"prunable"`
}

func projectGitClient() gitops.Client {
	return gitops.Client{Command: func(ctx context.Context, name string, args ...string) *exec.Cmd {
		cmd := executil.CommandContext(ctx, name, args...)
		cmd.Env = make([]string, 0)
		for _, entry := range os.Environ() {
			key, _, _ := strings.Cut(entry, "=")
			if !strings.HasPrefix(strings.ToUpper(key), "GIT_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		return cmd
	}}
}

// listProjectGitWorktrees delegates Git framing and execution to the shared SDK.
func listProjectGitWorktrees(parent context.Context, dir string) ([]ProjectGitWorktree, error) {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	worktrees, err := projectGitClient().Worktrees(ctx, dir)
	if err != nil {
		return nil, err
	}
	return projectGitWorktreeViews(worktrees), nil
}

func parseGitWorktreesPorcelain(output []byte) []ProjectGitWorktree {
	worktrees, err := gitops.ParseWorktrees(output)
	if err != nil {
		return []ProjectGitWorktree{}
	}
	return projectGitWorktreeViews(worktrees)
}

func projectGitWorktreeViews(worktrees []gitops.Worktree) []ProjectGitWorktree {
	views := make([]ProjectGitWorktree, 0, len(worktrees))
	for i, wt := range worktrees {
		views = append(views, ProjectGitWorktree{
			Path:      filepath.Clean(wt.Path),
			Head:      wt.Head,
			Branch:    wt.Branch,
			IsPrimary: i == 0,
			Detached:  wt.Detached,
			Locked:    wt.Locked,
			Prunable:  wt.Prunable,
		})
	}
	return views
}
