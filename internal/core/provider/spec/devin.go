package spec

import (
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/runtime"
)

// DevinInProcessArgs keeps every Nexus-launched Devin command out of the
// shared background daemon. The daemon serves all `devin` invocations of the
// OS user, so with two Nexus profiles one account's daemon could answer the
// other's session.
var DevinInProcessArgs = []string{"--process-model", "in-process"}

// WithDevinInProcess prepends DevinInProcessArgs unless the arguments already
// choose a process model. Supervised launches build the command twice (once
// in the launcher, once in the detached host from the stored launch args), and
// Devin rejects a repeated --process-model with exit status 2.
func WithDevinInProcess(args []string) []string {
	for _, arg := range args {
		if arg == "--process-model" || strings.HasPrefix(arg, "--process-model=") {
			return append([]string(nil), args...)
		}
	}
	return append(append([]string(nil), DevinInProcessArgs...), args...)
}

// DevinProfileDirs are the per-profile directories Devin needs before it
// starts. On Windows Devin derives its config and credential paths from
// USERPROFILE (credentials.toml lives in AppData\Roaming\devin) and fails
// with "Failed to determine config directory" when they do not exist.
func DevinProfileDirs(profileHome string) []string {
	return []string{
		filepath.Join(profileHome, ".config"),
		filepath.Join(profileHome, "AppData", "Roaming"),
		filepath.Join(profileHome, "AppData", "Local"),
	}
}

var devinSpec = Spec{
	ClearLine:        "\x15",
	ID:               "devin",
	BinaryCandidates: []string{"devin"},
	EnvKeys: func(profileHome, binDir, profileName string) map[string]string {
		return map[string]string{
			"HOME":            profileHome,
			"USERPROFILE":     profileHome,
			"APPDATA":         filepath.Join(profileHome, "AppData", "Roaming"),
			"LOCALAPPDATA":    filepath.Join(profileHome, "AppData", "Local"),
			"XDG_CONFIG_HOME": filepath.Join(profileHome, ".config"),
			"AI_PROFILE":      profileName,
			"AI_PROVIDER":     "devin",
			"PATH":            runtime.EnhancedPATH(binDir),
		}
	},
	Kickoff: func(prompt string) []string {
		if prompt == "" {
			return nil
		}
		// Print mode cannot show Devin's workspace-trust prompt and fails in
		// an untrusted directory; Nexus already chose the workspace.
		return []string{"--respect-workspace-trust", "false", "-p", prompt}
	},
	Resume: func(sessionID string) []string {
		return []string{"--resume", sessionID}
	},
	AutoApproval:  []string{"--permission-mode", "dangerous"},
	ReviewMode:    []string{"--permission-mode", "normal"},
	Quota:         QuotaUnsupported,
	KnownVersions: []string{"3000.16.16"},
}
