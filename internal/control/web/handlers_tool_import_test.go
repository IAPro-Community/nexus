package web

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func toolImportCall(t *testing.T, client *http.Client, method, address, csrf, body string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, address, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if method == http.MethodPost {
		req.Header.Set(csrfHeaderName, csrf)
		req.Header.Set("Content-Type", "application/json")
		origin, _ := url.Parse(address)
		req.Header.Set("Origin", origin.Scheme+"://"+origin.Host)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, strings.TrimSpace(string(raw))
}

func TestToolImportRoutes(t *testing.T) {
	owner, srv, csrf := csrfClient(t)
	home, _ := filepath.EvalSymlinks(t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", home)
	base := srv.URL() + "/api/v1/tool-import"
	if status, body := toolImportCall(t, owner, http.MethodGet, base, csrf, ""); status != 200 || !strings.Contains(body, `"tools":[]`) {
		t.Fatalf("nothing installed: %d %s", status, body)
	}

	shop := filepath.Join(home, "loja-secreta")
	docs := filepath.Join(home, ".local", "state", "herdr-core", "default", "docs.json")
	for _, dir := range []string{filepath.Join(shop, ".git"), filepath.Dir(docs)} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := json.Marshal(map[string]any{"herdr-app": map[string]any{"value": map[string]any{"spaces": []any{
		map[string]any{"name": "loja-secreta", "folder": shop}, map[string]any{"name": "sistema", "folder": "/etc"},
	}}}})
	if err := os.WriteFile(docs, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	status, body := toolImportCall(t, owner, http.MethodGet, base, csrf, "")
	if status != 200 || !strings.Contains(body, `"suggested":true`) {
		t.Fatalf("preview: %d %s", status, body)
	}
	// Windows has no /etc, so the folder is not there to be refused.
	if runtime.GOOS != "windows" && !strings.Contains(body, `"blocked":"FOLDER_BLOCKED"`) {
		t.Fatalf("system folder not refused: %s", body)
	}
	status, body = toolImportCall(t, owner, http.MethodGet, base+"/conversations?path="+url.QueryEscape(shop), csrf, "")
	if status != 200 || body != `{"conversations":[]}` {
		t.Fatalf("conversations: %d %s", status, body)
	}

	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	const id = "0199aaaa-1111-7222-8333-444455556666"
	// A Windows path has backslashes, which a JSON string has to escape.
	quoted, _ := json.Marshal(shop)
	folder := `"path":` + string(quoted)
	item := `{` + folder + `,"provider":"claude","conversation_id":"` + id + `","profile_id":"ia1"}`
	for name, c := range map[string]struct {
		body   string
		status int
		want   string
	}{
		"invalid":         {`{"items":`, 400, `"error"`},
		"empty":           {`{"items":[]}`, 400, `"error"`},
		"too large":       {`{"items":[{"path":"` + strings.Repeat("a", 70<<10) + `"}]}`, 400, `"error"`},
		"too many":        {`{"items":[` + strings.Repeat(item+",", 5) + item + `]}`, 400, `"code":"TOO_MANY"`},
		"unknown folder":  {`{"items":[{"path":"/tmp"}]}`, 200, `"code":"FOLDER_UNKNOWN"`},
		"no conversation": {`{"items":[` + item + `]}`, 200, `"code":"CONVERSATION_MISSING"`},
	} {
		if status, body := toolImportCall(t, owner, http.MethodPost, base, csrf, c.body); status != c.status || !strings.Contains(body, c.want) {
			t.Errorf("%s: %d %s", name, status, body)
		}
	}
	if status, body := toolImportCall(t, owner, http.MethodGet, base+"/conversations?path=/tmp", csrf, ""); status != 409 || !strings.Contains(body, "FOLDER_UNKNOWN") {
		t.Errorf("unknown folder: %d %s", status, body)
	}
	if text := logs.String(); strings.Contains(text, "loja-secreta") || strings.Contains(text, id) {
		t.Errorf("the log tells what the person has: %s", text)
	}

	status, body = toolImportCall(t, owner, http.MethodPost, base, csrf, `{"items":[{`+folder+`}]}`)
	if status != 200 || !strings.Contains(body, `"result":"added"`) {
		t.Fatalf("bring: %d %s", status, body)
	}
	if status, _ := toolImportCall(t, owner, http.MethodDelete, base, csrf, ""); status != 405 && status != 403 {
		t.Errorf("DELETE = %d", status)
	}

	viewer := viewerClient(t, srv)
	for _, path := range []string{"/api/v1/tool-import", "/api/v1/tool-import/conversations?path=" + url.QueryEscape(shop)} {
		if status, body := viewer(http.MethodGet, path, ""); status != 403 || strings.Contains(body, "loja-secreta") {
			t.Errorf("viewer GET %s = %d %s", path, status, body)
		}
	}
	if status, _ := viewer(http.MethodPost, "/api/v1/tool-import", `{"items":[{`+folder+`}]}`); status != 403 {
		t.Errorf("viewer POST = %d", status)
	}
}
