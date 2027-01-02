package web

import (
	"net/http"
	"strings"
	"testing"
)

func TestReadOnlySessionCanRotateAndLogOutItself(t *testing.T) {
	_, srv, _ := csrfClient(t)
	viewer := viewerClient(t, srv)
	if status, body := viewer(http.MethodPost, "/api/v1/session/logout", ""); status != http.StatusNoContent {
		t.Fatalf("logout = %d %s", status, body)
	}
	if status, _ := viewer(http.MethodGet, "/api/v1/projects", ""); status != http.StatusUnauthorized {
		t.Fatalf("the session survived its own logout: %d", status)
	}
	other := viewerClient(t, srv)
	if status, body := other(http.MethodPost, "/api/v1/session/rotate", ""); status != http.StatusOK || !strings.Contains(body, `"viewer"`) {
		t.Fatalf("rotate = %d %s, want a viewer session", status, body)
	}
}

func TestRequestBodiesAreBounded(t *testing.T) {
	owner, srv, csrf := csrfClient(t)
	huge := `{"path":"` + strings.Repeat("a", maxRequestBody) + `"}`
	req, err := http.NewRequest(http.MethodPost, srv.URL()+"/api/v1/fs/mkdir", strings.NewReader(huge))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(csrfHeaderName, csrf)
	req.Header.Set("Content-Type", "application/json")
	res, err := owner.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw := make([]byte, 200)
	n, _ := res.Body.Read(raw)
	if res.StatusCode != http.StatusBadRequest || strings.Contains(string(raw[:n]), "name too long") {
		t.Fatalf("an oversized body was read whole: %d %s", res.StatusCode, raw[:n])
	}
}
