package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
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
	status, reject := postGitIndex(t, client, csrf, gitIndexURL(base, project.ID),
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

	status, payload = postGitIndex(t, client, csrf, gitIndexURL(base, project.ID),
		`{"action":"commit","message":"test: review loop commit"}`)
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
