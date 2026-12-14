package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func workspaceChatRunURL(base, projectID, sessionID string) string {
	return base + "/api/v1/projects/" + projectID + "/workspace-chat/sessions/" + sessionID + "/run"
}

// runTurn posts to /run and decodes the accepted/completed envelope.
func runTurn(t *testing.T, client *http.Client, url, csrf, content string) (int, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"content": content})
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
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
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		t.Fatalf("decode /run response (status=%d): %v", response.StatusCode, err)
	}
	return response.StatusCode, payload
}

func fetchTurns(t *testing.T, client *http.Client, url string) []store.WorkspaceChatTurn {
	t.Helper()
	response, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var turns []store.WorkspaceChatTurn
	if err := json.NewDecoder(response.Body).Decode(&turns); err != nil {
		t.Fatalf("decode turns: %v", err)
	}
	return turns
}

// The run endpoint must record the user turn and an honest SYSTEM error turn
// when no delegated resource is eligible in the test environment. Assistant
// fabrication is forbidden: the thread never shows content the provider did
// not produce.
func TestWorkspaceChatRunPersistsUserTurnAndHonestFailure(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()

	// Create a thread.
	body, _ := json.Marshal(map[string]string{"title": "Run probe"})
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var session store.WorkspaceChatSession
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()

	// The test environment has no eligible registered resource, so the
	// delegated turn fails before any provider dispatch and the endpoint
	// reports 202 with an honest error (and a SYSTEM turn in the thread).
	status, payload := runTurn(t, client, workspaceChatRunURL(base, project.ID, session.ID), csrf, "Explique por que o build falhou")
	if status != http.StatusAccepted && status != http.StatusOK {
		t.Fatalf("run status=%d payload=%v", status, payload)
	}
	if status == http.StatusAccepted {
		if payload["status"] != "failed" {
			t.Fatalf("expected failed status, got %v", payload["status"])
		}
		if _, ok := payload["error"].(string); !ok || payload["error"].(string) == "" {
			t.Fatalf("expected non-empty error, got %v", payload["error"])
		}
	} else {
		if payload["status"] != "completed" {
			t.Fatalf("expected completed status, got %v", payload["status"])
		}
		if payload["assistant_turn"] == nil {
			t.Fatalf("completed run must carry the assistant turn")
		}
	}

	// The user turn always exists.
	turns := fetchTurns(t, client, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/"+session.ID+"/turns")
	if len(turns) == 0 {
		t.Fatal("user turn missing from thread")
	}
	if turns[0].Role != store.WorkspaceChatUser {
		t.Fatalf("first turn role=%s, want USER", turns[0].Role)
	}
	if turns[0].Content != "Explique por que o build falhou" {
		t.Fatalf("user turn content mismatch: %q", turns[0].Content)
	}
	// Every persisted turn beyond the user request must be SYSTEM (error note)
	// or a real ASSISTANT answer; nothing else may appear.
	for _, turn := range turns[1:] {
		if turn.Role != store.WorkspaceChatSystem && turn.Role != store.WorkspaceChatAssistant {
			t.Fatalf("unexpected turn role %s: %+v", turn.Role, turn)
		}
	}
}

// Viewer sessions must never trigger a delegated CLI turn.
func TestWorkspaceChatRunForbiddenForViewer(t *testing.T) {
	_, srv, _, project := workspaceChatTestEnv(t)
	base := srv.URL()
	// A fresh client without authentication gets 401; the route-level viewer
	// denial is covered by the shared route tests (enforceControl). Here we
	// verify unauthenticated access is refused at all.
	request, _ := http.NewRequest(http.MethodPost, workspaceChatRunURL(base, project.ID, "wchat_any"), bytes.NewReader([]byte(`{"content":"hi"}`)))
	response, err := (&http.Client{}).Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusUnauthorized && response.StatusCode != http.StatusForbidden {
		t.Fatalf("unauthenticated run status=%d, want 401/403", response.StatusCode)
	}
}
