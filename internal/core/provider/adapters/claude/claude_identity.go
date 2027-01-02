package claude

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/IAPro-Community/nexus/internal/core/security"
)

// readClaudeIdentityJSON reads Claude Code's identity state from both known
// locations. Recent Claude Code builds keep profile state under
// `.claude/.claude.json`; legacy builds wrote `$HOME/.claude.json`. The newer
// location wins and the legacy file stays as a fallback for older profiles.
// Without this, a live quota probe can be silently discarded by the account
// attribution gate because the profile's authenticated email is invisible.
func readClaudeIdentityJSON(home string) ([]byte, error) {
	candidates := []string{
		filepath.Join(home, ".claude", ".claude.json"),
		filepath.Join(home, ".claude.json"),
	}
	for _, candidate := range candidates {
		data, err := os.ReadFile(candidate)
		if err == nil {
			return data, nil
		}
		if !os.IsNotExist(err) {
			return nil, err
		}
	}
	return nil, os.ErrNotExist
}

// HostAccountEmail is the account this computer is signed in to, or "". It is
// only compared with other accounts, never shown.
func HostAccountEmail() string {
	home := security.FindHostHome()
	if home == "" {
		return ""
	}
	raw, err := readClaudeIdentityJSON(home)
	if err != nil {
		return ""
	}
	var identity struct {
		Account struct {
			Email        string `json:"email"`
			EmailAddress string `json:"emailAddress"`
		} `json:"oauthAccount"`
	}
	if json.Unmarshal(raw, &identity) != nil {
		return ""
	}
	if identity.Account.EmailAddress != "" {
		return identity.Account.EmailAddress
	}
	return identity.Account.Email
}
