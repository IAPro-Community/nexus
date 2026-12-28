package codex

import (
	"context"
	"os"
	"path/filepath"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

// authSourceFileName stores credential provenance inside the profile root.
const authSourceFileName = "auth-source.json"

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

// profileAuthPath reports the profile credential, if any, and whether it
// already exists. Both the canonical and the legacy location are accepted.
func profileAuthPath(home string) (string, bool) {
	candidates := []string{
		filepath.Join(home, "auth.json"),
		filepath.Join(home, ".codex", "auth.json"),
	}
	for _, candidate := range candidates {
		if st, err := os.Stat(candidate); err == nil && st.Size() > 0 {
			return candidate, true
		}
	}
	return candidates[0], false
}

// AdoptHostAuth is disabled per security policy (D3 / P0-02): Nexus never
// silently copies host Codex CLI credentials into isolated profiles. Users
// must authenticate each profile explicitly via `codex login`.
func AdoptHostAuth(_ context.Context, _ model.Profile) (model.AuthSource, bool) {
	return model.AuthSource{}, false
}
