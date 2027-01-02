package driver

import (
	"context"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// SessionIDProver is an optional driver capability that ties a provider session
// to the runtime's own process. Unlike SessionIDDiscoverer, its answer is proof
// rather than a guess, so it may authorize an unattended account switch. An
// empty id means nothing could be proven. Implementations only read.
type SessionIDProver interface {
	ProveSessionID(ctx context.Context, p model.Profile, pid int) (string, error)
}

// ProveSessionID implements SessionIDProver.
func (d *ClaudeDriver) ProveSessionID(_ context.Context, p model.Profile, pid int) (string, error) {
	home, err := config.ProfileHome(d.ProviderID(), p.Name)
	if err != nil {
		return "", err
	}
	return proveClaudeSession(home, pid), nil
}

// ProveSessionID implements SessionIDProver.
func (d *CodexDriver) ProveSessionID(_ context.Context, p model.Profile, pid int) (string, error) {
	home, err := config.ProfileHome(d.ProviderID(), p.Name)
	if err != nil {
		return "", err
	}
	return proveCodexSession(home, pid), nil
}

// TurnIdleProver is an optional driver capability reporting that the provider
// is between turns. False means busy or unknown.
type TurnIdleProver interface {
	TurnIdle(p model.Profile, pid int) bool
}

// TurnIdle implements TurnIdleProver.
func (d *ClaudeDriver) TurnIdle(p model.Profile, pid int) bool {
	home, err := config.ProfileHome(d.ProviderID(), p.Name)
	return err == nil && claudeTurnIdle(home, pid)
}

// TurnIdle implements TurnIdleProver.
func (d *CodexDriver) TurnIdle(p model.Profile, pid int) bool {
	home, err := config.ProfileHome(d.ProviderID(), p.Name)
	return err == nil && codexTurnIdle(home, pid)
}
