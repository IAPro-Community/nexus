package doctor

import (
	"os"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestBuildTerminalReportDescribesRecoveryContract(t *testing.T) {
	t.Setenv("CODEX_TUI_DISABLE_KEYBOARD_ENHANCEMENT", "1")
	t.Setenv("NEXUS_RUNTIME_ID", "rt-current")

	report := BuildTerminalReport(-1, []registry.RuntimeSession{
		{RuntimeID: "rt-current", State: registry.StateStale, HostPID: 99999999},
		{RuntimeID: "rt-stopped", State: registry.StateStopped},
	})

	if report.Schema != "nexus.doctor.terminal/v1" || report.AttachedRuntimeID != "rt-current" {
		t.Fatalf("unexpected report identity: %#v", report)
	}
	if report.CodexKeyboardEnhancement != "1" {
		t.Fatalf("expected enhancement guard to be visible, got %q", report.CodexKeyboardEnhancement)
	}
	for _, mode := range []string{"application_cursor", "kitty_csi_u", "modify_other_keys", "focus_reporting", "bracketed_paste"} {
		if report.KeyboardModes[mode] == "" {
			t.Fatalf("missing keyboard mode %q", mode)
		}
	}
	if len(report.Runtimes) != 1 || report.Runtimes[0].RuntimeID != "rt-current" {
		t.Fatalf("stale runtime should remain diagnosable, got %#v", report.Runtimes)
	}
	item := report.Runtimes[0]
	if item.Attachable || item.RecoveryAction == "" || item.ProcessStatus != "host-not-live" || item.BinaryStatus != "missing" {
		t.Fatalf("dead runtime must have an actionable recovery and truthful provenance: %#v", item)
	}
}

func TestBuildTerminalReportReportsLiveProcessNotBinaryGate(t *testing.T) {
	fingerprint := "deadbeefcafebabefeedface1234567890"
	live := registry.RuntimeSession{
		RuntimeID:             "rt-live",
		State:                 registry.StateRunning,
		PID:                   os.Getpid(),
		HostPID:               os.Getpid(),
		HostBinaryPath:        "/missing/old-nexus",
		HostBinaryFingerprint: fingerprint,
	}
	recoverable := live
	recoverable.RuntimeID = "rt-stale-live"
	recoverable.State = registry.StateStale
	deadProvider := live
	deadProvider.RuntimeID = "rt-dead-provider"
	deadProvider.PID = 99999999

	report := BuildTerminalReport(-1, []registry.RuntimeSession{live, recoverable, deadProvider})
	if len(report.Runtimes) != 3 {
		t.Fatalf("expected three diagnosable runtimes, got %#v", report.Runtimes)
	}

	gotLive := report.Runtimes[0]
	if !gotLive.Attachable || gotLive.ProcessStatus != "live" || gotLive.BinaryStatus != "recorded" ||
		gotLive.BinaryGeneration != fingerprint[:12] || strings.Contains(gotLive.RecoveryAction, "recreate") {
		t.Fatalf("live runtime with stale fingerprint must remain attachable: %#v", gotLive)
	}
	gotRecoverable := report.Runtimes[1]
	if !gotRecoverable.Attachable || gotRecoverable.ProcessStatus != "recoverable-stale" ||
		!strings.Contains(gotRecoverable.RecoveryAction, "recovers") {
		t.Fatalf("live STALE runtime should be recoverable by attach: %#v", gotRecoverable)
	}
	gotDeadProvider := report.Runtimes[2]
	if gotDeadProvider.Attachable || gotDeadProvider.ProcessStatus != "provider-not-live" {
		t.Fatalf("dead provider must not be attachable: %#v", gotDeadProvider)
	}
}

func TestRecoverTerminalIsSafeWithoutTTY(t *testing.T) {
	if err := RecoverTerminal(os.Stdout); err != nil {
		t.Fatalf("non-TTY recovery should be a no-op: %v", err)
	}
}

func TestBuildTerminalReportExposesRuntimeHealthSignals(t *testing.T) {
	report := BuildTerminalReport(-1, []registry.RuntimeSession{
		{
			RuntimeID:    "rt-health",
			State:        registry.StateRunning,
			ProviderID:   "codex",
			ControlLevel: registry.ControlLevelTerminal,
			LastFault:    registry.StartupFaultConPTYStartFailed,
		},
	})
	if len(report.Runtimes) != 1 {
		t.Fatalf("expected one diagnosable runtime, got %#v", report.Runtimes)
	}
	health := report.Runtimes[0].Health
	if health.RuntimeID != "rt-health" {
		t.Fatalf("unexpected health runtime id: %#v", health)
	}
	if health.PTY.Status != registry.HealthError {
		t.Fatalf("pty status = %s, want ERROR", health.PTY.Status)
	}
	if health.PID.Status != registry.HealthError {
		t.Fatalf("pid status = %s, want ERROR", health.PID.Status)
	}
	if health.Lease.Status != registry.HealthUnknown {
		t.Fatalf("lease status = %s, want UNKNOWN", health.Lease.Status)
	}
	for name, detail := range map[string]string{
		"lease":               health.Lease.Detail,
		"pty":                 health.PTY.Detail,
		"heartbeat":           health.Heartbeat.Detail,
		"pid":                 health.PID.Detail,
		"provider_capability": health.ProviderCapability.Detail,
	} {
		if strings.Contains(strings.ToLower(detail), "recovered") {
			t.Fatalf("%s detail claims recovery: %q", name, detail)
		}
	}
}
