package driver

import (
	"context"
	"log/slog"
	"os"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/historysync"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/core/security"
)

// bootstrapProfile prepares a profile with non-credential conversation
// artifacts so a new supervised runtime can see prior local context.
func bootstrapProfile(provider string, p model.Profile) (string, error) {
	home, err := config.ProfileHome(provider, p.Name)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(home, 0700); err != nil {
		return "", err
	}
	if provider == "codex" {
		// Supervised launches previously skipped adapter.Prepare, so
		// CrossAccountResume never seeded into CODEX_HOME. Prepare also owns
		// isolation under its maintenance lock, native shared-store links,
		// database merges and artifact sharing.
		if err := codex.New().Prepare(context.Background(), p); err != nil {
			return "", err
		}
		return config.ProfileHome(provider, p.Name)
	}
	cfgObj, _ := config.LoadConfig()
	policy := security.GetPolicy(cfgObj.IsolationPreset)
	var isolationErr error
	if provider == "opencode" {
		isolationErr = security.ApplyIsolationPreservingConfigDirs(home, policy, "opencode")
	} else {
		isolationErr = security.ApplyIsolation(home, policy)
	}
	if isolationErr != nil {
		return "", isolationErr
	}
	if err := historysync.SyncProviderHistory(provider, p.Name, home); err != nil {
		slog.Warn("provider history sync warning", "provider", provider, "profile", p.Name, "err", err)
	}
	return home, nil
}
