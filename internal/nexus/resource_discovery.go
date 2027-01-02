package nexus

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// ResourceAllocation is the durable result of assigning a provider profile to
// an Agent. A scheduler recommendation alone never changes Agent state.
type ResourceAllocation struct {
	Decision  SchedulerDecision `json:"decision"`
	Impact    *ConfigImpact     `json:"impact,omitempty"`
	Persisted bool              `json:"persisted"`
}

func (n *Nexus) ListResources() ([]ProviderAccount, error) {
	return n.ListResourcesContext(context.Background())
}

// ListResourcesContext discovers provider accounts using the caller's
// cancellation context. ListResources remains the backwards-compatible
// context-free facade used by existing CLI/domain callers.
func (n *Nexus) ListResourcesContext(ctx context.Context) ([]ProviderAccount, error) {
	return n.listResourcesContext(ctx, true)
}

// ListManagerResourcesContext builds the standalone Manager's inventory from
// local profile and quota state. The Manager process is a passive observer, so
// this path deliberately skips provider detection and capability probes.
func (n *Nexus) ListManagerResourcesContext(ctx context.Context) ([]ProviderAccount, error) {
	return n.listResourcesContext(ctx, false)
}

func (n *Nexus) listResourcesContext(ctx context.Context, detectProviders bool) ([]ProviderAccount, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	profiles, err := profile.List()
	if err != nil {
		return nil, fmt.Errorf("list profiles: %w", err)
	}

	cfg, cfgErr := config.LoadConfig()
	cooldowns := cooldown.NewTracker()

	type providerDetect struct {
		installed bool
		ok        bool
		caps      map[string]string
	}
	detectCache := map[string]providerDetect{}
	var detectMu sync.Mutex
	var detectWG sync.WaitGroup
	uniqueProviders := make(map[string]struct{}, len(profiles))
	for _, p := range profiles {
		uniqueProviders[p.Provider] = struct{}{}
	}
	for prov := range uniqueProviders {
		if !detectProviders {
			detectCache[prov] = providerDetect{ok: true, installed: true, caps: map[string]string{}}
			continue
		}
		detectWG.Add(1)
		go func(provider string) {
			defer detectWG.Done()
			out := providerDetect{caps: map[string]string{}}
			d, derr := n.controlDrivers().Get(provider)
			if derr == nil {
				out.ok = true
				pctx, cancel := context.WithTimeout(ctx, 5*time.Second)
				if det, detectErr := d.Detect(pctx); detectErr == nil {
					out.installed = det.Installed
				}
				cancel()
			}
			detectMu.Lock()
			detectCache[provider] = out
			detectMu.Unlock()
		}(prov)
	}
	detectWG.Wait()

	accounts := make([]ProviderAccount, len(profiles))
	accountInfoByKey := make(map[string]model.AccountInfo, len(profiles))
	var accInfoMu sync.Mutex
	sem := make(chan struct{}, 6)
	var accWG sync.WaitGroup
	now := time.Now()
	history := NewUsageHistory(n.st)
	for i, prof := range profiles {
		accWG.Add(1)
		go func(idx int, p model.Profile) {
			defer accWG.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			id := p.Provider + ":" + p.Name
			displayName := p.Provider + " (" + p.Name + ")"

			acc, _ := profile.GetAccountInfoContext(ctx, p.Provider, p.Name)
			accInfoMu.Lock()
			accountInfoByKey[id] = acc
			accInfoMu.Unlock()
			authenticated := false
			health := strings.ToLower(string(acc.Health))
			if health == "" {
				health = "unknown"
			}

			capabilities := map[string]string{}
			det := detectCache[p.Provider]
			if det.ok {
				authenticated = det.installed && acc.Authenticated
				if !det.installed {
					health = "unavailable"
				} else if !acc.Authenticated {
					health = "auth_required"
				}
				if detectProviders {
					if d, derr := n.controlDrivers().Get(p.Provider); derr == nil {
						capabilities = effectiveCapabilityMap(d.EffectiveCaps(ctx, p))
					}
				}
			} else {
				health = "unavailable"
			}

			isDefault := false
			if cfgErr == nil {
				isDefault = cfg.Defaults[p.Provider] == p.Name
			}

			usageSnapshot := profile.GetSanitizedUsageSnapshot(p.Provider, p.Name, acc.Email)
			qv := profile.GetQuotaView(p.Provider, p.Name, acc.Plan, acc.Email)
			available := reconcileResourceAvailability(&qv, det.ok, det.installed, authenticated)

			// A profile reserved for quota monitoring stays visible for quota
			// reads, but it can never become an execution target. The policy
			// is projected onto the account (available=false plus the marker
			// itself) so the shared eligibility gate rejects it for automatic
			// and explicit selection alike, and continuity reaches the next
			// eligible candidate instead of stopping on the marked highest
			// score.
			reserved := profileReservedForMonitoring(p.Provider, p.Name)
			if reserved {
				available = false
			}
			proj := qv.ProjectionAt(now, quota.DefaultTTL, authenticated, health)
			quotaRemaining := quotaRemainingRatio(qv)
			if proj.EffectiveRemaining != nil {
				ratio := *proj.EffectiveRemaining / 100.0
				if ratio < 0 {
					ratio = 0
				} else if ratio > 1 {
					ratio = 1
				}
				quotaRemaining = ratio
			}
			quotaTotal := quotaTotalRatio(qv)
			resourceChannels := subscriptionResourceChannels(usageSnapshot)
			var cooling bool
			var cooldownRecord *cooldown.Record
			if acc.AccountScope.Verifiable() {
				cooling, cooldownRecord = cooldowns.IsRateLimitedForScope(acc.AccountScope)
			} else {
				cooling, cooldownRecord = cooldowns.IsRateLimited(p.Provider, p.Name)
			}
			var cooldownUntil *time.Time
			// Only a deadline still in the future is a block: a durable record
			// read between hops can already be expired, and projecting its past
			// ResetAt would block the identity for pointer-only consumers.
			if cooling && cooldownRecord != nil && cooldownRecord.ResetAt.After(now) {
				reset := cooldownRecord.ResetAt
				cooldownUntil = &reset
			}

			item := ProviderAccount{
				ID:                 id,
				Provider:           p.Provider,
				Profile:            p.Name,
				DisplayName:        displayName,
				Authenticated:      authenticated,
				Health:             health,
				IsDefault:          isDefault,
				Available:          available,
				AvailReasons:       &qv.AvailReasons,
				QuotaView:          &qv,
				QuotaProjection:    &proj,
				Capabilities:       capabilities,
				ResourceChannels:   resourceChannels,
				QuotaRemaining:     quotaRemaining,
				QuotaTotal:         quotaTotal,
				RateLimited:        qv.Status == "RATE_LIMITED",
				CooldownUntil:      cooldownUntil,
				NetworkError:       strings.EqualFold(strings.TrimSpace(qv.Status), "ERROR"),
				Scope:              acc.AccountScope,
				MonitoringOnly:     reserved,
				MonitoringRevision: p.MonitoringRevision,
				LastChecked:        now,
			}
			// The same reading of state, pace and forecast that the terminal shows.
			insight := history.Insight(qv, profile.PeekUsageSnapshot(p.Provider, p.Name), acc, now)
			item.Insight = &insight
			attachCredentialProvenance(&item, p.Provider, p.Name, authenticated, acc.ExternalAccountID)
			// The canonical projection carries the reservation policy, so the
			// inventory names the real barrier instead of a quota reason.
			elig := accountEligibility(item, false)
			item.Eligibility = &elig
			accounts[idx] = item
		}(i, prof)
	}
	accWG.Wait()

	if profile.HasDuplicateAccounts(profiles, accountInfoByKey) {
		if cleaned, _ := profile.DeduplicateAccounts(ctx); len(cleaned) > 0 {
			removed := make(map[string]struct{})
			for _, item := range cleaned {
				for _, removedProfile := range item.RemovedProfiles {
					removed[item.Provider+":"+removedProfile] = struct{}{}
				}
			}
			if len(removed) > 0 {
				filtered := make([]ProviderAccount, 0, len(accounts))
				for _, acc := range accounts {
					if _, drop := removed[acc.ID]; !drop {
						filtered = append(filtered, acc)
					}
				}
				accounts = filtered
			}
		}
	}

	sort.Slice(accounts, func(i, j int) bool {
		if accounts[i].Provider != accounts[j].Provider {
			return accounts[i].Provider < accounts[j].Provider
		}
		return accounts[i].Profile < accounts[j].Profile
	})

	return accounts, nil
}

// AllocateResource validates an exact provider/profile choice against the
// current discovery result and persists it as the Agent's current revision.
func (n *Nexus) AllocateResource(ctx context.Context, agentID, provider, profileName string, policy SchedulerPolicy) (*ResourceAllocation, error) {
	accounts, err := n.ListResourcesContext(ctx)
	if err != nil {
		return nil, err
	}
	return n.allocateResourceFromAccounts(ctx, agentID, provider, profileName, accounts, policy)
}

// ValidateResource verifies that an exact provider/profile is currently
// discoverable and eligible, without changing Agent configuration.
func (n *Nexus) ValidateResource(provider, profileName string) (ProviderAccount, error) {
	accounts, err := n.ListResources()
	if err != nil {
		return ProviderAccount{}, err
	}
	return validateResourceFromAccounts(provider, profileName, accounts)
}

func (n *Nexus) allocateResourceFromAccounts(ctx context.Context, agentID, provider, profileName string, accounts []ProviderAccount, policy SchedulerPolicy) (*ResourceAllocation, error) {
	provider = strings.TrimSpace(provider)
	profileName = strings.TrimSpace(profileName)
	if provider == "" || profileName == "" {
		return nil, fmt.Errorf("provider and profile are required")
	}
	// Allocation persists the pair as the Agent's execution resource. A profile
	// reserved for quota monitoring must never become a work target.
	if err := launcher.EnsureProfileExecutable(provider, profileName); err != nil {
		return nil, err
	}
	if policy == "" {
		policy = PolicyBalanced
	}

	selected, err := validateResourceFromAccounts(provider, profileName, accounts)
	if err != nil {
		return nil, err
	}

	st, err := n.OpenProject()
	if err != nil {
		return nil, err
	}
	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return nil, err
	}
	var config AgentConfig
	if agent.CurrentRevisionID != "" {
		if revision, revisionErr := st.GetRevision(agent.CurrentRevisionID); revisionErr == nil {
			config, _ = ParseAgentConfig(revision.Config)
		}
	}
	config.Provider = provider
	config.Profile = profileName

	impact, err := n.SafeApply(ctx, agentID, config)
	if err != nil {
		return nil, err
	}
	return &ResourceAllocation{
		Decision: SchedulerDecision{
			Selected:    selected,
			Policy:      policy,
			Reason:      "manually selected eligible resource",
			Score:       1,
			ExplainPath: []string{"manual exact provider/profile selection", "resource validated", "agent configuration revision persisted"},
		},
		Impact:    impact,
		Persisted: true,
	}, nil
}

func validateResourceFromAccounts(provider, profileName string, accounts []ProviderAccount) (ProviderAccount, error) {
	provider = strings.TrimSpace(provider)
	profileName = strings.TrimSpace(profileName)
	if provider == "" || profileName == "" {
		return ProviderAccount{}, fmt.Errorf("provider and profile are required")
	}
	for _, account := range accounts {
		if account.Provider == provider && account.Profile == profileName {
			if err := validateResourceAccount(account); err != nil {
				return ProviderAccount{}, err
			}
			return account, nil
		}
	}
	return ProviderAccount{}, fmt.Errorf("resource %s:%s was not found", provider, profileName)
}

func validateResourceAccount(account ProviderAccount) error {
	// Explicit selection must honor the persisted monitoring policy too: a
	// reserved profile is a valid quota read, never a work target.
	if err := launcher.EnsureProfileExecutable(account.Provider, account.Profile); err != nil {
		return err
	}
	elig := accountEligibility(account, true)
	if !elig.Eligible {
		if elig.Message != "" {
			return fmt.Errorf("resource %s: %s", account.ID, elig.Message)
		}
		return fmt.Errorf("resource %s is ineligible (%s)", account.ID, elig.Reason)
	}
	return nil
}

// profileReservedForMonitoring reports whether the persisted monitoring
// policy bars a discovered profile from becoming an execution target. An
// unreadable policy fails closed.
func profileReservedForMonitoring(provider, profile string) bool {
	return monitoringProfileExcluded(model.Profile{Provider: provider, Name: profile})
}

func (n *Nexus) ResolveStartParams(agentID, provider, profile string) (string, string, error) {
	if strings.TrimSpace(provider) != "" || strings.TrimSpace(profile) != "" {
		return "", "", fmt.Errorf("start only accepts a persisted resource; allocate provider and profile to the agent first")
	}

	st, err := n.OpenProject()
	if err != nil {
		return "", "", err
	}

	agent, err := st.GetAgent(agentID, "")
	if err != nil {
		return "", "", err
	}

	if agent.CurrentRevisionID != "" {
		rev, rerr := st.GetRevision(agent.CurrentRevisionID)
		if rerr == nil {
			cfg, _ := ParseAgentConfig(rev.Config)
			if cfg.Provider != "" {
				p := cfg.Profile
				if p == "" {
					p = "default"
				}
				if err := launcher.EnsureProfileExecutable(cfg.Provider, p); err != nil {
					return "", "", err
				}
				return cfg.Provider, p, nil
			}
		}
	}

	return "", "", fmt.Errorf("REQUIRED_RESOURCE_SELECTION: agent %s has no configured provider; select a resource first", agentID)
}

func subscriptionResourceChannels(snap model.UsageSnapshot) []model.ResourceChannelState {
	if snap.ProviderID == "" && snap.ProfileID == "" {
		return nil
	}
	copy := snap
	return []model.ResourceChannelState{{
		Channel: model.ResourceChannelSubscription,
		Quota:   &copy,
	}}
}

func reconcileResourceAvailability(qv *quota.QuotaView, detectionKnown, installed, authenticated bool) bool {
	if qv == nil {
		return false
	}
	available := qv.IsAvailable() && detectionKnown && installed && authenticated
	if !detectionKnown || !installed {
		qv.Available = false
		qv.AvailReasons.AllOK = false
		return false
	}
	if !authenticated {
		qv.Available = false
		qv.AvailReasons.AuthRequired = true
		qv.AvailReasons.AllOK = false
		return false
	}
	return available
}

func quotaTotalRatio(qv quota.QuotaView) float64 {
	if !quotaStatusKnown(qv.Status) {
		return 0
	}
	if _, ok := qv.BestGroupRemaining(); !ok {
		return 0
	}
	return 1
}

func quotaRemainingRatio(qv quota.QuotaView) float64 {
	if !quotaStatusKnown(qv.Status) {
		return 0
	}
	remaining, ok := qv.BestGroupRemaining()
	if !ok {
		return 0
	}
	ratio := remaining / 100.0
	if ratio < 0 {
		return 0
	}
	if ratio > 1 {
		return 1
	}
	return ratio
}

func quotaStatusKnown(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "LIVE", "CACHED", "ESTIMATED":
		return true
	default:
		return false
	}
}

func effectiveCapabilityMap(caps driver.EffectiveCapabilities) map[string]string {
	return map[string]string{
		"process":           projectedCapabilityStatus(caps.Process),
		"terminal":          projectedCapabilityStatus(caps.Terminal),
		"attach":            projectedCapabilityStatus(caps.Attach),
		"structured_events": projectedCapabilityStatus(caps.StructuredEvents),
		"sessions":          projectedCapabilityStatus(caps.Sessions),
		"resume":            projectedCapabilityStatus(caps.Resume),
		"fork":              projectedCapabilityStatus(caps.Fork),
		"submit_prompt":     projectedCapabilityStatus(caps.SubmitPrompt),
		"cancel_turn":       projectedCapabilityStatus(caps.CancelTurn),
		"approvals":         projectedCapabilityStatus(caps.Approvals),
		"native_ui_attach":  projectedCapabilityStatus(caps.NativeUIAttach),
		"headless":          projectedCapabilityStatus(caps.Headless),
		"slash_control":     projectedCapabilityStatus(caps.SlashControl),
		"read_only_review":  projectedCapabilityStatus(caps.ReadOnlyReview),
	}
}

func projectedCapabilityStatus(evidence driver.CapabilityEvidence) string {
	if evidence.Status == driver.CapabilitySupported && !evidence.Tested {
		return string(driver.CapabilityNotTested)
	}
	return string(evidence.Status)
}
