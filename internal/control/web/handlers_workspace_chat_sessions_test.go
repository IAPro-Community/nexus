package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func workspaceChatTestEnv(t *testing.T) (*http.Client, *Server, string, store.Project) {
	t.Helper()
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	nexus.ResetDefaultForTest()
	t.Cleanup(nexus.ResetDefaultForTest)
	client, srv, csrf := csrfClient(t)
	base := srv.URL()
	body, _ := json.Marshal(map[string]string{"name": "Workspace Chat", "path": t.TempDir()})
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create project status=%d", response.StatusCode)
	}
	var project store.Project
	if err := json.NewDecoder(response.Body).Decode(&project); err != nil {
		t.Fatal(err)
	}
	return client, srv, csrf, project
}

func TestWorkspaceChatSessionLifecycleOverHTTP(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	threadURL := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions"

	// Create.
	body, _ := json.Marshal(map[string]string{"title": "Diagnóstico", "provider": "agy"})
	request, _ := http.NewRequest(http.MethodPost, threadURL, bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d", response.StatusCode)
	}
	var session store.WorkspaceChatSession
	if err := json.NewDecoder(response.Body).Decode(&session); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if session.ID == "" || session.Status != store.WorkspaceChatReady {
		t.Fatalf("unexpected session: %+v", session)
	}

	// Append user turns; assistant content is appended only by the execution
	// path (Fase B), never over HTTP.
	turnURL := threadURL + "/" + session.ID + "/turns"
	contents := []string{"Por que o build falhou?", "Reexecutar com -timeout=30m"}
	for i, content := range contents {
		payload, _ := json.Marshal(map[string]string{"content": content})
		request, _ = http.NewRequest(http.MethodPost, turnURL, bytes.NewReader(payload))
		request.Header.Set("X-CSRF-Token", csrf)
		response, err = client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusCreated {
			t.Fatalf("user turn %d status=%d", i, response.StatusCode)
		}
	}

	// List turns: exactly the two user turns survived.
	response, err = client.Get(turnURL)
	if err != nil {
		t.Fatal(err)
	}
	var turns []store.WorkspaceChatTurn
	if err := json.NewDecoder(response.Body).Decode(&turns); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if len(turns) != len(contents) {
		t.Fatalf("turn count=%d, want %d", len(turns), len(contents))
	}
	if turns[0].Sequence >= turns[1].Sequence {
		t.Fatalf("turns not ascending: %d then %d", turns[0].Sequence, turns[1].Sequence)
	}

	// Rename.
	renameBody, _ := json.Marshal(map[string]string{"title": "Diagnóstico de release"})
	request, _ = http.NewRequest(http.MethodPatch, threadURL+"/"+session.ID, bytes.NewReader(renameBody))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("patch status=%d", response.StatusCode)
	}

	// List sessions shows the renamed thread.
	response, err = client.Get(threadURL)
	if err != nil {
		t.Fatal(err)
	}
	var sessions []store.WorkspaceChatSession
	if err := json.NewDecoder(response.Body).Decode(&sessions); err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if len(sessions) != 1 || sessions[0].Title != "Diagnóstico de release" {
		t.Fatalf("sessions=%+v", sessions)
	}

	// Delete the thread; turns cascade.
	request, _ = http.NewRequest(http.MethodDelete, threadURL+"/"+session.ID, nil)
	request.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("delete status=%d", response.StatusCode)
	}
	response, err = client.Get(turnURL)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("turns of deleted session status=%d, want 404", response.StatusCode)
	}
}

func TestWorkspaceChatSessionRoutesRequireProjectMatch(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	body, _ := json.Marshal(map[string]string{"title": "x"})
	request, _ := http.NewRequest(http.MethodPost, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions", bytes.NewReader(body))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("create status=%d", response.StatusCode)
	}

	// A made-up session id under a valid project returns 404, not 500.
	request, _ = http.NewRequest(http.MethodGet, base+"/api/v1/projects/"+project.ID+"/workspace-chat/sessions/wchat_does_not_exist", nil)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing session status=%d, want 404", response.StatusCode)
	}
}

func TestWorkspaceChatTurnValidationRejectsOversizeAndEmpty(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	body, _ := json.Marshal(map[string]string{})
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
	turnURL := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions/" + session.ID + "/turns"

	// Empty content.
	request, _ = http.NewRequest(http.MethodPost, turnURL, bytes.NewReader([]byte(`{"content":"   "}`)))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("empty content status=%d", response.StatusCode)
	}

	// Oversize content (>64k runes).
	oversize := bytes.Repeat([]byte("a"), 1<<16+10)
	payload := append([]byte(`{"content":"`), oversize...)
	payload = append(payload, []byte(`"}`)...)
	request, _ = http.NewRequest(http.MethodPost, turnURL, bytes.NewReader(payload))
	request.Header.Set("X-CSRF-Token", csrf)
	response, err = client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("oversize content status=%d", response.StatusCode)
	}
}
