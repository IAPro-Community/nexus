package web

import (
	"context"
	"encoding/json"
	"net/http"
	"runtime"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// officialInstall is a vendor's own installer. The command is fixed here: a
// client names a provider and never sends anything that will be executed.
type officialInstall struct {
	Command   string `json:"command"`
	SourceURL string `json:"source_url"`
}

// officialInstaller returns the published installer of a provider for one
// operating system. Commands were read from the vendor pages on 2026-12-30.
// OpenCode has no entry: its current installer ships a new major version that
// Nexus has not verified, and there is none for native Windows.
func officialInstaller(provider, goos string) (officialInstall, bool) {
	type source struct{ unix, windows, url string }
	sources := map[string]source{
		"claude": {
			unix:    "curl -fsSL https://claude.ai/install.sh | bash",
			windows: `powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://claude.ai/install.ps1 | iex"`,
			url:     "https://code.claude.com/docs/en/setup",
		},
		"codex": {
			unix:    "curl -fsSL https://chatgpt.com/codex/install.sh | sh",
			windows: `powershell -NoProfile -ExecutionPolicy Bypass -Command "irm https://chatgpt.com/codex/install.ps1 | iex"`,
			url:     "https://github.com/openai/codex",
		},
	}
	found, ok := sources[provider]
	if !ok {
		return officialInstall{}, false
	}
	switch goos {
	case "linux", "darwin":
		return officialInstall{Command: found.unix, SourceURL: found.url}, true
	case "windows":
		return officialInstall{Command: found.windows, SourceURL: found.url}, true
	}
	return officialInstall{}, false
}

// installerFor is the installer to offer on this computer, or nil.
func installerFor(provider string) *officialInstall {
	if found, ok := officialInstaller(provider, runtime.GOOS); ok {
		return &found
	}
	return nil
}

// isLocalInstallHost accepts the loopback addresses and the Desktop webview.
func isLocalInstallHost(host string) bool {
	return host != "" && (isLoopbackHost(host) || host == "wails.localhost")
}

// requireLocalInstaller keeps software installation on the computer itself:
// paired phones and remote origins can use Nexus but cannot add programs.
func (s *Server) requireLocalInstaller(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.auth.AuthenticateRequest(r)
		if sess == nil || sess.Remote || !sess.CanControl() || !isLocalInstallHost(normalizePairingHost(r.Host)) {
			writeError(w, http.StatusForbidden, "installing programs requires the local host session")
			return
		}
		next(w, r)
	}
}

type projectShellStarter func(context.Context, string, nexus.ProjectShellOptions) (*registry.RuntimeSession, string, error)

// providerInstallHandler serves POST /api/v1/providers/{id}/install. The
// installer runs in a visible project terminal, only after confirmation.
func providerInstallHandler(goos string, start projectShellStarter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/providers/"), "/install")
		installer, known := officialInstaller(id, goos)
		if !ok || !known {
			writeError(w, http.StatusNotFound, "no official installer for this provider")
			return
		}
		if r.Method != http.MethodPost {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		var body struct {
			ProjectID string `json:"project_id"`
			Confirm   bool   `json:"confirm"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeError(w, http.StatusBadRequest, "invalid install request")
			return
		}
		if !body.Confirm || strings.TrimSpace(body.ProjectID) == "" {
			writeError(w, http.StatusBadRequest, "confirmation and project are required")
			return
		}
		session, _, err := start(r.Context(), strings.TrimSpace(body.ProjectID), nexus.ProjectShellOptions{
			Title:          "Install · " + id,
			StartupCommand: installer.Command,
		})
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"runtime": session})
	}
}
