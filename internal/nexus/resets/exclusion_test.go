package resets

import (
	"errors"
	"slices"
	"testing"

	"github.com/IAPro-Community/nexus/internal/core/reset"
)

func TestResetDisableAfterProfileRemoval(t *testing.T) {
	f := testResets(t, 3)
	f.enable(t, "codex:ia0", "codex:ia1")
	f.profiles = f.profiles[1:]
	p := f.run(t, Request{Operation: "list"}).Policy
	p.Automatic = false
	view := f.run(t, Request{Operation: "policy", Policy: &p})
	if view.Policy.Automatic || !slices.Equal(view.Policy.Excluded, []string{"codex:ia1"}) {
		t.Fatalf("expected a revoked policy preserving live exclusions, got %+v", view.Policy)
	}
	if _, err := f.Run(t.Context(), Request{Operation: "policy", Policy: &p}); !errors.Is(err, ErrStale) {
		t.Fatalf("expected revision conflict, got %v", err)
	}
	p = view.Policy
	p.Excluded = append(p.Excluded, "codex:unknown")
	if _, err := f.Run(t.Context(), Request{Operation: "policy", Policy: &p}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unexpected exclusion should be rejected, got %v", err)
	}
}

func TestResetExclusionRequiresIdentity(t *testing.T) {
	for _, state := range []string{"unread", "lost", "known alias", "known distinct", "other provider", "changed generation"} {
		t.Run(state, func(t *testing.T) {
			f := testResets(t, 4)
			f.dedup = state != "known distinct" && state != "changed generation"
			f.usage = 100
			excluded := "codex:ia0"
			if state == "other provider" {
				excluded = "claude:ia3"
			}
			f.enable(t, excluded)
			if state != "unread" && state != "other provider" {
				f.run(t, Request{Operation: "refresh", Accounts: []string{excluded}})
			}
			switch state {
			case "lost":
				if err := f.observe(f.profiles[0], reset.Snapshot{Status: reset.Login}, f.now()); err != nil {
					t.Fatal(err)
				}
			case "changed generation":
				f.profiles[0].AccountScope.IdentityVersion = "2"
			}
			restored := f.Blocked(t.Context(), f.profiles[1].AccountScope)
			want := state == "known distinct" || state == "other provider"
			if restored != want || (f.posts.Load() > 0) != want {
				t.Fatalf("restored=%v, posts=%d, want restoration=%v", restored, f.posts.Load(), want)
			}
		})
	}
}

func TestResetUnrelatedSettingPreservesMissingExclusion(t *testing.T) {
	f := testResets(t, 2)
	f.enable(t, "codex:ia0")
	f.profiles = f.profiles[1:]
	p := f.run(t, Request{Operation: "list"}).Policy
	p.Claude = false
	v := f.run(t, Request{Operation: "policy", Policy: &p})
	if !slices.Equal(v.Policy.Excluded, []string{"codex:ia0"}) {
		t.Fatalf("lost exclusion while automation remained enabled, got %+v", v.Policy)
	}
	f.usage = 100
	if f.Blocked(t.Context(), f.profiles[0].AccountScope) || f.posts.Load() != 0 {
		t.Fatal("an unrelated policy change silently enabled a possible alias")
	}
}
