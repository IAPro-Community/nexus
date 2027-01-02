package testutil

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

// UsageFixtureDataFile is the canonical synthetic scenario shared by Go and
// Vitest. It carries the fixed clock, two independent model families, the
// verified accounts (A, alias of A, B, auxiliary C) and one manual
// subscription in USD minor units.
const UsageFixtureDataFile = "testdata/usage-manager.json"

// UsageFixtureClock is the fixed UTC instant of the shared scenario.
const UsageFixtureClock = "2026-12-18T12:00:00Z"

// UsageFixtureWindow is one declared usage window of a model family.
type UsageFixtureWindow struct {
	Kind               string   `json:"kind"`
	Group              string   `json:"group"`
	Label              string   `json:"label"`
	UsedPercent        *float64 `json:"used_percent"`
	RemainingPercent   *float64 `json:"remaining_percent"`
	ResetOffsetSeconds int64    `json:"reset_offset_seconds"`
}

// UsageFixtureFamily is one independent capacity pool.
type UsageFixtureFamily struct {
	Key     string               `json:"key"`
	Name    string               `json:"name"`
	Tier    string               `json:"tier"`
	Windows []UsageFixtureWindow `json:"windows"`
}

// UsageFixtureSubscription is the declared manual subscription. It never grants
// provider access and is never backed by invented telemetry.
type UsageFixtureSubscription struct {
	Name             string `json:"name"`
	Provider         string `json:"provider"`
	Ownership        string `json:"ownership"`
	AssignedTo       string `json:"assigned_to"`
	Team             string `json:"team"`
	PlanLabel        string `json:"plan_label"`
	MonthlyCostMinor int64  `json:"monthly_cost_minor"`
	Currency         string `json:"currency"`
}

// UsageFixtureAccount is one synthetic account identity.
type UsageFixtureAccount struct {
	Label           string   `json:"label"`
	Role            string   `json:"role"`
	AliasOf         string   `json:"alias_of,omitempty"`
	Provider        string   `json:"provider"`
	Profile         string   `json:"profile"`
	AccountID       string   `json:"account_id"`
	IdentityVersion string   `json:"identity_version"`
	Identity        string   `json:"identity"`
	Plan            string   `json:"plan"`
	Status          string   `json:"status"`
	Source          string   `json:"source"`
	CacheAgeSeconds int64    `json:"cache_age_seconds"`
	FamilyKeys      []string `json:"family_keys"`
}

// UsageFixtureScenario is one reproducible case of the diagnostic matrix. It
// keeps the raw input, because the task that consumes it must show the received
// value next to the projection and the decision reason.
type UsageFixtureScenario struct {
	ID               string               `json:"id"`
	Title            string               `json:"title"`
	Note             string               `json:"note"`
	Status           string               `json:"status"`
	Source           string               `json:"source"`
	CacheAgeSeconds  int64                `json:"cache_age_seconds"`
	AccountID        string               `json:"account_id,omitempty"`
	IdentityVersion  string               `json:"identity_version,omitempty"`
	CompanionAccount string               `json:"companion_account,omitempty"`
	Windows          []UsageFixtureWindow `json:"windows"`
	CompanionWindows []UsageFixtureWindow `json:"companion_windows,omitempty"`
}

// UsageFixtureSpec is the on-disk shape of UsageFixtureDataFile.
type UsageFixtureSpec struct {
	Version      int                      `json:"version"`
	Name         string                   `json:"name"`
	Clock        string                   `json:"clock"`
	TTLSeconds   int64                    `json:"ttl_seconds"`
	Subscription UsageFixtureSubscription `json:"subscription"`
	Families     []UsageFixtureFamily     `json:"families"`
	Accounts     []UsageFixtureAccount    `json:"accounts"`
	Scenarios    []UsageFixtureScenario   `json:"scenarios"`
}

// UsageFixture is the shared, fully isolated scenario for usage and manager
// work. It never reads or writes the host home: every path lives under its own
// root, the child environment is built from scratch, the clock is injected, the
// database and runtime registry are exclusive, and the loopback port is dynamic.
//
// Snapshots carry FetchedAt derived from the injected clock, so consumers must
// judge freshness with the fixture clock (see Fresh) instead of time.Now.
type UsageFixture struct {
	Spec UsageFixtureSpec

	Root         string
	ExternalRoot string

	Home      string
	RealHome  string
	BinDir    string
	Workspace string

	XDGConfigHome string
	XDGCacheHome  string
	XDGDataHome   string
	XDGStateHome  string

	DataDir   string
	ConfigDir string
	StateDir  string

	LegacyDataDir   string
	LegacyConfigDir string
	LegacyStateDir  string

	DatabasePath string
	RegistryPath string
	LoopbackAddr string
	LoopbackURL  string
	TTL          time.Duration

	Accounts     []UsageFixtureAccount
	Families     []UsageFixtureFamily
	Subscription UsageFixtureSubscription
	Scenarios    []UsageFixtureScenario

	mu       sync.Mutex
	now      time.Time
	calls    map[string]int64
	failures map[string]error
	env      []string
	listener net.Listener
	server   *http.Server
}

// NewUsageFixture builds the shared scenario under its own unique root.
func NewUsageFixture(tb testing.TB) *UsageFixture {
	tb.Helper()
	return NewUsageFixtureAt(tb, tb.TempDir())
}

// NewUsageFixtureAt builds the shared scenario under a fresh root created
// inside parent. Two fixtures built from the same parent receive distinct roots
// and distinct loopback ports while sharing the same external sentinel, which is
// how the isolation acceptance is proved.
func NewUsageFixtureAt(tb testing.TB, parent string) *UsageFixture {
	tb.Helper()
	if err := os.MkdirAll(parent, 0o700); err != nil {
		tb.Fatalf("create fixture parent %s: %v", parent, err)
	}
	root, err := os.MkdirTemp(parent, "usage-fixture-")
	if err != nil {
		tb.Fatalf("create fixture root under %s: %v", parent, err)
	}
	return OpenUsageFixture(tb, root, filepath.Join(parent, "external-sentinel"))
}

// OpenUsageFixture reopens a fixture root, for example inside a child process
// that received the isolated environment from its parent. When the environment
// declares the parent's dynamic loopback, the child adopts and verifies that
// address instead of binding another one.
func OpenUsageFixture(tb testing.TB, root, externalRoot string) *UsageFixture {
	tb.Helper()
	spec := LoadUsageFixtureSpec(tb)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		tb.Fatalf("fixture root %s is not a directory: %v", root, err)
	}
	f := &UsageFixture{
		Spec:         spec,
		Root:         root,
		ExternalRoot: externalRoot,
		calls:        make(map[string]int64),
		failures:     make(map[string]error),
		Accounts:     append([]UsageFixtureAccount(nil), spec.Accounts...),
		Families:     append([]UsageFixtureFamily(nil), spec.Families...),
		Subscription: spec.Subscription,
		Scenarios:    append([]UsageFixtureScenario(nil), spec.Scenarios...),
	}
	f.TTL = time.Duration(spec.TTLSeconds) * time.Second
	if f.TTL <= 0 {
		f.TTL = 5 * time.Minute
	}
	f.now = mustParseFixtureClock(tb, spec.Clock)
	f.derivePaths()
	f.ensureLayout(tb)
	f.seedProfiles(tb)
	f.adoptOrStartLoopback(tb)
	f.env = f.buildEnv()
	f.RequireIsolation(tb)
	tb.Cleanup(f.close)
	return f
}

// ensureLayout creates every directory the isolated environment advertises.
// config.BaseHome only accepts NEXUS_REAL_HOME when the directory exists, and a
// missing workspace would make the child process fail for the wrong reason.
func (f *UsageFixture) ensureLayout(tb testing.TB) {
	tb.Helper()
	dirs := []string{
		f.Home,
		f.RealHome,
		f.BinDir,
		f.Workspace,
		f.XDGConfigHome,
		f.XDGCacheHome,
		f.XDGDataHome,
		f.XDGStateHome,
		filepath.Join(f.Home, "tmp"),
		filepath.Join(f.Home, "AppData", "Roaming"),
		filepath.Join(f.Home, "AppData", "Local"),
		filepath.Join(f.Home, ".cache", "go-build"),
		filepath.Join(f.Home, ".cache", "go-mod"),
		f.DataDir,
		f.ConfigDir,
		f.StateDir,
		f.LegacyDataDir,
		f.LegacyConfigDir,
		f.LegacyStateDir,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			tb.Fatalf("create fixture directory %s: %v", dir, err)
		}
	}
}

func mustParseFixtureClock(tb testing.TB, raw string) time.Time {
	tb.Helper()
	now, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		tb.Fatalf("parse fixture clock %q: %v", raw, err)
	}
	return now.UTC()
}

func (f *UsageFixture) derivePaths() {
	f.Home = filepath.Join(f.Root, "home")
	f.RealHome = filepath.Join(f.Root, "real-home")
	f.BinDir = filepath.Join(f.Root, "bin")
	f.Workspace = filepath.Join(f.Root, "workspace")
	f.XDGConfigHome = filepath.Join(f.Home, ".config")
	f.XDGCacheHome = filepath.Join(f.Home, ".cache")
	f.XDGDataHome = filepath.Join(f.Home, ".local", "share")
	f.XDGStateHome = filepath.Join(f.Home, ".local", "state")
	f.DataDir = filepath.Join(f.Root, "data")
	f.ConfigDir = filepath.Join(f.Root, "config")
	f.StateDir = filepath.Join(f.Root, "state")
	f.LegacyDataDir = filepath.Join(f.Root, "legacy", "ai-cli", "data")
	f.LegacyConfigDir = filepath.Join(f.Root, "legacy", "ai-manager", "config")
	f.LegacyStateDir = filepath.Join(f.Root, "legacy", "ai-cli", "state")
	f.DatabasePath = filepath.Join(f.DataDir, "nexus.db")
	f.RegistryPath = filepath.Join(f.DataDir, "runtimes.json")
}

// LoadUsageFixtureSpec reads the canonical scenario from the repository root.
func LoadUsageFixtureSpec(tb testing.TB) UsageFixtureSpec {
	tb.Helper()
	path := filepath.Join(moduleRootFor(tb), filepath.FromSlash(UsageFixtureDataFile))
	raw, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("read shared usage scenario %s: %v", path, err)
	}
	var spec UsageFixtureSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		tb.Fatalf("decode shared usage scenario %s: %v", path, err)
	}
	if spec.Clock != UsageFixtureClock {
		tb.Fatalf("shared usage scenario clock is %q, want the fixed %q", spec.Clock, UsageFixtureClock)
	}
	if len(spec.Accounts) < 4 || len(spec.Families) < 2 || len(spec.Scenarios) == 0 {
		tb.Fatalf("shared usage scenario is incomplete: accounts=%d families=%d scenarios=%d", len(spec.Accounts), len(spec.Families), len(spec.Scenarios))
	}
	if spec.Subscription.MonthlyCostMinor != 1200 || spec.Subscription.Currency != "USD" {
		tb.Fatalf("shared usage scenario subscription is %d %s, want 1200 USD", spec.Subscription.MonthlyCostMinor, spec.Subscription.Currency)
	}
	return spec
}

// moduleRootFor resolves the repository root from the compiled source location,
// so a child process running outside the module tree still finds the shared
// scenario file.
func moduleRootFor(tb testing.TB) string {
	tb.Helper()
	var starts []string
	if _, file, _, ok := runtime.Caller(0); ok {
		starts = append(starts, filepath.Dir(file))
	}
	if dir, err := os.Getwd(); err == nil {
		starts = append(starts, dir)
	}
	for _, start := range starts {
		if root, ok := findModuleRoot(start); ok {
			return root
		}
	}
	tb.Fatalf("go.mod not found above %v", starts)
	return ""
}

func findModuleRoot(dir string) (string, bool) {
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// Now returns the injected fixture clock.
func (f *UsageFixture) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// SetNow moves the injected clock.
func (f *UsageFixture) SetNow(now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = now.UTC()
}

// Advance moves the injected clock by d.
func (f *UsageFixture) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// Account returns the account with the given label.
func (f *UsageFixture) Account(label string) (UsageFixtureAccount, bool) {
	for _, account := range f.Accounts {
		if account.Label == label {
			return account, true
		}
	}
	return UsageFixtureAccount{}, false
}

// AccountLabels lists the account labels in declaration order.
func (f *UsageFixture) AccountLabels() []string {
	out := make([]string, 0, len(f.Accounts))
	for _, account := range f.Accounts {
		out = append(out, account.Label)
	}
	return out
}

// Family returns the family with the given key.
func (f *UsageFixture) Family(key string) (UsageFixtureFamily, bool) {
	for _, family := range f.Families {
		if family.Key == key {
			return family, true
		}
	}
	return UsageFixtureFamily{}, false
}

// Scenario returns one reproducible diagnostic case.
func (f *UsageFixture) Scenario(id string) (UsageFixtureScenario, bool) {
	for _, scenario := range f.Scenarios {
		if scenario.ID == id {
			return scenario, true
		}
	}
	return UsageFixtureScenario{}, false
}

// Scope returns the verified identity scope of an account label.
func (f *UsageFixture) Scope(label string) (model.AccountScope, error) {
	account, ok := f.Account(label)
	if !ok {
		return model.AccountScope{}, fmt.Errorf("unknown fixture account %q", label)
	}
	var scope model.AccountScope
	scope.ProviderID = account.Provider
	scope.ProfileID = account.Profile
	scope.AccountID = account.AccountID
	scope.IdentityVersion = account.IdentityVersion
	if !scope.Verifiable() {
		return model.AccountScope{}, fmt.Errorf("fixture account %q has an unverifiable scope: %+v", label, scope)
	}
	return scope, nil
}

// ScopeKey returns the identity key shared by an account and its alias.
func (f *UsageFixture) ScopeKey(label string) (string, error) {
	scope, err := f.Scope(label)
	if err != nil {
		return "", err
	}
	return scope.Key(), nil
}

// ProfileRoot returns the isolated profile root of an account label.
func (f *UsageFixture) ProfileRoot(label string) (string, error) {
	account, ok := f.Account(label)
	if !ok {
		return "", fmt.Errorf("unknown fixture account %q", label)
	}
	return filepath.Join(f.DataDir, "profiles", account.Provider, account.Profile), nil
}

// ProfileHome returns the isolated provider home of an account label.
func (f *UsageFixture) ProfileHome(label string) (string, error) {
	root, err := f.ProfileRoot(label)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "home"), nil
}

// AccountSnapshot projects an account label into a usage snapshot at the fixed
// clock. Windows come from the declared families, so no duration is inferred
// from position.
func (f *UsageFixture) AccountSnapshot(label string) (model.UsageSnapshot, error) {
	account, ok := f.Account(label)
	if !ok {
		return model.UsageSnapshot{}, fmt.Errorf("unknown fixture account %q", label)
	}
	windows, err := f.familyWindows(account.FamilyKeys)
	if err != nil {
		return model.UsageSnapshot{}, err
	}
	return f.snapshotFrom(account.Provider, account.Profile, account.Status, account.Source, account.CacheAgeSeconds, windows)
}

// ScenarioSnapshot projects a diagnostic case into a usage snapshot.
func (f *UsageFixture) ScenarioSnapshot(id string) (model.UsageSnapshot, error) {
	return f.scenarioSnapshot(id, false)
}

// ScenarioCompanionSnapshot projects the companion windows of a diagnostic case
// (for example the alias that reports the complementary window).
func (f *UsageFixture) ScenarioCompanionSnapshot(id string) (model.UsageSnapshot, error) {
	return f.scenarioSnapshot(id, true)
}

func (f *UsageFixture) scenarioSnapshot(id string, companion bool) (model.UsageSnapshot, error) {
	scenario, ok := f.Scenario(id)
	if !ok {
		return model.UsageSnapshot{}, fmt.Errorf("unknown fixture scenario %q", id)
	}
	windows := scenario.Windows
	provider, profile := "codex", "scenario-"+scenario.ID
	if companion {
		windows = scenario.CompanionWindows
		if scenario.CompanionAccount != "" {
			if account, found := f.Account(scenario.CompanionAccount); found {
				provider, profile = account.Provider, account.Profile
			}
		}
	} else if scenario.AccountID != "" {
		accountID := scenario.AccountID
		identityVersion := scenario.IdentityVersion
		if identityVersion == "" {
			identityVersion = "1"
		}
		snap, err := f.snapshotFrom(provider, profile, scenario.Status, scenario.Source, scenario.CacheAgeSeconds, windows)
		if err != nil {
			return model.UsageSnapshot{}, err
		}
		snap.AccountScope = model.AccountScope{
			ProviderID:      provider,
			ProfileID:       profile,
			AccountID:       accountID,
			IdentityVersion: identityVersion,
		}
		return snap, nil
	}
	if len(windows) == 0 {
		which := "declared"
		if companion {
			which = "companion"
		}
		return model.UsageSnapshot{}, fmt.Errorf("fixture scenario %q has no %s windows", id, which)
	}
	return f.snapshotFrom(provider, profile, scenario.Status, scenario.Source, scenario.CacheAgeSeconds, windows)
}

func (f *UsageFixture) familyWindows(keys []string) ([]UsageFixtureWindow, error) {
	var windows []UsageFixtureWindow
	for _, key := range keys {
		family, ok := f.Family(key)
		if !ok {
			return nil, fmt.Errorf("unknown fixture family %q", key)
		}
		windows = append(windows, family.Windows...)
	}
	if len(windows) == 0 {
		return nil, fmt.Errorf("fixture account declared no known family: %v", keys)
	}
	return windows, nil
}

func (f *UsageFixture) snapshotFrom(provider, profile, status, source string, cacheAge int64, windows []UsageFixtureWindow) (model.UsageSnapshot, error) {
	now := f.Now()
	var snap model.UsageSnapshot
	snap.ProviderID = provider
	snap.ProfileID = profile
	snap.Status = model.UsageStatus(status)
	snap.Source = model.UsageSource(source)
	snap.FetchedAt = now.Add(-time.Duration(cacheAge) * time.Second).UTC()
	snap.Windows = make([]model.UsageWindow, 0, len(windows))
	for _, window := range windows {
		var converted model.UsageWindow
		converted.Kind = window.Kind
		converted.Group = window.Group
		converted.UsedPercent = cloneFloat(window.UsedPercent)
		converted.RemainingPercent = cloneFloat(window.RemainingPercent)
		converted.ResetDescription = window.Label
		if window.ResetOffsetSeconds != 0 {
			reset := now.Add(time.Duration(window.ResetOffsetSeconds) * time.Second).UTC()
			converted.ResetTime = &reset
		}
		snap.Windows = append(snap.Windows, converted)
	}
	return snap, nil
}

// Fresh reports whether a snapshot is attributable and inside the fixture trust
// window when evaluated at the fixture clock. Reset times already in the past
// invalidate the observation, matching the product rule.
func (f *UsageFixture) Fresh(snap model.UsageSnapshot) bool {
	now := f.Now()
	if snap.Source == "" || snap.Source == model.SourceNone || snap.FetchedAt.IsZero() || len(snap.Windows) == 0 {
		return false
	}
	age := now.Sub(snap.FetchedAt)
	if age < -time.Minute || age > f.TTL {
		return false
	}
	for _, window := range snap.Windows {
		if window.ResetTime != nil && !window.ResetTime.After(now) {
			return false
		}
	}
	return true
}

func cloneFloat(v *float64) *float64 {
	if v == nil {
		return nil
	}
	cloned := *v
	return &cloned
}

// Env returns the isolated child environment as a copy.
func (f *UsageFixture) Env() []string {
	return append([]string(nil), f.env...)
}

// EnvMap returns the isolated child environment as a map.
func (f *UsageFixture) EnvMap() map[string]string {
	out := make(map[string]string, len(f.env))
	for _, entry := range f.env {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		out[key] = value
	}
	return out
}

// ApplyEnv installs the fixture product paths in the current process so code
// that resolves directories through config uses the fixture instead of the
// host. Only the path variables are applied: HOME and USERPROFILE stay those of
// the running process, and the child environment (Env) remains independent.
func (f *UsageFixture) ApplyEnv(tb testing.TB) {
	tb.Helper()
	env := f.EnvMap()
	for _, key := range []string{
		"NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR",
		"AI_MANAGER_DATA_DIR", "AI_MANAGER_CONFIG_DIR", "AI_MANAGER_STATE_DIR",
		"AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR",
		"NEXUS_REAL_HOME", "AI_REAL_HOME",
		"XDG_CONFIG_HOME", "XDG_CACHE_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME",
		"CODEX_HOME", "TMPDIR", "TMP", "TEMP",
	} {
		if value, ok := env[key]; ok {
			tb.Setenv(key, value)
		}
	}
}

func (f *UsageFixture) buildEnv() []string {
	env := make(map[string]string, 64)
	env["HOME"] = f.Home
	env["USERPROFILE"] = f.Home
	env["HOMEDRIVE"] = filepath.VolumeName(f.Home)
	env["HOMEPATH"] = strings.TrimPrefix(f.Home, filepath.VolumeName(f.Home))
	env["APPDATA"] = filepath.Join(f.Home, "AppData", "Roaming")
	env["LOCALAPPDATA"] = filepath.Join(f.Home, "AppData", "Local")
	env["TMPDIR"] = filepath.Join(f.Home, "tmp")
	env["TMP"] = filepath.Join(f.Home, "tmp")
	env["TEMP"] = filepath.Join(f.Home, "tmp")
	env["NEXUS_REAL_HOME"] = f.RealHome
	env["AI_REAL_HOME"] = f.RealHome
	env["XDG_CONFIG_HOME"] = f.XDGConfigHome
	env["XDG_CACHE_HOME"] = f.XDGCacheHome
	env["XDG_DATA_HOME"] = f.XDGDataHome
	env["XDG_STATE_HOME"] = f.XDGStateHome
	env["NEXUS_DATA_DIR"] = f.DataDir
	env["NEXUS_CONFIG_DIR"] = f.ConfigDir
	env["NEXUS_STATE_DIR"] = f.StateDir
	env["AI_MANAGER_DATA_DIR"] = f.DataDir
	env["AI_MANAGER_CONFIG_DIR"] = f.ConfigDir
	env["AI_MANAGER_STATE_DIR"] = f.StateDir
	env["AI_CLI_DATA_DIR"] = f.LegacyDataDir
	env["AI_CLI_CONFIG_DIR"] = f.LegacyConfigDir
	env["AI_CLI_STATE_DIR"] = f.LegacyStateDir
	env["GOCACHE"] = filepath.Join(f.Home, ".cache", "go-build")
	env["GOMODCACHE"] = filepath.Join(f.Home, ".cache", "go-mod")
	env["GOTMPDIR"] = filepath.Join(f.Home, "tmp", "go-build")
	env["NPM_CONFIG_CACHE"] = filepath.Join(f.Home, ".cache", "npm")
	env["NEXUS_ISOLATE_BUILD_CACHES"] = "1"
	env["NEXUS_WEB_HOST"] = "127.0.0.1"
	env["NEXUS_WEB_PORT"] = f.port()
	env["NEXUS_DISABLE_HUD"] = "1"
	env["NEXUS_ANALYTICS"] = "0"
	env["NEXUS_USAGE_FIXTURE_ROOT"] = f.Root
	env["NEXUS_USAGE_FIXTURE_SENTINEL"] = f.ExternalRoot
	env["NEXUS_USAGE_FIXTURE_NOW"] = f.Now().Format(time.RFC3339Nano)
	env["NEXUS_USAGE_FIXTURE_LOOPBACK"] = f.LoopbackAddr
	// PATH contains the fixture bin directory only: a host provider CLI must
	// never be discoverable from an isolated child process.
	env["PATH"] = f.BinDir

	// Windows cannot start a process from a fully replaced environment: the
	// loader and the OS libraries need SystemRoot and its siblings. Those
	// values come from the parent and are declared external below, so the
	// isolation contract keeps holding on every platform.
	if runtime.GOOS == "windows" {
		for _, key := range []string{
			"SystemRoot", "SystemDrive", "windir", "COMSPEC",
			"PATHEXT", "NUMBER_OF_PROCESSORS", "OS", "PROCESSOR_ARCHITECTURE",
		} {
			if value := os.Getenv(key); value != "" {
				env[key] = value
			}
		}
	}

	// The provider home variable names the first declared profile of each
	// provider. Product code resolves per-profile homes from the data dir, so
	// this variable is only a hint for a single-provider child process.
	seenProvider := make(map[string]struct{}, 4)
	for _, account := range f.Accounts {
		if _, done := seenProvider[account.Provider]; done {
			continue
		}
		home, err := f.ProfileHome(account.Label)
		if err != nil {
			continue
		}
		seenProvider[account.Provider] = struct{}{}
		switch account.Provider {
		case "codex":
			env["CODEX_HOME"] = home
		case "claude":
			env["CLAUDE_CONFIG_DIR"] = filepath.Join(home, ".claude")
		case "cursor":
			env["CURSOR_HOME"] = home
			env["CURSOR_CONFIG_DIR"] = filepath.Join(home, ".cursor")
		case "opencode":
			env["OPENCODE_CONFIG_DIR"] = filepath.Join(home, ".config", "opencode")
		}
	}

	keys := make([]string, 0, len(env))
	for key := range env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		out = append(out, key+"="+env[key])
	}
	return out
}

func (f *UsageFixture) port() string {
	_, port, err := net.SplitHostPort(f.LoopbackAddr)
	if err != nil {
		return "0"
	}
	return port
}

// adoptOrStartLoopback reuses the loopback address published by a parent
// fixture process for the same root, and otherwise binds a new dynamic port.
// The hint is fixture-specific and tied to the root, so a NEXUS_WEB_PORT from
// the operator's shell is never adopted by accident.
func (f *UsageFixture) adoptOrStartLoopback(tb testing.TB) {
	tb.Helper()
	hint := strings.TrimSpace(os.Getenv("NEXUS_USAGE_FIXTURE_LOOPBACK"))
	if hintRoot := strings.TrimSpace(os.Getenv("NEXUS_USAGE_FIXTURE_ROOT")); hint != "" && hintRoot == f.Root && isLoopbackAddr(hint) {
		f.LoopbackAddr = hint
		f.LoopbackURL = "http://" + hint
		return
	}
	f.startLoopback(tb)
}

func (f *UsageFixture) startLoopback(tb testing.TB) {
	tb.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		tb.Fatalf("bind fixture loopback: %v", err)
	}
	f.listener = listener
	f.LoopbackAddr = listener.Addr().String()
	f.LoopbackURL = "http://" + f.LoopbackAddr

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, fmt.Sprintf(`{"fixture":%q}`, f.Spec.Name))
	})
	f.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = f.server.Serve(listener) }()
}

func (f *UsageFixture) close() {
	if f.server != nil {
		_ = f.server.Close()
	}
	if f.listener != nil {
		_ = f.listener.Close()
	}
}

func (f *UsageFixture) seedProfiles(tb testing.TB) {
	tb.Helper()
	for _, account := range f.Accounts {
		root, err := f.ProfileRoot(account.Label)
		if err != nil {
			tb.Fatalf("resolve profile root for %q: %v", account.Label, err)
		}
		home := filepath.Join(root, "home")
		dirs := []string{root, home, filepath.Join(home, ".cache"), filepath.Join(home, ".config"), f.DataDir, f.ConfigDir, f.StateDir}
		for _, dir := range dirs {
			if err := os.MkdirAll(dir, 0o700); err != nil {
				tb.Fatalf("seed fixture directory %s: %v", dir, err)
			}
		}
		var profile model.Profile
		profile.Provider = account.Provider
		profile.Name = account.Profile
		profile.CreatedAt = f.Now()
		if err := writeJSONFile(filepath.Join(root, "profile.json"), profile); err != nil {
			tb.Fatalf("seed profile.json for %q: %v", account.Label, err)
		}
		// Deterministic identity: the shared scenario owns account IDs, so
		// AccountScope reads them instead of minting a random identity.
		scopeRecord := make(map[string]any, 3)
		scopeRecord["account_id"] = account.AccountID
		scopeRecord["identity_version"] = account.IdentityVersion
		scopeRecord["identity"] = account.Identity
		if err := writeJSONFile(filepath.Join(root, "account-scope.json"), scopeRecord); err != nil {
			tb.Fatalf("seed account scope for %q: %v", account.Label, err)
		}
		snap, err := f.AccountSnapshot(account.Label)
		if err != nil {
			tb.Fatalf("build snapshot for %q: %v", account.Label, err)
		}
		snap.AccountScope = model.AccountScope{
			ProviderID:      account.Provider,
			ProfileID:       account.Profile,
			AccountID:       account.AccountID,
			IdentityVersion: account.IdentityVersion,
		}
		if err := writeJSONFile(filepath.Join(root, "usage.json"), snap); err != nil {
			tb.Fatalf("seed usage cache for %q: %v", account.Label, err)
		}
	}
	registry := filepath.Join(f.DataDir, "runtimes.json")
	if _, err := os.Stat(registry); err != nil {
		if err := os.WriteFile(registry, []byte("[]\n"), 0o600); err != nil {
			tb.Fatalf("seed exclusive runtime registry: %v", err)
		}
	}
}

func writeJSONFile(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// RequireIsolation asserts that every fixture path and every isolated
// environment value stays inside the fixture root and outside the external
// sentinel.
func (f *UsageFixture) RequireIsolation(tb testing.TB) {
	tb.Helper()
	sentinel := filepath.Clean(f.ExternalRoot)
	paths := make(map[string]string, 20)
	paths["root"] = f.Root
	paths["home"] = f.Home
	paths["real home"] = f.RealHome
	paths["bin"] = f.BinDir
	paths["workspace"] = f.Workspace
	paths["xdg config"] = f.XDGConfigHome
	paths["xdg cache"] = f.XDGCacheHome
	paths["xdg data"] = f.XDGDataHome
	paths["xdg state"] = f.XDGStateHome
	paths["data dir"] = f.DataDir
	paths["config dir"] = f.ConfigDir
	paths["state dir"] = f.StateDir
	paths["legacy data dir"] = f.LegacyDataDir
	paths["legacy config dir"] = f.LegacyConfigDir
	paths["legacy state dir"] = f.LegacyStateDir
	paths["database"] = f.DatabasePath
	paths["registry"] = f.RegistryPath
	names := make([]string, 0, len(paths))
	for name := range paths {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		path := paths[name]
		if !pathWithin(f.Root, path) {
			tb.Fatalf("fixture %s %q escapes its root %q", name, path, f.Root)
		}
		if pathWithin(sentinel, path) {
			tb.Fatalf("fixture %s %q points into the external sentinel", name, path)
		}
	}
	if !isLoopbackAddr(f.LoopbackAddr) {
		tb.Fatalf("fixture loopback %q is not a loopback address", f.LoopbackAddr)
	}
	env := f.EnvMap()
	required := []string{
		"HOME", "USERPROFILE", "NEXUS_REAL_HOME", "AI_REAL_HOME",
		"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_STATE_HOME", "XDG_CACHE_HOME",
		"NEXUS_DATA_DIR", "NEXUS_CONFIG_DIR", "NEXUS_STATE_DIR",
		"AI_MANAGER_DATA_DIR", "AI_MANAGER_CONFIG_DIR", "AI_MANAGER_STATE_DIR",
		"AI_CLI_DATA_DIR", "AI_CLI_CONFIG_DIR", "AI_CLI_STATE_DIR",
		"CODEX_HOME", "TMPDIR", "GOCACHE", "NEXUS_USAGE_FIXTURE_ROOT",
	}
	for _, key := range required {
		value, ok := env[key]
		if !ok {
			tb.Fatalf("isolated environment is missing %s", key)
		}
		if !pathWithin(f.Root, value) {
			tb.Fatalf("isolated environment %s=%q escapes the fixture root", key, value)
		}
	}
	for _, entry := range usageFixtureExternalEnvViolations(f.Env(), f.Root) {
		tb.Fatalf("isolated environment %s escapes the fixture root", entry)
	}
	if env["NEXUS_WEB_HOST"] != "127.0.0.1" {
		tb.Fatalf("fixture loopback host must stay on 127.0.0.1, got %q", env["NEXUS_WEB_HOST"])
	}
	if !isLoopbackAddr(net.JoinHostPort(env["NEXUS_WEB_HOST"], env["NEXUS_WEB_PORT"])) {
		tb.Fatalf("fixture loopback %s:%s is not a loopback address", env["NEXUS_WEB_HOST"], env["NEXUS_WEB_PORT"])
	}
}

func isLoopbackAddr(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func pathWithin(base, target string) bool {
	rel, err := filepath.Rel(filepath.Clean(base), filepath.Clean(target))
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// usageFixtureExternalEnvKeys lists the variables whose values may point
// outside the fixture root: the external sentinel, the adopted loopback address
// and the OS-critical values Windows needs to start a process at all. Every
// other absolute value must stay inside the root.
var usageFixtureExternalEnvKeys = map[string]struct{}{
	"NEXUS_USAGE_FIXTURE_SENTINEL": {},
	"NEXUS_USAGE_FIXTURE_LOOPBACK": {},
	"SystemRoot":                   {},
	"SystemDrive":                  {},
	"windir":                       {},
	"COMSPEC":                      {},
	"PATHEXT":                      {},
	"NUMBER_OF_PROCESSORS":         {},
	"OS":                           {},
	"PROCESSOR_ARCHITECTURE":       {},
}

// usageFixtureExternalEnvViolations returns the sorted KEY=VALUE entries whose
// absolute value escapes root without being declared external. It accepts the
// fixture environment and the real process environment, so a child process can
// audit what it actually inherited instead of what the builder intended.
func usageFixtureExternalEnvViolations(entries []string, root string) []string {
	var out []string
	for _, entry := range entries {
		key, value, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		if _, external := usageFixtureExternalEnvKeys[key]; external {
			continue
		}
		if !filepath.IsAbs(value) || pathWithin(root, value) {
			continue
		}
		out = append(out, key+"="+value)
	}
	sort.Strings(out)
	return out
}

// SentinelDigest returns a deterministic digest over the external sentinel tree.
// Tests compare it before and after running subprocesses to prove that no code
// path wrote outside the fixture root.
func SentinelDigest(tb testing.TB, root string) string {
	tb.Helper()
	hash := sha256.New()
	paths := make([]string, 0, 16)
	err := filepath.WalkDir(root, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		tb.Fatalf("walk sentinel %s: %v", root, err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			tb.Fatalf("relativize sentinel path %s: %v", path, err)
		}
		info, err := os.Lstat(path)
		if err != nil {
			tb.Fatalf("stat sentinel path %s: %v", path, err)
		}
		fmt.Fprintf(hash, "%s|%d|%d\n", filepath.ToSlash(rel), info.Mode(), info.Size())
		if !info.Mode().IsRegular() {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			tb.Fatalf("read sentinel path %s: %v", path, err)
		}
		hash.Write(data)
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// SeedExternalSentinel creates a decoy host tree outside every fixture root: it
// looks like a real host home with provider credentials, a Nexus data dir and a
// marker file. A leak that reads or writes the host then becomes visible instead
// of silent.
func SeedExternalSentinel(tb testing.TB, root string) string {
	tb.Helper()
	home := filepath.Join(root, "home")
	codexHome := filepath.Join(home, ".codex")
	dataDir := filepath.Join(home, ".local", "share", "nexus")
	dirs := []string{codexHome, filepath.Join(home, ".claude"), filepath.Join(dataDir, "profiles", "codex", "host")}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			tb.Fatalf("create sentinel directory %s: %v", dir, err)
		}
	}
	files := make(map[string]string, 4)
	files[filepath.Join(codexHome, "auth.json")] = `{"tokens":{"access_token":"sentinel-never-used"}}`
	files[filepath.Join(home, ".claude", ".credentials.json")] = `{"claudeAiOauth":{"accessToken":"sentinel-never-used"}}`
	files[filepath.Join(dataDir, "profiles", "codex", "host", "usage.json")] = `{"provider_id":"codex","profile_id":"host","status":"LIVE"}`
	files[filepath.Join(root, "SENTINEL.txt")] = "external sentinel: must stay untouched\n"
	for path, content := range files {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			tb.Fatalf("write sentinel file %s: %v", path, err)
		}
	}
	return root
}

// FakeAdapter is the deterministic usage adapter of the scenario. It answers
// from the shared data at the injected clock, counts calls and can be told to
// fail once, so tests exercise error paths without a provider CLI, network or
// host profile.
type FakeAdapter struct {
	fixture  *UsageFixture
	label    string
	scenario string
}

// Adapter returns a fake adapter for an account label.
func (f *UsageFixture) Adapter(label string) *FakeAdapter {
	return &FakeAdapter{fixture: f, label: label}
}

// ScenarioAdapter returns a fake adapter for a scenario ID.
func (f *UsageFixture) ScenarioAdapter(id string) *FakeAdapter {
	return &FakeAdapter{fixture: f, scenario: id}
}

// ProbeUsage returns the configured snapshot and records the call.
func (a *FakeAdapter) ProbeUsage(_ context.Context, profile model.Profile) (model.UsageSnapshot, error) {
	key := a.Key()
	a.fixture.mu.Lock()
	a.fixture.calls[key]++
	failure := a.fixture.failures[key]
	a.fixture.mu.Unlock()
	if failure != nil {
		return model.UsageSnapshot{}, failure
	}
	if a.scenario != "" {
		return a.fixture.ScenarioSnapshot(a.scenario)
	}
	snap, err := a.fixture.AccountSnapshot(a.label)
	if err != nil {
		return model.UsageSnapshot{}, err
	}
	if profile.Name != "" {
		snap.ProfileID = profile.Name
	}
	if scope, scopeErr := a.fixture.Scope(a.label); scopeErr == nil {
		snap.AccountScope = scope
	}
	return snap, nil
}

// SetFailure makes the adapter fail with err, or clear the failure when err is nil.
func (a *FakeAdapter) SetFailure(err error) {
	a.fixture.mu.Lock()
	defer a.fixture.mu.Unlock()
	if err == nil {
		delete(a.fixture.failures, a.Key())
		return
	}
	a.fixture.failures[a.Key()] = err
}

// Calls returns how many probes this adapter served.
func (a *FakeAdapter) Calls() int64 {
	a.fixture.mu.Lock()
	defer a.fixture.mu.Unlock()
	return a.fixture.calls[a.Key()]
}

// Key identifies the adapter inside the fixture counters.
func (a *FakeAdapter) Key() string {
	if a.scenario != "" {
		return "scenario:" + a.scenario
	}
	return "account:" + a.label
}
