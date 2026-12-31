package web

import (
	"net/http"
	"testing"
)

func TestProfileLogoutRefusesNamesThatAreNotAFolder(t *testing.T) {
	client, srv, csrf, _ := workspaceChatTestEnv(t)
	for _, id := range [][2]string{{"codex", ".."}, {"codex", "../claude/work"}, {"../../x", "work"}} {
		status := chatCall(t, client, csrf, http.MethodPost, srv.URL()+"/api/v1/profiles/logout", map[string]string{"provider": id[0], "profile": id[1]}, nil)
		if status != http.StatusBadRequest {
			t.Errorf("logout(%q) = %d, want 400", id, status)
		}
	}
}
