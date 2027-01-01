package web

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

// A second opinion is a question another agent answers without being able to
// change anything, about the uncommitted changes of the project.
func TestConsultationAsksAnotherAgentAboutTheChanges(t *testing.T) {
	consulted := make(chan string, 4)
	previous := delegateChatTurn
	delegateChatTurn = func(_ *nexus.Nexus, _ context.Context, req nexus.SingleTurnDelegateRequest) (*nexus.SingleTurnDelegateResult, error) {
		consulted <- req.Workspace
		return &nexus.SingleTurnDelegateResult{Output: "ok"}, nil
	}
	t.Cleanup(func() { delegateChatTurn = previous })
	client, srv, csrf := csrfClient(t)
	base := srv.URL()
	repo := t.TempDir()
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("init", "-q")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, "soma.txt"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("um\n")
	git("add", "soma.txt")
	git("commit", "-qm", "inicio")

	projectID := createCollisionProject(t, client, base, repo, csrf)
	st := nexus.Default().Store()
	author, err := st.CreateAgent(store.Agent{ProjectID: projectID, Name: "Autora"})
	if err != nil {
		t.Fatal(err)
	}
	reviewer, err := st.CreateAgent(store.Agent{ProjectID: projectID, Name: "Revisora"})
	if err != nil {
		t.Fatal(err)
	}
	revision, err := st.AddRevision(reviewer.ID, `{"provider":"codex","profile":"segunda"}`)
	if err != nil {
		t.Fatal(err)
	}
	reviewer.CurrentRevisionID = revision.ID
	if err := st.UpdateAgent(reviewer); err != nil {
		t.Fatal(err)
	}

	ask := func(requestID, requester, target string) (int, map[string]string) {
		t.Helper()
		body, _ := json.Marshal(map[string]string{
			"request_id": requestID, "requester_agent_id": requester, "target_agent_id": target,
			"question": "A soma está certa?", "title": "Segunda opinião · Revisora",
		})
		req, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+projectID+"/consultations", bytes.NewReader(body))
		req.Header.Set("X-CSRF-Token", csrf)
		res, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var payload map[string]any
		_ = json.NewDecoder(res.Body).Decode(&payload)
		text := map[string]string{}
		for key, value := range payload {
			if s, ok := value.(string); ok {
				text[key] = s
			}
		}
		return res.StatusCode, text
	}

	if status, got := ask("r0", author.ID, reviewer.ID); status != http.StatusConflict {
		t.Fatalf("nothing changed, nothing to ask about: %d %v", status, got)
	}
	write("um\ndois\n")
	if status, got := ask("r1", author.ID, author.ID); status != http.StatusBadRequest {
		t.Fatalf("an agent must not consult itself: %d %v", status, got)
	}
	if status, got := ask("r2", author.ID, "agent_of_nowhere"); status != http.StatusNotFound {
		t.Fatalf("the consulted agent belongs to the project: %d %v", status, got)
	}

	status, first := ask("r3", author.ID, reviewer.ID)
	if status != http.StatusAccepted || first["session_id"] == "" || first["id"] == "" {
		t.Fatalf("consultation not accepted: %d %v", status, first)
	}
	session, err := st.GetWorkspaceChatSession(first["session_id"])
	if err != nil || session == nil {
		t.Fatalf("the answer has a conversation: %v", err)
	}
	if session.ExecutionMode != "SAFE" || session.Provider != "codex" || session.Profile != "segunda" {
		t.Fatalf("read-only, on the consulted agent's account: %+v", session)
	}
	if session.Title != "Segunda opinião · Revisora" {
		t.Fatalf("title = %q", session.Title)
	}
	turns, err := st.ListWorkspaceChatTurns(session.ID, 10)
	if err != nil || len(turns) == 0 {
		t.Fatalf("turns: %v", err)
	}
	for _, want := range []string{"A soma está certa?", "soma.txt", "+dois", "without changing files"} {
		if !strings.Contains(turns[0].Content, want) {
			t.Fatalf("question lacks %q:\n%s", want, turns[0].Content)
		}
	}

	// The consulted agent reads the folder the changes are in, not another one.
	select {
	case folder := <-consulted:
		if want, _ := store.CanonicalPath(repo); folder != want {
			t.Fatalf("consulted in %q, want %q", folder, want)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the consultation never ran")
	}
	// A folder no agent worked in still gets an opinion: the person asks.
	if status, got := ask("r4", "", reviewer.ID); status != http.StatusAccepted {
		t.Fatalf("no known author: %d %v", status, got)
	}

	status, again := ask("r3", author.ID, reviewer.ID)
	if status != http.StatusOK || again["id"] != first["id"] {
		t.Fatalf("a repeat returns the same consultation: %d %v", status, again)
	}
}
