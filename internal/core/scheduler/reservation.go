package scheduler

import (
	"context"
	"crypto/rand"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/lease"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
)

// The default store is private to Nexus. Cross-product dispatch admission
// requires a common private directory, local owner and verified provider ID.
func launchStore() (*lease.FileStore, bool, error) {
	dir := os.Getenv("IAPRO_SHARED_LEASE_DIR")
	shared := dir != ""
	if shared && !filepath.IsAbs(dir) {
		return nil, false, errors.New("IAPRO_SHARED_LEASE_DIR must be absolute")
	}
	if !shared {
		state, err := config.StateDir()
		if err != nil {
			return nil, false, err
		}
		dir = filepath.Join(state, "launch-leases")
	}
	store, err := lease.NewFileStore(dir)
	return store, shared, err
}

func launchKey(provider string, p model.Profile, accounts map[string]model.AccountInfo, shared bool) (lease.Key, error) {
	scope := profileScope(p, accounts)
	if scope.Verifiable() {
		if scope.ProviderID != provider || scope.ProfileID != p.Name {
			return lease.Key{}, errors.New("launch lease scope mismatch")
		}
		if other := accounts[p.Name].AccountScope; other.Verifiable() && other != scope {
			return lease.Key{}, errors.New("launch identity changed")
		}
		return lease.PhysicalKey("owner", scope), nil
	}
	if shared || provider == "" || p.Name == "" {
		return lease.Key{}, errors.New("verified account required for shared launch admission")
	}
	// Legacy local profiles have no physical identity. Do not manufacture one
	// or let a display label collide with a verified account's namespace.
	return lease.Key{OwnerID: "nexus-profile", Provider: provider, AccountID: p.Name}, nil
}

// Observe live claims for load-aware selection. Only AcquireManaged at the
// dispatch boundary authorizes launching. Read failures never permit dispatch.
func (s *Selector) SelectReserved(ctx context.Context, provider string, profiles []model.Profile, accounts map[string]model.AccountInfo, choose func() (*SelectionResult, error)) (*SelectionResult, error) {
	store, shared, err := launchStore()
	if err != nil {
		return nil, err
	}
	base := s.load
	load := maps.Clone(base)
	if load == nil {
		load = map[string]int{}
	}
	for _, p := range profiles {
		key, err := launchKey(provider, p, accounts, shared)
		if err != nil {
			continue
		}
		record, err := store.Load(ctx, key)
		if err != nil {
			return nil, err
		}
		if record.Holder != "" && !orphanedLaunch(record, time.Now()) {
			load[provider+":"+p.Name]++
		}
	}
	s.load = load
	defer func() { s.load = base }()
	return choose()
}

// ReserveLaunch protects the interval through the launcher's registry
// handshake. Runtime lifetime exclusion remains the profile admission's job.
func ReserveLaunch(ctx context.Context, provider, name string, profiles []model.Profile, accounts map[string]model.AccountInfo) (*lease.Guard, error) {
	store, shared, err := launchStore()
	if err != nil {
		return nil, err
	}
	profile := model.Profile{Provider: provider, Name: name}
	for _, p := range profiles {
		if p.Name == name {
			profile = p
			break
		}
	}
	key, err := launchKey(provider, profile, accounts, shared)
	if err != nil {
		return nil, err
	}
	coordinator, err := lease.New(store, time.Now)
	if err != nil {
		return nil, err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	holder := launchHolder(nonce[:])
	options := lease.ManagedOptions{TTL: 30 * time.Second, RenewEvery: 8 * time.Second, StoreTimeout: 3 * time.Second}
	guard, err := coordinator.AcquireManaged(ctx, key, holder, options)
	if !errors.Is(err, lease.ErrReconcile) {
		return guard, err
	}
	if err := reclaimOrphanedLaunch(ctx, store, coordinator, key); err != nil {
		return nil, err
	}
	return coordinator.AcquireManaged(ctx, key, holder, options)
}
