package nexus

import (
	"context"
	"errors"
	"testing"
)

func TestNormalizeMaestroVersion(t *testing.T) {
	for in, want := range map[string]string{
		"1.2.1":                         "1.2.1",
		"v1.2.1\n":                      "1.2.1",
		"orquestrador-maestro 1.2.1\nx": "1.2.1",
		"1.3.0-beta.2":                  "1.3.0-beta.2",
		"bridge-v1":                     "",
		"vbridge-v1":                    "",
		"":                              "",
		"Usage: maestro [command]":      "",
	} {
		if got := NormalizeMaestroVersion(in); got != want {
			t.Errorf("NormalizeMaestroVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestResolveInstalledVersionPrefersBridgeServerInfo(t *testing.T) {
	prev := maestroVersionProbe
	t.Cleanup(func() { maestroVersionProbe = prev })
	probed := false
	maestroVersionProbe = func(context.Context, string) (string, error) {
		probed = true
		return "9.9.9", nil
	}
	c := &MaestroClient{maestroBin: "maestro"}
	if got := c.resolveInstalledVersion("1.4.0"); got != "1.4.0" || probed {
		t.Fatalf("got %q (probed=%v), want bridge serverInfo.version without probing", got, probed)
	}
}

func TestResolveInstalledVersionFallsBackToVersionFlag(t *testing.T) {
	prev := maestroVersionProbe
	t.Cleanup(func() { maestroVersionProbe = prev })
	maestroVersionProbe = func(_ context.Context, bin string) (string, error) {
		if bin != "maestro" {
			t.Fatalf("probed %q", bin)
		}
		return "1.2.1\n", nil
	}
	c := &MaestroClient{maestroBin: "maestro"}
	// Bridge v1 sends serverInfo without a version.
	if got := c.resolveInstalledVersion(""); got != "1.2.1" {
		t.Fatalf("got %q, want 1.2.1 from --version", got)
	}

	maestroVersionProbe = func(context.Context, string) (string, error) { return "", errors.New("exit 1") }
	if got := c.resolveInstalledVersion(""); got != "" {
		t.Fatalf("got %q, want empty when --version fails", got)
	}
	if got := (&MaestroClient{}).resolveInstalledVersion(""); got != "" {
		t.Fatalf("got %q, want empty without a Maestro binary", got)
	}
}

func TestInstalledVersionUsesHandshakeBeforeProbing(t *testing.T) {
	prev := maestroVersionProbe
	t.Cleanup(func() { maestroVersionProbe = prev })
	probed := false
	maestroVersionProbe = func(context.Context, string) (string, error) {
		probed = true
		return "1.2.1", nil
	}
	c := &MaestroClient{maestroBin: "maestro"}
	c.status.Capabilities = &MaestroCapability{Version: "bridge-v1", InstalledVersion: "1.4.0"}
	if got := c.InstalledVersion(); got != "1.4.0" || probed {
		t.Fatalf("got %q (probed=%v), want handshake version without probing", got, probed)
	}
	c.status.Capabilities.InstalledVersion = ""
	if got := c.InstalledVersion(); got != "1.2.1" || !probed {
		t.Fatalf("got %q (probed=%v), want --version fallback", got, probed)
	}
}
