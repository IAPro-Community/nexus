package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
)

func createProjectBody(t *testing.T, client *http.Client, csrf, base, name, path string) (int, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name, "path": path})
	request, err := http.NewRequest(http.MethodPost, base+"/api/v1/projects", bytes.NewReader(body))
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
	_ = json.NewDecoder(response.Body).Decode(&payload)
	return response.StatusCode, payload
}

// System directories must never be registrable as projects, even on loopback:
// serving them through the project files endpoint would expose credentials and
// kernel state to every agent and remote viewer with project read access.
func TestProjectCreationRejectsSensitivePaths(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has its own folders: TestProjectCreationRejectsWindowsSystemFolders")
	}
	client, srv, csrf, _ := workspaceChatTestEnv(t)
	base := srv.URL()

	cases := []struct {
		name string
		path string
	}{
		{"etc", "/etc"},
		{"etc subtree", "/etc/ssl"},
		{"boot", "/boot"},
		{"root home", "/root"},
		{"proc", "/proc"},
	}
	for _, tc := range cases {
		// macOS has no /boot, /proc or /root; a missing folder is refused earlier.
		if _, err := os.Stat(tc.path); os.IsNotExist(err) {
			continue
		}
		status, payload := createProjectBody(t, client, csrf, base, tc.name, tc.path)
		if status != http.StatusBadRequest {
			t.Fatalf("%s: status=%d payload=%v, want 400", tc.name, status, payload)
		}
		if msg, _ := payload["error"].(string); !strings.Contains(msg, "system directory") {
			t.Fatalf("%s: error=%q, want system-directory refusal", tc.name, msg)
		}
	}
}

// Ordinary user trees still register fine (loopback in tests).
func TestProjectCreationStillAcceptsUserTrees(t *testing.T) {
	client, srv, csrf, _ := workspaceChatTestEnv(t)
	base := srv.URL()
	status, _ := createProjectBody(t, client, csrf, base, "normal", t.TempDir())
	if status != http.StatusCreated {
		t.Fatalf("normal project status=%d, want 201", status)
	}
}
