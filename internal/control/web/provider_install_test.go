package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

func TestOfficialInstallerCoversOnlyKnownProvidersAndSystems(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		for _, provider := range []string{"claude", "codex"} {
			installer, ok := officialInstaller(provider, goos)
			if !ok || installer.Command == "" || !strings.HasPrefix(installer.SourceURL, "https://") {
				t.Fatalf("%s on %s = %+v, %v", provider, goos, installer, ok)
			}
			if len(installer.Command) > 1024 || strings.ContainsAny(installer.Command, "\r\n\x00") {
				t.Fatalf("%s on %s: command the shell would refuse", provider, goos)
			}
		}
	}
	for _, tc := range [][2]string{{"opencode", "linux"}, {"claude; rm -rf /", "linux"}, {"claude", "plan9"}, {"", "linux"}} {
		if installer, ok := officialInstaller(tc[0], tc[1]); ok {
			t.Fatalf("%q on %q must have no installer, got %+v", tc[0], tc[1], installer)
		}
	}
}

// installCall runs one request through the route and reports what, if
// anything, would have been started.
func installCall(t *testing.T, path, body string, session func(local, remote *Session) *Session, origin string) (int, []nexus.ProjectShellOptions) {
	t.Helper()
	a, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	local, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	a.SetTunnelActive(true)
	remote, err := a.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	a.AnnotateDevice(remote.ID, "Phone", "mobile")

	var started []nexus.ProjectShellOptions
	s := &Server{auth: a}
	h := s.authMiddleware(s.requireLocalInstaller(providerInstallHandler("linux",
		func(_ context.Context, projectID string, opts nexus.ProjectShellOptions) (*registry.RuntimeSession, string, error) {
			if projectID != "prj_1" {
				t.Fatalf("project = %q", projectID)
			}
			started = append(started, opts)
			return &registry.RuntimeSession{RuntimeID: "run_1"}, "", nil
		})))

	sess := session(local, remote)
	r := httptest.NewRequest(http.MethodPost, origin+path, strings.NewReader(body))
	r.Header.Set("Origin", origin)
	r.Header.Set(csrfHeaderName, sess.CSRFToken)
	r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sess.ID})
	w := httptest.NewRecorder()
	h(w, r)
	return w.Code, started
}

func localSession(local, _ *Session) *Session   { return local }
func remoteSession(_, remote *Session) *Session { return remote }

const confirmedInstall = `{"project_id":"prj_1","confirm":true}`

func TestProviderInstallRunsOnlyTheFixedCommand(t *testing.T) {
	// A command sent by the client is ignored: the server picks it.
	body := `{"project_id":"prj_1","confirm":true,"startup_command":"rm -rf /","command":"rm -rf /"}`
	code, started := installCall(t, "/api/v1/providers/claude/install", body, localSession, "http://127.0.0.1")
	want, _ := officialInstaller("claude", "linux")
	if code != http.StatusCreated || len(started) != 1 || started[0].StartupCommand != want.Command {
		t.Fatalf("code=%d started=%+v", code, started)
	}
}

func TestProviderInstallRefusals(t *testing.T) {
	for name, tc := range map[string]struct {
		path, body, origin string
		session            func(local, remote *Session) *Session
		want               int
	}{
		"not confirmed":       {"/api/v1/providers/claude/install", `{"project_id":"prj_1"}`, "http://127.0.0.1", localSession, http.StatusBadRequest},
		"no project":          {"/api/v1/providers/claude/install", `{"confirm":true}`, "http://127.0.0.1", localSession, http.StatusBadRequest},
		"unknown provider":    {"/api/v1/providers/opencode/install", confirmedInstall, "http://127.0.0.1", localSession, http.StatusNotFound},
		"other provider path": {"/api/v1/providers/claude", confirmedInstall, "http://127.0.0.1", localSession, http.StatusNotFound},
		"remote session":      {"/api/v1/providers/claude/install", confirmedInstall, "http://127.0.0.1", remoteSession, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			code, started := installCall(t, tc.path, tc.body, tc.session, tc.origin)
			if code != tc.want || len(started) != 0 {
				t.Fatalf("code=%d (want %d) started=%+v", code, tc.want, started)
			}
		})
	}
}

func TestLocalInstallerAcceptsOnlyThisComputer(t *testing.T) {
	for host, want := range map[string]bool{
		"127.0.0.1": true, "localhost": true, nexusHostname: true, "wails.localhost": true,
		"example.com": false, "wails.localhost.evil.com": false, "": false,
	} {
		if got := isLocalInstallHost(host); got != want {
			t.Errorf("host %q = %v, want %v", host, got, want)
		}
	}
}
