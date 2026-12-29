package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func initTestGitRepo(t testing.TB, dir string) {
	t.Helper()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("init", "-q", "-b", "main")
	run("commit", "--allow-empty", "-m", "init")
}

func TestReadGitBranchFastRepoWorktreeDetachedAndMissing(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}

	root := t.TempDir()
	if got := readGitBranchFast(root); got != "" {
		t.Fatalf("expected empty branch for non-git dir, got %q", got)
	}

	repo := filepath.Join(root, "repo")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	initTestGitRepo(t, repo)

	if got := readGitBranchFast(repo); got != "main" {
		t.Fatalf("readGitBranchFast(repo) = %q, want main", got)
	}

	subdir := filepath.Join(repo, "packages", "test")
	if err := os.MkdirAll(subdir, 0o700); err != nil {
		t.Fatal(err)
	}
	if got := readGitBranchFast(subdir); got != "main" {
		t.Fatalf("project subdirectory branch = %q", got)
	}
	if got := readGitBranchFast(filepath.Join(subdir, "missing")); got != "" {
		t.Fatalf("removed subdirectory reports branch %q", got)
	}

	linked := filepath.Join(root, "wt-fast")
	cmd := exec.Command("git", "-C", repo, "worktree", "add", "-b", "feat/fast-wt", linked)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git worktree add: %v: %s", err, out)
	}
	if got := readGitBranchFast(linked); got != "feat/fast-wt" {
		t.Fatalf("readGitBranchFast(linked) = %q, want feat/fast-wt", got)
	}

	headOut, err := exec.Command("git", "-C", repo, "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.TrimSpace(string(headOut))
	if out, err := exec.Command("git", "-C", repo, "checkout", "--detach", sha).CombinedOutput(); err != nil {
		t.Fatalf("git checkout --detach: %v: %s", err, out)
	}
	if got := readGitBranchFast(repo); got != sha[:7] {
		t.Fatalf("readGitBranchFast(detached) = %q, want %q", got, sha[:7])
	}
}

func TestHandleProjectGitBranchesSummarySkipsFullEnumeration(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")

	repo := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	initTestGitRepo(t, repo)

	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	proj, err := st.CreateProject(store.Project{
		Name:          "git-summary-test",
		CanonicalPath: repo,
		DefaultBranch: "main",
	})
	if err != nil {
		t.Fatal(err)
	}

	handler := NewNexusHandler(nil)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/branches?summary=1", nil)
	handler.handleProjectGitBranches(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("summary status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	var resp ProjectGitBranchesResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.CurrentBranch != "main" {
		t.Fatalf("CurrentBranch = %q, want main", resp.CurrentBranch)
	}
	if len(resp.Branches) != 1 || resp.Branches[0] != "main" || resp.WorktreesAvailable {
		t.Fatalf("unexpected summary response: %+v", resp)
	}
}

func BenchmarkHandleProjectGitBranchesSummary(b *testing.B) {
	if _, err := exec.LookPath("git"); err != nil {
		b.Skip("git not installed")
	}
	b.Setenv("HOME", b.TempDir())
	b.Setenv("NEXUS_REAL_HOME", "")

	repo := filepath.Join(b.TempDir(), "bench-proj")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		b.Fatal(err)
	}
	initTestGitRepo(b, repo)

	st, err := nexus.Default().OpenProject()
	if err != nil {
		b.Fatal(err)
	}
	proj, err := st.CreateProject(store.Project{
		Name:          "git-bench",
		CanonicalPath: repo,
		DefaultBranch: "main",
	})
	if err != nil {
		b.Fatal(err)
	}

	handler := NewNexusHandler(nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/branches?summary=1", nil)
		handler.handleProjectGitBranches(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status=%d", rec.Code)
		}
	}
}

func BenchmarkHandleProjectGitBranchesFull(b *testing.B) {
	if _, err := exec.LookPath("git"); err != nil {
		b.Skip("git not installed")
	}
	b.Setenv("HOME", b.TempDir())
	b.Setenv("NEXUS_REAL_HOME", "")

	repo := filepath.Join(b.TempDir(), "bench-proj-full")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		b.Fatal(err)
	}
	initTestGitRepo(b, repo)

	st, err := nexus.Default().OpenProject()
	if err != nil {
		b.Fatal(err)
	}
	proj, err := st.CreateProject(store.Project{
		Name:          "git-bench-full",
		CanonicalPath: repo,
		DefaultBranch: "main",
	})
	if err != nil {
		b.Fatal(err)
	}

	handler := NewNexusHandler(nil)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/branches", nil)
		handler.handleProjectGitBranches(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status=%d", rec.Code)
		}
	}
}

func TestHandleProjectGitDiffAndWorktreeValidation(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", "")

	root := t.TempDir()
	repo := filepath.Join(root, "proj-diff")
	if err := os.MkdirAll(repo, 0o700); err != nil {
		t.Fatal(err)
	}
	initTestGitRepo(t, repo)

	if err := os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	addCommit := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	addCommit("add", "app.go")
	addCommit("commit", "-m", "add app.go")

	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	proj, err := st.CreateProject(store.Project{
		Name:          "git-diff-test",
		CanonicalPath: repo,
		DefaultBranch: "main",
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewNexusHandler(nil)

	// 1. Clean repo
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/diff", nil)
	handler.handleProjectGitDiff(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("clean diff status=%d body=%s", rec.Code, rec.Body.String())
	}
	var cleanResp ProjectGitDiffResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &cleanResp); err != nil {
		t.Fatal(err)
	}
	if !cleanResp.IsClean || len(cleanResp.Files) != 0 {
		t.Fatalf("expected clean diff, got %+v", cleanResp)
	}

	// 2. Dirty modification + untracked file
	if err := os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\nfunc main() { println(1) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "notes.txt"), []byte("todo\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/diff", nil)
	handler.handleProjectGitDiff(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("dirty diff status=%d body=%s", rec.Code, rec.Body.String())
	}
	var dirtyResp ProjectGitDiffResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &dirtyResp); err != nil {
		t.Fatal(err)
	}
	if dirtyResp.IsClean || len(dirtyResp.Files) != 2 || !strings.Contains(dirtyResp.DiffText, "println(1)") {
		t.Fatalf("unexpected dirty diff response: %+v", dirtyResp)
	}

	// A commit draft must reflect staged files only.
	addCommit("add", "app.go")
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/diff", nil)
	handler.handleProjectGitDiff(rec, req)
	var staged ProjectGitDiffResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &staged); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK || staged.CommitDraft == nil || staged.CommitDraft.Files != 1 {
		t.Fatalf("unexpected staged draft: %+v", staged)
	}

	// Mixed staged/unstaged changes must be shown independently.
	if err := os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\nfunc main() { println(2) }\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		scope string
		want  string
		files int
	}{
		{scope: "staged", want: "println(1)", files: 1},
		{scope: "unstaged", want: "println(2)", files: 2},
	} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/diff?scope="+tc.scope, nil)
		handler.handleProjectGitDiff(rec, req)
		var response ProjectGitDiffResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatal(err)
		}
		if rec.Code != http.StatusOK || len(response.Files) != tc.files || !strings.Contains(response.DiffText, tc.want) {
			t.Fatalf("%s scope: status=%d response=%+v", tc.scope, rec.Code, response)
		}
		if response.Files[0].IndexStatus != "M" || response.Files[0].WorktreeStatus != "M" {
			t.Fatalf("mixed index status lost: %+v", response.Files)
		}
		if tc.scope == "staged" && strings.Contains(response.DiffText, "println(2)") {
			t.Fatal("staged diff leaked unstaged content")
		}
	}

	// 3. Invalid external worktree must be rejected with 400 Bad Request
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/diff?worktree=/etc", nil)
	handler.handleProjectGitDiff(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for external worktree path, got %d", rec.Code)
	}
}

// Review item 3/6 follow-up: per-file patches power the side-by-side diff
// view without re-parsing the combined text. The split must preserve every
// hunk and key each patch by its b/ path.
func TestProjectGitDiffSplitsPerFilePatches(t *testing.T) {
	t.Setenv("AI_CLI_CONFIG_DIR", t.TempDir())
	t.Setenv("AI_CLI_DATA_DIR", t.TempDir())

	repo := t.TempDir()
	cmd := exec.Command("git", "-C", repo, "init", "-b", "main")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, out)
	}
	if err := os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitEnv := append(os.Environ(),
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	)
	commit := func(args ...string) {
		c := exec.Command("git", append([]string{"-C", repo}, args...)...)
		c.Env = gitEnv
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	commit("add", "app.go")
	commit("commit", "-m", "add app.go")

	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	proj, err := st.CreateProject(store.Project{Name: "git-patches", CanonicalPath: repo, DefaultBranch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	handler := NewNexusHandler(nil)

	// Dirty the repo: a modification plus a rename.
	if err := os.WriteFile(filepath.Join(repo, "app.go"), []byte("package main\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repo, "old.txt"), []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	commit("add", "old.txt")
	commit("commit", "-m", "add old.txt")
	if err := os.Rename(filepath.Join(repo, "old.txt"), filepath.Join(repo, "new.txt")); err != nil {
		t.Fatal(err)
	}
	commit("add", "-A")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/diff", nil)
	rec := httptest.NewRecorder()
	handler.handleProjectGitDiff(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("diff status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload ProjectGitDiffResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.FilePatches) < 2 {
		t.Fatalf("file patches=%d, want >=2: %+v", len(payload.FilePatches), payload.FilePatches)
	}
	paths := map[string]bool{}
	for _, patch := range payload.FilePatches {
		paths[patch.Path] = true
		if patch.Patch == "" {
			t.Fatalf("empty patch for %s", patch.Path)
		}
	}
	if !paths["app.go"] || !paths["new.txt"] {
		t.Fatalf("patches keyed wrong: %v", paths)
	}
}

func TestSplitGitDiffPerFile(t *testing.T) {
	combined := "" +
		"diff --git a/main.go b/main.go\n" +
		"index 111..222 100644\n" +
		"--- a/main.go\n" +
		"+++ b/main.go\n" +
		"@@ -1,2 +1,3 @@\n" +
		" package main\n" +
		"+func main() {}\n" +
		"diff --git a/old.txt b/new.txt\n" +
		"similarity index 90%\n" +
		"rename from old.txt\n" +
		"rename to new.txt\n" +
		"--- a/old.txt\n" +
		"+++ b/new.txt\n" +
		"@@ -1 +1 @@\n" +
		"-old\n" +
		"+new\n"

	patches := splitGitDiffPerFile(combined)
	if len(patches) != 2 {
		t.Fatalf("patches=%d, want 2", len(patches))
	}
	if patches[0].Path != "main.go" || !strings.Contains(patches[0].Patch, "+func main() {}") {
		t.Fatalf("first patch wrong: %+v", patches[0])
	}
	// Renames key by the b/ side.
	if patches[1].Path != "new.txt" || !strings.Contains(patches[1].Patch, "rename to new.txt") {
		t.Fatalf("second patch wrong: %+v", patches[1])
	}
	if got := splitGitDiffPerFile(""); got != nil {
		t.Fatalf("empty diff must return nil, got %v", got)
	}
}

func TestProjectGitHeadObservation(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	_, handler, proj := openTestWebProjectHarness(t)
	git := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", proj.CanonicalPath}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	check := func(query, want string, detached bool, branches ...string) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+proj.ID+"/git/branches"+query, nil)
		handler.handleProjectGitBranches(rec, req)
		var resp ProjectGitBranchesResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil || rec.Code != http.StatusOK {
			t.Fatalf("unexpected response %d: %s", rec.Code, rec.Body.String())
		}
		if resp.CurrentBranch != want || resp.HeadDetached != detached || strings.Join(resp.Branches, ",") != strings.Join(branches, ",") {
			t.Errorf("%s: got %+v, want %q, detached=%t, branches=%v", query, resp, want, detached, branches)
		}
	}
	const summary = "?summary=1"
	check(summary, "", false)
	git("init", "-q", "-b", "abcdef0")
	check(summary, "abcdef0", false, "abcdef0")
	check("", "abcdef0", false, "abcdef0")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "--allow-empty", "-m", "init")
	git("checkout", "--detach", "HEAD")
	short := git("rev-parse", "HEAD")[:7]
	check(summary, short, true)
	check("", short, true, "abcdef0")
	if err := os.WriteFile(filepath.Join(proj.CanonicalPath, ".git", "HEAD"), []byte("not valid"), 0600); err != nil {
		t.Fatal(err)
	}
	check(summary, "", false)
}

func TestHandleProjectGitCheckoutTargetsOnlyBranches(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	initTestGitRepo(t, repo)
	dir := filepath.Join(repo, "pkg")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("remote", "add", "origin", "../local-fixture")
	// A stale menu may still show a branch that has since been deleted.
	// A tracked file of the same name must never become a checkout target.
	file := filepath.Join(dir, "draft")
	if err := os.WriteFile(file, []byte("saved"), 0o600); err != nil {
		t.Fatal(err)
	}
	git("add", "pkg/draft")
	git("-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-qm", "draft")
	git("branch", "draft")
	git("branch", "-d", "draft")
	if err := os.WriteFile(file, []byte("unsaved"), 0o600); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{CanonicalPath: dir, DefaultBranch: "main"})
	if err != nil {
		t.Fatal(err)
	}
	h := NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	checkout := func(body string, status int, branch string) {
		t.Helper()
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+project.ID+"/git/checkout", strings.NewReader(body))
		h.handleProjectGitCheckout(rec, req)
		if got, err := os.ReadFile(file); err != nil || string(got) != "unsaved" {
			t.Fatalf("checkout modified unrelated draft file: %q, %v", got, err)
		}
		if rec.Code != status {
			t.Fatalf("checkout %s status=%d want %d: %s", body, rec.Code, status, rec.Body.String())
		}
		if got := git("branch", "--show-current"); got != branch {
			t.Fatalf("checkout %s selected %q, want %q", body, got, branch)
		}
		if status == http.StatusOK {
			var result struct {
				Current string `json:"current_branch"`
				Success bool   `json:"success"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || !result.Success || result.Current != branch {
				t.Fatalf("checkout response does not match observed HEAD: %s", rec.Body.String())
			}
		}
	}
	checkout(`{"branch":"draft"}`, http.StatusBadRequest, "main")
	checkout(`{"branch":"--detach"}`, http.StatusBadRequest, "main")
	checkout(`{"branch":"feature/new","create":true}`, http.StatusOK, "feature/new")
	checkout(`{"branch":"main"}`, http.StatusOK, "main")
	git("update-ref", "refs/remotes/origin/topic", "HEAD")
	git("update-ref", "refs/remotes/origin/feature/remote", "HEAD")
	checkout(`{"branch":"topic"}`, http.StatusOK, "topic")
	checkout(`{"branch":"origin/feature/remote"}`, http.StatusOK, "feature/remote")
	if got := git("rev-parse", "--abbrev-ref", "@{upstream}"); got != "origin/feature/remote" {
		t.Fatalf("unexpected tracking branch %q", got)
	}
	// Repository hooks must not execute in a checkout run by the daemon.
	hooks := t.TempDir()
	git("config", "core.hooksPath", filepath.ToSlash(hooks))
	if err := os.WriteFile(filepath.Join(hooks, "post-checkout"), []byte("#!/bin/sh\ngit symbolic-ref HEAD refs/heads/main\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	checkout(`{"branch":"topic"}`, http.StatusOK, "topic")
	// Even a successful switch may race an external change of HEAD.
	rec := httptest.NewRecorder()
	writeCheckoutResult(rec, "topic", "refs/heads/main", nil, nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("mismatched HEAD status=%d", rec.Code)
	}
}
