package web

import (
	"bytes"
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

func gitIndexURL(base, projectID string) string {
	return base + "/api/v1/projects/" + projectID + "/git/index"
}

func postGitIndex(t *testing.T, client *http.Client, csrf, url, body string) (int, map[string]any) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader([]byte(body)))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var payload map[string]any
	_ = json.NewDecoder(response.Body).Decode(&payload)
	return response.StatusCode, payload
}

func getGitIndexReview(t *testing.T, client *http.Client, url string) (string, string) {
	t.Helper()
	response, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("git diff status=%d", response.StatusCode)
	}
	var payload struct {
		IndexHead        string `json:"index_head"`
		IndexFingerprint string `json:"index_fingerprint"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatal(err)
	}
	if payload.IndexHead == "" || payload.IndexFingerprint == "" {
		t.Fatalf("git diff omitted staged index review identity: %+v", payload)
	}
	return payload.IndexHead, payload.IndexFingerprint
}

// Stage then commit round trip through the admitted SDK effect.
func TestGitIndexStageAndCommitRoundTrip(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()

	// The test project starts as a plain directory: make it a repo first.
	dir := project.CanonicalPath
	for _, args := range [][]string{
		{"git", "-C", dir, "init", "-q"},
		{"git", "-C", dir, "config", "user.email", "test@nexus.local"},
		{"git", "-C", dir, "config", "user.name", "Nexus Test"},
	} {
		if out, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
			t.Fatalf("git init failed: %v\n%s", err, out)
		}
	}
	// A baseline commit so HEAD exists before the first stage/commit.
	if err := writeFileInDir(dir, "README.md", "baseline\n"); err != nil {
		t.Fatalf("seed file: %v", err)
	}
	if out, err := exec.Command("git", "-C", dir, "add", "-A").CombinedOutput(); err != nil {
		t.Fatalf("git add failed: %v\n%s", err, out)
	}
	if out, err := exec.Command("git", "-C", dir, "commit", "-q", "-m", "baseline").CombinedOutput(); err != nil {
		t.Fatalf("baseline commit failed: %v\n%s", err, out)
	}
	if err := writeFileInDir(dir, "review-me.txt", "hello review loop\n"); err != nil {
		t.Fatalf("seed file: %v", err)
	}

	// Stage first: unstage of an untracked path is (correctly) rejected by
	// the SDK's observed-status validation.
	_, reject := postGitIndex(t, client, csrf, gitIndexURL(base, project.ID),
		`{"action":"unstage","paths":["review-me.txt"]}`)
	if reject == nil || reject["error"] == nil {
		t.Fatalf("unstage of untracked path must fail, got %v", reject)
	}

	status, payload := postGitIndex(t, client, csrf, gitIndexURL(base, project.ID),
		`{"action":"stage","paths":["review-me.txt"]}`)
	if status != http.StatusOK {
		t.Fatalf("stage status=%d payload=%v", status, payload)
	}

	status, payload = postGitIndex(t, client, csrf, gitIndexURL(base, project.ID),
		`{"action":"unstage","paths":["review-me.txt"]}`)
	if status != http.StatusOK {
		t.Fatalf("unstage status=%d payload=%v", status, payload)
	}

	status, payload = postGitIndex(t, client, csrf, gitIndexURL(base, project.ID),
		`{"action":"stage","paths":["review-me.txt"]}`)
	if status != http.StatusOK {
		t.Fatalf("stage status=%d payload=%v", status, payload)
	}

	reviewHead, reviewFingerprint := getGitIndexReview(t, client, base+"/api/v1/projects/"+project.ID+"/git/diff")
	if err := writeFileInDir(dir, "unreviewed.txt", "arrived after the review\n"); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", dir, "add", "--", "unreviewed.txt").CombinedOutput(); err != nil {
		t.Fatalf("stage concurrent change: %v\n%s", err, out)
	}
	commitBody, err := json.Marshal(map[string]string{
		"action": "commit", "message": "test: review loop commit",
		"expected_head": reviewHead, "expected_fingerprint": reviewFingerprint,
	})
	if err != nil {
		t.Fatal(err)
	}
	status, payload = postGitIndex(t, client, csrf, gitIndexURL(base, project.ID), string(commitBody))
	if status != http.StatusConflict {
		t.Fatalf("commit with stale reviewed index status=%d payload=%v", status, payload)
	}

	reviewHead, reviewFingerprint = getGitIndexReview(t, client, base+"/api/v1/projects/"+project.ID+"/git/diff")
	commitBody, err = json.Marshal(map[string]string{
		"action": "commit", "message": "test: review loop commit",
		"expected_head": reviewHead, "expected_fingerprint": reviewFingerprint,
	})
	if err != nil {
		t.Fatal(err)
	}
	status, payload = postGitIndex(t, client, csrf, gitIndexURL(base, project.ID), string(commitBody))
	if status != http.StatusOK {
		t.Fatalf("commit status=%d payload=%v", status, payload)
	}

	out, err := exec.Command("git", "-C", dir, "log", "-1", "--pretty=%s").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := string(bytes.TrimSpace(out)); got != "test: review loop commit" {
		t.Fatalf("commit subject=%q, want the API message", got)
	}
}

func writeFileInDir(dir, name, content string) error {
	return writeFileAll(filepath.Join(dir, name), content)
}

func writeFileAll(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

// Validation failures are explicit.
func TestGitIndexValidation(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()

	cases := []struct {
		name string
		body string
		want int
	}{
		{"bad action", `{"action":"rebase"}`, http.StatusBadRequest},
		{"stage without paths", `{"action":"stage"}`, http.StatusBadRequest},
		{"commit without message", `{"action":"commit","paths":["a.txt"]}`, http.StatusBadRequest},
		{"commit without reviewed index", `{"action":"commit","message":"test: missing review"}`, http.StatusConflict},
		{"flag-like path", `{"action":"stage","paths":["--upload-pack=x"]}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		status, _ := postGitIndex(t, client, csrf, gitIndexURL(base, project.ID), tc.body)
		if status != tc.want {
			t.Fatalf("%s: status=%d want %d", tc.name, status, tc.want)
		}
	}
}

// Unknown project id is a 404, never a mutation on a guessed repo.
func TestGitIndexUnknownProject(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	_ = project
	status, _ := postGitIndex(t, client, csrf, gitIndexURL(base, "proj_missing"),
		`{"action":"stage","paths":["a.txt"]}`)
	if status != http.StatusNotFound {
		t.Fatalf("unknown project status=%d, want 404", status)
	}
}

// Both mutations must use the actual checkout, even when isolation and the
// explicit workspace disagree. Run Git against distinct real indexes.
func TestGitMutationsRespectAgentWorkspace(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", data)
	initTestGitRepo(t, repo)
	st, err := store.Open(filepath.Join(data, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	project, err := st.CreateProject(store.Project{CanonicalPath: repo, DefaultIsolation: "worktree"})
	if err != nil {
		t.Fatal(err)
	}
	agent, err := st.CreateAgent(store.Agent{ProjectID: project.ID, Name: "worker", Status: store.AgentWorking})
	if err != nil {
		t.Fatal(err)
	}
	h := NexusHandler{nexus: nexus.NewWithStoreAndExecutor(st, nil)}
	git := func(dir string, args ...string) string {
		t.Helper()
		out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	tree := filepath.Join(data, "worktrees", project.ID, agent.ID)
	git(repo, "worktree", "add", "-qb", "worker", tree)
	git(repo, "branch", "other")
	for _, dir := range []string{repo, tree} {
		if err := writeFileInDir(dir, "src/file.txt", "draft"); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, isolation, workspace string
		blockRepo, blockTree       bool
	}{
		{"explicit canonical", "worktree", repo, true, false},
		{"canonical subfolder", "worktree", filepath.Join(repo, "src"), true, false},
		{"linked subfolder", "project", filepath.Join(tree, "src"), false, true},
		{"explicit linked", "worktree", tree, false, true},
		{"managed worktree", "worktree", "", false, true},
		{"project default", "", "", false, true},
		{"project", "project", "", true, false},
		{"unknown workspace", "worktree", filepath.Join(data, "gone"), true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := nexus.AgentConfig{Workspace: tc.workspace, Isolation: tc.isolation}
			rev, err := st.AddRevision(agent.ID, cfg.ConfigJSON())
			if err != nil {
				t.Fatal(err)
			}
			agent.CurrentRevisionID = rev.ID
			if err := st.UpdateAgent(agent); err != nil {
				t.Fatal(err)
			}
			post := func(action string, handler http.HandlerFunc, body string, blocked bool) {
				t.Helper()
				req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+project.ID+"/git/"+action, strings.NewReader(body))
				rec := httptest.NewRecorder()
				handler(rec, req)
				want := http.StatusOK
				if blocked {
					want = http.StatusConflict
				}
				if rec.Code != want {
					t.Errorf("%s %s got %d want %d: %s", action, body, rec.Code, want, rec.Body.String())
				}
			}
			post("checkout", h.handleProjectGitCheckout, `{"branch":"other"}`, tc.blockRepo)
			if got := git(repo, "branch", "--show-current"); tc.blockRepo && got != "main" {
				t.Errorf("checkout moved HEAD to %s", got)
			}
			git(repo, "switch", "main")
			for dir, blocked := range map[string]bool{repo: tc.blockRepo, tree: tc.blockTree} {
				body, err := json.Marshal(map[string]any{"action": "stage", "paths": []string{"src/file.txt"}, "worktree": dir})
				if err != nil {
					t.Fatal(err)
				}
				post("index", h.handleProjectGitIndex, string(body), blocked)
				want := "src/file.txt"
				if blocked {
					want = ""
				}
				if got := git(dir, "diff", "--cached", "--name-only"); got != want {
					t.Errorf("staged %q in %s, blocked=%v", got, dir, blocked)
				}
				git(dir, "reset", "-q", "HEAD", "--", "src/file.txt")
			}
		})
	}

	// A managed path that is an unrelated repository must not pass as
	// isolation. Ephemeral workers also own the workspace while running.
	git(repo, "worktree", "move", tree, filepath.Join(data, "other-tree"))
	if err := os.Mkdir(tree, 0o700); err != nil {
		t.Fatal(err)
	}
	initTestGitRepo(t, tree)
	rev, err := st.AddRevision(agent.ID, "{}")
	if err != nil {
		t.Fatal(err)
	}
	agent.CurrentRevisionID = rev.ID
	agent.IdentityKind = "EPHEMERAL_WORKER"
	if err := st.UpdateAgent(agent); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/projects/"+project.ID+"/git/checkout", strings.NewReader(`{"branch":"other"}`))
	h.handleProjectGitCheckout(rec, req)
	if rec.Code != http.StatusConflict || git(repo, "branch", "--show-current") != "main" {
		t.Fatalf("unregistered worktree must block checkout: %d %s", rec.Code, rec.Body.String())
	}
}
