package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/usagegen"
)

// generationProvider keeps the fixture provider id out of the shipped catalog:
// ProfileRoot is provider-agnostic, so a synthetic id cannot resolve a real
// host profile or credential.
const generationProvider = "usage-generation-test"

func createGenerationProfile(t *testing.T, provider, name string) {
	t.Helper()
	if _, err := createProfileRecord(context.Background(), sdkproviders.ProfileRegistration{
		OwnerID:    "local",
		ProviderID: provider,
		Label:      name,
	}); err != nil {
		t.Fatalf("create %s:%s: %v", provider, name, err)
	}
}

func generationSnapshot(provider, name, account, label string, fetchedAt time.Time) model.UsageSnapshot {
	remaining := 80.0
	return model.UsageSnapshot{
		ProviderID: provider,
		ProfileID:  name,
		Status:     model.UsageLive,
		Source:     model.SourceCLIOutput,
		Confidence: model.UsageConfidenceHigh,
		FetchedAt:  fetchedAt,
		Account:    account,
		ModelName:  label,
		Windows: []model.UsageWindow{{
			Kind:             "weekly",
			RemainingPercent: &remaining,
		}},
	}
}

func readPersistedUsage(t *testing.T, provider, name string) (model.UsageSnapshot, bool) {
	t.Helper()
	root, err := Root(provider, name)
	if err != nil {
		t.Fatalf("profile root %s:%s: %v", provider, name, err)
	}
	data, err := os.ReadFile(filepath.Join(root, "usage.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return model.UsageSnapshot{}, false
		}
		t.Fatalf("read usage.json: %v", err)
	}
	var snap model.UsageSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatalf("decode usage.json: %v", err)
	}
	return snap, true
}

func mustAccountScope(t *testing.T, provider, name, identity string) model.AccountScope {
	t.Helper()
	scope, err := AccountScope(provider, name, identity)
	if err != nil {
		t.Fatalf("account scope %s:%s: %v", provider, name, err)
	}
	if !scope.Verifiable() {
		t.Fatalf("account scope %s:%s is not verifiable: %+v", provider, name, scope)
	}
	return scope
}

// TestUsageRecreatedProfileRejectsLateWrite is the regression for a read that
// finishes after the profile was removed and recreated under the same name. The
// late observation must not reach the cache, and reopening the cache must not
// resurrect it for the new generation.
func TestUsageRecreatedProfileRejectsLateWrite(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "work"
	createGenerationProfile(t, generationProvider, name)

	oldScope := mustAccountScope(t, generationProvider, name, "same@example.test")
	engine := quota.NewEngine(quota.DefaultTTL)
	if err := saveUsageForScopeCurrent(engine, oldScope, generationSnapshot(generationProvider, name, "same@example.test", "old-read", time.Now())); err != nil {
		t.Fatalf("first write for the current generation must succeed: %v", err)
	}
	if _, found := readPersistedUsage(t, generationProvider, name); !found {
		t.Fatal("first write must be persisted")
	}

	if err := Delete(generationProvider, name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	createGenerationProfile(t, generationProvider, name)

	newScope := mustAccountScope(t, generationProvider, name, "same@example.test")
	if newScope.AccountID == oldScope.AccountID {
		t.Fatalf("recreated profile reuses the previous account id: %+v", newScope)
	}
	if newScope.Key() == oldScope.Key() {
		t.Fatal("recreated profile must expose a distinct generation key")
	}

	err := saveUsageForScopeCurrent(engine, oldScope, generationSnapshot(generationProvider, name, "same@example.test", "late-read", time.Now()))
	if !errors.Is(err, ErrUsageGenerationSuperseded) {
		t.Fatalf("late write for a recreated profile must be rejected, got %v", err)
	}

	// Reopening the cache must not surface the observation of the previous
	// generation, neither by name nor by the new account scope.
	if snap, found := readPersistedUsage(t, generationProvider, name); found {
		t.Fatalf("late write resurrected the previous observation: %+v", snap)
	}
	reopened := quota.NewEngine(quota.LastKnownTTL)
	if snap, found := reopened.GetCachedUsage(generationProvider, name); found {
		t.Fatalf("reopened cache served a recreated profile: %+v", snap)
	}
	if snap, found := reopened.GetCachedUsageForScope(newScope); found {
		t.Fatalf("reopened cache attributed the old observation to the new scope: %+v", snap)
	}
}

// TestUsageDeletedProfileDoesNotRecreateRoot proves a late write for a removed
// profile cannot recreate its directory (quota.SaveUsage creates directories).
func TestUsageDeletedProfileDoesNotRecreateRoot(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "gone"
	createGenerationProfile(t, generationProvider, name)
	scope := mustAccountScope(t, generationProvider, name, "gone@example.test")

	if err := Delete(generationProvider, name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	err := saveUsageForScopeCurrent(quota.NewEngine(quota.DefaultTTL), scope, generationSnapshot(generationProvider, name, "gone@example.test", "late", time.Now()))
	if !errors.Is(err, ErrUsageGenerationSuperseded) {
		t.Fatalf("write for a deleted profile must be rejected, got %v", err)
	}
	if Exists(generationProvider, name) {
		t.Fatal("late write recreated profile metadata")
	}
	root, err := Root(generationProvider, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(root); !os.IsNotExist(statErr) {
		t.Fatalf("late write recreated the profile root (%v)", statErr)
	}
}

// TestUsageLoginKeepsNewGenerationWritable proves the guard is a generation
// check, not a rejection of any identity change: the observation of the
// previous credentials is discarded, and the new login persists normally.
func TestUsageLoginKeepsNewGenerationWritable(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "login"
	createGenerationProfile(t, generationProvider, name)

	first := mustAccountScope(t, generationProvider, name, "first@example.test")
	engine := quota.NewEngine(quota.DefaultTTL)
	if err := saveUsageForScopeCurrent(engine, first, generationSnapshot(generationProvider, name, "first@example.test", "first", time.Now())); err != nil {
		t.Fatalf("write for the first identity: %v", err)
	}

	second := mustAccountScope(t, generationProvider, name, "second@example.test")
	if second.Key() == first.Key() {
		t.Fatal("login must produce a new generation key")
	}
	err := saveUsageForScopeCurrent(engine, first, generationSnapshot(generationProvider, name, "first@example.test", "stale-login", time.Now()))
	if !errors.Is(err, ErrUsageGenerationSuperseded) {
		t.Fatalf("write captured before the login must be rejected, got %v", err)
	}

	fresh := generationSnapshot(generationProvider, name, "second@example.test", "second", time.Now())
	if err := saveUsageForScopeCurrent(engine, second, fresh); err != nil {
		t.Fatalf("write for the new identity must succeed: %v", err)
	}
	got, found := quota.NewEngine(quota.DefaultTTL).GetCachedUsageForScope(second)
	if !found {
		t.Fatal("new identity observation must be readable")
	}
	if got.ModelName != "second" || got.AccountScope.Key() != second.Key() {
		t.Fatalf("cached observation belongs to the wrong generation: %+v", got)
	}
}

// TestUsageRenameInvalidatesOldGeneration covers renaming: the old name no
// longer owns a profile root, so a read captured before the rename must not
// recreate it.
func TestUsageRenameInvalidatesOldGeneration(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const oldName, newName = "old-name", "new-name"
	createGenerationProfile(t, generationProvider, oldName)
	scope := mustAccountScope(t, generationProvider, oldName, "rename@example.test")

	if err := Rename(generationProvider, oldName, newName); err != nil {
		t.Fatalf("rename: %v", err)
	}
	err := saveUsageForScopeCurrent(quota.NewEngine(quota.DefaultTTL), scope, generationSnapshot(generationProvider, oldName, "rename@example.test", "late", time.Now()))
	if !errors.Is(err, ErrUsageGenerationSuperseded) {
		t.Fatalf("write for a renamed profile must be rejected, got %v", err)
	}
	if Exists(generationProvider, oldName) {
		t.Fatal("late write recreated the renamed profile metadata")
	}
	root, err := Root(generationProvider, oldName)
	if err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(root); !os.IsNotExist(statErr) {
		t.Fatalf("late write recreated the renamed profile root (%v)", statErr)
	}
	if !Exists(generationProvider, newName) {
		t.Fatal("rename must preserve the destination profile")
	}
}

// TestUsageEqualGenerationKeepsCacheWritable covers the common case: two reads
// of the same generation must both persist, newest last.
func TestUsageEqualGenerationKeepsCacheWritable(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "same"
	createGenerationProfile(t, generationProvider, name)
	scope := mustAccountScope(t, generationProvider, name, "same@example.test")
	engine := quota.NewEngine(quota.DefaultTTL)

	firstRead := generationSnapshot(generationProvider, name, "same@example.test", "first", time.Now().Add(-time.Minute))
	secondRead := generationSnapshot(generationProvider, name, "same@example.test", "second", time.Now())
	if err := saveUsageForScopeCurrent(engine, scope, firstRead); err != nil {
		t.Fatalf("first write: %v", err)
	}
	if err := saveUsageForScopeCurrent(engine, scope, secondRead); err != nil {
		t.Fatalf("second write for the same generation must succeed: %v", err)
	}
	got, found := engine.GetCachedUsageForScope(scope)
	if !found || got.ModelName != "second" {
		t.Fatalf("cache did not keep the newest observation of the same generation: %+v", got)
	}
}

// TestUsagePartialBatchPersistsOnlyCurrentGenerations covers a batch refresh
// whose profiles are recreated mid-flight: only the still-current accounts are
// written, so one stale account cannot drop or overwrite the fresh ones.
func TestUsagePartialBatchPersistsOnlyCurrentGenerations(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const current, recreated = "current", "recreated"
	createGenerationProfile(t, generationProvider, current)
	createGenerationProfile(t, generationProvider, recreated)

	scopes := map[string]model.AccountScope{
		current:   mustAccountScope(t, generationProvider, current, "current@example.test"),
		recreated: mustAccountScope(t, generationProvider, recreated, "recreated@example.test"),
	}

	// The batch was captured before the recreation.
	batched := make(map[string]model.AccountScope, len(scopes))
	for name, scope := range scopes {
		batched[name] = scope
	}
	if err := Delete(generationProvider, recreated); err != nil {
		t.Fatalf("delete: %v", err)
	}
	createGenerationProfile(t, generationProvider, recreated)
	newScope := mustAccountScope(t, generationProvider, recreated, "recreated@example.test")

	engine := quota.NewEngine(quota.DefaultTTL)
	var staleErr error
	for _, name := range []string{current, recreated} {
		err := saveUsageForScopeCurrent(engine, batched[name], generationSnapshot(generationProvider, name, "batch@example.test", "batch-"+name, time.Now()))
		if name == recreated {
			staleErr = err
			continue
		}
		if err != nil {
			t.Fatalf("batch write for a current generation failed: %v", err)
		}
	}
	if !errors.Is(staleErr, ErrUsageGenerationSuperseded) {
		t.Fatalf("batch write for the recreated profile must be rejected, got %v", staleErr)
	}
	if _, found := quota.NewEngine(quota.DefaultTTL).GetCachedUsageForScope(scopes[current]); !found {
		t.Fatal("partial batch must persist the account that stayed current")
	}
	if _, found := readPersistedUsage(t, generationProvider, recreated); found {
		t.Fatal("partial batch persisted an observation for the recreated generation")
	}
	if _, found := quota.NewEngine(quota.LastKnownTTL).GetCachedUsageForScope(newScope); found {
		t.Fatal("recreated account inherited the batched observation")
	}
}

// TestUsageGenerationRaceNeverResurrectsProfile interleaves writes with a
// deletion plus recreation. Whatever the order, the persisted cache may only
// belong to the new generation; a stale writer must never pass revalidation.
func TestUsageGenerationRaceNeverResurrectsProfile(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "racy"
	createGenerationProfile(t, generationProvider, name)
	oldScope := mustAccountScope(t, generationProvider, name, "same@example.test")

	const writers = 6
	const writesPerWriter = 12
	start := make(chan struct{})
	newScopeCh := make(chan model.AccountScope, 1)
	var wg sync.WaitGroup

	for writer := range writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			engine := quota.NewEngine(quota.DefaultTTL)
			for i := range writesPerWriter {
				snap := generationSnapshot(generationProvider, name, "same@example.test", fmt.Sprintf("stale-%d-%d", writer, i), time.Now())
				err := saveUsageForScopeCurrent(engine, oldScope, snap)
				if err != nil && !errors.Is(err, ErrUsageGenerationSuperseded) {
					t.Errorf("unexpected write error: %v", err)
					return
				}
			}
		}()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		<-start
		if err := Delete(generationProvider, name); err != nil {
			t.Errorf("delete: %v", err)
			return
		}
		if _, err := createProfileRecord(context.Background(), sdkproviders.ProfileRegistration{
			OwnerID:    "local",
			ProviderID: generationProvider,
			Label:      name,
		}); err != nil {
			t.Errorf("recreate: %v", err)
			return
		}
		scope, err := AccountScope(generationProvider, name, "same@example.test")
		if err != nil {
			t.Errorf("scope after recreate: %v", err)
			return
		}
		newScopeCh <- scope
	}()

	close(start)
	wg.Wait()
	close(newScopeCh)

	newScope, ok := <-newScopeCh
	if !ok {
		t.Fatal("recreation did not produce a generation")
	}
	if newScope.AccountID == oldScope.AccountID {
		t.Fatalf("recreated profile reused the old account id: %+v", newScope)
	}
	if snap, found := readPersistedUsage(t, generationProvider, name); found {
		if snap.AccountScope.AccountID != newScope.AccountID {
			t.Fatalf("stale writer persisted into the recreated profile: %+v", snap.AccountScope)
		}
		if snap.AccountScope.Key() != newScope.Key() {
			t.Fatalf("persisted scope is not the current generation: %+v want %+v", snap.AccountScope, newScope)
		}
	}
}

// blockingUsageProvider lets a test hold a live refresh open while the profile
// is removed, recreated or re-authenticated.
type blockingUsageProvider struct {
	id      model.ProviderID
	email   string
	entered chan struct{}
	release chan struct{}
	mu      sync.Mutex
	once    sync.Once
}

func newBlockingUsageProvider(id model.ProviderID, email string) *blockingUsageProvider {
	return &blockingUsageProvider{
		id:      id,
		email:   email,
		entered: make(chan struct{}, 1),
		release: make(chan struct{}),
	}
}

func (p *blockingUsageProvider) ID() model.ProviderID { return p.id }
func (p *blockingUsageProvider) Name() string         { return string(p.id) }

func (p *blockingUsageProvider) Detect(context.Context) model.DetectionResult {
	return model.DetectionResult{Installed: true}
}

func (p *blockingUsageProvider) Capabilities() model.Capabilities {
	return model.Capabilities{Usage: true, Login: true}
}

func (p *blockingUsageProvider) Prepare(context.Context, model.Profile) error { return nil }

func (p *blockingUsageProvider) Run(context.Context, model.Profile, []string) (model.Failure, error) {
	return model.Failure{}, nil
}

func (p *blockingUsageProvider) Login(context.Context, model.Profile) error  { return nil }
func (p *blockingUsageProvider) Logout(context.Context, model.Profile) error { return nil }

func (p *blockingUsageProvider) currentEmail() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.email
}

func (p *blockingUsageProvider) setEmail(email string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.email = email
}

func (p *blockingUsageProvider) InspectAuth(context.Context, model.Profile) model.AccountInfo {
	return model.AccountInfo{
		Authenticated: true,
		Health:        model.HealthHealthy,
		Email:         p.currentEmail(),
		Status:        "authenticated",
	}
}

func (p *blockingUsageProvider) RefreshUsage(_ context.Context, profile model.Profile) model.UsageSnapshot {
	p.once.Do(func() { p.entered <- struct{}{} })
	<-p.release
	email := p.currentEmail()
	return generationSnapshot(string(p.id), profile.Name, email, "live-"+email, time.Now())
}

func registerBlockingProvider(t *testing.T, p *blockingUsageProvider) {
	t.Helper()
	registry := Registry()
	if err := registry.Register(p); err != nil {
		t.Fatalf("register provider: %v", err)
	}
	t.Cleanup(func() { registry.Unregister(string(p.id)) })
}

// TestUsageLiveRefreshDiscardedWhenProfileRecreated exercises the real read
// path: a provider probe blocked while the profile is removed and recreated.
// The late answer must be neither persisted nor returned as current evidence.
func TestUsageLiveRefreshDiscardedWhenProfileRecreated(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "work"
	prov := newBlockingUsageProvider(generationProvider, "same@example.test")
	registerBlockingProvider(t, prov)
	createGenerationProfile(t, generationProvider, name)
	mustAccountScope(t, generationProvider, name, "same@example.test")

	result := make(chan model.UsageSnapshot, 1)
	go func() {
		result <- RefreshUsageSnapshotContext(context.Background(), generationProvider, name)
	}()

	select {
	case <-prov.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("provider probe never started")
	}

	if err := Delete(generationProvider, name); err != nil {
		t.Fatalf("delete during probe: %v", err)
	}
	createGenerationProfile(t, generationProvider, name)
	newScope := mustAccountScope(t, generationProvider, name, "same@example.test")
	close(prov.release)

	snap := <-result
	if snap.Status != model.UsageUnknown {
		t.Fatalf("late refresh must return UNKNOWN instead of a stale observation: %+v", snap)
	}
	if persisted, found := readPersistedUsage(t, generationProvider, name); found {
		t.Fatalf("late refresh persisted evidence for the recreated profile: %+v", persisted)
	}
	if persisted, found := quota.NewEngine(quota.LastKnownTTL).GetCachedUsageForScope(newScope); found {
		t.Fatalf("recreated profile inherited the previous cache: %+v", persisted)
	}
}

// TestUsageLiveRefreshDiscardedWhenIdentityChanges exercises a login that lands
// during a probe: the observation of the previous credentials is not persisted,
// and the next read under the new identity is persisted normally.
func TestUsageLiveRefreshDiscardedWhenIdentityChanges(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "login"
	prov := newBlockingUsageProvider(generationProvider, "first@example.test")
	registerBlockingProvider(t, prov)
	createGenerationProfile(t, generationProvider, name)
	mustAccountScope(t, generationProvider, name, "first@example.test")

	result := make(chan model.UsageSnapshot, 1)
	go func() {
		result <- RefreshUsageSnapshotContext(context.Background(), generationProvider, name)
	}()
	select {
	case <-prov.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("provider probe never started")
	}

	// The operator logs in as another account while the probe is running.
	prov.setEmail("second@example.test")
	second := mustAccountScope(t, generationProvider, name, "second@example.test")
	close(prov.release)

	snap := <-result
	if snap.Status != model.UsageUnknown {
		t.Fatalf("refresh captured before the login must not return stale evidence: %+v", snap)
	}
	if persisted, found := readPersistedUsage(t, generationProvider, name); found {
		t.Fatalf("refresh captured before the login persisted: %+v", persisted)
	}

	// A read started after the login owns the new generation and must persist.
	if err := saveUsageForScopeCurrent(quota.NewEngine(quota.DefaultTTL), second, generationSnapshot(generationProvider, name, "second@example.test", "after-login", time.Now())); err != nil {
		t.Fatalf("post-login write must succeed: %v", err)
	}
	persisted, found := readPersistedUsage(t, generationProvider, name)
	if !found {
		t.Fatal("post-login observation must be persisted")
	}
	if persisted.AccountScope.Key() != second.Key() || persisted.Account != "second@example.test" {
		t.Fatalf("persisted observation belongs to the wrong identity: %+v", persisted)
	}
}

// TestReadProfileGenerationNeverCreatesProfiles keeps the capture cheap and
// side-effect free: an unknown profile must stay unknown.
func TestReadProfileGenerationNeverCreatesProfiles(t *testing.T) {
	setupIsolatedProfileEnv(t)
	if scope, ok := ReadProfileGeneration(generationProvider, "absent"); ok {
		t.Fatalf("absent profile reported a generation: %+v", scope)
	}
	root, err := Root(generationProvider, "absent")
	if err != nil {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(root); !os.IsNotExist(statErr) {
		t.Fatalf("capture created a profile root (%v)", statErr)
	}
}

// TestCaptureUsageGenerationNormalizesLegacyRecord covers records written
// before identity versions were durable. They carry an account id but an empty
// version: capturing them must normalize the durable record so interactive
// reads get a verifiable scope instead of losing their scoped cache.
func TestCaptureUsageGenerationNormalizesLegacyRecord(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "legacy-version"
	email := "legacy@example.test"
	createGenerationProfile(t, generationProvider, name)
	if _, err := AccountScope(generationProvider, name, email); err != nil {
		t.Fatal(err)
	}
	root, err := Root(generationProvider, name)
	if err != nil {
		t.Fatal(err)
	}
	legacy := fmt.Sprintf(`{"account_id":"legacy-account","identity":%q}`, email)
	if err := os.WriteFile(filepath.Join(root, "account-scope.json"), []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}

	generation := CaptureUsageGeneration(generationProvider, name)
	if !generation.Known {
		t.Fatalf("legacy account id must still anchor the generation: %+v", generation)
	}
	if !generation.Scope.Verifiable() || generation.Scope.IdentityVersion == "" {
		t.Fatalf("capture left a legacy record without a verifiable version: %+v", generation.Scope)
	}

	scope, ok := usageScope(generationProvider, name, email, generation, true)
	if !ok || !scope.Verifiable() {
		t.Fatalf("interactive read lost its scoped cache after normalization: %+v ok=%v", scope, ok)
	}
	if err := saveUsageForScopeCurrent(quota.NewEngine(quota.DefaultTTL), scope, generationSnapshot(generationProvider, name, email, "normalized", time.Now())); err != nil {
		t.Fatalf("normalized generation must persist: %v", err)
	}
	if _, found := readPersistedUsage(t, generationProvider, name); !found {
		t.Fatal("scoped cache was not written for the normalized generation")
	}
}

// TestPersistUsageForScopeRejectsSupersededGeneration covers the shared
// boundary used by the quota engine, BatchFetch and the adapters: the guard is
// engine-agnostic, so a stale probe result cannot be cached through it either.
func TestPersistUsageForScopeRejectsSupersededGeneration(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "boundary"
	createGenerationProfile(t, generationProvider, name)
	oldScope := mustAccountScope(t, generationProvider, name, "boundary@example.test")

	engine := quota.NewEngine(quota.DefaultTTL)
	if err := engine.PersistUsageForScope(oldScope, generationSnapshot(generationProvider, name, "boundary@example.test", "first", time.Now())); err != nil {
		t.Fatalf("current generation must persist through the shared boundary: %v", err)
	}

	if err := Delete(generationProvider, name); err != nil {
		t.Fatalf("delete: %v", err)
	}
	createGenerationProfile(t, generationProvider, name)
	current := mustAccountScope(t, generationProvider, name, "boundary@example.test")

	err := engine.PersistUsageForScope(oldScope, generationSnapshot(generationProvider, name, "boundary@example.test", "late", time.Now()))
	if !errors.Is(err, usagegen.ErrSuperseded) {
		t.Fatalf("shared boundary accepted a superseded generation: %v", err)
	}
	if _, found := readPersistedUsage(t, generationProvider, name); found {
		t.Fatal("superseded write reached the recreated profile")
	}
	if err := engine.PersistUsageForScope(current, generationSnapshot(generationProvider, name, "boundary@example.test", "fresh", time.Now())); err != nil {
		t.Fatalf("current generation must stay writable: %v", err)
	}
	persisted, found := readPersistedUsage(t, generationProvider, name)
	if !found || persisted.AccountScope.Key() != current.Key() {
		t.Fatalf("fresh observation was not persisted for the current generation: %+v", persisted)
	}
}

// TestBatchFetchDropsSupersededAccounts proves the batch path applies the same
// generation rule: accounts recreated mid-flight are neither cached nor returned
// as current evidence, while the untouched account is persisted normally.
func TestBatchFetchDropsSupersededAccounts(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const currentName, recreatedName = "batch-current", "batch-recreated"
	createGenerationProfile(t, generationProvider, currentName)
	createGenerationProfile(t, generationProvider, recreatedName)

	currentScope := mustAccountScope(t, generationProvider, currentName, "current@example.test")
	recreatedScope := mustAccountScope(t, generationProvider, recreatedName, "recreated@example.test")

	// The batch captured the scope of the profile that is recreated mid-flight.
	if err := Delete(generationProvider, recreatedName); err != nil {
		t.Fatalf("delete: %v", err)
	}
	createGenerationProfile(t, generationProvider, recreatedName)
	newScope := mustAccountScope(t, generationProvider, recreatedName, "recreated@example.test")

	profiles := []model.Profile{
		{Provider: generationProvider, Name: currentName, AccountScope: currentScope},
		{Provider: generationProvider, Name: recreatedName, AccountScope: recreatedScope},
	}
	engine := quota.NewEngine(quota.DefaultTTL)
	results := engine.BatchFetch(context.Background(), profiles, func(_ context.Context, p model.Profile) model.UsageSnapshot {
		return generationSnapshot(p.Provider, p.Name, "batch@example.test", "probe-"+p.Name, time.Now())
	}, 2)

	if snap, ok := results[recreatedScope.Key()]; ok && snap.Status != model.UsageUnknown {
		t.Fatalf("batch returned stale evidence for a superseded generation: %+v", snap)
	}
	if _, found := readPersistedUsage(t, generationProvider, recreatedName); found {
		t.Fatal("batch persisted an observation for the recreated generation")
	}
	if _, found := quota.NewEngine(quota.LastKnownTTL).GetCachedUsageForScope(newScope); found {
		t.Fatal("recreated profile inherited the batched observation")
	}
	if snap, ok := results[currentScope.Key()]; !ok || snap.Status != model.UsageLive {
		t.Fatalf("batch dropped the still-current account: %+v", results)
	}
	if _, found := quota.NewEngine(quota.DefaultTTL).GetCachedUsageForScope(currentScope); !found {
		t.Fatal("batch did not persist the still-current account")
	}
}

// seedLegacyIdentityRecord rewrites the durable identity record of an existing
// profile root. An empty record removes account-scope.json: that is the layout
// of a root created before usage generations were tracked, where the profile
// exists but no account id was ever recorded.
func seedLegacyIdentityRecord(t *testing.T, provider, name, record string) {
	t.Helper()
	root, err := Root(provider, name)
	if err != nil {
		t.Fatalf("profile root %s:%s: %v", provider, name, err)
	}
	path := filepath.Join(root, "account-scope.json")
	if record == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			t.Fatalf("remove legacy record %s:%s: %v", provider, name, err)
		}
		return
	}
	if err := os.WriteFile(path, []byte(record+"\n"), 0o600); err != nil {
		t.Fatalf("rewrite legacy record %s:%s: %v", provider, name, err)
	}
}

// countingUsageProvider counts live probes and can act once from the identity
// inspection the batch performs before it revalidates a generation, which is
// exactly the window a concurrent removal/recreation occupies.
type countingUsageProvider struct {
	id        model.ProviderID
	mu        sync.Mutex
	email     string
	probes    int
	inspects  int
	onInspect func()
}

func (p *countingUsageProvider) ID() model.ProviderID { return p.id }
func (p *countingUsageProvider) Name() string         { return string(p.id) }

func (p *countingUsageProvider) Detect(context.Context) model.DetectionResult {
	return model.DetectionResult{Installed: true}
}

func (p *countingUsageProvider) Capabilities() model.Capabilities {
	return model.Capabilities{Usage: true, Login: true}
}

func (p *countingUsageProvider) Prepare(context.Context, model.Profile) error { return nil }

func (p *countingUsageProvider) Run(context.Context, model.Profile, []string) (model.Failure, error) {
	return model.Failure{}, nil
}

func (p *countingUsageProvider) Login(context.Context, model.Profile) error  { return nil }
func (p *countingUsageProvider) Logout(context.Context, model.Profile) error { return nil }

func (p *countingUsageProvider) InspectAuth(context.Context, model.Profile) model.AccountInfo {
	p.mu.Lock()
	p.inspects++
	hook := p.onInspect
	p.onInspect = nil
	p.mu.Unlock()
	if hook != nil {
		hook()
	}
	p.mu.Lock()
	email := p.email
	p.mu.Unlock()
	return model.AccountInfo{
		Authenticated: true,
		Health:        model.HealthHealthy,
		Email:         email,
		Status:        "synthetic authenticated",
	}
}

func (p *countingUsageProvider) RefreshUsage(_ context.Context, profile model.Profile) model.UsageSnapshot {
	p.mu.Lock()
	p.probes++
	email := p.email
	p.mu.Unlock()
	return generationSnapshot(string(p.id), profile.Name, email, "live-"+profile.Name, time.Now())
}

func (p *countingUsageProvider) probeCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.probes
}

func registerCountingProvider(t *testing.T, p *countingUsageProvider) {
	t.Helper()
	registry := Registry()
	if err := registry.Register(p); err != nil {
		t.Fatalf("register provider: %v", err)
	}
	t.Cleanup(func() { registry.Unregister(string(p.id)) })
}

// legacyGenerationCase describes the on-disk identity state before dispatch:
// no record, or a record missing its account ID with an empty or initialized
// identity version. Capture anchors each case before any probe is scheduled.
type legacyGenerationCase struct {
	name   string
	record string
	known  bool
}

func legacyGenerationCases() []legacyGenerationCase {
	return []legacyGenerationCase{
		{name: "no identity record", record: "", known: false},
		{name: "empty account id and empty version", record: `{"account_id":"","identity_version":""}`, known: true},
		{name: "empty account id with initialized version", record: `{"account_id":"","identity_version":"1"}`, known: true},
	}
}

// TestUsageBatchRefusesLegacyGenerationRecreatedBeforeProbe verifies that a
// root with legacy identity metadata is anchored before dispatch. Recreating
// it during identity inspection must never probe the replacement generation.
func TestUsageBatchRefusesLegacyGenerationRecreatedBeforeProbe(t *testing.T) {
	for _, tc := range legacyGenerationCases() {
		t.Run(tc.name, func(t *testing.T) {
			setupIsolatedProfileEnv(t)
			const name = "legacy"
			createGenerationProfile(t, generationProvider, name)
			seedLegacyIdentityRecord(t, generationProvider, name, tc.record)

			before, known := ReadProfileGeneration(generationProvider, name)
			if before.AccountID != "" || known != tc.known {
				t.Fatalf("legacy fixture: known=%v scope=%+v", known, before)
			}
			dispatch := CaptureUsageGeneration(generationProvider, name)
			if !dispatch.Known || dispatch.Scope.AccountID == "" {
				t.Fatalf("legacy root was not anchored before dispatch: %+v", dispatch)
			}

			prov := &countingUsageProvider{id: generationProvider, email: "recreated@example.test"}
			// The identity inspection runs inside the window between the
			// dispatch capture and the revalidation, so this mutates the root
			// exactly where a concurrent writer would.
			prov.onInspect = func() {
				if err := Delete(generationProvider, name); err != nil {
					t.Fatalf("delete before recreation: %v", err)
				}
				createGenerationProfile(t, generationProvider, name)
				mustAccountScope(t, generationProvider, name, "recreated@example.test")
			}
			registerCountingProvider(t, prov)

			key := generationProvider + ":" + name
			outcomes := RefreshUsageBatchFrom(context.Background(),
				[]model.Profile{{Provider: generationProvider, Name: name}},
				map[string]UsageGeneration{key: dispatch},
				sdkproviders.BatchOptions{MaxConcurrency: 1, PerProbeTimeout: 2 * time.Second, GlobalTimeout: 5 * time.Second})

			if got := prov.probeCount(); got != 0 {
				t.Fatalf("batch probed the recreated generation %d time(s); want 0", got)
			}
			for _, outcome := range outcomes {
				if outcome.Code == sdkproviders.ProbeOK {
					t.Fatalf("batch reported a successful probe of the recreated generation: %+v", outcome)
				}
			}
			if persisted, found := readPersistedUsage(t, generationProvider, name); found {
				t.Fatalf("the recreated generation received probe evidence: %+v", persisted)
			}
		})
	}
}

// TestUsageBatchProbesUnchangedLegacyGeneration keeps the adoption contract
// alive: a legacy root that nobody replaced is still probed, so the refusal
// above cannot be satisfied by rejecting every generation without an account
// id.
func TestUsageBatchProbesUnchangedLegacyGeneration(t *testing.T) {
	for _, tc := range legacyGenerationCases() {
		t.Run(tc.name, func(t *testing.T) {
			setupIsolatedProfileEnv(t)
			const name = "legacy"
			createGenerationProfile(t, generationProvider, name)
			seedLegacyIdentityRecord(t, generationProvider, name, tc.record)

			dispatch := CaptureUsageGeneration(generationProvider, name)
			if !dispatch.Known || dispatch.Scope.AccountID == "" {
				t.Fatalf("legacy root was not anchored before dispatch: %+v", dispatch)
			}

			prov := &countingUsageProvider{id: generationProvider, email: "legacy@example.test"}
			registerCountingProvider(t, prov)

			key := generationProvider + ":" + name
			outcomes := RefreshUsageBatchFrom(context.Background(),
				[]model.Profile{{Provider: generationProvider, Name: name}},
				map[string]UsageGeneration{key: dispatch},
				sdkproviders.BatchOptions{MaxConcurrency: 1, PerProbeTimeout: 2 * time.Second, GlobalTimeout: 5 * time.Second})

			if got := prov.probeCount(); got != 1 {
				t.Fatalf("an unchanged legacy generation must be probed once, got %d", got)
			}
			if len(outcomes) != 1 || outcomes[0].Code != sdkproviders.ProbeOK {
				t.Fatalf("unchanged legacy generation was not refreshed: %+v", outcomes)
			}
			if persisted, found := readPersistedUsage(t, generationProvider, name); !found {
				t.Fatal("unchanged legacy generation did not persist its observation")
			} else if persisted.Status != model.UsageLive {
				t.Fatalf("persisted observation is not the probed evidence: %+v", persisted)
			}
		})
	}
}

func TestUsageBatchDoesNotRewriteReplacementIdentity(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "legacy-identity"
	createGenerationProfile(t, generationProvider, name)
	seedLegacyIdentityRecord(t, generationProvider, name, "")
	generation := CaptureUsageGeneration(generationProvider, name)

	var replacementRecord []byte
	prov := &countingUsageProvider{id: generationProvider, email: "stale@example.test"}
	prov.onInspect = func() {
		if err := Delete(generationProvider, name); err != nil {
			t.Fatal(err)
		}
		createGenerationProfile(t, generationProvider, name)
		mustAccountScope(t, generationProvider, name, "replacement@example.test")
		root, err := Root(generationProvider, name)
		if err != nil {
			t.Fatal(err)
		}
		replacementRecord, err = os.ReadFile(filepath.Join(root, "account-scope.json"))
		if err != nil {
			t.Fatal(err)
		}
	}
	registerCountingProvider(t, prov)
	key := generationProvider + ":" + name
	RefreshUsageBatchFrom(context.Background(),
		[]model.Profile{{Provider: generationProvider, Name: name}},
		map[string]UsageGeneration{key: generation},
		sdkproviders.BatchOptions{MaxConcurrency: 1, PerProbeTimeout: 2 * time.Second, GlobalTimeout: 5 * time.Second})

	root, err := Root(generationProvider, name)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join(root, "account-scope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(replacementRecord, after) {
		t.Fatalf("stale inspection rewrote the replacement identity: before=%s after=%s", replacementRecord, after)
	}
	if prov.probeCount() != 0 {
		t.Fatal("stale request probed the replacement profile")
	}
}

func TestPersistUsageReturnsUnknownForReplacedGeneration(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "superseded-at-save"
	createGenerationProfile(t, generationProvider, name)
	scope := mustAccountScope(t, generationProvider, name, "old@example.test")
	snapshot := generationSnapshot(generationProvider, name, "old@example.test", "old", time.Now())
	if err := Delete(generationProvider, name); err != nil {
		t.Fatal(err)
	}
	createGenerationProfile(t, generationProvider, name)
	mustAccountScope(t, generationProvider, name, "new@example.test")

	got := persistUsageSnapshot(quota.NewEngine(quota.DefaultTTL), scope, snapshot)
	if got.Status != model.UsageUnknown || got.Source != model.SourceNone {
		t.Fatalf("a superseded observation must not be returned as current: %+v", got)
	}
	if _, found := readPersistedUsage(t, generationProvider, name); found {
		t.Fatal("the replacement profile received the old observation")
	}
}

func TestUsageReadDoesNotRewriteReplacementIdentity(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "single-read-identity"
	createGenerationProfile(t, generationProvider, name)
	mustAccountScope(t, generationProvider, name, "old@example.test")

	var replacementRecord []byte
	prov := &countingUsageProvider{id: generationProvider, email: "stale@example.test"}
	prov.onInspect = func() {
		if err := Delete(generationProvider, name); err != nil {
			t.Fatal(err)
		}
		createGenerationProfile(t, generationProvider, name)
		mustAccountScope(t, generationProvider, name, "replacement@example.test")
		root, err := Root(generationProvider, name)
		if err != nil {
			t.Fatal(err)
		}
		replacementRecord, err = os.ReadFile(filepath.Join(root, "account-scope.json"))
		if err != nil {
			t.Fatal(err)
		}
	}
	registerCountingProvider(t, prov)
	got := GetUsageSnapshot(generationProvider, name)
	root, err := Root(generationProvider, name)
	if err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join(root, "account-scope.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(replacementRecord, after) {
		t.Fatal("a stale usage read rewrote the replacement identity")
	}
	if got.Status != model.UsageUnknown {
		t.Fatalf("a stale usage read must be unknown: %+v", got)
	}
}

// TestUsageBatchNormalizesLegacyDurableGeneration covers the legacy shape that
// carries an account ID but no durable identity version. Capture must normalize
// the record instead of leaving the read without a verifiable scope, and the
// normalized generation must probe and persist exactly like a current one.
func TestUsageBatchNormalizesLegacyDurableGeneration(t *testing.T) {
	setupIsolatedProfileEnv(t)
	const name = "incomplete-generation"
	createGenerationProfile(t, generationProvider, name)
	seedLegacyIdentityRecord(t, generationProvider, name, `{"account_id":"legacy","identity_version":""}`)
	generation := CaptureUsageGeneration(generationProvider, name)
	if !generation.Known || !generation.Scope.Verifiable() {
		t.Fatalf("legacy generation was not normalized into a verifiable scope: %+v", generation)
	}
	if generation.Scope.AccountID != "legacy" || generation.Scope.IdentityVersion == "" {
		t.Fatalf("normalization changed the durable account or left the version empty: %+v", generation.Scope)
	}
	prov := &countingUsageProvider{id: generationProvider, email: "user@example.test"}
	registerCountingProvider(t, prov)
	key := generationProvider + ":" + name
	outcomes := RefreshUsageBatchFrom(context.Background(),
		[]model.Profile{{Provider: generationProvider, Name: name}},
		map[string]UsageGeneration{key: generation},
		sdkproviders.BatchOptions{MaxConcurrency: 1, PerProbeTimeout: 2 * time.Second, GlobalTimeout: 5 * time.Second})
	if prov.probeCount() != 1 {
		t.Fatalf("normalized legacy generation must be probed once, got %d", prov.probeCount())
	}
	if len(outcomes) != 1 || outcomes[0].Code != sdkproviders.ProbeOK {
		t.Fatalf("normalized legacy generation was not refreshed: %+v", outcomes)
	}
	if persisted, found := readPersistedUsage(t, generationProvider, name); !found {
		t.Fatal("normalized legacy generation did not persist its observation")
	} else if persisted.AccountScope.AccountID != "legacy" || persisted.Status != model.UsageLive {
		t.Fatalf("persisted observation belongs to the wrong generation: %+v", persisted)
	}
}
