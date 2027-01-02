package web

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"github.com/IAPro-Community/nexus/internal/nexus"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestWorkspaceChatListSearchesAndPages(t *testing.T) {
	client, srv, csrf, project := workspaceChatTestEnv(t)
	base := srv.URL()
	url := base + "/api/v1/projects/" + project.ID + "/workspace-chat/sessions"
	first := createChatSession(t, client, base, csrf, project.ID)
	for i := 0; i < 2; i++ {
		createChatSession(t, client, base, csrf, project.ID)
	}
	st, err := nexus.Default().OpenProject()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AppendWorkspaceChatTurn(store.WorkspaceChatTurn{SessionID: first.ID, Role: "ASSISTANT", Content: "o certificado venceu"}); err != nil {
		t.Fatal(err)
	}
	list := func(query string) []struct {
		ID      string `json:"id"`
		Snippet string `json:"snippet"`
	} {
		response, err := client.Get(url + query)
		if err != nil {
			t.Fatal(err)
		}
		defer response.Body.Close()
		body, _ := io.ReadAll(response.Body)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("status %d: %s", response.StatusCode, body)
		}
		var out []struct {
			ID      string `json:"id"`
			Snippet string `json:"snippet"`
		}
		if err := json.Unmarshal(body, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	if got := list("?q=certificado"); len(got) != 1 || got[0].ID != first.ID || got[0].Snippet != "o certificado venceu" {
		t.Fatalf("search = %+v", got)
	}
	if got := list("?limit=2"); len(got) != 2 {
		t.Fatalf("limit = %+v", got)
	}
	// A limit out of range falls back to the usual page.
	for _, bad := range []string{"0", "-1", "x", strconv.Itoa(1 << 30)} {
		if got := list("?limit=" + bad); len(got) != 3 {
			t.Fatalf("limit %q = %+v", bad, got)
		}
	}
}

// Asking for more than the most brings the most, not the first page again.
func TestWorkspaceChatListLimit(t *testing.T) {
	for raw, want := range map[string]int{"": 50, "x": 50, "-1": 50, "0": 50, "100": 100, "550": 500} {
		if got := chatListLimit(raw); got != want {
			t.Fatalf("limit %q = %d, want %d", raw, got, want)
		}
	}
}
