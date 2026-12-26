package testutil

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

const (
	usageFixtureChildEnv    = "NEXUS_USAGE_FIXTURE_CHILD"
	usageFixtureChildReport = "NEXUS_USAGE_FIXTURE_REPORT"
	usageFixtureChildRun    = "^TestUsageFixtureChildProcess$"
)

// TestUsageFixtureIsolation is the acceptance test of the shared scenario. Two
// child processes start from distinct roots with a fully replaced environment
// and must produce the same normalized results while the external sentinel tree
// stays byte-identical.
func TestUsageFixtureIsolation(t *testing.T) {
	parent := t.TempDir()
	sentinelRoot := filepath.Join(parent, "external-sentinel")
	SeedExternalSentinel(t, sentinelRoot)
	before := SentinelDigest(t, sentinelRoot)
	sentinelFiles := sentinelManifest(t, sentinelRoot)

	first := NewUsageFixtureAt(t, parent)
	second := NewUsageFixtureAt(t, parent)
	if first.Root == second.Root {
		t.Fatalf("two fixtures under %s share the root %s", parent, first.Root)
	}
	if first.LoopbackAddr == second.LoopbackAddr {
		t.Fatalf("two fixtures share the loopback address %s", first.LoopbackAddr)
	}

	firstReport := runUsageFixtureChild(t, first)
	secondReport := runUsageFixtureChild(t, second)

	t.Run("distinct roots", func(t *testing.T) {
		if firstReport.Root == secondReport.Root {
			t.Fatalf("children reported the same root %s", firstReport.Root)
		}
		for _, report := range []usageFixtureReport{firstReport, secondReport} {
			if !pathWithin(parent, report.Root) {
				t.Fatalf("child root %s escaped the fixture parent %s", report.Root, parent)
			}
			if report.Loopback != first.LoopbackAddr && report.Loopback != second.LoopbackAddr {
				t.Fatalf("child loopback %s is not one of the isolated fixture addresses", report.Loopback)
			}
			if report.HostPaths != 0 {
				t.Fatalf("child observed %d host paths outside the fixture root", report.HostPaths)
			}
			if report.ProviderCLI != "" {
				t.Fatalf("child resolved a host provider CLI: %s", report.ProviderCLI)
			}
		}
	})

	t.Run("same results", func(t *testing.T) {
		firstDigest := firstReport.normalizedDigest(t, first.Root, first.LoopbackAddr)
		secondDigest := secondReport.normalizedDigest(t, second.Root, second.LoopbackAddr)
		if firstDigest != secondDigest {
			t.Fatalf("fixture runs differ\nfirst : %s\nsecond: %s",
				firstReport.normalized(t, first.Root, first.LoopbackAddr),
				secondReport.normalized(t, second.Root, second.LoopbackAddr))
		}
		if firstReport.raw(t) == secondReport.raw(t) {
			t.Fatal("raw reports are identical, so the runs did not use distinct roots and ports")
		}
		if len(firstReport.Accounts) != 4 || len(firstReport.ScopeKeys) != 4 {
			t.Fatalf("child reported %d accounts and %d scopes, want four of each", len(firstReport.Accounts), len(firstReport.ScopeKeys))
		}
		if firstReport.Projects != 1 || len(firstReport.RegistryIDs) != 1 {
			t.Fatalf("child wrote %d projects and %d runtimes, want one of each", firstReport.Projects, len(firstReport.RegistryIDs))
		}
		if !firstReport.Monitoring {
			t.Fatal("child monitoring marker did not reserve the auxiliary profile")
		}
	})

	t.Run("external sentinel intact", func(t *testing.T) {
		after := SentinelDigest(t, sentinelRoot)
		if after != before {
			t.Fatalf("external sentinel changed: before=%s after=%s", before, after)
		}
		if firstReport.SentinelDigest != before || secondReport.SentinelDigest != before {
			t.Fatalf("children observed a different sentinel: parent=%s first=%s second=%s",
				before, firstReport.SentinelDigest, secondReport.SentinelDigest)
		}
		if !equalManifests(sentinelFiles, sentinelManifest(t, sentinelRoot)) {
			t.Fatal("a file inside the external sentinel changed or disappeared")
		}
	})
}

// sentinelManifest lists the sentinel tree so a digest collision cannot hide a
// rewrite of a same-sized file with the same timestamps.
func sentinelManifest(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			return infoErr
		}
		line := fmt.Sprintf("%s|%d|%v", filepath.ToSlash(rel), info.Size(), info.ModTime().UnixNano())
		if info.Mode().IsRegular() {
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			sum := sha256.Sum256(data)
			line += "|" + hex.EncodeToString(sum[:])
		}
		out = append(out, line)
		return nil
	})
	if err != nil {
		t.Fatalf("walk sentinel %s: %v", root, err)
	}
	sort.Strings(out)
	return out
}

func equalManifests(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestUsageFixtureChildProcess is the subprocess entry point. It only runs when
// the parent sets the child marker together with the isolated environment.
func TestUsageFixtureChildProcess(t *testing.T) {
	if os.Getenv(usageFixtureChildEnv) != "1" {
		t.Skip("usage fixture child process; started by TestUsageFixtureIsolation")
	}
	root := os.Getenv("NEXUS_USAGE_FIXTURE_ROOT")
	sentinel := os.Getenv("NEXUS_USAGE_FIXTURE_SENTINEL")
	if root == "" || sentinel == "" {
		t.Fatalf("child process is missing the fixture environment: root=%q sentinel=%q", root, sentinel)
	}
	fixture := OpenUsageFixture(t, root, sentinel)
	report := buildUsageFixtureReport(t, fixture)
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal child report: %v", err)
	}
	path := os.Getenv(usageFixtureChildReport)
	if path == "" {
		t.Fatalf("child process is missing %s", usageFixtureChildReport)
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
		t.Fatalf("write child report %s: %v", path, err)
	}
}

// TestUsageFixtureScenario verifies the local contract of the shared scenario:
// fixed clock, declared identities, two independent families, the manual
// subscription, exclusive database and registry, dynamic loopback and the fake
// adapter. It never touches the host.
func TestUsageFixtureScenario(t *testing.T) {
	fixture := NewUsageFixture(t)

	t.Run("fixed clock", func(t *testing.T) {
		want := mustParseFixtureClock(t, UsageFixtureClock)
		if got := fixture.Now(); !got.Equal(want) {
			t.Fatalf("fixture clock is %s, want %s", got, want)
		}
		snap, err := fixture.AccountSnapshot("A")
		if err != nil {
			t.Fatal(err)
		}
		if !snap.FetchedAt.Equal(want) {
			t.Fatalf("live snapshot fetched at %s, want the fixed clock %s", snap.FetchedAt, want)
		}
		cached, err := fixture.AccountSnapshot("B")
		if err != nil {
			t.Fatal(err)
		}
		if !cached.FetchedAt.Equal(want.Add(-time.Hour)) {
			t.Fatalf("cached snapshot fetched at %s, want one hour before the clock", cached.FetchedAt)
		}
		if !fixture.Fresh(snap) {
			t.Fatal("fresh live snapshot must be attributable at the fixed clock")
		}
		if fixture.Fresh(cached) {
			t.Fatal("a one hour old sample must not be fresh with a five minute TTL")
		}
	})

	t.Run("identities", func(t *testing.T) {
		labels := fixture.AccountLabels()
		want := []string{"A", "A alias", "B", "C"}
		if strings.Join(labels, ",") != strings.Join(want, ",") {
			t.Fatalf("account labels are %v, want %v", labels, want)
		}
		aKey, err := fixture.ScopeKey("A")
		if err != nil {
			t.Fatal(err)
		}
		aliasKey, err := fixture.ScopeKey("A alias")
		if err != nil {
			t.Fatal(err)
		}
		if aKey != aliasKey {
			t.Fatalf("A and its alias must share one identity: %s != %s", aKey, aliasKey)
		}
		bKey, err := fixture.ScopeKey("B")
		if err != nil {
			t.Fatal(err)
		}
		cKey, err := fixture.ScopeKey("C")
		if err != nil {
			t.Fatal(err)
		}
		if bKey == aKey || cKey == aKey || cKey == bKey {
			t.Fatalf("distinct accounts must not share an identity: A=%s B=%s C=%s", aKey, bKey, cKey)
		}
		auxiliary, ok := fixture.Account("C")
		if !ok || auxiliary.Role != "auxiliary" {
			t.Fatalf("C must be the auxiliary account, got %+v", auxiliary)
		}
		if auxiliary.Provider != "agy" {
			t.Fatalf("auxiliary account must use a different provider, got %q", auxiliary.Provider)
		}
		if _, ok := fixture.Account("unknown"); ok {
			t.Fatal("unknown labels must not resolve")
		}
		if _, err := fixture.Scope("unknown"); err == nil {
			t.Fatal("unknown labels must not produce a scope")
		}
	})

	t.Run("families", func(t *testing.T) {
		if len(fixture.Families) < 2 {
			t.Fatalf("scenario declares %d families, want at least two", len(fixture.Families))
		}
		seen := make(map[string]struct{}, len(fixture.Families))
		for _, family := range fixture.Families {
			if family.Key == "" || family.Name == "" {
				t.Fatalf("family without key or name: %+v", family)
			}
			for _, window := range family.Windows {
				if window.Group != family.Key {
					t.Fatalf("window %q declares group %q, want its family %q", window.Kind, window.Group, family.Key)
				}
				if window.Kind == "" {
					t.Fatalf("family %q has a window without a duration", family.Key)
				}
			}
			seen[family.Key] = struct{}{}
		}
		if len(seen) != len(fixture.Families) {
			t.Fatalf("families must have distinct keys, got %v", seen)
		}
		snap, err := fixture.AccountSnapshot("A")
		if err != nil {
			t.Fatal(err)
		}
		kinds := make([]string, 0, len(snap.Windows))
		groups := make(map[string]struct{}, len(snap.Windows))
		for _, window := range snap.Windows {
			kinds = append(kinds, window.Kind)
			groups[window.Group] = struct{}{}
		}
		if strings.Join(kinds, ",") != "5h,weekly,daily,monthly" {
			t.Fatalf("A must expose the declared durations, got %v", kinds)
		}
		if len(groups) != 2 {
			t.Fatalf("A must span two independent groups, got %v", groups)
		}
	})

	t.Run("subscription", func(t *testing.T) {
		want := UsageFixtureSubscription{
			Name:             "Plano compartilhado sintético",
			Provider:         "codex",
			Ownership:        "company",
			AssignedTo:       "Pessoa Sintética",
			Team:             "Equipe Sintética",
			PlanLabel:        "Team",
			MonthlyCostMinor: 1200,
			Currency:         "USD",
		}
		if fixture.Subscription != want {
			t.Fatalf("subscription is %+v, want %+v", fixture.Subscription, want)
		}
	})

	t.Run("scenarios", func(t *testing.T) {
		required := []string{
			"zero_and_weekly_80",
			"independent_group_usable",
			"reset_in_past",
			"cache_one_hour",
			"negative_percent",
			"null_percent",
			"rate_limited_with_percent",
			"rate_limited_without_percent",
			"identity_switch",
			"alias_complementary",
		}
		for _, id := range required {
			scenario, ok := fixture.Scenario(id)
			if !ok {
				t.Fatalf("scenario %q is missing from %s", id, UsageFixtureDataFile)
			}
			if scenario.Title == "" || scenario.Note == "" {
				t.Fatalf("scenario %q must explain itself, got %+v", id, scenario)
			}
			if _, err := fixture.ScenarioSnapshot(id); err != nil {
				t.Fatalf("scenario %q does not project: %v", id, err)
			}
		}
		past, err := fixture.ScenarioSnapshot("reset_in_past")
		if err != nil {
			t.Fatal(err)
		}
		if fixture.Fresh(past) {
			t.Fatal("a window whose reset is already past cannot be fresh")
		}
		negative, err := fixture.ScenarioSnapshot("negative_percent")
		if err != nil {
			t.Fatal(err)
		}
		if negative.Windows[0].RemainingPercent != nil {
			t.Fatal("a negative percent must not be converted into a remaining value")
		}
		upgraded, err := fixture.ScenarioSnapshot("identity_switch")
		if err != nil {
			t.Fatal(err)
		}
		if upgraded.AccountScope.IdentityVersion != "2" || upgraded.AccountScope.AccountID != "acct_a_v2" {
			t.Fatalf("identity switch must carry a new scope, got %+v", upgraded.AccountScope)
		}
		companion, err := fixture.ScenarioCompanionSnapshot("alias_complementary")
		if err != nil {
			t.Fatal(err)
		}
		if len(companion.Windows) != 1 || companion.Windows[0].Kind != "weekly" {
			t.Fatalf("alias companion must report the complementary weekly window, got %+v", companion.Windows)
		}
		if _, err := fixture.ScenarioSnapshot("missing"); err == nil {
			t.Fatal("unknown scenario IDs must not project")
		}
	})

	t.Run("exclusive database and registry", func(t *testing.T) {
		if !pathWithin(fixture.Root, fixture.DatabasePath) || !pathWithin(fixture.Root, fixture.RegistryPath) {
			t.Fatalf("database %s and registry %s must stay inside %s", fixture.DatabasePath, fixture.RegistryPath, fixture.Root)
		}
		if _, err := os.Stat(fixture.RegistryPath); err != nil {
			t.Fatalf("exclusive registry was not seeded: %v", err)
		}
		database, err := store.Open(fixture.DatabasePath)
		if err != nil {
			t.Fatalf("open exclusive database: %v", err)
		}
		if _, err := database.CreateProject(store.Project{Name: "fixture", CanonicalPath: fixture.Workspace}); err != nil {
			_ = database.Close()
			t.Fatalf("write to the exclusive database: %v", err)
		}
		if err := database.Close(); err != nil {
			t.Fatalf("close exclusive database: %v", err)
		}
		reg := registry.NewRegistry(fixture.RegistryPath)
		if err := reg.Register(registry.RuntimeSession{RuntimeID: "rt-fixture", ProviderID: "codex", ProfileID: "a", Workspace: fixture.Workspace}); err != nil {
			t.Fatalf("write to the exclusive registry: %v", err)
		}
		reopened := registry.NewRegistry(fixture.RegistryPath)
		if _, ok := reopened.Get("rt-fixture"); !ok {
			t.Fatal("the exclusive registry did not persist the runtime")
		}
	})

	t.Run("dynamic loopback", func(t *testing.T) {
		if !isLoopbackAddr(fixture.LoopbackAddr) {
			t.Fatalf("loopback %q is not on a loopback interface", fixture.LoopbackAddr)
		}
		body := httpGet(t, fixture.LoopbackURL+"/health")
		if !strings.Contains(body, `"fixture":"usage-manager"`) {
			t.Fatalf("unexpected loopback health payload: %s", body)
		}
		if _, port, err := net.SplitHostPort(fixture.LoopbackAddr); err != nil || port == "0" || port == "" {
			t.Fatalf("loopback port is not resolved: %q", fixture.LoopbackAddr)
		}
		other := NewUsageFixtureAt(t, t.TempDir())
		if other.LoopbackAddr == fixture.LoopbackAddr {
			t.Fatalf("two fixtures bound the same port %s", fixture.LoopbackAddr)
		}
	})

	t.Run("fake adapter", func(t *testing.T) {
		adapter := fixture.Adapter("A")
		if adapter.Calls() != 0 {
			t.Fatalf("fake adapter started with %d calls", adapter.Calls())
		}
		snap, err := adapter.ProbeUsage(context.Background(), model.Profile{Provider: "codex", Name: "a"})
		if err != nil {
			t.Fatalf("fake adapter probe: %v", err)
		}
		if adapter.Calls() != 1 {
			t.Fatalf("fake adapter recorded %d calls, want 1", adapter.Calls())
		}
		if snap.ProviderID != "codex" || !snap.AccountScope.Verifiable() {
			t.Fatalf("fake adapter returned an unattributed snapshot: %+v", snap)
		}
		failure := errors.New("synthetic provider failure")
		adapter.SetFailure(failure)
		if _, err := adapter.ProbeUsage(context.Background(), model.Profile{Provider: "codex", Name: "a"}); !errors.Is(err, failure) {
			t.Fatalf("fake adapter must surface the injected failure, got %v", err)
		}
		adapter.SetFailure(nil)
		if _, err := adapter.ProbeUsage(context.Background(), model.Profile{Provider: "codex", Name: "a"}); err != nil {
			t.Fatalf("fake adapter did not recover: %v", err)
		}
		scenario := fixture.ScenarioAdapter("null_percent")
		projected, err := scenario.ProbeUsage(context.Background(), model.Profile{Provider: "codex", Name: "scenario-null"})
		if err != nil {
			t.Fatalf("scenario adapter probe: %v", err)
		}
		if len(projected.Windows) != 1 || projected.Windows[0].RemainingPercent != nil {
			t.Fatalf("scenario adapter must preserve the absent percent, got %+v", projected.Windows)
		}
	})

	t.Run("monitoring marker", func(t *testing.T) {
		fixture.ApplyEnv(t)
		root, err := fixture.ProfileRoot("C")
		if err != nil {
			t.Fatal(err)
		}
		if blocked, err := profilepolicy.MonitoringOnly("agy", "c"); err != nil || blocked {
			t.Fatalf("auxiliary profile started unmarked: blocked=%v err=%v", blocked, err)
		}
		if err := os.WriteFile(filepath.Join(root, "monitoring-only"), nil, 0o600); err != nil {
			t.Fatalf("write monitoring marker: %v", err)
		}
		if blocked, err := profilepolicy.MonitoringOnly("agy", "c"); err != nil || !blocked {
			t.Fatalf("monitoring marker was not honored: blocked=%v err=%v", blocked, err)
		}
	})

	t.Run("isolated environment", func(t *testing.T) {
		env := fixture.EnvMap()
		sentinel := env["NEXUS_USAGE_FIXTURE_SENTINEL"]
		if sentinel == "" || pathWithin(fixture.Root, sentinel) {
			t.Fatalf("NEXUS_USAGE_FIXTURE_SENTINEL=%q must point outside the fixture root", sentinel)
		}
		for _, entry := range usageFixtureExternalEnvViolations(fixture.Env(), fixture.Root) {
			t.Fatalf("isolated environment %s escapes the fixture root", entry)
		}
		if env["PATH"] != fixture.BinDir {
			t.Fatalf("isolated PATH=%q must contain only the fixture bin dir %q", env["PATH"], fixture.BinDir)
		}
		if env["NEXUS_WEB_HOST"] != "127.0.0.1" {
			t.Fatalf("isolated loopback host is %q, want 127.0.0.1", env["NEXUS_WEB_HOST"])
		}
		if hostHome := os.Getenv("HOME"); hostHome != "" && env["HOME"] == hostHome {
			t.Fatalf("isolated HOME still points at the host home %q", hostHome)
		}
		if env["NEXUS_REAL_HOME"] != fixture.RealHome || env["AI_REAL_HOME"] != fixture.RealHome {
			t.Fatalf("both real-home variables must point at the fixture real home: %q / %q", env["NEXUS_REAL_HOME"], env["AI_REAL_HOME"])
		}
		if port := env["NEXUS_WEB_PORT"]; port == "" || port == "0" {
			t.Fatalf("dynamic loopback port was not published: %q", port)
		}
		if env["XDG_DATA_HOME"] != fixture.XDGDataHome || env["XDG_CONFIG_HOME"] != fixture.XDGConfigHome {
			t.Fatalf("XDG directories are not the fixture directories: %q / %q", env["XDG_DATA_HOME"], env["XDG_CONFIG_HOME"])
		}
		if env["AI_CLI_DATA_DIR"] != fixture.LegacyDataDir || env["AI_MANAGER_CONFIG_DIR"] != fixture.ConfigDir {
			t.Fatalf("legacy directories are not the fixture directories: %q / %q", env["AI_CLI_DATA_DIR"], env["AI_MANAGER_CONFIG_DIR"])
		}
	})

	t.Run("product paths resolve to the fixture", func(t *testing.T) {
		fixture.ApplyEnv(t)
		if got, err := config.DataDir(); err != nil || filepath.Clean(got) != filepath.Clean(fixture.DataDir) {
			t.Fatalf("config.DataDir()=%q,%v, want the fixture data dir %q", got, err, fixture.DataDir)
		}
		if got, err := config.ConfigDir(); err != nil || filepath.Clean(got) != filepath.Clean(fixture.ConfigDir) {
			t.Fatalf("config.ConfigDir()=%q,%v, want the fixture config dir %q", got, err, fixture.ConfigDir)
		}
		if got, err := config.StateDir(); err != nil || filepath.Clean(got) != filepath.Clean(fixture.StateDir) {
			t.Fatalf("config.StateDir()=%q,%v, want the fixture state dir %q", got, err, fixture.StateDir)
		}
		if got := config.BaseHome(); filepath.Clean(got) != filepath.Clean(fixture.RealHome) {
			t.Fatalf("config.BaseHome()=%q, want the fixture real home %q", got, fixture.RealHome)
		}
		if got, err := config.ProfileRoot("codex", "a"); err != nil || filepath.Clean(got) != filepath.Clean(filepath.Join(fixture.DataDir, "profiles", "codex", "a")) {
			t.Fatalf("config.ProfileRoot()=%q,%v, want the fixture profile root", got, err)
		}
	})
}

// usageFixtureReport is the path-normalized description a child process writes.
type usageFixtureReport struct {
	Root           string   `json:"root"`
	Loopback       string   `json:"loopback"`
	Clock          string   `json:"clock"`
	RealHome       string   `json:"real_home"`
	Home           string   `json:"home"`
	DataDir        string   `json:"data_dir"`
	ConfigDir      string   `json:"config_dir"`
	StateDir       string   `json:"state_dir"`
	DatabasePath   string   `json:"database_path"`
	RegistryPath   string   `json:"registry_path"`
	XDGData        string   `json:"xdg_data"`
	LegacyDataDir  string   `json:"legacy_data_dir"`
	HostPaths      int      `json:"host_paths"`
	Accounts       []string `json:"accounts"`
	ScopeKeys      []string `json:"scope_keys"`
	Families       []string `json:"families"`
	Kinds          []string `json:"kinds"`
	Subscription   string   `json:"subscription"`
	CacheStatuses  []string `json:"cache_statuses"`
	Profiles       []string `json:"profiles"`
	Projects       int      `json:"projects"`
	RegistryIDs    []string `json:"registry_ids"`
	Monitoring     bool     `json:"monitoring"`
	FreshLive      []string `json:"fresh_live"`
	SentinelDigest string   `json:"sentinel_digest"`
	LoopbackBody   string   `json:"loopback_body"`
	ProviderCLI    string   `json:"provider_cli"`
}

func buildUsageFixtureReport(t *testing.T, fixture *UsageFixture) usageFixtureReport {
	t.Helper()
	report := usageFixtureReport{
		Root:           fixture.Root,
		Loopback:       fixture.LoopbackAddr,
		Clock:          fixture.Now().Format(time.RFC3339Nano),
		RealHome:       fixture.RealHome,
		Home:           fixture.Home,
		DataDir:        fixture.DataDir,
		ConfigDir:      fixture.ConfigDir,
		StateDir:       fixture.StateDir,
		DatabasePath:   fixture.DatabasePath,
		RegistryPath:   fixture.RegistryPath,
		XDGData:        fixture.XDGDataHome,
		LegacyDataDir:  fixture.LegacyDataDir,
		Subscription:   fmt.Sprintf("%s|%d|%s", fixture.Subscription.Name, fixture.Subscription.MonthlyCostMinor, fixture.Subscription.Currency),
		SentinelDigest: SentinelDigest(t, fixture.ExternalRoot),
		LoopbackBody:   httpGet(t, fixture.LoopbackURL+"/health"),
	}

	dataDir, err := config.DataDir()
	if err != nil {
		t.Fatalf("child config.DataDir: %v", err)
	}
	configDir, err := config.ConfigDir()
	if err != nil {
		t.Fatalf("child config.ConfigDir: %v", err)
	}
	stateDir, err := config.StateDir()
	if err != nil {
		t.Fatalf("child config.StateDir: %v", err)
	}
	if filepath.Clean(dataDir) != filepath.Clean(fixture.DataDir) ||
		filepath.Clean(configDir) != filepath.Clean(fixture.ConfigDir) ||
		filepath.Clean(stateDir) != filepath.Clean(fixture.StateDir) {
		t.Fatalf("child product paths are not the fixture paths: data=%q config=%q state=%q", dataDir, configDir, stateDir)
	}
	if got := config.BaseHome(); filepath.Clean(got) != filepath.Clean(fixture.RealHome) {
		t.Fatalf("child config.BaseHome()=%q, want the fixture real home %q", got, fixture.RealHome)
	}

	// The audit reads the environment the child actually inherited, not the one
	// the builder intended, so an inherited host value cannot slip through.
	for _, entry := range usageFixtureExternalEnvViolations(os.Environ(), fixture.Root) {
		t.Fatalf("child environment %s escapes the fixture root", entry)
	}
	if hostHome := os.Getenv("HOME"); hostHome != "" && filepath.Clean(hostHome) != filepath.Clean(fixture.Home) {
		report.HostPaths++
	}

	labels := fixture.AccountLabels()
	sort.Strings(labels)
	report.Accounts = labels
	for _, label := range fixture.AccountLabels() {
		key, err := fixture.ScopeKey(label)
		if err != nil {
			t.Fatalf("child scope for %q: %v", label, err)
		}
		report.ScopeKeys = append(report.ScopeKeys, label+"="+key)
		account, ok := fixture.Account(label)
		if !ok {
			t.Fatalf("child account %q disappeared", label)
		}
		snap, err := fixture.AccountSnapshot(label)
		if err != nil {
			t.Fatalf("child snapshot for %q: %v", label, err)
		}
		report.CacheStatuses = append(report.CacheStatuses, label+"="+account.Status)
		report.Kinds = append(report.Kinds, label+"="+windowKinds(snap))
		if account.Status == string(model.UsageLive) && fixture.Fresh(snap) {
			report.FreshLive = append(report.FreshLive, label)
		}
	}
	sort.Strings(report.CacheStatuses)
	sort.Strings(report.Kinds)
	sort.Strings(report.FreshLive)

	for _, family := range fixture.Families {
		report.Families = append(report.Families, family.Key)
	}

	profiles, err := profile.List()
	if err != nil {
		t.Fatalf("child profile.List: %v", err)
	}
	for _, p := range profiles {
		report.Profiles = append(report.Profiles, p.Provider+"/"+p.Name)
	}
	sort.Strings(report.Profiles)

	database, err := store.Open(fixture.DatabasePath)
	if err != nil {
		t.Fatalf("child open exclusive database: %v", err)
	}
	if _, err := database.CreateProject(store.Project{Name: "fixture", CanonicalPath: fixture.Workspace}); err != nil {
		_ = database.Close()
		t.Fatalf("child write to the exclusive database: %v", err)
	}
	projects, err := database.ListProjects()
	if err != nil {
		_ = database.Close()
		t.Fatalf("child list projects: %v", err)
	}
	report.Projects = len(projects)
	if err := database.Close(); err != nil {
		t.Fatalf("child close exclusive database: %v", err)
	}

	reg := registry.NewRegistry(fixture.RegistryPath)
	if err := reg.Register(registry.RuntimeSession{RuntimeID: "rt-fixture", ProviderID: "codex", ProfileID: "a", Workspace: fixture.Workspace}); err != nil {
		t.Fatalf("child write to the exclusive registry: %v", err)
	}
	reopened := registry.NewRegistry(fixture.RegistryPath)
	for _, session := range reopened.List() {
		report.RegistryIDs = append(report.RegistryIDs, session.RuntimeID)
	}
	sort.Strings(report.RegistryIDs)
	if len(report.RegistryIDs) != 1 {
		t.Fatalf("child registry must persist exactly one runtime, got %v", report.RegistryIDs)
	}

	auxiliaryRoot, err := fixture.ProfileRoot("C")
	if err != nil {
		t.Fatalf("child resolve auxiliary profile root: %v", err)
	}
	if err := os.WriteFile(filepath.Join(auxiliaryRoot, "monitoring-only"), nil, 0o600); err != nil {
		t.Fatalf("child write monitoring marker: %v", err)
	}
	blocked, err := profilepolicy.MonitoringOnly("agy", "c")
	if err != nil {
		t.Fatalf("child monitoring policy: %v", err)
	}
	report.Monitoring = blocked

	for _, name := range []string{"codex", "claude", "gemini", "cursor-agent", "opencode"} {
		path, lookErr := exec.LookPath(name)
		if lookErr != nil {
			continue
		}
		if !pathWithin(fixture.Root, path) {
			report.ProviderCLI = name + "=" + path
			break
		}
	}
	if report.ProviderCLI != "" {
		t.Fatalf("child resolved the host provider CLI instead of a fixture stub: %s", report.ProviderCLI)
	}
	return report
}

func windowKinds(snap model.UsageSnapshot) string {
	kinds := make([]string, 0, len(snap.Windows))
	for _, window := range snap.Windows {
		kinds = append(kinds, window.Kind+"/"+window.Group)
	}
	return strings.Join(kinds, ",")
}

func (r usageFixtureReport) raw(t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	return string(data)
}

// normalized replaces every run-specific absolute path and port with a stable
// token, so two isolated runs become comparable.
func (r usageFixtureReport) normalized(t *testing.T, root, loopback string) string {
	t.Helper()
	out := r.raw(t)
	for _, pair := range [][2]string{{root, "{root}"}, {loopback, "{loopback}"}} {
		if pair[0] == "" {
			continue
		}
		out = strings.ReplaceAll(out, pair[0], pair[1])
		out = strings.ReplaceAll(out, strings.ReplaceAll(pair[0], `\`, `\\`), pair[1])
	}
	return out
}

func (r usageFixtureReport) normalizedDigest(t *testing.T, root, loopback string) string {
	t.Helper()
	sum := sha256.Sum256([]byte(r.normalized(t, root, loopback)))
	return hex.EncodeToString(sum[:])
}

func runUsageFixtureChild(t *testing.T, fixture *UsageFixture) usageFixtureReport {
	t.Helper()
	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("resolve test executable: %v", err)
	}
	// The report lives inside the fixture root: the child asserts that every
	// absolute environment value stays there.
	reportPath := filepath.Join(fixture.Root, "child-report.json")
	cmd := exec.Command(executable, "-test.run="+usageFixtureChildRun)
	// The child environment is built from scratch: it never inherits the parent
	// process environment, so no host path or credential variable can leak in.
	cmd.Env = append(fixture.Env(), usageFixtureChildEnv+"=1", usageFixtureChildReport+"="+reportPath)
	cmd.Dir = fixture.Workspace
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("fixture child process failed: %v\n%s", err, out)
	}
	raw, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("read child report %s: %v\n%s", reportPath, err, out)
	}
	var report usageFixtureReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatalf("decode child report %s: %v\n%s", reportPath, err, raw)
	}
	return report
}

func httpGet(t *testing.T, url string) string {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: status %d", url, response.StatusCode)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read %s: %v", url, err)
	}
	return string(body)
}
