package browsercontrol

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNexResearchChromiumFixture(t *testing.T) {
	if os.Getenv("NEXUS_BROWSER_INTEGRATION") != "1" {
		t.Skip("set NEXUS_BROWSER_INTEGRATION=1 to check the isolated browser fixture")
	}
	if _, err := chromeExecutable(); err != nil {
		t.Skipf("no Chromium available: %v", err)
	}
	var loads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		loads.Add(1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, `<!doctype html><html><head><title>Reviewed title</title><link rel="icon" href="data:,"></head><body>
			<p>Public article</p><p>editor@example.org</p>
			<form><label>Private label</label><input value="Private input"><textarea>Private textarea</textarea></form>
			<div contenteditable="true">Private edit</div><p hidden>Private hidden</p>
			<p style="opacity:0">Private opacity</p><p aria-hidden="true">Private accessible</p>
			<a href="/forbidden">Public link</a>
			<script>document.createTreeWalker = () => { throw Error('page script') }</script>
		</body></html>`)
	}))
	t.Cleanup(server.Close)
	m := NewManager()
	t.Cleanup(m.Shutdown)
	ctx, cancel := context.WithTimeout(t.Context(), 40*time.Second)
	defer cancel()
	info, err := m.Create(ctx, "fixture", server.URL+"/guide?q=first#section")
	if err != nil {
		t.Fatal(err)
	}
	s, ok := m.Get(info.ID)
	if !ok {
		t.Fatal("missing fixture session")
	}
	onlyFixture := func(u *url.URL) bool { return u.Scheme+"://"+u.Host == server.URL }
	var page NexResearchPage
	for until := time.Now().Add(7 * time.Second); time.Now().Before(until); time.Sleep(75 * time.Millisecond) {
		page, err = s.nexResearchPage(ctx, "fixture", nil, onlyFixture, func(string) bool { return true })
		if err == nil {
			break
		}
	}
	if err != nil || page.URL != server.URL+"/guide" || page.Title != "Reviewed title" || page.Text != "" || page.DocumentID == "" {
		t.Fatalf("fixture preview: %+v %v remote=%+v", page, err, s.researchRemoteIPs)
	}
	if _, err = s.NexResearchPreview(ctx, "fixture"); !errors.Is(err, ErrNexResearchUnavailable) {
		t.Fatal("production preview allowed loopback")
	}
	if _, err = s.NexResearchRead(ctx, "fixture", page); !errors.Is(err, ErrNexResearchUnavailable) {
		t.Fatal("production read allowed loopback")
	}
	read, err := s.nexResearchPage(ctx, "fixture", &page, onlyFixture, func(string) bool { return true })
	if err != nil || read.DocumentID != page.DocumentID || read.Text != "Public article\n[REDACTED_EMAIL]\nPublic link" || read.Truncated || loads.Load() != 1 {
		t.Fatalf("unexpected fixture extraction %+v, loads=%d, err=%v", read, loads.Load(), err)
	}
}

func TestNexResearchOrigins(t *testing.T) {
	for _, raw := range []string{
		"http://docs.example.org", "https://127.0.0.1", "https://[::1]/", "https://localhost/",
		"https://console.local", "https://home.arpa", "https://docs.example.org:9000", "https://user:secret@docs.example.org/",
		"https://accounts.example.org", "https://docs.example.org/login", "https://docs.example.org/sign-in",
		"https://docs.example.org/path?access_token=private", "https://docs.example.org/#code=secret",
		"file:///secret", "chrome://version/", "data:text/plain,test", "https://docs.example.org/" + strings.Repeat("a", 2049),
	} {
		if researchURL(raw, publicResearchOrigin) != "" {
			t.Errorf("unsafe origin accepted: %.45s", raw)
		}
	}
	if got := researchURL("https://docs.example.org/page?q=sample#part", publicResearchOrigin); got != "https://docs.example.org/page" {
		t.Fatalf("unexpected display URL %q", got)
	}
}

func TestNexResearchPublicConnectedAddress(t *testing.T) {
	for _, raw := range []string{"8.8.8.8", "1.1.1.1", "2606:4700:4700::1111"} {
		if !publicResearchIP(raw) {
			t.Errorf("public address rejected: %s", raw)
		}
	}
	for _, raw := range []string{
		"127.0.0.1", "10.1.2.3", "172.16.0.1", "192.168.1.1", "169.254.1.1",
		"0.1.2.3", "100.64.0.1", "198.18.0.1", "192.0.2.1", "203.0.113.1", "224.0.0.1",
		"::1", "::", "::2", "fc00::1", "fe80::1", "::ffff:127.0.0.1", "2001:db8::1",
		"2001:20::1", "3fff::1", "5f00::1", "64:ff9b::a00:1", "",
	} {
		if publicResearchIP(raw) {
			t.Errorf("non-public address accepted: %s", raw)
		}
	}
}

func TestNexResearchRejectsUnsafeCurrentFrameResources(t *testing.T) {
	for _, tc := range []struct {
		name  string
		event map[string]any
	}{
		{
			name: "private subresource",
			event: map[string]any{
				"frameId": "main", "loaderId": "main-loader", "type": "Image",
				"response": map[string]any{"url": "https://assets.example.org/image.png", "remoteIPAddress": "10.0.0.2"},
			},
		},
		{
			name: "cached subresource",
			event: map[string]any{
				"frameId": "child", "loaderId": "child-loader", "type": "Document",
				"response": map[string]any{"url": "https://docs.example.org/embed", "remoteIPAddress": "8.8.8.8", "fromDiskCache": true},
			},
		},
		{
			name: "resource without loader",
			event: map[string]any{
				"frameId": "child", "type": "Fetch",
				"response": map[string]any{"url": "https://api.example.org/data", "remoteIPAddress": "192.168.1.1"},
			},
		},
		{
			name: "worker response without frame or loader",
			event: map[string]any{
				"type":     "Fetch",
				"response": map[string]any{"url": "https://api.example.org/data", "remoteIPAddress": "10.0.0.2"},
			},
		},
		{
			name: "removed private iframe",
			event: map[string]any{
				"frameId": "removed", "loaderId": "removed-loader", "type": "Document",
				"response": map[string]any{"url": "https://private.example.org/embed", "remoteIPAddress": "192.168.1.2"},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := &Session{}
			payload, err := json.Marshal(tc.event)
			if err != nil {
				t.Fatal(err)
			}
			s.recordResearchResponse(payload)
			if s.researchResponsesArePublic(publicResearchIP) {
				t.Fatal("unsafe response from a current page frame was accepted")
			}
		})
	}

	for _, event := range []string{
		"Network.webSocketCreated", "Network.webTransportCreated",
		"Network.directTCPSocketCreated", "Network.directUDPSocketCreated",
	} {
		s := &Session{}
		if !isResearchUnverifiableNetworkEvent(event) {
			t.Errorf("unverified transport is not classified: %s", event)
			continue
		}
		s.markResearchUnverifiableResponse()
		if s.researchResponsesArePublic(publicResearchIP) {
			t.Errorf("unverified transport did not block page reads: %s", event)
		}
	}

	s := &Session{
		researchMainFrameID:  "main",
		researchMainLoaderID: "old-loader",
		researchUnsafe:       researchUnsafeResponse{remote: "127.0.0.1"},
	}
	publicNavigation, err := json.Marshal(map[string]any{
		"frameId": "main", "loaderId": "new-loader", "type": "Document",
		"response": map[string]any{"url": "https://docs.example.org/guide", "remoteIPAddress": "8.8.8.8"},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.recordResearchResponse(publicNavigation)
	if !s.researchResponsesArePublic(publicResearchIP) {
		t.Fatal("a verified top-level navigation did not clear the prior page marker")
	}
	privateNavigation, err := json.Marshal(map[string]any{
		"frameId": "main", "loaderId": "next-loader", "type": "Document",
		"response": map[string]any{"url": "https://docs.example.org/guide", "remoteIPAddress": "10.0.0.2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.recordResearchResponse(privateNavigation)
	if s.researchResponsesArePublic(publicResearchIP) {
		t.Fatal("a private top-level navigation was accepted after marker reset")
	}
}

func researchFixture(t *testing.T, loader, raw, title string, changeDuringRead bool) (*Session, *atomic.Int32) {
	return researchFixtureWithIP(t, loader, raw, title, changeDuringRead, "8.8.8.8")
}

func researchFixtureWithIP(t *testing.T, loader, raw, title string, changeDuringRead bool, remoteIP string) (*Session, *atomic.Int32) {
	t.Helper()
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upgrade websocket.Upgrader
		conn, err := upgrade.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade: %v", err)
			return
		}
		defer func() { _ = conn.Close() }()
		for {
			var request struct {
				ID     int
				Method string
				Params struct {
					Expression string
					ContextID  int
				}
			}
			if conn.ReadJSON(&request) != nil {
				return
			}
			var result any
			switch request.Method {
			case "Page.getFrameTree":
				frame := researchFrame{ID: "main", Loader: loader, URL: raw, Mime: "text/html"}
				if changeDuringRead && reads.Load() > 0 {
					frame.Loader = "replaced"
				}
				result = map[string]any{"frameTree": map[string]any{"frame": frame}}
			case "Page.createIsolatedWorld":
				result = map[string]int{"executionContextId": 123}
			case "Runtime.evaluate":
				if request.Params.ContextID != 123 {
					t.Error("did not use an isolated execution context")
				}
				view := researchView{URL: raw, Title: title}
				if strings.HasPrefix(request.Params.Expression, researchText+"(") {
					reads.Add(1)
					view.Text = "Visible foo@example.org https://docs.example.org/path?token=secret"
					view.Truncated = true
				} else if request.Params.Expression != researchMetadata {
					t.Error("unexpected evaluation")
				}
				result = map[string]any{"result": map[string]any{"value": view}}
			default:
				t.Errorf("unexpected command %q", request.Method)
				return
			}
			if request.Method == "Page.getFrameTree" {
				if err := conn.WriteJSON(map[string]any{
					"method": "Network.responseReceived",
					"params": map[string]any{
						"frameId": "main", "loaderId": loader, "type": "Document",
						"response": map[string]any{"url": raw, "remoteIPAddress": remoteIP},
					},
				}); err != nil {
					return
				}
			}
			if conn.WriteJSON(map[string]any{"id": request.ID, "result": result}) != nil {
				return
			}
		}
	}))
	t.Cleanup(server.Close)
	s := &Session{info: Info{ID: "session", ProjectID: "project", URL: "https://stale.example.org/", Title: "old"}, wsURL: "ws" + strings.TrimPrefix(server.URL, "http")}
	t.Cleanup(func() {
		if s.cdpConn != nil {
			_ = s.cdpConn.Close()
		}
	})
	return s, &reads
}

func TestNexResearchBindsConsentToPublicConnectedAddress(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "10.0.0.4", "169.254.10.20", "fd00::1"} {
		t.Run(address, func(t *testing.T) {
			s, reads := researchFixtureWithIP(t, "loader", "https://docs.example.org/guide", "Reviewed", false, address)
			if _, err := s.NexResearchPreview(t.Context(), "project"); !errors.Is(err, ErrNexResearchUnavailable) || reads.Load() != 0 {
				t.Fatalf("preview accepted private connection %s: reads=%d err=%v", address, reads.Load(), err)
			}
		})
	}
}

func TestNexResearchLiveDocument(t *testing.T) {
	const raw = "https://docs.example.org/guide?q=first"
	s, reads := researchFixture(t, "loader", raw, "Reviewed", false)
	page, err := s.NexResearchPreview(t.Context(), "project")
	if err != nil || page.DocumentID == "" || page.Title != "Reviewed" || page.URL != "https://docs.example.org/guide" || page.Text != "" || reads.Load() != 0 {
		t.Fatalf("preview: %+v %v", page, err)
	}
	for _, altered := range []NexResearchPage{
		{}, {URL: page.URL, Title: page.Title, DocumentID: "other"}, {URL: page.URL, Title: "other", DocumentID: page.DocumentID},
		{URL: "https://example.org", Title: page.Title, DocumentID: page.DocumentID},
	} {
		if got, err := s.NexResearchRead(t.Context(), "project", altered); !errors.Is(err, ErrNexResearchChanged) || got != (NexResearchPage{}) || reads.Load() != 0 {
			t.Fatalf("accepted modified review: %+v %v", got, err)
		}
	}
	got, err := s.NexResearchRead(t.Context(), "project", page)
	if err != nil || got.Text != "Visible [REDACTED_EMAIL] [link]" || !got.Truncated || got.DocumentID != page.DocumentID || reads.Load() != 1 || s.info.Title != "old" {
		t.Fatalf("read: %+v %v", got, err)
	}
	data, err := json.Marshal(got)
	if err != nil || strings.Contains(string(data), page.DocumentID) || strings.Contains(string(data), "first") {
		t.Fatalf("unsafe output: %s %v", data, err)
	}
	for _, tc := range []struct {
		name, loader, url, title string
		during                   bool
	}{
		{"reload", "new", raw, "Reviewed", false},
		{"query", "loader", raw + "2", "Reviewed", false},
		{"title", "loader", raw, "different", false},
		{"another session", "loader", raw, "Reviewed", false},
		{"navigation during extraction", "loader", raw, "Reviewed", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			next, count := researchFixture(t, tc.loader, tc.url, tc.title, tc.during)
			if tc.name == "another session" {
				next.info.ID = "new"
			}
			got, err := next.NexResearchRead(t.Context(), "project", page)
			if !errors.Is(err, ErrNexResearchChanged) || got != (NexResearchPage{}) || (count.Load() > 0) != tc.during {
				t.Fatalf("stale read: %+v %v (reads=%d)", got, err, count.Load())
			}
		})
	}
}

func TestNexResearchGuards(t *testing.T) {
	for name, alter := range map[string]func(*Session){
		"project":        func(s *Session) { s.info.ProjectID = "another" },
		"runtime":        func(s *Session) { s.info.OwnerRuntimeID = "owner" },
		"preview":        func(s *Session) { s.previewOrigin = "http://127.0.0.1" },
		"closed":         func(s *Session) { s.closed = true },
		"agent":          func(s *Session) { s.controller = "agent:other" },
		"human":          func(s *Session) { s.controller = "human:other" },
		"handoff":        func(s *Session) { s.handoff.Status = "requested" },
		"handoff active": func(s *Session) { s.handoff.Status = "human_active" },
	} {
		t.Run(name, func(t *testing.T) {
			s, _ := researchFixture(t, "loader", "https://docs.example.org/guide", "Reviewed", false)
			s.controllerUntil = time.Now().Add(time.Minute)
			alter(s)
			if _, err := s.NexResearchPreview(t.Context(), "project"); !errors.Is(err, ErrNexResearchUnavailable) || s.cdpNextID != 0 {
				t.Fatalf("preview bypassed guard: %v", err)
			}
			if _, err := s.NexResearchRead(t.Context(), "project", NexResearchPage{}); !errors.Is(err, ErrNexResearchUnavailable) || s.cdpNextID != 0 {
				t.Fatalf("read bypassed guard: %v", err)
			}
		})
	}
}
