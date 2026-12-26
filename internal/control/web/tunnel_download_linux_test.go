package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestTunnelStartReportsCloudflaredInstalledDuringStartup(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("NEXUS_TUNNEL_TOKEN", "")
	t.Setenv("NEXUS_CLOUDFLARED_ALLOW_PATH", "1")
	t.Setenv("PATH", dataDir)

	srv := &Server{tunnel: &tunnelManager{}}
	original := startQuickTunnel
	t.Cleanup(func() { startQuickTunnel = original })
	startQuickTunnel = func(context.Context, int) (*Tunnel, error) {
		pending := httptest.NewRecorder()
		srv.handleTunnelStatus(pending, httptest.NewRequest(http.MethodGet, "/api/v1/tunnel/status", nil))
		var status TunnelStatusResponse
		if err := json.Unmarshal(pending.Body.Bytes(), &status); err != nil {
			t.Fatal(err)
		}
		if !status.Starting || status.Active || status.CloudflaredInstalled {
			t.Fatalf("unexpected status before binary is available: %+v", status)
		}
		path := filepath.Join(dataDir, cloudflaredBinaryName())
		if err := os.WriteFile(path, []byte("#!/bin/sh\necho cloudflared fixture\n"), 0700); err != nil {
			t.Fatal(err)
		}
		return nil, errors.New("fixture launch failed after installation")
	}

	rec := httptest.NewRecorder()
	srv.handleTunnelStart(rec, httptest.NewRequest(http.MethodPost, "/api/v1/tunnel/start", nil))
	var status TunnelStatusResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &status); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusBadGateway || status.Starting || status.Active ||
		!status.CloudflaredInstalled || status.CloudflaredVersion != "cloudflared fixture" {
		t.Fatalf("code=%d, unexpected status after installation: %+v", rec.Code, status)
	}
}
