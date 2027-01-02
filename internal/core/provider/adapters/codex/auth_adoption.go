package codex

import (
	"context"
	"path/filepath"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

// hostAuthFile is the Codex CLI login file owned by the real user home.
func hostAuthFile() string {
	hostHome := security.FindHostHome()
	if hostHome == "" {
		return ""
	}
	return filepath.Join(hostHome, ".codex", "auth.json")
}

// HostAuthAccountID returns the chatgpt_account_id of the host CLI login,
// without exposing the credential. Empty when the host is not logged in.
func HostAuthAccountID() string {
	path := hostAuthFile()
	if path == "" {
		return ""
	}
	return readCodexAuthAccountID(path)
}

// AdoptHostAuth is disabled per security policy (D3 / P0-02): Nexus never
// silently copies host Codex CLI credentials into isolated profiles. Users
// must authenticate each profile explicitly via `codex login`.
func AdoptHostAuth(_ context.Context, _ model.Profile) (model.AuthSource, bool) {
	return model.AuthSource{}, false
}
