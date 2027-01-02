package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestWorkspaceChatControlsIsolatedPerSessionAndValidated(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	sessionsURL := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions"

	create := func(payload map[string]string) store.WorkspaceChatSession {
		t.Helper()
		raw, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, sessionsURL, bytes.NewReader(raw))
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create status=%d", resp.StatusCode)
		}
		var out store.WorkspaceChatSession
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	a := create(map[string]string{
		"title":          "Thread A",
		"provider":       "codex",
		"profile":        "work",
		"model":          "gpt-5-codex",
		"execution_mode": "YOLO",
	})
	b := create(map[string]string{
		"title":          "Thread B",
		"provider":       "claude",
		"profile":        "personal",
		"model":          "claude-sonnet-4-6",
		"execution_mode": "SAFE",
	})

	if a.Provider != "codex" || a.Profile != "work" || a.Model != "gpt-5-codex" || a.ExecutionMode != "YOLO" {
		t.Fatalf("thread A controls mismatch: %+v", a)
	}
	if b.Provider != "claude" || b.Profile != "personal" || b.Model != "claude-sonnet-4-6" || b.ExecutionMode != "SAFE" {
		t.Fatalf("thread B controls mismatch: %+v", b)
	}

	// Partial PATCH updates only thread A without touching title or thread B.
	patchRaw, _ := json.Marshal(map[string]string{"profile": "secondary", "execution_mode": "SAFE"})
	req, _ := http.NewRequest(http.MethodPatch, sessionsURL+"/"+a.ID, bytes.NewReader(patchRaw))
	req.Header.Set("X-CSRF-Token", csrf)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var updatedA store.WorkspaceChatSession
	_ = json.NewDecoder(resp.Body).Decode(&updatedA)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("patch A status=%d", resp.StatusCode)
	}
	if updatedA.Title != "Thread A" || updatedA.Provider != "codex" || updatedA.Profile != "secondary" || updatedA.ExecutionMode != "SAFE" {
		t.Fatalf("updated A mismatch: %+v", updatedA)
	}

	// Thread B stayed completely untouched.
	resp, err = client.Get(sessionsURL + "/" + b.ID)
	if err != nil {
		t.Fatal(err)
	}
	var reloadedB store.WorkspaceChatSession
	_ = json.NewDecoder(resp.Body).Decode(&reloadedB)
	resp.Body.Close()
	if reloadedB.Provider != "claude" || reloadedB.Profile != "personal" || reloadedB.ExecutionMode != "SAFE" {
		t.Fatalf("thread B leaked changes: %+v", reloadedB)
	}

	// Invalid execution_mode is rejected.
	badRaw, _ := json.Marshal(map[string]string{"execution_mode": "AUTO_DESTROY"})
	req, _ = http.NewRequest(http.MethodPatch, sessionsURL+"/"+a.ID, bytes.NewReader(badRaw))
	req.Header.Set("X-CSRF-Token", csrf)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid mode status=%d, want 400", resp.StatusCode)
	}

	// Pre-turn resolve endpoint reports ineligible explicit profile honestly (never switches account).
	resolveRaw, _ := json.Marshal(map[string]string{"content": "oi"})
	req, _ = http.NewRequest(http.MethodPost, sessionsURL+"/"+a.ID+"/resolve", bytes.NewReader(resolveRaw))
	req.Header.Set("X-CSRF-Token", csrf)
	resp, err = client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var resolved nexus.SingleTurnResolvedResource
	if err := json.NewDecoder(resp.Body).Decode(&resolved); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve status=%d, want 200", resp.StatusCode)
	}
	if resolved.Eligible {
		t.Fatalf("expected ineligible when explicit profile is unregistered: %+v", resolved)
	}
	if resolved.Source != "explicit_profile" || resolved.Provider != "codex" || resolved.Profile != "secondary" {
		t.Fatalf("unexpected resolve attribution: %+v", resolved)
	}
}
