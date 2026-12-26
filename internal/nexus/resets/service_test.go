package resets

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/reset"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

type fixture struct {
	*Service
	profiles     []model.Profile
	nowAt        time.Time
	reads, posts atomic.Int32
	outcome      string
	program      string
	usage        float64
	lifetime     time.Duration
	dedup        bool
	changed      bool
	mu           sync.Mutex
	used         map[string]bool
}

func testResets(t *testing.T, n int) *fixture {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "resets.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	f := &fixture{Service: New(st), nowAt: time.Date(2026, 11, 2, 14, 0, 0, 0, time.UTC), outcome: reset.Used, usage: 90, lifetime: 30 * time.Minute, used: map[string]bool{}}
	for i := 0; i < n; i++ {
		p := model.Profile{Provider: "codex", Name: fmt.Sprintf("ia%d", i)}
		if i >= 3 {
			p.Provider = "claude"
		}
		p.AccountScope = model.AccountScope{ProfileID: p.Name, ProviderID: p.Provider, AccountID: p.Name, IdentityVersion: "1"}
		f.profiles = append(f.profiles, p)
	}
	f.now = func() time.Time { return f.nowAt }
	f.notify = func(Event) bool { return true }
	f.onRecovery = nil
	f.admit = func(model.Profile) (func(), error) { return func() {}, nil }
	f.list = func() ([]model.Profile, error) { return slices.Clone(f.profiles), nil }
	f.probe = f.fake
	return f
}
func (f *fixture) fake(_ context.Context, p model.Profile, auth reset.Authorize) (reset.Snapshot, string) {
	f.reads.Add(1)
	id := name(p)
	if f.dedup {
		id = "alias"
	}
	if f.changed {
		id += "new"
	}
	allowed := true
	w := reset.Window{Kind: "5h", Used: f.usage, Renews: time.Date(2026, 11, 2, 18, 0, 0, 0, time.UTC).Unix()}
	snap := reset.Snapshot{Status: reset.Ready, Identity: reset.Hash(id), Allowed: &allowed}
	f.mu.Lock()
	used := f.used[id]
	f.mu.Unlock()
	if used {
		w.Used = 0
		snap.Windows = []reset.Window{w}
		return snap, ""
	}
	snap.Windows = []reset.Window{w}
	snap.Count = 1
	snap.Grants = []reset.Grant{{Program: f.program, Key: reset.Hash(id + "credit"), Usable: true, Count: 1, Expires: time.Date(2026, 11, 2, 14, 0, 0, 0, time.UTC).Add(f.lifetime).Unix(), Windows: snap.Windows}}
	if auth == nil {
		return snap, ""
	}
	key, request := auth(snap)
	if key == "" || request == "" {
		return snap, ""
	}
	f.posts.Add(1)
	if f.outcome == reset.Used {
		f.mu.Lock()
		f.used[id] = true
		f.mu.Unlock()
	}
	return snap, f.outcome
}
func (f *fixture) run(t *testing.T, r Request) View {
	t.Helper()
	v, err := f.Run(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func (f *fixture) enable(t *testing.T, except ...string) {
	t.Helper()
	prefs := store.DefaultCapacityPreferences()
	prefs.BackgroundEnabled = true
	if err := f.st.PutCapacityPreferences(prefs); err != nil {
		t.Fatal(err)
	}
	f.run(t, Request{Operation: "policy", Policy: &Policy{Automatic: true, Claude: true, Excluded: except}})
	if _, held, err := f.st.AcquireCapacityLease("leader", f.now(), time.Hour); err != nil || !held {
		t.Fatal(err)
	}
}
func TestResetFleetReview(t *testing.T) {
	f := testResets(t, 12)
	v := f.run(t, Request{Operation: "list"})
	if len(v.Rows) != 12 || v.Policy.Automatic || v.Policy.Claude || f.reads.Load() != 0 {
		t.Fatal("unsafe defaults")
	}
	v = f.run(t, Request{Operation: "preview", All: true})
	if len(v.Preview) != 3 {
		t.Fatal(v.Preview)
	}
	f.enable(t)
	f.profiles[1].MonitoringOnly = true
	f.profiles[5].Disabled = true
	v = f.run(t, Request{Operation: "preview", All: true})
	if len(v.Preview) != 10 || f.posts.Load() != 0 || f.reads.Load() != 23 || v.Token == "" {
		t.Fatal(v.Preview)
	}
	r := Request{Operation: "apply", Token: v.Token}
	v = f.run(t, r)
	if f.posts.Load() != 10 || v.Month.Used != 10 || v.Month.Received != 12 || v.Month.Recovered != 900 {
		t.Fatalf("%+v %+v", v.Month, v.Results)
	}
	if _, err := f.Run(t.Context(), r); !errors.Is(err, ErrStale) {
		t.Fatal(err)
	}
}
func TestResetPreviewBoundToIdentityUsagePolicyAndTime(t *testing.T) {
	for _, kind := range []string{"identity", "usage", "policy", "expiry", "generation", "monitoring"} {
		t.Run(kind, func(t *testing.T) {
			f := testResets(t, 1)
			v := f.run(t, Request{Operation: "preview", All: true})
			switch kind {
			case "identity":
				f.changed = true
			case "usage":
				f.usage = 96
			case "policy":
				f.enable(t)
			case "expiry":
				f.nowAt = f.nowAt.Add(4 * time.Minute)
			case "generation":
				f.profiles[0].AccountScope.IdentityVersion = "2"
			case "monitoring":
				f.profiles[0].MonitoringOnly = true
			}
			_, _ = f.Run(t.Context(), Request{Operation: "apply", Token: v.Token})
			if f.posts.Load() != 0 {
				t.Fatal("stale preview accepted")
			}
		})
	}
}
func TestResetUncertainAliasesAndConcurrentAttempts(t *testing.T) {
	f := testResets(t, 3)
	f.dedup = true
	f.outcome = reset.Uncertain
	v := f.run(t, Request{Operation: "preview", All: true})
	v2 := f.run(t, Request{Operation: "preview", All: true})
	if len(v.Preview) != 1 || v.Rows[1].Alias == "" {
		t.Fatal(v)
	}
	var wg sync.WaitGroup
	for _, token := range []string{v.Token, v2.Token} {
		wg.Go(func() { _, _ = f.Run(t.Context(), Request{Operation: "apply", Token: token}) })
	}
	wg.Wait()
	v = f.run(t, Request{Operation: "preview", All: true})
	if f.posts.Load() != 1 || !v.Rows[0].Blocked || v.Token != "" {
		t.Fatal(v)
	}
	f.used["alias"] = true
	v = f.run(t, Request{Operation: "refresh", All: true})
	if v.Rows[0].Blocked || v.Month.Used != 1 || f.posts.Load() != 1 {
		t.Fatal(v.Month)
	}
}

func TestResetExpiryCountdown(t *testing.T) {
	for _, kind := range []string{"use", "cancel", "late", "low", "no notice", "lost lease", "exclude", "changed usage", "disabled", "natural"} {
		t.Run(kind, func(t *testing.T) {
			f := testResets(t, 1)
			switch kind {
			case "exclude":
				f.enable(t, "codex:ia0")
			case "disabled":
			default:
				f.enable(t)
			}
			switch kind {
			case "late":
				f.lifetime = 4 * time.Minute
			case "low":
				f.usage = 74
			case "no notice":
				f.notify = func(Event) bool { return false }
			case "natural":
				original := f.probe
				f.probe = func(ctx context.Context, p model.Profile, auth reset.Authorize) (reset.Snapshot, string) {
					snap, result := original(ctx, p, auth)
					snap.Grants[0].Windows[0].Renews = f.now().Add(time.Minute).Unix()
					return snap, result
				}
			}
			tick := func() { f.Tick(t.Context(), f.profiles, "leader") }
			tick()
			f.nowAt = f.nowAt.Add(299 * time.Second)
			tick()
			if f.posts.Load() != 0 {
				t.Fatal("early spend")
			}
			switch kind {
			case "cancel":
				f.run(t, Request{Operation: "cancel", Accounts: []string{"codex:ia0"}})
			case "lost lease":
				_ = f.st.ReleaseCapacityLease("leader")
			case "changed usage":
				f.usage = 30
			}
			f.nowAt = f.nowAt.Add(time.Minute)
			tick()
			tick()
			want := int32(0)
			if kind == "use" {
				want = 1
			}
			if f.posts.Load() != want {
				t.Fatal(f.posts.Load())
			}
		})
	}
}

func TestResetBlockedDemandOnly(t *testing.T) {
	f := testResets(t, 1)
	scope := f.profiles[0].AccountScope
	if f.Blocked(t.Context(), scope) || f.reads.Load() != 0 {
		t.Fatal("default must not probe")
	}
	f.enable(t)
	if f.Blocked(t.Context(), scope) {
		t.Fatal("not exhausted")
	}
	f.usage = 100
	f.lifetime = 4 * time.Hour
	f.run(t, Request{Operation: "refresh", All: true})
	f.Tick(t.Context(), f.profiles, "leader")
	if f.posts.Load() != 0 {
		t.Fatal("idle account consumed")
	}
	if !f.Blocked(t.Context(), scope) || f.posts.Load() != 1 {
		t.Fatal("blocked task not restored")
	}
	if v := f.run(t, Request{Operation: "list"}); v.Month.Restored != 1 {
		t.Fatal(v.Month)
	}
}

func TestClaudeConsentLimitedToReviewedBatch(t *testing.T) {
	f := testResets(t, 4)
	v := f.run(t, Request{Operation: "preview", AllowClaudeOnce: true, Accounts: []string{"claude:ia3"}})
	if !slices.Equal(v.Preview, []string{"claude:ia3"}) || f.posts.Load() != 0 {
		t.Fatal(v.Preview)
	}
	v = f.run(t, Request{Operation: "apply", Token: v.Token})
	if v.Policy.Automatic || v.Policy.Claude || f.posts.Load() != 1 {
		t.Fatal(v)
	}
	if _, err := f.Run(t.Context(), Request{Operation: "preview", AllowClaudeOnce: true, Accounts: []string{"codex:ia0"}}); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}

func TestResetDisableAfterExcludedProfileRemoved(t *testing.T) {
	f := testResets(t, 2)
	f.enable(t, "codex:ia1")
	p := f.run(t, Request{Operation: "list"}).Policy
	f.profiles = f.profiles[:1]
	p.Automatic = false
	v := f.run(t, Request{Operation: "policy", Policy: &p})
	if v.Policy.Automatic || len(v.Policy.Excluded) != 0 {
		t.Fatal(v.Policy)
	}
}
