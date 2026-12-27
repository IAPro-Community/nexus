package web

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func newManagerLANBoundaryServer(t *testing.T) (*Server, string) {
	t.Helper()
	srv, err := NewServer(ServerOptions{
		Host: "127.0.0.1", Port: 0, NoOpen: true,
		ManagerInternal: true, ManagerAllowCIDRs: []string{"127.0.0.0/8"},
	})
	if err != nil {
		t.Fatalf("NewServer(manager internal): %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })
	addr, ok := srv.listener.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("unexpected listener address: %T", srv.listener.Addr())
	}
	return srv, strconv.Itoa(addr.Port)
}

func managerBoundaryRequest(method, host, path, peer string, body string) *http.Request {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, "http://"+host+path, nil)
	} else {
		req = httptest.NewRequest(method, "http://"+host+path, strings.NewReader(body))
	}
	req.Host = host
	req.RemoteAddr = peer
	return req
}

func TestManagerLANHostBoundaryRejectsUnexpectedHosts(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	peer := "127.0.0.1:50123"
	allowedHosts := []string{"127.0.0.1:" + port, "localhost:" + port}
	rejectedHosts := []string{
		"evil.example:" + port,
		"nexus.dev:" + port,
		"127.0.0.1",
		"127.0.0.1:" + strconv.Itoa(1),
		"127.0.0.1.:" + port,
		"localhost.evil:" + port,
		"",
	}
	for _, path := range []string{"/api/v1/session", "/manager"} {
		for _, host := range allowedHosts {
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, managerBoundaryRequest(http.MethodGet, host, path, peer, ""))
			if rec.Code == http.StatusForbidden || rec.Code == http.StatusBadRequest {
				t.Fatalf("allowed host %q on %s returned %d: %s", host, path, rec.Code, rec.Body.String())
			}
		}
		for _, host := range rejectedHosts {
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, managerBoundaryRequest(http.MethodGet, host, path, peer, ""))
			if rec.Code != http.StatusForbidden && rec.Code != http.StatusBadRequest {
				t.Fatalf("unexpected host %q on %s returned %d, want 403/400", host, path, rec.Code)
			}
			if strings.Contains(rec.Body.String(), `"authenticated"`) || strings.Contains(rec.Body.String(), "<html") {
				t.Fatalf("rejected host %q on %s leaked a payload: %s", host, path, rec.Body.String())
			}
		}
	}
}

func TestManagerLANBoundaryPeerCIDRAndFetchMetadata(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	host := "127.0.0.1:" + port

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, managerBoundaryRequest(http.MethodGet, host, "/api/v1/session", "192.168.1.10:50123", ""))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("peer outside CIDR returned %d, want 403", rec.Code)
	}

	req := managerBoundaryRequest(http.MethodGet, host, "/api/v1/session", "127.0.0.1:50123", "")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-site fetch metadata returned %d, want 403", rec.Code)
	}

	for _, site := range []string{"", "same-origin", "same-site", "none"} {
		req := managerBoundaryRequest(http.MethodGet, host, "/api/v1/session", "127.0.0.1:50123", "")
		req.Header.Set("X-Forwarded-For", "203.0.113.25")
		req.Header.Set("X-Forwarded-Host", "evil.example:1")
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("Sec-Fetch-Site %q returned %d, want 200: %s", site, rec.Code, rec.Body.String())
		}
	}
}

func TestManagerLANBoundaryRunsBeforeCORSPreflight(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	host := "127.0.0.1:" + port
	req := managerBoundaryRequest(http.MethodOptions, host, "/api/v1/resources", "192.168.1.10:50123", "")
	req.Header.Set("Origin", "http://"+host)
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("outside-CIDR CORS preflight returned %d, want 403: %s", rec.Code, rec.Body.String())
	}
	if allow := rec.Header().Get("Access-Control-Allow-Origin"); allow != "" {
		t.Fatalf("rejected CORS preflight exposed allow-origin %q", allow)
	}

	req = managerBoundaryRequest(http.MethodOptions, host, "/api/v1/resources", "127.0.0.1:50123", "")
	req.Header.Set("Origin", "http://"+host)
	req.Header.Set("Access-Control-Request-Method", "GET")
	rec = httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != "http://"+host {
		t.Fatalf("allowed CORS preflight returned %d with allow-origin %q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestManagerLANHostBoundarySupportsCanonicalIPv6(t *testing.T) {
	srv := &Server{managerLANIP: net.ParseIP("::1"), managerLANPort: "13000", loopback: true}
	for _, host := range []string{"[::1]:13000", "[0:0:0:0:0:0:0:1]:13000", "localhost:13000"} {
		if !srv.managerHostAllowed(host) {
			t.Errorf("valid loopback IPv6 Host %q was rejected", host)
		}
	}
	for _, host := range []string{"[::2]:13000", "[::1]:1", "::1:13000", "[::1]", "evil.example:13000"} {
		if srv.managerHostAllowed(host) {
			t.Errorf("invalid loopback IPv6 Host %q was accepted", host)
		}
	}
}

func TestManagerLANManagerMuxDeniesNonManagerRoutes(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	host := "127.0.0.1:" + port
	peer := "127.0.0.1:50123"

	excluded := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/capacity/status"},
		{http.MethodGet, "/api/v1/capacity/history"},
		{http.MethodGet, "/api/v1/cost/summary"},
		{http.MethodGet, "/api/v1/health"},
		{http.MethodGet, "/api/v1/workspaces"},
		{http.MethodGet, "/api/v1/projects"},
		{http.MethodGet, "/api/v1/shared/observations"},
		{http.MethodGet, "/api/v1/browser/mcp"},
		{http.MethodGet, "/api/v1/auth/pair"},
		{http.MethodGet, "/api/v1/desktop/bootstrap"},
		{http.MethodPost, "/api/v1/auth/bootstrap"},
	}
	for _, tc := range excluded {
		body := ""
		if tc.method == http.MethodPost {
			body = `{"token":"` + srv.BootstrapToken() + `"}`
		}
		req := managerBoundaryRequest(tc.method, host, tc.path, peer, body)
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if strings.HasPrefix(tc.path, "/api/v1/capacity/") || tc.path == "/api/v1/cost/summary" {
			if rec.Code != http.StatusNotFound {
				t.Fatalf("unused route %s %s returned %d, want 404: %s", tc.method, tc.path, rec.Code, rec.Body.String())
			}
		} else if rec.Code == http.StatusOK {
			t.Fatalf("%s %s is reachable in manager internal mode: %d %s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("Set-Cookie") != "" {
			t.Fatalf("%s %s issued a cookie in manager internal mode", tc.method, tc.path)
		}
	}

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, managerBoundaryRequest(http.MethodGet, host, "/api/v1/manager/access", peer, ""))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"internal-network"`) {
		t.Fatalf("manager access endpoint returned %d: %s", rec.Code, rec.Body.String())
	}
}

func TestManagerLANWritesRequireOriginCSRFJSONAndFetchMetadata(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	host := "127.0.0.1:" + port
	peer := "127.0.0.1:50123"
	path := "/api/v1/manager/assignments"

	valid := func() *http.Request {
		req := managerBoundaryRequest(http.MethodPut, host, path, peer, "{}")
		req.Header.Set("Origin", "http://"+host)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(csrfHeaderName, srv.managerLANCSRF)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		return req
	}

	mutations := map[string]func(*http.Request){
		"missing origin":      func(r *http.Request) { r.Header.Del("Origin") },
		"null origin":         func(r *http.Request) { r.Header.Set("Origin", "null") },
		"wrong origin port":   func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:1") },
		"missing csrf":        func(r *http.Request) { r.Header.Del(csrfHeaderName) },
		"wrong csrf":          func(r *http.Request) { r.Header.Set(csrfHeaderName, "another-instance") },
		"missing contenttype": func(r *http.Request) { r.Header.Del("Content-Type") },
		"text contenttype":    func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
		"cross-site fetch":    func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
	}
	for name, mutate := range mutations {
		req := valid()
		mutate(req)
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden && rec.Code != http.StatusUnsupportedMediaType {
			t.Fatalf("%s: returned %d, want 403/415: %s", name, rec.Code, rec.Body.String())
		}
	}

	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, valid())
	if rec.Code == http.StatusForbidden || rec.Code == http.StatusUnsupportedMediaType {
		t.Fatalf("valid manager write was rejected with %d: %s", rec.Code, rec.Body.String())
	}
}

type recordingChatRunReconciler struct{ calls int }

func (r *recordingChatRunReconciler) ReconcileWorkspaceChatRuns() { r.calls++ }
func (r *recordingChatRunReconciler) StopWorkspaceChat()          { r.calls++ }

func TestManagerLANStartIsPassive(t *testing.T) {
	srv, _ := newManagerLANBoundaryServer(t)
	rec := &recordingChatRunReconciler{}
	srv.chatRuns = rec
	cleanup := srv.startBackgroundServices()
	cleanup()
	if rec.calls != 0 {
		t.Fatalf("manager LAN mode reconciled %d workspace chat runs, want 0", rec.calls)
	}
}

func TestManagerLANBootstrapTokenDoesNotIssueControllerSession(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	host := "127.0.0.1:" + port
	req := managerBoundaryRequest(http.MethodPost, host, "/api/v1/auth/bootstrap", "127.0.0.1:50123", `{"token":"`+srv.bootstrap+`"}`)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://"+host)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound && rec.Code != http.StatusForbidden {
		t.Fatalf("bootstrap route in manager mode returned %d: %s", rec.Code, rec.Body.String())
	}
	if cookie := rec.Header().Get("Set-Cookie"); cookie != "" {
		t.Fatalf("bootstrap route issued cookie in manager mode: %s", cookie)
	}
}

func TestManagerLANBoundaryNeverInvokesInnerHandlerOnRejection(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	called := 0
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called++
		w.WriteHeader(http.StatusTeapot)
	})
	boundary := srv.managerInternalBoundary(inner)

	cases := []struct {
		name   string
		method string
		host   string
		peer   string
		site   string
	}{
		{"bad host", http.MethodGet, "evil.example:" + port, "127.0.0.1:50123", ""},
		{"empty host", http.MethodGet, "", "127.0.0.1:50123", ""},
		{"trailing dot host", http.MethodGet, "127.0.0.1.:" + port, "127.0.0.1:50123", ""},
		{"wrong port host", http.MethodGet, "127.0.0.1:1", "127.0.0.1:50123", ""},
		{"outside cidr", http.MethodGet, "127.0.0.1:" + port, "192.168.1.10:50123", ""},
		{"cross-site options", http.MethodOptions, "127.0.0.1:" + port, "127.0.0.1:50123", "cross-site"},
		{"cross-site head", http.MethodHead, "127.0.0.1:" + port, "127.0.0.1:50123", "cross-site"},
	}
	for _, tc := range cases {
		var req *http.Request
		if tc.host == "" {
			req = httptest.NewRequest(tc.method, "/manager", nil)
			req.Host = ""
		} else {
			req = managerBoundaryRequest(tc.method, tc.host, "/manager", tc.peer, "")
		}
		req.RemoteAddr = tc.peer
		if tc.site != "" {
			req.Header.Set("Sec-Fetch-Site", tc.site)
		}
		rec := httptest.NewRecorder()
		boundary.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s: returned %d, want 403", tc.name, rec.Code)
		}
	}
	if called != 0 {
		t.Fatalf("inner handler invoked %d times on rejected requests", called)
	}

	rec := httptest.NewRecorder()
	boundary.ServeHTTP(rec, managerBoundaryRequest(http.MethodGet, "127.0.0.1:"+port, "/manager", "127.0.0.1:50123", ""))
	if rec.Code != http.StatusTeapot || called != 1 {
		t.Fatalf("valid request reached inner handler code=%d calls=%d, want 418/1", rec.Code, called)
	}
}

func TestManagerLANMethodsAssetsOriginAndNoSideEffects(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	host := "127.0.0.1:" + port
	peer := "127.0.0.1:50123"

	for _, path := range []string{"/manager", "/bundle.js", "/api/v1/manager/access"} {
		for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
			rec := httptest.NewRecorder()
			srv.Handler().ServeHTTP(rec, managerBoundaryRequest(method, host, path, peer, ""))
			if rec.Code == http.StatusForbidden || rec.Code == http.StatusBadRequest {
				t.Fatalf("%s %s with allowed host returned %d: %s", method, path, rec.Code, rec.Body.String())
			}
		}
	}
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/manager"},
		{http.MethodHead, "/bundle.js"},
		{http.MethodOptions, "/api/v1/manager/access"},
	} {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, managerBoundaryRequest(tc.method, "evil.example:"+port, tc.path, peer, ""))
		if rec.Code != http.StatusForbidden && rec.Code != http.StatusBadRequest {
			t.Fatalf("%s %s with rejected host returned %d", tc.method, tc.path, rec.Code)
		}
	}

	snapshot := func(path string) string {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, managerBoundaryRequest(http.MethodGet, host, path, peer, ""))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s returned %d: %s", path, rec.Code, rec.Body.String())
		}
		return rec.Body.String()
	}
	beforeAssignments := snapshot("/api/v1/manager/assignments")
	beforeHistory := snapshot("/api/v1/manager/history")

	validWrite := func() *http.Request {
		req := managerBoundaryRequest(http.MethodPut, host, "/api/v1/manager/assignments", peer, "{}")
		req.Header.Set("Origin", "http://"+host)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set(csrfHeaderName, srv.managerLANCSRF)
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		return req
	}
	rejected := []struct {
		name  string
		build func() *http.Request
	}{
		{"wrong origin scheme", func() *http.Request {
			r := validWrite()
			r.Header.Set("Origin", "https://"+host)
			return r
		}},
		{"same-site fetch", func() *http.Request {
			r := validWrite()
			r.Header.Set("Sec-Fetch-Site", "same-site")
			return r
		}},
		{"json wrong case", func() *http.Request {
			r := validWrite()
			r.Header.Set("Content-Type", "Application/JSON")
			return r
		}},
		{"forbidden method", func() *http.Request {
			r := managerBoundaryRequest(http.MethodPatch, host, "/api/v1/manager/assignments", peer, "{}")
			r.Header.Set("Origin", "http://"+host)
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set(csrfHeaderName, srv.managerLANCSRF)
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			return r
		}},
	}
	for _, tc := range rejected {
		rec := httptest.NewRecorder()
		srv.Handler().ServeHTTP(rec, tc.build())
		if rec.Code != http.StatusForbidden && rec.Code != http.StatusUnsupportedMediaType && rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s: returned %d, want 403/405/415: %s", tc.name, rec.Code, rec.Body.String())
		}
	}

	// Charset parameter is allowed by the JSON media-type check.
	req := validWrite()
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code == http.StatusForbidden || rec.Code == http.StatusUnsupportedMediaType {
		t.Fatalf("JSON with charset was rejected: %d %s", rec.Code, rec.Body.String())
	}

	if after := snapshot("/api/v1/manager/assignments"); after != beforeAssignments {
		t.Fatalf("rejected/empty writes changed assignments:\nbefore=%s\nafter=%s", beforeAssignments, after)
	}
	if after := snapshot("/api/v1/manager/history"); after != beforeHistory {
		t.Fatalf("rejected/empty writes changed assignment history:\nbefore=%s\nafter=%s", beforeHistory, after)
	}
}

func TestManagerLANHostBoundaryAcceptsImplicitDefaultPort(t *testing.T) {
	v4 := &Server{managerLANIP: net.ParseIP("192.168.1.10"), managerLANPort: "80"}
	v6 := &Server{managerLANIP: net.ParseIP("::1"), managerLANPort: "80", loopback: true}
	for _, tc := range []struct {
		srv  *Server
		host string
		want bool
	}{
		{v4, "192.168.1.10", true},
		{v4, "192.168.1.10:80", true},
		{v4, "192.168.1.11", false},
		{v4, "evil.example", false},
		{v4, "localhost", false},
		{v6, "[::1]", true},
		{v6, "localhost", true},
		{v6, "::1", false},
		{v6, "[::1", false},
		{v6, "[::2]", false},
	} {
		if got := tc.srv.managerHostAllowed(tc.host); got != tc.want {
			t.Errorf("Host %q allowed=%v, want %v", tc.host, got, tc.want)
		}
	}
}

func TestManagerLANAllowsOnlyTopLevelCrossSiteNavigation(t *testing.T) {
	srv, port := newManagerLANBoundaryServer(t)
	boundary := srv.managerInternalBoundary(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	for _, tc := range []struct {
		method, path, mode, dest string
		want                     int
	}{
		{http.MethodGet, "/manager", "navigate", "document", http.StatusTeapot},
		{http.MethodGet, "/manager", "navigate", "iframe", http.StatusForbidden},
		{http.MethodGet, "/manager", "no-cors", "script", http.StatusForbidden},
		{http.MethodPost, "/manager", "navigate", "document", http.StatusForbidden},
		{http.MethodGet, "/bundle.js", "navigate", "document", http.StatusForbidden},
		{http.MethodGet, "/api/v1/manager/assignments", "navigate", "document", http.StatusForbidden},
	} {
		req := managerBoundaryRequest(tc.method, "127.0.0.1:"+port, tc.path, "127.0.0.1:50123", "")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Sec-Fetch-Mode", tc.mode)
		req.Header.Set("Sec-Fetch-Dest", tc.dest)
		rec := httptest.NewRecorder()
		boundary.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s %s/%s returned %d, want %d", tc.method, tc.path, tc.mode, tc.dest, rec.Code, tc.want)
		}
	}
}
