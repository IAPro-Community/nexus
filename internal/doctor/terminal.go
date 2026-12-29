package doctor

import (
	"os"
	stdruntime "runtime"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	controlterminal "github.com/IAPro-Community/nexus/internal/control/terminal"
	nexusruntime "github.com/IAPro-Community/nexus/internal/runtime"
	"golang.org/x/term"
)

type TerminalRuntimeReport struct {
	RuntimeID        string `json:"runtime_id"`
	State            string `json:"state"`
	HostPID          int    `json:"host_pid,omitempty"`
	HostGeneration   int64  `json:"host_generation,omitempty"`
	HostLive         bool   `json:"host_live"`
	BinaryGeneration string `json:"binary_generation,omitempty"`
	// BinaryStatus reports only whether fingerprint provenance was recorded.
	// It is never a compatibility gate; ProcessStatus and the live IPC
	// handshake decide attachability.
	BinaryStatus   string                 `json:"binary_status"`
	ProcessStatus  string                 `json:"process_status"`
	Attachable     bool                   `json:"attachable"`
	RecoveryAction string                 `json:"recovery_action"`
	Health         registry.RuntimeHealth `json:"health"`
}

type TerminalReport struct {
	Schema                   string                  `json:"schema"`
	Platform                 string                  `json:"platform"`
	IsTTY                    bool                    `json:"is_tty"`
	TermiosStateReadable     bool                    `json:"termios_state_readable"`
	KeyboardModes            map[string]string       `json:"keyboard_modes"`
	CodexKeyboardEnhancement string                  `json:"codex_tui_disable_keyboard_enhancement"`
	AttachedRuntimeID        string                  `json:"attached_runtime_id,omitempty"`
	Runtimes                 []TerminalRuntimeReport `json:"runtimes"`
	RecoveryAction           string                  `json:"recovery_action"`
}

// BuildTerminalReport reports the state Nexus can verify without claiming
// that private terminal modes are queryable. The effective private-mode state
// is the idempotent reset emitted on entry/recovery; termios readability is
// reported separately so users can distinguish an unverified TTY from a safe
// one.
func BuildTerminalReport(fd int, sessions []registry.RuntimeSession) TerminalReport {
	isTTY := term.IsTerminal(fd)
	termiosReadable := false
	if isTTY {
		_, err := term.GetState(fd)
		termiosReadable = err == nil
	}
	value := os.Getenv(nexusruntime.EnvCodexDisableKeyboardEnhancement)
	if value == "" {
		value = "unset (Nexus injects 1 for Codex runtimes)"
	}

	report := TerminalReport{
		Schema:                   "nexus.doctor.terminal/v1",
		Platform:                 stdruntime.GOOS + "/" + stdruntime.GOARCH,
		IsTTY:                    isTTY,
		TermiosStateReadable:     termiosReadable,
		CodexKeyboardEnhancement: value,
		AttachedRuntimeID:        strings.TrimSpace(os.Getenv("NEXUS_RUNTIME_ID")),
		KeyboardModes: map[string]string{
			"application_cursor": "disabled by Nexus reset",
			"kitty_csi_u":        "disabled by Nexus reset",
			"modify_other_keys":  "disabled by Nexus reset",
			"focus_reporting":    "disabled by Nexus reset",
			"bracketed_paste":    "disabled by Nexus reset",
		},
		RecoveryAction: "nexus doctor terminal --recover (or reattach; recovery is safe to repeat)",
		Runtimes:       make([]TerminalRuntimeReport, 0, len(sessions)),
	}
	for _, session := range sessions {
		if !session.IsActive() && session.State != registry.StateStale {
			continue
		}
		hostLive := session.HostLive()
		providerLive := session.Transport == "mock" || session.ProviderLive()
		item := TerminalRuntimeReport{
			RuntimeID:      session.RuntimeID,
			State:          string(session.State),
			HostPID:        session.HostPID,
			HostGeneration: session.HostGeneration,
			HostLive:       hostLive,
			BinaryStatus:   "missing",
			ProcessStatus:  "inactive",
			RecoveryAction: "recreate with nexus codex --yolo; old process is not terminated automatically",
			Health:         registry.DiagnoseRuntimeHealth(session, time.Now().UTC()),
		}
		if session.HostBinaryFingerprint != "" {
			fingerprint := session.HostBinaryFingerprint
			if len(fingerprint) > 12 {
				fingerprint = fingerprint[:12]
			}
			item.BinaryGeneration = fingerprint
			item.BinaryStatus = "recorded"
		}
		switch {
		case !hostLive:
			item.ProcessStatus = "host-not-live"
		case !providerLive:
			item.ProcessStatus = "provider-not-live"
		case session.State == registry.StateStale:
			item.ProcessStatus = "recoverable-stale"
		case session.IsActive():
			item.ProcessStatus = "live"
		}
		if err := registry.ValidateAttachCompatibility(session); err == nil {
			item.Attachable = true
			if item.ProcessStatus == "recoverable-stale" {
				item.RecoveryAction = "none; attach or restart nexus web recovers the live STALE runtime"
			} else {
				item.RecoveryAction = "none; attach proves live process identity over IPC"
			}
		}
		report.Runtimes = append(report.Runtimes, item)
	}
	return report
}

func RecoverTerminal(w *os.File) error {
	if w == nil || !term.IsTerminal(int(w.Fd())) {
		return nil
	}
	return controlterminal.ResetKeyboardModes(w)
}
