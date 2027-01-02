package resets

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/browsercontrol"
	"github.com/IAPro-Community/nexus/internal/core/reset"
)

func TestResetWebConsentAndAccountIsolation(t *testing.T) {
	f := testResets(t, 1)
	f.profiles[0].Provider = "claude"
	f.profiles[0].AccountScope.ProviderID = "claude"
	p := f.profiles[0]
	snap := reset.Snapshot{Identity: "id"}
	other := p
	other.AccountScope.IdentityVersion = "2"
	if browserKey(p, snap) == browserKey(other, snap) || browserKey(p, snap) == browserKey(p, reset.Snapshot{Identity: "different"}) {
		t.Fatal("web login crossed an account or generation")
	}
	f.enable(t)
	f.usage = 100
	f.program = "web"
	if f.Blocked(t.Context(), p.AccountScope) || f.posts.Load() != 0 {
		t.Fatal("web automation without consent")
	}
	f.Tick(t.Context(), f.profiles, "leader")
	v := f.run(t, Request{Operation: "list"})
	if v.Rows[0].Due != 0 {
		t.Fatal("scheduled a browser action without consent")
	}
	policy := v.Policy
	policy.Web = true
	policy.Claude = false
	v = f.run(t, Request{Operation: "policy", Policy: &policy})
	if f.Blocked(t.Context(), p.AccountScope) || f.posts.Load() != 0 {
		t.Fatal("web consent bypassed provider consent")
	}
	policy = v.Policy
	policy.Claude = true
	f.run(t, Request{Operation: "policy", Policy: &policy})
	if !f.Blocked(t.Context(), p.AccountScope) || f.posts.Load() != 1 {
		t.Fatal("expected exactly one authorized recovery")
	}
}

func TestResetWebOfferNeedsKnownWindows(t *testing.T) {
	now := time.Now()
	snap := reset.Snapshot{Identity: "id", Windows: []reset.Window{{Kind: "five_hour", Used: 90, Renews: now.Add(time.Hour).Unix()}}}
	for _, e := range []browsercontrol.UsageEvidence{
		{Status: "verified", FiveHour: true}, {Status: "offer"}, {Status: "offer", Weekly: true, FiveHour: true},
		{Status: "offer", FiveHour: true, Expires: now.Unix()}, {Status: "mismatch", FiveHour: true},
	} {
		if webOffer(snap, e, now) != nil {
			t.Error("unexpected offer", e)
		}
	}
	evidence := browsercontrol.UsageEvidence{Status: "offer", FiveHour: true}
	g := webOffer(snap, evidence, now)
	if g == nil || !g.Usable || g.Program != "web" || g.Count != 1 || qualifies(g, "expiry", now) {
		t.Fatal(g)
	}
	snap.Windows[0].Kind = "5h"
	snap.Windows[0].Used = 10
	if webOffer(snap, evidence, now).Usable {
		t.Fatal("ignored Codex threshold")
	}
}
