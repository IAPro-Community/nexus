package web

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// viewerClient pairs a read-only remote device with the running test server.
func viewerClient(t *testing.T, srv *Server) func(method, path, body string) (int, string) {
	t.Helper()
	parsed, err := url.Parse(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	srv.auth.SetTunnelActive(true)
	t.Cleanup(func() { srv.auth.SetTunnelActive(false) })
	_, code, err := srv.auth.IssueTunnelInvitationWithRole(parsed.Host, RoleViewer)
	if err != nil {
		t.Fatal(err)
	}
	session, ok := srv.auth.ExchangeAccessCode(code, parsed.Host)
	if !ok || session == nil || session.CanControl() {
		t.Fatal("expected a read-only session")
	}
	return func(method, path, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, srv.URL()+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Cookie", sessionCookieName+"="+session.ID)
		req.Header.Set("Origin", srv.URL())
		req.Header.Set(csrfHeaderName, session.CSRFToken)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(raw)
	}
}

// A read-only session may use GET, HEAD and OPTIONS, so a route that changes
// state must refuse them itself.
func TestReadOnlySessionCannotChangeAnythingWithAReadMethod(t *testing.T) {
	owner, srv, csrf := csrfClient(t)
	repo := t.TempDir()
	git := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", repo, "-c", "user.email=a@b.c", "-c", "user.name=a"}, args...)...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "a.txt"), []byte("a\n"), 0600); err != nil {
		t.Fatal(err)
	}
	git("add", "a.txt")
	git("commit", "-q", "-m", "first")
	git("branch", "other")
	project := createCollisionProject(t, owner, srv.URL(), repo, csrf)
	viewer := viewerClient(t, srv)

	agents := func() string {
		status, body := viewer(http.MethodGet, "/api/v1/projects/"+project+"/agents", "")
		if status != http.StatusOK {
			t.Fatalf("list agents: %d %s", status, body)
		}
		return body
	}
	before := agents()

	// OPTIONS is answered by the preflight before any handler, so it is only
	// checked for having no effect.
	reads := []string{http.MethodGet, http.MethodHead, http.MethodOptions}
	routes := map[string]string{
		"/api/v1/agents/missing/start":                  `{}`,
		"/api/v1/agents/missing/stop":                   `{}`,
		"/api/v1/agents/missing/recover":                `{}`,
		"/api/v1/agents/missing/config/apply":           `{}`,
		"/api/v1/projects/" + project + "/git/checkout": `{"branch":"other"}`,
	}
	for path, body := range routes {
		for _, method := range reads {
			if status, out := viewer(method, path, body); status != http.StatusMethodNotAllowed && method != http.MethodOptions {
				t.Errorf("%s %s = %d %s, want 405", method, path, status, out)
			}
		}
	}
	// HEAD and OPTIONS on the collection used to fall into "create".
	for _, method := range []string{http.MethodHead, http.MethodOptions} {
		path := "/api/v1/projects/" + project + "/agents"
		if status, out := viewer(method, path, `{"name":"intruder"}`); status != http.StatusMethodNotAllowed && method != http.MethodOptions {
			t.Errorf("%s %s = %d %s, want 405", method, path, status, out)
		}
	}
	if after := agents(); after != before {
		t.Errorf("agents changed: %s -> %s", before, after)
	}
	if branch := git("rev-parse", "--abbrev-ref", "HEAD"); branch != "main" {
		t.Errorf("checked out branch = %q, want main", branch)
	}
}

// Every handler decides which methods it serves. The ones listed here only read,
// and adding to the list means saying why.
func TestEveryHandlerChecksTheHTTPMethod(t *testing.T) {
	readOnly := map[string]string{
		"handleAgentConfigGet":                            "returns the stored configuration",
		"handleAgentsList":                                "lists; the route sends it GET only",
		"handleBrowserStream":                             "screen stream; the route sends it GET only",
		"handleDesktopBootstrap":                          "hands the trusted desktop its own session",
		"handleEffectiveAdvancedFeatures":                 "delegates to a handler that switches on the method",
		"handleEffectiveAdvancedFeaturesWithHooks":        "delegates to a handler that switches on the method",
		"handleEffectiveAdvancedFeaturesWithPendingCheck": "delegates to a handler that switches on the method",
		"handleEvents":                                    "returns the event history",
		"handleHealth":                                    "liveness",
		"handleNexActionConfirm":                          "delegates to confirmNexAction, which takes POST only",
		"handleNexActionPropose":                          "delegates to proposeNexAction, which takes POST only",
		"handleSystemInfo":                                "delegates to a handler that takes GET only",
		"handleRunEvidence":                               "reads evidence; the caller sends it GET only",
		"handleSession":                                   "describes the current session",
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	set := token.NewFileSet()
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "handle") {
				continue
			}
			request := requestParam(fn)
			if request == "" || readOnly[fn.Name.Name] != "" || checksMethod(fn, request) {
				continue
			}
			t.Errorf("%s: %s never checks the HTTP method; use requireMethod, or list it as read-only", set.Position(fn.Pos()), fn.Name.Name)
		}
	}
}

func requestParam(fn *ast.FuncDecl) string {
	for _, param := range fn.Type.Params.List {
		if star, ok := param.Type.(*ast.StarExpr); ok {
			if sel, ok := star.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Request" && len(param.Names) > 0 {
				return param.Names[0].Name
			}
		}
	}
	return ""
}

func checksMethod(fn *ast.FuncDecl, request string) bool {
	found := false
	ast.Inspect(fn.Body, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.SelectorExpr:
			if ident, ok := value.X.(*ast.Ident); ok && ident.Name == request && value.Sel.Name == "Method" {
				found = true
			}
		case *ast.CallExpr:
			if ident, ok := value.Fun.(*ast.Ident); ok && ident.Name == "requireMethod" {
				found = true
			}
		}
		return !found
	})
	return found
}
