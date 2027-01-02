package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

// A phone that lost the answer sends the same creation again.
func TestRepeatedCreationDoesNotDuplicate(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL() + "/api/v1/projects/" + project.ID
	post := func(url string, payload map[string]string) (int, string) {
		t.Helper()
		raw, _ := json.Marshal(payload)
		req, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var out struct {
			ID string `json:"id"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		return resp.StatusCode, out.ID
	}

	for name, url := range map[string]string{
		"agent":        base + "/agents",
		"conversation": base + "/workspace-chat/sessions",
	} {
		payload := map[string]string{"name": "Busca", "title": "Busca", "request_id": "repeat-" + name}
		if name == "agent" {
			delete(payload, "title")
		} else {
			delete(payload, "name")
		}
		status, first := post(url, payload)
		if status >= 300 || first == "" {
			t.Fatalf("%s: create status=%d id=%q", name, status, first)
		}
		status, again := post(url, payload)
		if status >= 300 || again != first {
			t.Errorf("%s: repeat status=%d id=%q, want the first %q", name, status, again, first)
		}
	}
}
