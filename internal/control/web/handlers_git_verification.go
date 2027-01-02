package web

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// ProjectGitDiffVerification summarizes the newest structured verification
// evidence linked to the diff's workspace/revision. A completed run without
// recorded verifications intentionally stays "missing", and uncommitted edits
// prevent reporting a stale green "passed" badge.
type ProjectGitDiffVerification struct {
	Status      string `json:"status"` // "passed" | "failed" | "pending" | "stale" | "missing"
	RunID       string `json:"run_id,omitempty"`
	Command     string `json:"command,omitempty"`
	PassedCount int    `json:"passed_count,omitempty"`
	FailedCount int    `json:"failed_count,omitempty"`
	CommitSHA   string `json:"commit_sha,omitempty"`
	CurrentHead string `json:"current_head,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	// Results are the checks behind Status, so a reviewer reads the same list
	// the summary was computed from.
	Results []ProjectGitDiffCheck `json:"results,omitempty"`
}

// ProjectGitDiffCheck is one recorded command. It comes from a process that
// ran, never from what an agent wrote.
type ProjectGitDiffCheck struct {
	Command       string `json:"command"`
	Passed        bool   `json:"passed"`
	Skipped       bool   `json:"skipped,omitempty"`
	ExitCode      int    `json:"exit_code"`
	OutputSnippet string `json:"output_snippet,omitempty"`
	DurationMs    int64  `json:"duration_ms,omitempty"`
	VerifiedAt    string `json:"verified_at,omitempty"`
}

func projectGitDiffChecks(latest []runner.VerificationResult) []ProjectGitDiffCheck {
	checks := make([]ProjectGitDiffCheck, 0, len(latest))
	for _, v := range latest {
		check := ProjectGitDiffCheck{
			Command:       strings.TrimSpace(v.Command),
			Passed:        v.Passed,
			Skipped:       v.Skipped,
			ExitCode:      v.ExitCode,
			OutputSnippet: v.OutputSnippet,
			DurationMs:    v.DurationMs,
		}
		if !v.VerifiedAt.IsZero() {
			check.VerifiedAt = v.VerifiedAt.UTC().Format(time.RFC3339)
		}
		checks = append(checks, check)
	}
	return checks
}

func readGitHeadSHA(ctx context.Context, dir string) string {
	if strings.TrimSpace(dir) == "" {
		return ""
	}
	cmd := executil.GitCommandContext(ctx, "git", "-C", dir, "rev-parse", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func resolveProjectGitDiffVerification(
	st *store.Store,
	projectID, targetDir, branch, currentHead string,
) *ProjectGitDiffVerification {
	missing := &ProjectGitDiffVerification{
		Status:      "missing",
		CurrentHead: strings.TrimSpace(currentHead),
	}
	if st == nil || strings.TrimSpace(projectID) == "" {
		return missing
	}
	records, err := st.ListMissionRunsForProject(projectID, 20)
	if err != nil || len(records) == 0 {
		return missing
	}
	cleanTarget := ""
	if strings.TrimSpace(targetDir) != "" {
		cleanTarget = filepath.Clean(targetDir)
	}
	branch = strings.TrimSpace(branch)
	head := strings.TrimSpace(currentHead)

	for i := range records {
		rec := records[i]
		if strings.TrimSpace(rec.PayloadJSON) == "" {
			continue
		}
		var run runner.MissionRun
		if err := json.Unmarshal([]byte(rec.PayloadJSON), &run); err != nil {
			continue
		}
		if !missionRunMatchesDiff(&run, cleanTarget, branch) {
			continue
		}
		if isActiveVerificationState(run.State) && !missionRunHasLatestFailedVerification(&run) {
			return &ProjectGitDiffVerification{
				Status:      "pending",
				RunID:       run.ID,
				CurrentHead: head,
				UpdatedAt:   rec.UpdatedAt.UTC().Format(time.RFC3339),
				Results:     projectGitDiffChecks(collectLatestVerifications(&run)),
			}
		}
		summary, ok := summarizeMissionRunVerifications(&run, cleanTarget, head, rec.UpdatedAt)
		if ok {
			return summary
		}
	}
	return missing
}

func missionRunMatchesDiff(run *runner.MissionRun, cleanTarget, branch string) bool {
	ws := strings.TrimSpace(run.Workspace)
	intWS := strings.TrimSpace(run.IntegratedWorkspace)
	if intWS != "" {
		// After integration, only the integrated workspace represents the final
		// diff. The original path may still be a clean base checkout.
		return cleanTarget != "" && filepath.Clean(intWS) == cleanTarget
	}
	if ws != "" {
		return cleanTarget != "" && filepath.Clean(ws) == cleanTarget
	}
	if branch == "" {
		return false
	}
	for i := range run.PackageRuns {
		if cap := run.PackageRuns[i].ContextCapsule; cap != nil && strings.TrimSpace(cap.Branch) == branch {
			return true
		}
	}
	return false
}

func isActiveVerificationState(state runner.State) bool {
	switch state {
	case runner.StatePending,
		runner.StateReady,
		runner.StateAllocating,
		runner.StateCompiling,
		runner.StateExecuting,
		runner.StateTesting,
		runner.StateReviewing,
		runner.StateVerifying,
		runner.StateRemediating:
		return true
	default:
		return false
	}
}

func collectLatestVerifications(run *runner.MissionRun) []runner.VerificationResult {
	byCommand := make(map[string]runner.VerificationResult)
	orderedKeys := make([]string, 0, 8)
	seq := 0

	record := func(scope string, v runner.VerificationResult) {
		seq++
		cmd := strings.ToLower(strings.TrimSpace(v.Command))
		var key string
		if cmd == "" {
			key = scope + "#idx:" + strconv.Itoa(seq)
		} else {
			key = scope + ":" + cmd
		}
		prev, exists := byCommand[key]
		if !exists {
			orderedKeys = append(orderedKeys, key)
			byCommand[key] = v
			return
		}
		// Prefer the newer timestamp; when timestamps are equal or unset,
		// prefer the later appended attempt.
		if !v.VerifiedAt.Before(prev.VerifiedAt) {
			byCommand[key] = v
		}
	}

	for i := range run.PackageRuns {
		pkg := &run.PackageRuns[i]
		if len(pkg.Verifications) == 0 {
			continue
		}
		pkgScope := "pkg:" + strconv.Itoa(i) + ":" + strings.TrimSpace(pkg.ID)
		for _, v := range pkg.Verifications {
			record(pkgScope, v)
		}
	}
	for _, v := range run.GlobalVerifications {
		record("global", v)
	}
	latest := make([]runner.VerificationResult, 0, len(orderedKeys))
	for _, key := range orderedKeys {
		result := byCommand[key]
		if strings.HasPrefix(key, "pkg:") {
			command := strings.ToLower(strings.TrimSpace(result.Command))
			global, exists := byCommand["global:"+command]
			if exists && (global.VerifiedAt.IsZero() || result.VerifiedAt.IsZero() || !global.VerifiedAt.Before(result.VerifiedAt)) {
				// A later integrated check is authoritative for every package
				// result of the same command.
				continue
			}
		}
		latest = append(latest, result)
	}
	return latest
}

func missionRunHasLatestFailedVerification(run *runner.MissionRun) bool {
	latest := collectLatestVerifications(run)
	for _, v := range latest {
		if !v.Passed {
			return true
		}
	}
	return false
}

func summarizeMissionRunVerifications(
	run *runner.MissionRun,
	targetDir string,
	currentHead string,
	fallbackUpdatedAt time.Time,
) (*ProjectGitDiffVerification, bool) {
	latest := collectLatestVerifications(run)
	if len(latest) == 0 {
		return nil, false
	}
	targetDir = filepath.Clean(strings.TrimSpace(targetDir))
	currentFingerprint := runner.WorkspaceVerificationFingerprint(context.Background(), targetDir)
	var (
		passedCount           int
		failedCount           int
		lastCommand           string
		failCommand           string
		latestAt              time.Time
		evidenceMatchesTarget = targetDir != "" && currentHead != ""
		commitSHA             string
	)
	for _, v := range latest {
		cmd := strings.TrimSpace(v.Command)
		if filepath.Clean(strings.TrimSpace(v.Workspace)) != targetDir ||
			!v.WorkspaceStable ||
			!commitSHAsMatch(v.WorkspaceHead, currentHead) ||
			v.WorkspaceFingerprint != currentFingerprint {
			evidenceMatchesTarget = false
		}
		if commitSHA == "" {
			commitSHA = strings.TrimSpace(v.WorkspaceHead)
		}
		switch {
		case v.Skipped:
			// It proved nothing, so it is neither a pass nor a failure.
		case v.Passed:
			passedCount++
		default:
			failedCount++
			if failCommand == "" && cmd != "" {
				failCommand = cmd
			}
		}
		if cmd != "" {
			lastCommand = cmd
		}
		if v.VerifiedAt.After(latestAt) {
			latestAt = v.VerifiedAt
		}
	}
	if latestAt.IsZero() {
		latestAt = fallbackUpdatedAt
	}
	command := lastCommand
	if failCommand != "" {
		command = failCommand
	}
	status := "missing"
	switch {
	case failedCount > 0:
		if evidenceMatchesTarget {
			status = "failed"
		} else {
			status = "stale"
		}
	case passedCount > 0 && evidenceMatchesTarget:
		status = "passed"
	case passedCount > 0:
		status = "stale"
	}
	return &ProjectGitDiffVerification{
		Status:      status,
		RunID:       run.ID,
		Command:     command,
		PassedCount: passedCount,
		FailedCount: failedCount,
		CommitSHA:   commitSHA,
		CurrentHead: currentHead,
		UpdatedAt:   latestAt.UTC().Format(time.RFC3339),
		Results:     projectGitDiffChecks(latest),
	}, true
}

func commitSHAsMatch(a, b string) bool {
	a = strings.ToLower(strings.TrimSpace(a))
	b = strings.ToLower(strings.TrimSpace(b))
	if a == "" || b == "" {
		return false
	}
	if len(a) < len(b) {
		return strings.HasPrefix(b, a)
	}
	return strings.HasPrefix(a, b)
}
