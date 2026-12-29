package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidateNamedTunnelHostname(t *testing.T) {
	for _, valid := range []string{"nexus.example.com", "App-01.Sub.Example.ORG"} {
		if _, err := ValidateNamedTunnelHostname(valid); err != nil {
			t.Fatalf("expected %q valid, got %v", valid, err)
		}
	}
	for _, invalid := range []string{
		"",
		"https://nexus.example.com",
		"nexus.example.com/path",
		"nexus.example.com:8443",
		"127.0.0.1",
		"localhost",
		"foo.localhost",
		"abc.trycloudflare.com",
		"singlelabel",
		"-bad.example.com",
	} {
		if _, err := ValidateNamedTunnelHostname(invalid); err == nil {
			t.Fatalf("expected %q invalid", invalid)
		}
	}
}

func TestHandleTunnelNamedConfigSaveAndDelete(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("AI_CLI_STATE_DIR", t.TempDir())
	t.Setenv("NEXUS_TUNNEL_TOKEN", "")
	t.Setenv("NEXUS_TUNNEL_HOSTNAME", "")

	srv := &Server{}
	// Save hostname + token (token must never be echoed).
	putBody := bytes.NewBufferString(`{"hostname":"nexus.example.com","token":"eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ"}`)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/tunnel/named-config", putBody)
	srv.handleTunnelNamedConfig(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT status=%d body=%s", rec.Code, rec.Body.String())
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("eyJhI")) {
		t.Fatal("response must never echo tunnel token")
	}

	// Update hostname while keeping saved token.
	putHost := bytes.NewBufferString(`{"hostname":"remote.example.com"}`)
	rec2 := httptest.NewRecorder()
	srv.handleTunnelNamedConfig(rec2, httptest.NewRequest(http.MethodPut, "/api/v1/tunnel/named-config", putHost))
	if rec2.Code != http.StatusOK {
		t.Fatalf("PUT hostname update status=%d body=%s", rec2.Code, rec2.Body.String())
	}
	cfg, src, ok := ResolveNamedTunnelConfig()
	if !ok || src != "saved" || cfg.Hostname != "remote.example.com" {
		t.Fatalf("ResolveNamedTunnelConfig got ok=%v src=%q host=%q", ok, src, cfg.Hostname)
	}

	// Env vars override saved config.
	t.Setenv("NEXUS_TUNNEL_HOSTNAME", "env.example.com")
	t.Setenv("NEXUS_TUNNEL_TOKEN", "env-token-value-1234567890")
	cfg, src, ok = ResolveNamedTunnelConfig()
	if !ok || src != "env" || cfg.Hostname != "env.example.com" {
		t.Fatalf("env override got ok=%v src=%q host=%q", ok, src, cfg.Hostname)
	}
	t.Setenv("NEXUS_TUNNEL_HOSTNAME", "")
	t.Setenv("NEXUS_TUNNEL_TOKEN", "")

	// DELETE clears saved config.
	recDel := httptest.NewRecorder()
	srv.handleTunnelNamedConfig(recDel, httptest.NewRequest(http.MethodDelete, "/api/v1/tunnel/named-config", nil))
	if recDel.Code != http.StatusOK {
		t.Fatalf("DELETE status=%d", recDel.Code)
	}
	var out struct {
		Configured bool `json:"named_tunnel_configured"`
	}
	_ = json.NewDecoder(recDel.Body).Decode(&out)
	if out.Configured {
		t.Fatal("expected named_tunnel_configured=false after DELETE")
	}
	if _, _, ok := ResolveNamedTunnelConfig(); ok {
		t.Fatal("expected no resolved named config after DELETE")
	}
}
