package tui

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/core/model"
	coreprovider "github.com/IAPro-Community/nexus/internal/core/provider"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// waveBehavior selects the synthetic answer a waveProvider returns for one
// profile. The provider is registered through the real registry, so these
// tests exercise the production collection path instead of forwarding arguments
// through a stub.
type waveBehavior string

const (
	waveUpdated     waveBehavior = "updated"
	waveCached      waveBehavior = "cached"
	waveLimited     waveBehavior = "limited"
	waveAuth        waveBehavior = "auth"
	waveUnsupported waveBehavior = "unsupported"
	waveLocked      waveBehavior = "locked"
	waveTimeoutText waveBehavior = "timeout"
	waveFailed      waveBehavior = "failed"
	waveBlock       waveBehavior = "block"
)

type waveProvider struct {
	id        string
	mu        sync.Mutex
	behaviors map[string]waveBehavior
	calls     map[string]int
	active    int
	maxActive int
	started   chan string
	release   chan struct{}
}

func newWaveProvider(id string) *waveProvider {
	return &waveProvider{
		id:        id,
		behaviors: map[string]waveBehavior{},
		calls:     map[string]int{},
		started:   make(chan string, 64),
		release:   make(chan struct{}, 64),
	}
}

func (p *waveProvider) setBehavior(name string, behavior waveBehavior) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.behaviors[name] = behavior
}

func (p *waveProvider) callsFor(name string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls[name]
}

func (p *waveProvider) activeCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.active
}

func (p *waveProvider) peakActive() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.maxActive
}

func (p *waveProvider) ID() model.ProviderID { return model.ProviderID(p.id) }
func (p *waveProvider) Name() string         { return p.id }
func (p *waveProvider) Detect(context.Context) model.DetectionResult {
	return model.DetectionResult{Installed: true, Version: "synthetic"}
}
func (p *waveProvider) Capabilities() model.Capabilities {
	return model.Capabilities{Usage: true, Login: true}
}
func (p *waveProvider) Prepare(context.Context, model.Profile) error { return nil }
func (p *waveProvider) Run(context.Context, model.Profile, []string) (model.Failure, error) {
	return model.Failure{}, nil
}
func (p *waveProvider) Login(context.Context, model.Profile) error  { return nil }
func (p *waveProvider) Logout(context.Context, model.Profile) error { return nil }

func (p *waveProvider) InspectAuth(_ context.Context, pr model.Profile) model.AccountInfo {
	identity := "acct-" + pr.Name
	return model.AccountInfo{
		Authenticated:     true,
		Health:            model.HealthHealthy,
		Email:             identity,
		ExternalAccountID: identity,
		Status:            "synthetic authenticated",
	}
}

func (p *waveProvider) RefreshUsage(ctx context.Context, pr model.Profile) model.UsageSnapshot {
	p.mu.Lock()
	p.calls[pr.Name]++
	p.active++
	if p.active > p.maxActive {
		p.maxActive = p.active
	}
	behavior := p.behaviors[pr.Name]
	if behavior == "" {
		behavior = waveUpdated
	}
	p.mu.Unlock()
	defer func() {
		p.mu.Lock()
		p.active--
		p.mu.Unlock()
	}()

	account := "acct-" + pr.Name
	now := time.Now()
	if behavior == waveBlock {
		select {
		case p.started <- pr.Name:
		default:
		}
		select {
		case <-p.release:
			return waveLiveSnapshot(p.id, pr.Name, account, model.UsageLive, now)
		case <-ctx.Done():
			errText := "context canceled"
			if ctx.Err() == context.DeadlineExceeded {
				errText = "deadline exceeded"
			}
			return model.UsageSnapshot{
				ProviderID: p.id,
				ProfileID:  pr.Name,
				Status:     model.UsageUnknown,
				Source:     model.SourceNone,
				Account:    account,
				FetchedAt:  time.Now(),
				Error:      errText,
			}
		}
	}

	switch behavior {
	case waveUpdated:
		return waveLiveSnapshot(p.id, pr.Name, account, model.UsageLive, now)
	case waveCached:
		return waveLiveSnapshot(p.id, pr.Name, account, model.UsageCached, now)
	case waveLimited:
		return waveLiveSnapshot(p.id, pr.Name, account, model.UsageRateLimited, now)
	case waveAuth:
		return model.UsageSnapshot{
			ProviderID:     p.id,
			ProfileID:      pr.Name,
			Status:         model.UsageError,
			Source:         model.SourceNone,
			Account:        account,
			FetchedAt:      now,
			DiagnosticCode: "AUTH_REQUIRED",
			Error:          "login required",
		}
	case waveUnsupported:
		return model.UsageSnapshot{
			ProviderID: p.id,
			ProfileID:  pr.Name,
			Status:     model.UsageUnsupported,
			Source:     model.SourceNone,
			Account:    account,
			FetchedAt:  now,
		}
	case waveLocked:
		return model.UsageSnapshot{
			ProviderID: p.id,
			ProfileID:  pr.Name,
			Status:     model.UsageUnknown,
			Source:     model.SourceNone,
			Account:    account,
			FetchedAt:  now,
			Error:      "profile locked by active TUI session",
		}
	case waveTimeoutText:
		return model.UsageSnapshot{
			ProviderID: p.id,
			ProfileID:  pr.Name,
			Status:     model.UsageUnknown,
			Source:     model.SourceNone,
			Account:    account,
			FetchedAt:  now,
			Error:      "probe timeout exceeded",
		}
	default:
		return model.UsageSnapshot{
			ProviderID: p.id,
			ProfileID:  pr.Name,
			Status:     model.UsageError,
			Source:     model.SourceNone,
			Account:    account,
			FetchedAt:  now,
			Error:      "probe failed unexpectedly",
		}
	}
}

func waveLiveSnapshot(providerID, name, account string, status model.UsageStatus, fetchedAt time.Time) model.UsageSnapshot {
	remaining := 80.0
	used := 20.0
	return model.UsageSnapshot{
		ProviderID: providerID,
		ProfileID:  name,
		Status:     status,
		Source:     model.SourceOfficialAPI,
		Confidence: model.UsageConfidenceHigh,
		Account:    account,
		FetchedAt:  fetchedAt,
		Windows: []model.UsageWindow{{
			Kind:             "5h",
			Group:            "claude_gpt",
			RemainingPercent: &remaining,
			UsedPercent:      &used,
		}},
	}
}

// waveSetupEnv isolates every profile root, lock and cache from the host.
func waveSetupEnv(t *testing.T) {
	t.Helper()
	dataDir := t.TempDir()
	cfgDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	t.Setenv("AI_CLI_DATA_DIR", dataDir)
	t.Setenv("AI_MANAGER_DATA_DIR", dataDir)
	t.Setenv("NEXUS_CONFIG_DIR", cfgDir)
	t.Setenv("AI_CLI_CONFIG_DIR", cfgDir)
	t.Setenv("AI_MANAGER_CONFIG_DIR", cfgDir)
	t.Setenv("NEXUS_REAL_HOME", t.TempDir())
}

func waveRegisterProvider(t *testing.T, p *waveProvider) {
	t.Helper()
	coreprovider.ResetDefaultRegistryForTest()
	t.Cleanup(coreprovider.ResetDefaultRegistryForTest)
	profile.Registry().Unregister(p.id)
	if err := profile.Registry().Register(p); err != nil {
		t.Fatalf("register synthetic provider %s: %v", p.id, err)
	}
}

func waveSeedProfiles(t *testing.T, provider string, names []string) {
	t.Helper()
	for _, name := range names {
		identity := "acct-" + name
		seedGenerationProfile(t, provider, name, identity, "1", identity)
	}
}

func waveProfiles(provider string, names []string) []model.Profile {
	profiles := make([]model.Profile, 0, len(names))
	for _, name := range names {
		profiles = append(profiles, model.Profile{Provider: provider, Name: name})
	}
	return profiles
}

func waveNames() []string {
	return []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7", "p8", "p9"}
}

func waveRunTUI(t *testing.T, provider string, profiles []model.Profile, forceLive bool) usageTableModel {
	t.Helper()
	m := newUnifiedUsageModel(UnifiedUsageOptions{ProfilesToLoad: profiles, ForceLiveRefresh: forceLive})
	loaded := loadQuotasCmdOpts(profiles, nil, false, time.Now())()
	res, nextCmd := m.Update(loaded)
	m = res.(usageTableModel)
	if nextCmd != nil {
		if msg := nextCmd(); msg != nil {
			res, _ = m.Update(msg)
			m = res.(usageTableModel)
		}
	}
	return m
}

// TestUsageRefreshCallsPerWave is the task 07 regression. It exercises the
// real TUI collection commands against a synthetic provider registered in the
// production registry, counting one probe per eligible profile, wave bounds,
// cancellation/timeout release, removed profiles and the accepted summary.
func TestUsageRefreshCallsPerWave(t *testing.T) {
	t.Run("initial query runs once with and without refresh", func(t *testing.T) {
		for _, forceLive := range []bool{false, true} {
			name := "without-refresh"
			if forceLive {
				name = "with-refresh"
			}
			t.Run(name, func(t *testing.T) {
				waveSetupEnv(t)
				codexAutoRefreshState.Lock()
				codexAutoRefreshState.attempted = map[string]time.Time{}
				codexAutoRefreshState.Unlock()
				t.Cleanup(func() {
					codexAutoRefreshState.Lock()
					codexAutoRefreshState.attempted = map[string]time.Time{}
					codexAutoRefreshState.Unlock()
				})
				prov := newWaveProvider("codex")
				waveRegisterProvider(t, prov)
				names := waveNames()
				waveSeedProfiles(t, prov.id, names)
				profiles := waveProfiles(prov.id, names)

				_ = waveRunTUI(t, prov.id, profiles, forceLive)
				for _, profileName := range names {
					if got := prov.callsFor(profileName); got != 1 {
						t.Errorf("forceLive=%v profile=%s probes=%d want 1", forceLive, profileName, got)
					}
				}
			})
		}
	})

	t.Run("nine profiles run in waves of four", func(t *testing.T) {
		waveSetupEnv(t)
		prov := newWaveProvider("usage-wave-test")
		waveRegisterProvider(t, prov)
		names := waveNames()
		waveSeedProfiles(t, prov.id, names)
		for _, name := range names {
			prov.setBehavior(name, waveBlock)
		}
		profiles := waveProfiles(prov.id, names)

		done := make(chan []sdkproviders.ProbeOutcome, 1)
		go func() {
			done <- profile.RefreshUsageBatch(context.Background(), profiles, sdkproviders.BatchOptions{
				MaxConcurrency:  4,
				PerProbeTimeout: 5 * time.Second,
				GlobalTimeout:   15 * time.Second,
			})
		}()

		for wave := 0; wave < 3; wave++ {
			size := 4
			if wave == 2 {
				size = 1
			}
			for i := range size {
				select {
				case <-prov.started:
				case <-time.After(2 * time.Second):
					t.Fatalf("wave %d did not start profile %d", wave, i)
				}
			}
			if wave == 0 {
				select {
				case fifth := <-prov.started:
					t.Fatalf("fifth profile %s started before the first wave released", fifth)
				case <-time.After(120 * time.Millisecond):
				}
			}
			for range size {
				prov.release <- struct{}{}
			}
		}

		var outcomes []sdkproviders.ProbeOutcome
		select {
		case outcomes = <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("RefreshUsageBatch did not finish after every wave released")
		}
		if len(outcomes) != len(names) {
			t.Fatalf("outcomes=%d want %d", len(outcomes), len(names))
		}
		for _, outcome := range outcomes {
			if outcome.Code != sdkproviders.ProbeOK {
				t.Errorf("profile=%s outcome=%s err=%v want OK", outcome.Account.Scope.ProfileID, outcome.Code, outcome.Err)
			}
		}
		for _, name := range names {
			if got := prov.callsFor(name); got != 1 {
				t.Errorf("profile=%s probes=%d want 1", name, got)
			}
		}
		if peak := prov.peakActive(); peak != 4 {
			t.Errorf("peak concurrent probes=%d want 4", peak)
		}
		if active := prov.activeCount(); active != 0 {
			t.Errorf("active probes after batch=%d want 0", active)
		}
	})

	t.Run("canceled batch releases every goroutine", func(t *testing.T) {
		waveSetupEnv(t)
		prov := newWaveProvider("usage-wave-cancel")
		waveRegisterProvider(t, prov)
		names := waveNames()
		waveSeedProfiles(t, prov.id, names)
		for _, name := range names {
			prov.setBehavior(name, waveBlock)
		}
		profiles := waveProfiles(prov.id, names)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan []sdkproviders.ProbeOutcome, 1)
		go func() {
			done <- profile.RefreshUsageBatch(ctx, profiles, sdkproviders.BatchOptions{
				MaxConcurrency:  4,
				PerProbeTimeout: 5 * time.Second,
				GlobalTimeout:   15 * time.Second,
			})
		}()
		for i := range 4 {
			select {
			case <-prov.started:
			case <-time.After(2 * time.Second):
				t.Fatalf("profile %d did not start before cancellation", i)
			}
		}
		cancel()
		select {
		case outcomes := <-done:
			if len(outcomes) != len(names) {
				t.Fatalf("outcomes=%d want %d", len(outcomes), len(names))
			}
			for _, outcome := range outcomes {
				if outcome.Code == sdkproviders.ProbeOK {
					t.Errorf("canceled profile=%s unexpectedly reported OK", outcome.Account.Scope.ProfileID)
				}
			}
		case <-time.After(2 * time.Second):
			t.Fatal("canceled batch left a goroutine blocked")
		}
		if got := prov.activeCount(); got != 0 {
			t.Errorf("active probes after cancel=%d want 0", got)
		}
		probed := 0
		for _, name := range names {
			probed += prov.callsFor(name)
		}
		if probed != 4 {
			t.Errorf("probes after cancel=%d want 4 (only the in-flight wave)", probed)
		}
	})

	t.Run("probe timeout returns ProbeTimeout and releases goroutine", func(t *testing.T) {
		waveSetupEnv(t)
		prov := newWaveProvider("usage-wave-timeout")
		waveRegisterProvider(t, prov)
		waveSeedProfiles(t, prov.id, []string{"slow"})
		prov.setBehavior("slow", waveBlock)
		outcomes := profile.RefreshUsageBatch(context.Background(), waveProfiles(prov.id, []string{"slow"}), sdkproviders.BatchOptions{
			MaxConcurrency:  4,
			PerProbeTimeout: 30 * time.Millisecond,
			GlobalTimeout:   2 * time.Second,
		})
		if len(outcomes) != 1 {
			t.Fatalf("outcomes=%d want 1", len(outcomes))
		}
		if outcomes[0].Code != sdkproviders.ProbeTimeout {
			t.Fatalf("outcome code=%s err=%v want ProbeTimeout", outcomes[0].Code, outcomes[0].Err)
		}
		if got := prov.activeCount(); got != 0 {
			t.Errorf("active probes after timeout=%d want 0", got)
		}
	})

	t.Run("profile removed before collection receives no probe", func(t *testing.T) {
		waveSetupEnv(t)
		prov := newWaveProvider("usage-wave-remove")
		waveRegisterProvider(t, prov)
		names := waveNames()
		waveSeedProfiles(t, prov.id, names)
		profiles := waveProfiles(prov.id, names)

		cmd := refreshAllCmd(profiles, nil, time.Now())
		removeGenerationProfile(t, prov.id, "p9")
		msg := cmd()
		if _, ok := msg.(accountsRefreshedMsg); !ok {
			t.Fatalf("refreshAllCmd returned %T want accountsRefreshedMsg", msg)
		}
		if got := prov.callsFor("p9"); got != 0 {
			t.Errorf("removed profile p9 received %d probe(s), want 0", got)
		}
		for _, name := range names[:len(names)-1] {
			if got := prov.callsFor(name); got != 1 {
				t.Errorf("profile=%s probes=%d want 1", name, got)
			}
		}
	})

	t.Run("summary matches accepted ProbeOutcome results", func(t *testing.T) {
		waveSetupEnv(t)
		prov := newWaveProvider("usage-wave-summary")
		waveRegisterProvider(t, prov)
		names := []string{"u1", "u2", "c1", "l1", "a1", "n1", "k1", "t1", "f1"}
		behaviors := map[string]waveBehavior{
			"u1": waveUpdated, "u2": waveUpdated,
			"c1": waveCached,
			"l1": waveLimited,
			"a1": waveAuth,
			"n1": waveUnsupported,
			"k1": waveLocked,
			"t1": waveTimeoutText,
			"f1": waveFailed,
		}
		waveSeedProfiles(t, prov.id, names)
		for name, behavior := range behaviors {
			prov.setBehavior(name, behavior)
		}
		profiles := waveProfiles(prov.id, names)

		m := waveRunTUI(t, prov.id, profiles, false)
		for _, name := range names {
			if got := prov.callsFor(name); got != 1 {
				t.Errorf("profile=%s probes=%d want 1", name, got)
			}
		}
		for _, want := range []string{
			"2 atualizadas",
			"1 sem leitura nova",
			"1 limitada",
			"1 sem login",
			"1 sem suporte",
			"3 com falha",
		} {
			if !strings.Contains(m.statusMsg, want) {
				t.Errorf("summary %q misses %q", m.statusMsg, want)
			}
		}
	})
}
