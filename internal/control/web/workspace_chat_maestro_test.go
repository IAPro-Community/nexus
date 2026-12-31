package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func chatCall(t *testing.T, client *http.Client, csrf, method, url string, body any, into any) int {
	t.Helper()
	raw, _ := json.Marshal(body)
	request, err := http.NewRequest(method, url, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("X-CSRF-Token", csrf)
	response, err := client.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if into != nil {
		if err := json.NewDecoder(response.Body).Decode(into); err != nil {
			t.Fatal(err)
		}
	}
	return response.StatusCode
}

func fakeMaestro(t *testing.T, script string) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("node is not installed")
	}
	cli := filepath.Join(t.TempDir(), "orquestrador-maestro.js")
	if err := os.WriteFile(cli, []byte("#!/usr/bin/env node\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("NEXUS_MAESTRO_BIN", cli)
}

func TestWorkspaceChatMaestroIsHiddenAndRefusedWhileTheExperimentIsOff(t *testing.T) {
	t.Setenv("NEXUS_EXPERIMENTAL_HARNESSES", "")
	client, srv, csrf, project := workspaceChatTestEnv(t)
	chat := srv.URL() + "/api/v1/projects/" + project.ID + "/workspace-chat"

	var resolved map[string]any
	if status := chatCall(t, client, csrf, http.MethodPost, chat+"/resolve", map[string]any{}, &resolved); status != http.StatusOK {
		t.Fatalf("resolve status = %d", status)
	}
	if _, offered := resolved["maestro"]; offered {
		t.Fatalf("resolve offers Maestro: %v", resolved)
	}
	if status := chatCall(t, client, csrf, http.MethodPost, chat+"/sessions", map[string]any{"title": "x", "via_maestro": true}, nil); status != http.StatusBadRequest {
		t.Fatalf("create status = %d, want 400", status)
	}
	var session store.WorkspaceChatSession
	chatCall(t, client, csrf, http.MethodPost, chat+"/sessions", map[string]any{"title": "x"}, &session)
	if session.ViaMaestro {
		t.Fatal("a new conversation must not use Maestro")
	}
	if status := chatCall(t, client, csrf, http.MethodPatch, chat+"/sessions/"+session.ID, map[string]any{"via_maestro": true}, nil); status != http.StatusBadRequest {
		t.Fatalf("patch status = %d, want 400", status)
	}
}

func TestWorkspaceChatMaestroStoresNothingWithoutACompatibleCLI(t *testing.T) {
	t.Setenv("NEXUS_EXPERIMENTAL_HARNESSES", "1")
	t.Setenv("NEXUS_MAESTRO_BIN", filepath.Join(t.TempDir(), "missing"))
	client, srv, csrf, project := workspaceChatTestEnv(t)
	chat := srv.URL() + "/api/v1/projects/" + project.ID + "/workspace-chat"

	var resolved map[string]any
	chatCall(t, client, csrf, http.MethodPost, chat+"/resolve", map[string]any{}, &resolved)
	if resolved["maestro"] != "unavailable" {
		t.Fatalf("resolve = %v", resolved)
	}
	var session store.WorkspaceChatSession
	chatCall(t, client, csrf, http.MethodPost, chat+"/sessions", map[string]any{"title": "x", "via_maestro": true}, &session)
	if !session.ViaMaestro {
		t.Fatal("the choice was not saved")
	}
	var refusal map[string]any
	status := chatCall(t, client, csrf, http.MethodPost, chat+"/sessions/"+session.ID+"/run", map[string]any{"content": "oi"}, &refusal)
	if status != http.StatusServiceUnavailable || !strings.Contains(refusal["error"].(string), chatMaestroRefusal) {
		t.Fatalf("run = %d %v", status, refusal)
	}
	if turns := fetchTurns(t, client, chat+"/sessions/"+session.ID+"/turns"); len(turns) != 0 {
		t.Fatalf("the refused message was stored: %+v", turns)
	}

	// The same conversation goes back to the normal chat.
	var updated store.WorkspaceChatSession
	chatCall(t, client, csrf, http.MethodPatch, chat+"/sessions/"+session.ID, map[string]any{"via_maestro": false}, &updated)
	if updated.ViaMaestro {
		t.Fatal("the choice was not turned off")
	}
	if status := chatCall(t, client, csrf, http.MethodPost, chat+"/sessions/"+session.ID+"/run", map[string]any{"content": "oi"}, nil); status != http.StatusAccepted {
		t.Fatalf("normal chat status = %d", status)
	}
	finalChatNote(t, client, chat+"/sessions/"+session.ID+"/turns")
}

// The provider is only reached with a valid route. No account is eligible
// here, so reaching it shows as the "delegated turn" failure.
func TestWorkspaceChatMaestroRouteComesBeforeTheProvider(t *testing.T) {
	for name, tc := range map[string]struct{ script, stage string }{
		"valid route":  {`console.log('{"routingVersion":3,"complexity":"STANDARD","contextBudget":10,"estimatedContextOverBudget":false,"skills":[]}')`, "delegated turn: "},
		"broken route": {`console.log('{}')`, "maestro route: " + chatMaestroRefusal},
		"CLI failure":  {`console.error('/home/someone/secret'); process.exit(1)`, "maestro route: " + chatMaestroRefusal},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("NEXUS_EXPERIMENTAL_HARNESSES", "1")
			fakeMaestro(t, tc.script)
			client, srv, csrf, project := workspaceChatTestEnv(t)
			chat := srv.URL() + "/api/v1/projects/" + project.ID + "/workspace-chat"
			var session store.WorkspaceChatSession
			chatCall(t, client, csrf, http.MethodPost, chat+"/sessions", map[string]any{"title": "x"}, &session)
			status := chatCall(t, client, csrf, http.MethodPost, chat+"/sessions/"+session.ID+"/run", map[string]any{"content": "oi", "via_maestro": true}, nil)
			if status != http.StatusAccepted {
				t.Fatalf("run status = %d", status)
			}
			note := finalChatNote(t, client, chat+"/sessions/"+session.ID+"/turns")
			if !strings.HasPrefix(note, tc.stage) || strings.Contains(note, "/home/someone") {
				t.Fatalf("note = %q, want %q", note, tc.stage)
			}
		})
	}
}

func finalChatNote(t *testing.T, client *http.Client, url string) string {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		turns := fetchTurns(t, client, url)
		if last := len(turns) - 1; last >= 0 && turns[last].Role == store.WorkspaceChatSystem {
			return turns[last].Content
		}
	}
	t.Fatal("the turn never ended")
	return ""
}
