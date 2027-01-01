package web

import (
	"os"
	"testing"
)

func TestTunnelTokenLeavesTheEnvironmentThatAgentsInherit(t *testing.T) {
	t.Setenv(tunnelTokenEnv, "env-token-value-1234567890")
	t.Setenv(tunnelHostnameEnv, "nexus.example.com")
	t.Cleanup(func() { heldTunnelToken.Store(nil) })
	HoldTunnelToken()
	if value, found := os.LookupEnv(tunnelTokenEnv); found {
		t.Fatalf("the token is still inherited: %d characters", len(value))
	}
	HoldTunnelToken()
	if cfg, ok := NamedTunnelConfigFromEnv(); !ok || cfg.Token != "env-token-value-1234567890" {
		t.Fatal("the server lost the token it must hand to cloudflared")
	}
}
