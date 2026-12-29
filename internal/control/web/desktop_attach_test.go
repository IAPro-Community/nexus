package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoopbackBackendPreservesNexWebViewBodyWithoutLength(t *testing.T) {
	const message = "Resumo dos agentes ativos"
	core := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body nexAssistantChatRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Message != message {
			t.Errorf("forwarded Nex message = %q, decode error = %v", body.Message, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer core.Close()
	handler, err := NewLoopbackBackendHandler(core.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nex/assistant",
		strings.NewReader(`{"message":"Resumo dos agentes ativos","persist":true}`))
	req.ContentLength = 0 // WebKit stream without a Content-Length header.
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("proxy status = %d", rec.Code)
	}
}

func TestAttachLoopbackSessionReusesWebSession(t *testing.T) {
	srv := newStartedTestServer(t)

	sess, err := AttachLoopbackSession(ListenState{
		URL:            srv.URL(),
		BootstrapToken: srv.bootstrap,
		Loopback:       true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if sess.ID == "" || sess.CSRFToken == "" {
		t.Fatalf("expected authenticated desktop session, got %+v", sess)
	}
}

func TestAttachLoopbackSessionRejectsDifferentBootstrapOrigin(t *testing.T) {
	sess, err := AttachLoopbackSession(ListenState{
		URL:            "http://127.0.0.1:13000",
		BootstrapToken: "local",
		Loopback:       true,
	})
	if err == nil || sess != nil {
		t.Fatal("expected bootstrap origin mismatch to be rejected")
	}
}

func TestLoopbackBackendProxyRewritesWailsOrigin(t *testing.T) {
	srv := newStartedTestServer(t)
	sess, err := AttachLoopbackSession(ListenState{
		URL:            srv.URL(),
		BootstrapToken: srv.bootstrap,
		Loopback:       true,
	})
	if err != nil {
		t.Fatal(err)
	}

	proxy, err := NewLoopbackBackendProxy(srv.URL())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/session", nil)
	req.Header.Set("Origin", "wails://wails")
	req.Header.Set("Authorization", "Bearer "+sess.ID)
	resp := httptest.NewRecorder()
	proxy.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected proxied session 200, got %d: %s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Authenticated bool `json:"authenticated"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Authenticated {
		t.Fatal("expected proxied request to remain authenticated")
	}
}

func TestLoopbackBackendHandlerServesLocalSPAForNavigation(t *testing.T) {
	srv := newStartedTestServer(t)
	handler, err := NewLoopbackBackendHandler(srv.URL(), fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html>desktop-shell</html>")},
	})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/p/project-1/terminals", nil)
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected local SPA fallback 200, got %d", resp.Code)
	}
	if got := resp.Body.String(); got != "<html>desktop-shell</html>" {
		t.Fatalf("expected local index document, got %q", got)
	}
}

func TestLoopbackBackendHandlerServesStaticAssetsAndFallbackToSPA(t *testing.T) {
	srv := newStartedTestServer(t)
	handler, err := NewLoopbackBackendHandler(srv.URL(), fstest.MapFS{
		"index.html":             &fstest.MapFile{Data: []byte("<html>desktop-shell</html>")},
		"bundle.js":              &fstest.MapFile{Data: []byte("console.log('nexus bundle');")},
		"bundle.css":             &fstest.MapFile{Data: []byte("body { background: #000; }")},
		"chunks/chunk-ABC123.js": &fstest.MapFile{Data: []byte("export const y = 2;")},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. Static asset: bundle.js must NOT return index.html
	reqJs := httptest.NewRequest(http.MethodGet, "/bundle.js", nil)
	respJs := httptest.NewRecorder()
	handler.ServeHTTP(respJs, reqJs)
	if respJs.Code != http.StatusOK {
		t.Fatalf("expected bundle.js 200, got %d", respJs.Code)
	}
	if got := respJs.Body.String(); got != "console.log('nexus bundle');" {
		t.Fatalf("expected bundle.js content, got %q", got)
	}
	if cc := respJs.Header().Get("Cache-Control"); cc != "no-cache, no-store, must-revalidate" {
		t.Fatalf("expected uncached bundle.js, got %q", cc)
	}

	reqChunk := httptest.NewRequest(http.MethodGet, "/chunks/chunk-ABC123.js", nil)
	respChunk := httptest.NewRecorder()
	handler.ServeHTTP(respChunk, reqChunk)
	if respChunk.Code != http.StatusOK || respChunk.Header().Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("expected immutable chunk cache header, got status=%d cc=%q", respChunk.Code, respChunk.Header().Get("Cache-Control"))
	}

	missingChunk := httptest.NewRecorder()
	handler.ServeHTTP(missingChunk, httptest.NewRequest(http.MethodGet, "/assets/BrowserSurface-old.js", nil))
	if missingChunk.Code != http.StatusNotFound {
		t.Fatalf("expected missing chunk 404, got %d: %s", missingChunk.Code, missingChunk.Body.String())
	}

	// 2. Static asset: bundle.css must NOT return index.html
	reqCss := httptest.NewRequest(http.MethodGet, "/bundle.css", nil)
	respCss := httptest.NewRecorder()
	handler.ServeHTTP(respCss, reqCss)
	if respCss.Code != http.StatusOK {
		t.Fatalf("expected bundle.css 200, got %d", respCss.Code)
	}
	if got := respCss.Body.String(); got != "body { background: #000; }" {
		t.Fatalf("expected bundle.css content, got %q", got)
	}

	// 3. SPA route: /projects must return index.html
	reqSpa := httptest.NewRequest(http.MethodGet, "/projects", nil)
	respSpa := httptest.NewRecorder()
	handler.ServeHTTP(respSpa, reqSpa)
	if respSpa.Code != http.StatusOK {
		t.Fatalf("expected /projects SPA fallback 200, got %d", respSpa.Code)
	}
	if got := respSpa.Body.String(); got != "<html>desktop-shell</html>" {
		t.Fatalf("expected index.html for SPA route, got %q", got)
	}
}
