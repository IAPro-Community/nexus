package web

import (
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/runner"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func saveMissionRunFixture(t *testing.T, st *store.Store, run runner.MissionRun) {
	t.Helper()
	if _, err := st.GetProject(run.ProjectID); err != nil {
		if _, err := st.CreateProject(store.Project{
			ID:            run.ProjectID,
			Name:          "Test Project",
			CanonicalPath: run.Workspace,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.GetWorkPlan("plan-1"); err != nil {
		if _, err := st.CreateWorkPlan(store.WorkPlan{
			ID:        "plan-1",
			ProjectID: run.ProjectID,
			Title:     "Test Plan",
		}); err != nil {
			t.Fatal(err)
		}
	}
	payload, err := json.Marshal(run)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err := st.UpsertMissionRun(store.MissionRunRecord{
		ID:          run.ID,
		PlanID:      "plan-1",
		ProjectID:   run.ProjectID,
		State:       string(run.State),
		PayloadJSON: string(payload),
		CreatedAt:   now,
		UpdatedAt:   now,
	}); err != nil {
		t.Fatal(err)
	}
}

func verificationEvidence(command string, passed bool, workspace, head string, at time.Time) runner.VerificationResult {
	return runner.VerificationResult{
		Command: command, Passed: passed, VerifiedAt: at,
		Workspace: workspace, WorkspaceHead: head, WorkspaceStable: true,
	}
}

func TestProjectGitDiffVerification(t *testing.T) {
	newStore := func(t *testing.T) *store.Store {
		t.Helper()
		st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = st.Close() })
		return st
	}

	const (
		projID  = "proj-1"
		ws      = "/tmp/worktree-a"
		otherWS = "/tmp/worktree-b"
		fullSHA = "0123456789abcdef0123456789abcdef01234567"
	)

	t.Run("no runs returns missing", func(t *testing.T) {
		st := newStore(t)
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "missing" || got.CurrentHead != fullSHA {
			t.Fatalf("got %+v, want status=missing", got)
		}
	})

	t.Run("completed run without verifications stays missing", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-empty",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateCompletedVerified,
			PackageRuns: []runner.PackageRun{
				{ID: "pkg-1", State: runner.StateCompletedVerified},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "missing" {
			t.Fatalf("completed run without verifications must be missing, got %+v", got)
		}
	})

	t.Run("unrelated worktree run is ignored", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-other",
			ProjectID: projID,
			Workspace: otherWS,
			State:     runner.StateVerified,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA},
					Verifications:  []runner.VerificationResult{verificationEvidence("go test ./...", true, otherWS, fullSHA, time.Now().UTC())},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "missing" {
			t.Fatalf("unrelated worktree leaked verification: %+v", got)
		}
	})

	t.Run("prefix-matched short and full SHA on clean tree returns passed", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-pass",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateVerified,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA[:7]},
					Verifications: []runner.VerificationResult{
						verificationEvidence("go test ./...", true, ws, fullSHA, time.Now().UTC()),
					},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "passed" || got.PassedCount != 1 || got.FailedCount != 0 || got.Command != "go test ./..." {
			t.Fatalf("unexpected passed result: %+v", got)
		}
	})

	t.Run("matching dirty working tree reports its verified pass", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-dirty",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateVerified,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA},
					Verifications:  []runner.VerificationResult{verificationEvidence("go test ./...", true, ws, fullSHA, time.Now().UTC())},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "passed" {
			t.Fatalf("matching dirty diff should show its verified pass, got %+v", got)
		}
	})

	t.Run("matching dirty working tree reports its verified failure", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-dirty-fail",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateFailedVerification,
			PackageRuns: []runner.PackageRun{{
				ID: "pkg-1",
				Verifications: []runner.VerificationResult{
					verificationEvidence("go test ./...", false, ws, fullSHA, time.Now().UTC()),
				},
			}},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "failed" || got.FailedCount != 1 {
			t.Fatalf("matching dirty diff should show its verified failure, got %+v", got)
		}
	})

	t.Run("verification without a recorded workspace head stays stale", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-no-sha",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateVerified,
			PackageRuns: []runner.PackageRun{
				{
					ID: "pkg-1",
					Verifications: []runner.VerificationResult{
						verificationEvidence("go test ./...", true, ws, "", time.Now().UTC()),
					},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "stale" {
			t.Fatalf("verification without a recorded workspace head must stay stale, got %+v", got)
		}
	})

	t.Run("mismatched SHA returns stale", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-stale",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateVerified,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: "deadbeef1234567"},
					Verifications: []runner.VerificationResult{
						verificationEvidence("npm test", true, ws, "deadbeef1234567", time.Now().UTC()),
					},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "stale" || got.CommitSHA != "deadbeef1234567" {
			t.Fatalf("unexpected stale result: %+v", got)
		}
	})

	t.Run("integrated worktree evidence cannot make the clean base workspace green", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:                  "run-integrated-other-worktree",
			ProjectID:           projID,
			Workspace:           ws,
			IntegratedWorkspace: otherWS,
			State:               runner.StateCompletedVerified,
			PackageRuns: []runner.PackageRun{{
				ID: "pkg-1",
				Verifications: []runner.VerificationResult{
					verificationEvidence("make quality", true, otherWS, fullSHA, time.Now().UTC()),
				},
			}},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "missing" {
			t.Fatalf("base workspace inherited verification from another worktree: %+v", got)
		}
	})

	t.Run("global verification failure overrides passing package checks", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-global-fail",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateFailedNoProgress,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA},
					Verifications:  []runner.VerificationResult{verificationEvidence("go test ./...", true, ws, fullSHA, time.Now().UTC())},
				},
			},
			GlobalVerifications: []runner.VerificationResult{
				verificationEvidence("make quality", false, ws, fullSHA, time.Now().UTC()),
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "failed" || got.FailedCount != 1 || got.PassedCount != 1 || got.Command != "make quality" {
			t.Fatalf("global failure was ignored: %+v", got)
		}
	})

	t.Run("retried command uses latest result", func(t *testing.T) {
		st := newStore(t)
		base := time.Now().UTC().Add(-2 * time.Minute)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-retried",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateCompletedVerified,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA},
					Verifications: []runner.VerificationResult{
						verificationEvidence("go test ./...", false, ws, fullSHA, base),
						verificationEvidence("go test ./...", true, ws, fullSHA, base.Add(time.Minute)),
					},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "passed" || got.PassedCount != 1 || got.FailedCount != 0 {
			t.Fatalf("retried passing command stayed failed: %+v", got)
		}
	})

	t.Run("skipped dependency setup supersedes a failed install when locked dependencies already exist", func(t *testing.T) {
		st := newStore(t)
		verifiedAt := time.Now().UTC()
		failedInstall := verificationEvidence("npm ci --ignore-scripts", false, ws, fullSHA, verifiedAt)
		skippedInstall := verificationEvidence("npm ci --ignore-scripts", true, ws, fullSHA, verifiedAt.Add(time.Second))
		skippedInstall.Skipped = true
		skippedInstall.Source = runner.VerificationSourceDependencySetupSkipped
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID: "run-install-retry", ProjectID: projID, Workspace: ws, State: runner.StateVerified,
			PackageRuns: []runner.PackageRun{{
				ID: "pkg-1",
				Verifications: []runner.VerificationResult{
					failedInstall,
					skippedInstall,
					verificationEvidence("npm test", true, ws, fullSHA, verifiedAt.Add(2*time.Second)),
				},
			}},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "passed" || got.PassedCount != 1 || got.FailedCount != 0 {
			t.Fatalf("later skipped dependency setup did not supersede stale install failure: %+v", got)
		}
	})

	t.Run("same command failing in one package is not masked by another package passing", func(t *testing.T) {
		st := newStore(t)
		base := time.Now().UTC().Add(-2 * time.Minute)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-cross-pkg",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateCompletedVerified,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA},
					Verifications: []runner.VerificationResult{
						verificationEvidence("go test ./...", false, ws, fullSHA, base),
					},
				},
				{
					ID:             "pkg-2",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA},
					Verifications: []runner.VerificationResult{
						verificationEvidence("go test ./...", true, ws, fullSHA, base.Add(time.Minute)),
					},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "failed" || got.FailedCount != 1 || got.PassedCount != 1 || got.Command != "go test ./..." {
			t.Fatalf("cross-package failure was masked by sibling package: %+v", got)
		}
	})

	t.Run("later integrated success supersedes package failures for that command", func(t *testing.T) {
		st := newStore(t)
		base := time.Now().UTC().Add(-2 * time.Minute)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-global-retry",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateCompletedVerified,
			PackageRuns: []runner.PackageRun{{
				ID: "pkg-1",
				Verifications: []runner.VerificationResult{
					verificationEvidence("go test ./...", false, ws, fullSHA, base),
				},
			}},
			GlobalVerifications: []runner.VerificationResult{
				verificationEvidence("go test ./...", true, ws, fullSHA, base.Add(time.Minute)),
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "passed" || got.PassedCount != 1 || got.FailedCount != 0 {
			t.Fatalf("later integrated success did not supersede package failure: %+v", got)
		}
	})

	t.Run("global result without timestamp supersedes older package evidence", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-global-retry-no-timestamp",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateCompletedVerified,
			PackageRuns: []runner.PackageRun{{
				ID: "pkg-1",
				Verifications: []runner.VerificationResult{
					verificationEvidence("go test ./...", false, ws, fullSHA, time.Now().UTC()),
				},
			}},
			GlobalVerifications: []runner.VerificationResult{{
				Command: "go test ./...", Passed: true,
				Workspace: ws, WorkspaceHead: fullSHA, WorkspaceStable: true,
			}},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "passed" || got.PassedCount != 1 || got.FailedCount != 0 {
			t.Fatalf("untimestamped later integrated success did not supersede package failure: %+v", got)
		}
	})

	t.Run("failing verification returns failed and picks failing command", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-fail",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateFailedVerification,
			PackageRuns: []runner.PackageRun{
				{
					ID:             "pkg-1",
					ContextCapsule: &runner.ContextCapsule{Head: fullSHA},
					Verifications: []runner.VerificationResult{
						verificationEvidence("go vet ./...", true, ws, fullSHA, time.Now().UTC()),
						verificationEvidence("go test ./...", false, ws, fullSHA, time.Now().UTC()),
						verificationEvidence("npm run lint", true, ws, fullSHA, time.Now().UTC()),
					},
				},
			},
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "failed" || got.FailedCount != 1 || got.PassedCount != 2 || got.Command != "go test ./..." {
			t.Fatalf("unexpected failed result: %+v", got)
		}
	})

	t.Run("active verifying run returns pending", func(t *testing.T) {
		st := newStore(t)
		saveMissionRunFixture(t, st, runner.MissionRun{
			ID:        "run-pending",
			ProjectID: projID,
			Workspace: ws,
			State:     runner.StateVerifying,
		})
		got := resolveProjectGitDiffVerification(st, projID, ws, "main", fullSHA)
		if got.Status != "pending" || got.RunID != "run-pending" {
			t.Fatalf("unexpected pending result: %+v", got)
		}
	})
}

func TestProjectGitDiffVerificationListsTheChecksItCounted(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	const ws, head = "/tmp/worktree-list", "0123456789abcdef0123456789abcdef01234567"
	at := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	retried := verificationEvidence("make test", false, ws, head, at)
	fixed := verificationEvidence("make test", true, ws, head, at.Add(time.Minute))
	lint := verificationEvidence("make lint", false, ws, head, at)
	lint.ExitCode, lint.OutputSnippet, lint.DurationMs = 2, "main.go:3: unused", 1500
	saveMissionRunFixture(t, st, runner.MissionRun{
		ID: "run-list", ProjectID: "proj-list", Workspace: ws, State: runner.StateFailed,
		PackageRuns: []runner.PackageRun{{ID: "pkg-1", Verifications: []runner.VerificationResult{retried, lint, fixed}}},
	})

	got := resolveProjectGitDiffVerification(st, "proj-list", ws, "main", head)
	if len(got.Results) != got.PassedCount+got.FailedCount || len(got.Results) != 2 {
		t.Fatalf("the list must match the counts: %+v", got)
	}
	if r := got.Results[0]; r.Command != "make test" || !r.Passed {
		t.Fatalf("only the newest attempt of a command counts: %+v", r)
	}
	want := ProjectGitDiffCheck{Command: "make lint", ExitCode: 2, OutputSnippet: "main.go:3: unused", DurationMs: 1500, VerifiedAt: "2026-12-31T12:00:00Z"}
	if got.Results[1] != want {
		t.Fatalf("got %+v, want %+v", got.Results[1], want)
	}
}
