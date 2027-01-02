package app

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/control/web"
)

func TestValidateAttachSessionStatusRecoversLiveStaleAndRejectsMismatch(t *testing.T) {
	reg := registry.NewRegistry(t.TempDir() + "/runtimes.json")
	session := registry.RuntimeSession{
		RuntimeID:          "rt-cli-stale",
		State:              registry.StateStale,
		PID:                os.Getpid(),
		ProviderGeneration: 45,
		HostPID:            os.Getpid(),
		HostGeneration:     67,
	}
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	status := protocol.StatusData{
		RuntimeID:          session.RuntimeID,
		PID:                session.PID,
		ProviderGeneration: session.ProviderGeneration,
		HostPID:            session.HostPID,
		HostGeneration:     session.HostGeneration,
		State:              string(registry.StateWaiting),
	}
	if err := validateAttachSessionStatus(reg, session, status); err != nil {
		t.Fatalf("recover live stale session: %v", err)
	}
	stored, ok := reg.Get(session.RuntimeID)
	if !ok || stored.State != registry.StateWaiting {
		t.Fatalf("expected WAITING after CLI handshake recovery, got %+v (found=%v)", stored, ok)
	}

	active := registry.RuntimeSession{
		RuntimeID:          "rt-cli-mismatch",
		State:              registry.StateRunning,
		PID:                os.Getpid(),
		ProviderGeneration: 45,
		HostPID:            os.Getpid(),
		HostGeneration:     67,
	}
	if err := reg.Register(active); err != nil {
		t.Fatal(err)
	}
	mismatch := status
	mismatch.RuntimeID = active.RuntimeID
	mismatch.HostGeneration = active.HostGeneration + 1
	if err := validateAttachSessionStatus(reg, active, mismatch); err == nil {
		t.Fatal("expected mismatched generation to be rejected")
	}
	stored, ok = reg.Get(active.RuntimeID)
	if !ok || stored.State != registry.StateStale {
		t.Fatalf("mismatched identity must mark matching row STALE, got %+v (found=%v)", stored, ok)
	}

	// A delayed CLI recovery must not accept the old process after another
	// path has replaced the registry row with a newer generation.
	replacedID := "rt-cli-replaced"
	stale := registry.RuntimeSession{
		RuntimeID:          replacedID,
		State:              registry.StateStale,
		PID:                os.Getpid(),
		ProviderGeneration: 45,
		HostPID:            os.Getpid(),
		HostGeneration:     67,
	}
	replacement := stale
	replacement.State = registry.StateRunning
	replacement.HostGeneration = 68
	if err := reg.Register(replacement); err != nil {
		t.Fatal(err)
	}
	oldStatus := status
	oldStatus.RuntimeID = replacedID
	oldStatus.HostGeneration = 67
	if err := validateAttachSessionStatus(reg, stale, oldStatus); err == nil {
		t.Fatal("expected concurrently replaced row to reject the old generation")
	}
	stored, ok = reg.Get(replacedID)
	if !ok || stored.State != registry.StateRunning || stored.HostGeneration != 68 {
		t.Fatalf("replaced active row must not be marked STALE by a stale attach, got %+v (found=%v)", stored, ok)
	}
}

func TestParseControlWebArgsHelpDoesNotSelectServerStartup(t *testing.T) {
	options, err := parseControlWebArgs([]string{"--help"}, "")
	if err != nil {
		t.Fatalf("parse help: %v", err)
	}
	if !options.help {
		t.Fatal("--help must be returned as a help request")
	}
	if options.port != web.DefaultPort || options.host != "127.0.0.1" {
		t.Fatalf("help must not change startup defaults: %+v", options)
	}
}

func TestParseControlWebArgsRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "unknown flag", args: []string{"--unknown"}},
		{name: "unexpected positional argument", args: []string{"unexpected"}},
		{name: "missing port value", args: []string{"--port"}},
		{name: "invalid port value", args: []string{"--port", "not-a-port"}},
		{name: "out of range port", args: []string{"--port", "65536"}},
		{name: "missing listen value", args: []string{"--listen"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := parseControlWebArgs(test.args, ""); err == nil {
				t.Fatalf("parseControlWebArgs(%q) must reject the invalid input", test.args)
			}
		})
	}
}

func TestParseControlWebArgsAcceptsSupportedFlags(t *testing.T) {
	options, err := parseControlWebArgs([]string{"-p", "0", "-l", "127.0.0.1", "--no-open", "--remote"}, "")
	if err != nil {
		t.Fatalf("parse supported flags: %v", err)
	}
	if options.port != 0 || options.host != "127.0.0.1" || !options.noOpen || !options.remote {
		t.Fatalf("parsed options = %+v", options)
	}
}

func TestParseControlWebArgsAcceptsPasswordlessInternalManagerMode(t *testing.T) {
	options, err := parseControlWebArgs([]string{
		"--listen", "127.0.0.1", "--manager-internal", "--manager-allow-cidr", "127.0.0.0/8",
	}, "")
	if err != nil {
		t.Fatalf("parse manager internal mode: %v", err)
	}
	if !options.managerInternal || !options.remote || len(options.managerAllowCIDRs) != 1 || options.managerAllowCIDRs[0] != "127.0.0.0/8" {
		t.Fatalf("parsed manager internal options = %+v", options)
	}
	if _, err := parseControlWebArgs([]string{"--manager-internal"}, ""); err == nil {
		t.Fatal("manager internal mode without an explicit private CIDR should be rejected")
	}
}

func TestParseControlWebArgsUsesValidEnvironmentPort(t *testing.T) {
	options, err := parseControlWebArgs(nil, "13042")
	if err != nil {
		t.Fatalf("parse default options: %v", err)
	}
	if options.port != 13042 {
		t.Fatalf("environment port = %d, want 13042", options.port)
	}
}

func TestRunWebHelpDoesNotStartServer(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	t.Setenv("NEXUS_WEB_PORT", "43129")
	t.Setenv("NEXUS_HUD_SPAWN", "0")

	output, err := captureStdout(func() error {
		return Run([]string{"web", "--help"})
	})
	if err != nil {
		t.Fatalf("Run web help: %v", err)
	}
	if !strings.Contains(output, "Nexus Web Workspace OS") || !strings.Contains(output, "USAGE:") {
		t.Fatalf("web help output is missing usage text: %q", output)
	}
}

func TestRunWebRejectsUnknownFlagsBeforeStartup(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	t.Setenv("NEXUS_WEB_PORT", "43129")
	t.Setenv("NEXUS_HUD_SPAWN", "0")

	err := Run([]string{"web", "--unknown"})
	if err == nil || !strings.Contains(err.Error(), "invalid web option") {
		t.Fatalf("Run web with unknown flag must reject before startup, got %v", err)
	}
}

func TestSecondLocalWebLaunchReusesBindWithoutPrintingCapability(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", dir)
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	t.Setenv("NEXUS_HUD_SPAWN", "0")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/health" {
			t.Errorf("unexpected workspace request %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"status":"ok","version":"fixture"}`)
	}))
	defer server.Close()
	store := filepath.Join(dir, "web-auth")
	if err := os.Mkdir(store, 0o700); err != nil {
		t.Fatal(err)
	}
	state := web.ListenState{URL: server.URL, Loopback: true, PID: os.Getpid(), BootstrapToken: "synthetic-never-print"}
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	listenPath := filepath.Join(store, fmt.Sprintf("listen-%d.json", os.Getpid()))
	if err := os.WriteFile(listenPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	port := strconv.Itoa(server.Listener.Addr().(*net.TCPAddr).Port)
	out, err := captureStdout(func() error { return controlWebCmd([]string{"--port", port, "--no-open"}) })
	if err != nil {
		t.Fatalf("expected second launch to reuse the occupied loopback bind: %v", err)
	}
	if !strings.Contains(out, "already running at "+server.URL) || strings.Contains(out, state.BootstrapToken) {
		t.Fatalf("unexpected reopen output: %q", out)
	}
}

func TestManagerInternalWebOpenUsesStandaloneManagerRoute(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", dir)
	t.Setenv("NEXUS_STATE_DIR", t.TempDir())
	store := filepath.Join(dir, "web-auth")
	if err := os.Mkdir(store, 0o700); err != nil {
		t.Fatal(err)
	}
	health := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/manager/access" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"access_mode":"internal-network"}`)
	}))
	defer health.Close()
	state := web.ListenState{
		URL: health.URL, BootstrapURL: health.URL + "/#nexus_bootstrap=secret",
		BootstrapToken: "secret", PID: os.Getpid(), ManagerInternal: true,
	}
	raw, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	listenPath := filepath.Join(store, fmt.Sprintf("listen-%d.json", os.Getpid()))
	if err := os.WriteFile(listenPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	out, err := captureStdout(func() error { return controlWebReopenCmd(true) })
	if err != nil {
		t.Fatalf("manager internal reopen: %v", err)
	}
	if strings.TrimSpace(out) != health.URL+"/manager" || strings.Contains(out, "secret") {
		t.Fatalf("manager internal reopen target = %q", out)
	}
}
