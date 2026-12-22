package web

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

const (
	managerResourceSnapshotTTL    = 15 * time.Second
	managerResourceRefreshTimeout = 30 * time.Second
)

// managerResourceRefresh is one inventory read shared by every waiting caller.
// accounts and err are written before done is closed.
type managerResourceRefresh struct {
	done     chan struct{}
	accounts []nexus.ProviderAccount
	err      error
}

type managerResourceCache struct {
	mu       sync.Mutex
	accounts []nexus.ProviderAccount
	loadedAt time.Time
	refresh  *managerResourceRefresh
}

type managerResourceScopeDTO struct {
	ProviderID      string `json:"provider_id"`
	ProfileID       string `json:"profile_id"`
	AccountID       string `json:"account_id"`
	IdentityVersion string `json:"identity_version"`
}

type managerQuotaWindowDTO struct {
	Kind      string     `json:"kind"`
	Label     string     `json:"label,omitempty"`
	Remaining float64    `json:"remaining"`
	ResetTime *time.Time `json:"reset_time,omitempty"`
	Status    string     `json:"status,omitempty"`
}

type managerQuotaGroupDTO struct {
	Key     string                  `json:"key"`
	Name    string                  `json:"name,omitempty"`
	Windows []managerQuotaWindowDTO `json:"windows"`
}

type managerQuotaViewDTO struct {
	Plan        string                 `json:"plan,omitempty"`
	Status      string                 `json:"status,omitempty"`
	FetchedAt   time.Time              `json:"fetched_at,omitempty"`
	ModelGroups []managerQuotaGroupDTO `json:"model_groups"`
}

// managerResourceDTO is the allowlisted inventory needed for quota and
// allocation management. It excludes host credential provenance, capability
// inventories, diagnostic text and the composite scope key.
type managerResourceDTO struct {
	ID               string                   `json:"id"`
	Provider         string                   `json:"provider"`
	Profile          string                   `json:"profile"`
	DisplayName      string                   `json:"display_name"`
	Authenticated    bool                     `json:"authenticated"`
	RateLimited      bool                     `json:"rate_limited"`
	QuotaView        *managerQuotaViewDTO     `json:"quota_view,omitempty"`
	Insight          *quota.AccountInsight    `json:"insight,omitempty"`
	AccountScope     *managerResourceScopeDTO `json:"account_scope,omitempty"`
	IdentityVerified bool                     `json:"identity_verified"`
}

// managerIdentityVerified is the single rule for attaching Manager data to an
// account: a complete scope that belongs to this profile and no identity
// warning.
func managerIdentityVerified(account nexus.ProviderAccount) bool {
	return account.Scope.Verifiable() && account.Scope.ProviderID == account.Provider &&
		account.Scope.ProfileID == account.Profile && account.AccountWarning == ""
}

// workspaceResourceDTO is the full Workspace inventory row plus the identity
// verdict the embedded Manager panel relies on.
type workspaceResourceDTO struct {
	nexus.ProviderAccount
	IdentityVerified bool `json:"identity_verified"`
}

func toWorkspaceResourceDTOs(accounts []nexus.ProviderAccount) []workspaceResourceDTO {
	out := make([]workspaceResourceDTO, 0, len(accounts))
	for _, account := range accounts {
		out = append(out, workspaceResourceDTO{
			ProviderAccount: account, IdentityVerified: managerIdentityVerified(account),
		})
	}
	return out
}

func toManagerResourceDTO(account nexus.ProviderAccount) managerResourceDTO {
	dto := managerResourceDTO{
		ID: account.ID, Provider: account.Provider, Profile: account.Profile,
		DisplayName: account.DisplayName, Authenticated: account.Authenticated,
		RateLimited: account.RateLimited, Insight: account.Insight,
	}
	scopeVerified := managerIdentityVerified(account)
	dto.IdentityVerified = scopeVerified
	if scopeVerified {
		dto.AccountScope = &managerResourceScopeDTO{
			ProviderID: account.Scope.ProviderID, ProfileID: account.Scope.ProfileID,
			AccountID: account.Scope.AccountID, IdentityVersion: account.Scope.IdentityVersion,
		}
	}
	if account.QuotaView != nil {
		view := &managerQuotaViewDTO{
			Plan: account.QuotaView.Plan, Status: account.QuotaView.Status,
			FetchedAt: account.QuotaView.FetchedAt, ModelGroups: make([]managerQuotaGroupDTO, 0, len(account.QuotaView.ModelGroups)),
		}
		for _, group := range account.QuotaView.ModelGroups {
			quotaGroup := managerQuotaGroupDTO{
				Key: group.Key, Name: group.Name, Windows: make([]managerQuotaWindowDTO, 0, len(group.Windows)),
			}
			for _, window := range group.Windows {
				quotaGroup.Windows = append(quotaGroup.Windows, managerQuotaWindowDTO{
					Kind: window.Kind, Label: window.Label, Remaining: window.Remaining,
					ResetTime: window.ResetTime, Status: window.Status,
				})
			}
			view.ModelGroups = append(view.ModelGroups, quotaGroup)
		}
		dto.QuotaView = view
	}
	return dto
}

func (c *managerResourceCache) list(ctx context.Context, service *nexus.ResourceApplicationService) ([]nexus.ProviderAccount, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	c.mu.Lock()
	if !c.loadedAt.IsZero() && time.Since(c.loadedAt) < managerResourceSnapshotTTL {
		accounts := append([]nexus.ProviderAccount(nil), c.accounts...)
		c.mu.Unlock()
		return accounts, nil
	}
	refresh := c.refresh
	if refresh == nil {
		refresh = &managerResourceRefresh{done: make(chan struct{})}
		c.refresh = refresh
		// The snapshot serves every client, so the read must outlive the request
		// that happened to start it.
		go c.load(context.WithoutCancel(ctx), service, refresh)
	}
	c.mu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-refresh.done:
		return append([]nexus.ProviderAccount(nil), refresh.accounts...), refresh.err
	}
}

func (c *managerResourceCache) load(ctx context.Context, service *nexus.ResourceApplicationService, refresh *managerResourceRefresh) {
	ctx, cancel := context.WithTimeout(ctx, managerResourceRefreshTimeout)
	defer cancel()
	accounts, err := service.ListManager(ctx)
	if err == nil {
		// Account reads under an ended context degrade to "disconnected" without
		// reporting an error; that partial view must never be shared.
		err = ctx.Err()
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		c.accounts = accounts
		c.loadedAt = time.Now()
		refresh.accounts = accounts
	}
	refresh.err = err
	c.refresh = nil
	close(refresh.done)
}

// listManagerResources shares one host inventory read across Manager endpoints
// for a short interval. A Manager LAN page loads metrics, reports and account
// inventory together; without the snapshot each endpoint would re-run provider
// CLI detection and capability discovery independently.
func (h *NexusHandler) listManagerResources(ctx context.Context) ([]nexus.ProviderAccount, error) {
	if h == nil || h.resources == nil {
		return nil, errors.New("manager account inventory unavailable")
	}
	if !h.managerInternal {
		return h.resources.List(ctx)
	}
	return h.managerResourceCache.list(ctx, h.resources)
}

func (h *NexusHandler) handleManagerResourcesList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	accounts, err := h.listManagerResources(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "manager account inventory unavailable")
		return
	}
	if accounts == nil {
		accounts = []nexus.ProviderAccount{}
	}
	publicAccounts := make([]managerResourceDTO, 0, len(accounts))
	for _, account := range accounts {
		publicAccounts = append(publicAccounts, toManagerResourceDTO(account))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accounts":    publicAccounts,
		"policy":      "BALANCED",
		"can_control": false,
	})
}
