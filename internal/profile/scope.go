package profile

import (
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

// The durable identity generation of a profile root, its cross-process lock and
// the write guard live in internal/core/usagegen. The quota engine and the
// provider adapters need the very same generation check to persist usage, and
// they cannot import this package (profile imports the adapters), so the
// mechanism is shared instead of duplicated.
//
// Lock order is always usagegen → quota cache mutex, never the reverse.

// AccountScope returns the stable scope for a registered profile. An empty
// identity never upgrades an unknown account into an attributed observation.
// When a verified identity changes, a new identity version is created.
func AccountScope(provider, profileName, authenticatedIdentity string) (model.AccountScope, error) {
	return usagegen.Scope(provider, profileName, authenticatedIdentity)
}

// ReadProfileGeneration returns the durable creation/identity generation
// recorded for a profile root and whether the profile currently exists. Unlike
// AccountScope it never creates or mutates anything, so callers capture it
// before and after a live probe to detect deletion, recreation or an identity
// switch in flight.
func ReadProfileGeneration(provider, profileName string) (model.AccountScope, bool) {
	return usagegen.ReadGeneration(provider, profileName)
}

// currentAccountScope returns the durable scope of an existing profile without
// creating, adopting or bumping anything. Attribution comparisons must use it
// instead of AccountScope: a late read that resolves a superseded identity
// would otherwise rewrite the record and invalidate the live generation.
func currentAccountScope(provider, profileName string) (model.AccountScope, bool) {
	return usagegen.Current(provider, profileName)
}

// usageGenerationCurrent reports whether the generation captured at the start
// of a read still owns the profile root.
func usageGenerationCurrent(scope model.AccountScope) bool {
	return usagegen.IsCurrent(scope)
}

// persistedScopeContainsIdentity reports whether accountID's durable record
// still lists identity as one of its historical identities.
func persistedScopeContainsIdentity(provider, profileName, accountID, identity string) bool {
	return usagegen.ContainsIdentity(provider, profileName, accountID, identity)
}
