package web

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestRuntimeAttachmentUpload(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("HOME", dataDir)

	client, srv, csrf := csrfClient(t)
	base := srv.URL()
	session := registry.RuntimeSession{
		RuntimeID:  "rt-attach-1",
		ProviderID: "codex",
		State:      registry.StateRunning,
	}
	if err := srv.api.reg.Register(session); err != nil {
		t.Fatal(err)
	}
	uploadURL := base + "/api/v1/runtimes/" + session.RuntimeID + "/attachments"

	t.Run("accepts PNG image and writes file under runtime directory", func(t *testing.T) {
		pngBytes := encodeTestPNG(t, 6, 6)
		resp := uploadAttachment(t, client, uploadURL, csrf, "../../screen.png", "application/octet-stream", pngBytes)
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("status=%d body=%s", resp.StatusCode, raw)
		}
		var view RuntimeAttachmentView
		if err := json.Unmarshal(raw, &view); err != nil {
			t.Fatal(err)
		}
		if view.Kind != "image" || view.MimeType != "image/png" || filepath.Ext(view.Path) != ".png" {
			t.Fatalf("unexpected view: %+v", view)
		}
		if !strings.Contains(view.Path, filepath.Join("terminal-attachments", session.RuntimeID)) {
			t.Fatalf("unexpected storage path: %s", view.Path)
		}
		info, err := os.Stat(view.Path)
		if err != nil || info.Size() != view.Size {
			t.Fatalf("saved file mismatch: err=%v info=%v view=%+v", err, info, view)
		}
	})

	t.Run("accepts UTF-8 log and markdown files", func(t *testing.T) {
		content := []byte("panic: boom\nline 2\n")
		resp := uploadAttachment(t, client, uploadURL, csrf, "crash.log", "text/plain", content)
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("status=%d body=%s", resp.StatusCode, raw)
		}
		var view RuntimeAttachmentView
		if err := json.Unmarshal(raw, &view); err != nil {
			t.Fatal(err)
		}
		if view.Kind != "text" || filepath.Ext(view.Path) != ".log" {
			t.Fatalf("unexpected view: %+v", view)
		}
	})

	t.Run("rejects NUL binary disguised as txt", func(t *testing.T) {
		resp := uploadAttachment(t, client, uploadURL, csrf, "evil.txt", "text/plain", []byte("abc\x00def"))
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", resp.StatusCode, raw)
		}
	})

	t.Run("rejects unknown runtime and path traversal", func(t *testing.T) {
		for _, target := range []string{
			base + "/api/v1/runtimes/does-not-exist/attachments",
			base + "/api/v1/runtimes/..%2Fevil/attachments",
		} {
			resp := uploadAttachment(t, client, target, csrf, "note.md", "text/markdown", []byte("hi"))
			raw, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			if resp.StatusCode != http.StatusNotFound && resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("url=%s expected 404/400, got %d: %s", target, resp.StatusCode, raw)
			}
		}
	})

	t.Run("rejects viewer session with 403", func(t *testing.T) {
		parsed, err := url.Parse(base)
		if err != nil {
			t.Fatal(err)
		}
		srv.auth.SetTunnelActive(true)
		t.Cleanup(func() { srv.auth.SetTunnelActive(false) })
		_, code, err := srv.auth.IssueTunnelInvitationWithRole(parsed.Host, RoleViewer)
		if err != nil {
			t.Fatal(err)
		}
		viewerSess, ok := srv.auth.ExchangeAccessCode(code, parsed.Host)
		if !ok || viewerSess == nil {
			t.Fatal("failed to exchange viewer access code")
		}
		viewerClient := &http.Client{}
		req, _ := http.NewRequest(http.MethodPost, uploadURL, strings.NewReader(""))
		req.Header.Set("Cookie", sessionCookieName+"="+viewerSess.ID)
		req.Header.Set("Origin", base)
		req.Header.Set(csrfHeaderName, viewerSess.CSRFToken)
		resp, err := viewerClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for viewer, got %d", resp.StatusCode)
		}
	})

	t.Run("rejects malformed multipart, disallowed extension, invalid UTF-8, and oversized text", func(t *testing.T) {
		req, _ := http.NewRequest(http.MethodPost, uploadURL, strings.NewReader("not-multipart"))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", csrf)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("malformed multipart expected 400, got %d", resp.StatusCode)
		}

		for _, tc := range []struct {
			name string
			body []byte
			want int
		}{
			{"script.exe", []byte("plain"), http.StatusBadRequest},
			{"bad.txt", []byte{0xff, 0xfe, 0x61}, http.StatusBadRequest},
			{"huge.log", []byte(strings.Repeat("a", runtimeAttachmentMaxTextBytes+1)), http.StatusRequestEntityTooLarge},
		} {
			r := uploadAttachment(t, client, uploadURL, csrf, tc.name, "application/octet-stream", tc.body)
			r.Body.Close()
			if r.StatusCode != tc.want {
				t.Fatalf("%s expected %d, got %d", tc.name, tc.want, r.StatusCode)
			}
		}
	})

	t.Run("rejects manager role with 403", func(t *testing.T) {
		parsed, err := url.Parse(base)
		if err != nil {
			t.Fatal(err)
		}
		srv.auth.SetTunnelActive(true)
		t.Cleanup(func() { srv.auth.SetTunnelActive(false) })
		_, code, err := srv.auth.IssueTunnelInvitationWithRole(parsed.Host, RoleManager)
		if err != nil {
			t.Fatal(err)
		}
		mgrSess, ok := srv.auth.ExchangeAccessCode(code, parsed.Host)
		if !ok || mgrSess == nil {
			t.Fatal("failed to exchange manager access code")
		}
		mgrClient := &http.Client{}
		req, _ := http.NewRequest(http.MethodPost, uploadURL, strings.NewReader(""))
		req.Header.Set("Cookie", sessionCookieName+"="+mgrSess.ID)
		req.Header.Set("Origin", base)
		req.Header.Set(csrfHeaderName, mgrSess.CSRFToken)
		resp, err := mgrClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for manager, got %d", resp.StatusCode)
		}
	})

	t.Run("enforces per-runtime file count quota with 429", func(t *testing.T) {
		quotaRT := registry.RuntimeSession{
			RuntimeID:  "rt-attach-quota",
			ProviderID: "codex",
			State:      registry.StateRunning,
		}
		if err := srv.api.reg.Register(quotaRT); err != nil {
			t.Fatal(err)
		}
		quotaURL := base + "/api/v1/runtimes/" + quotaRT.RuntimeID + "/attachments"
		for i := 0; i < runtimeAttachmentMaxPerRuntime; i++ {
			r := uploadAttachment(t, client, quotaURL, csrf, "note.txt", "text/plain", []byte("ok"))
			r.Body.Close()
			if r.StatusCode != http.StatusCreated {
				t.Fatalf("upload %d expected 201, got %d", i, r.StatusCode)
			}
		}
		r := uploadAttachment(t, client, quotaURL, csrf, "overflow.txt", "text/plain", []byte("no"))
		r.Body.Close()
		if r.StatusCode != http.StatusTooManyRequests {
			t.Fatalf("overflow upload expected 429, got %d", r.StatusCode)
		}
	})
}
