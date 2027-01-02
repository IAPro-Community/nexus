//go:build windows

package web

import (
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func requireSystemFolderRefusal(t *testing.T, paths map[string]string) {
	t.Helper()
	client, srv, csrf, _ := workspaceChatTestEnv(t)
	for name, path := range paths {
		t.Run(name, func(t *testing.T) {
			status, payload := createProjectBody(t, client, csrf, srv.URL(), "sistema", path)
			if msg, _ := payload["error"].(string); status != http.StatusBadRequest || !strings.Contains(msg, "system directory") {
				t.Fatalf("%s: status=%d payload=%v, want the system-directory refusal", path, status, payload)
			}
		})
	}
}

// The same refusal as on Unix, in the forms Windows accepts for one folder.
func TestProjectCreationRejectsWindowsSystemFolders(t *testing.T) {
	windowsDir := os.Getenv("SystemRoot")
	requireSystemFolderRefusal(t, map[string]string{
		"windows":           windowsDir,
		"windows subtree":   filepath.Join(windowsDir, "System32"),
		"upper case":        strings.ToUpper(windowsDir),
		"forward slashes":   filepath.ToSlash(windowsDir),
		"extended form":     `\\?\` + windowsDir,
		"extended subtree":  `\\?\` + filepath.Join(windowsDir, "System32"),
		"program files":     os.Getenv("ProgramFiles"),
		"program files x86": os.Getenv("ProgramFiles(x86)"),
		"program data":      os.Getenv("ProgramData"),
	})
}

// Any user can create a junction, and it is not resolved as a symlink is.
func TestProjectCreationRejectsAJunctionToAWindowsSystemFolder(t *testing.T) {
	windowsDir := os.Getenv("SystemRoot")
	junction := filepath.Join(t.TempDir(), "atalho")
	if out, err := exec.Command("cmd", "/c", "mklink", "/J", junction, windowsDir).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v %s", err, out)
	}
	requireSystemFolderRefusal(t, map[string]string{
		"junction":         junction,
		"below a junction": filepath.Join(junction, "System32"),
	})
}
