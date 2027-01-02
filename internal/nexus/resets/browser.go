package resets

import (
	"context"
	"slices"
	"time"

	"github.com/IAPro-Community/nexus/internal/browsercontrol"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/core/reset"
)

func browserKey(p model.Profile, snap reset.Snapshot) string {
	return reset.Hash([]string{p.AccountScope.Key(), snap.Identity})
}

func browserFallback(ctx context.Context, p model.Profile, snap reset.Snapshot, authorize reset.Authorize) (reset.Snapshot, string) {
	if snap.Identity == "" || !p.AccountScope.Verifiable() || p.Disabled || p.MonitoringOnly {
		return snap, ""
	}
	b := browsercontrol.UsageBinding{Provider: p.Provider, Digest: browserKey(p, snap)}
	snap.Browser = browsercontrol.UsageLoginState(b.Digest)
	if snap.Browser != "saved" {
		return snap, ""
	}
	switch p.Provider {
	case "claude":
		b.Account, b.Organization, b.Email = claude.ResetBrowserBinding(p, snap.Identity)
	case "codex":
		b.Account = codex.ResetBrowserAccount(p, snap.Identity)
	}
	visit, err := browsercontrol.OpenUsageVisit(ctx, b)
	if err != nil {
		snap.Browser = "startup"
		return snap, ""
	}
	defer visit.Close()
	evidence := visit.Evidence(ctx)
	snap.Browser = evidence.Status
	if snap.Status == reset.Ready { // Native balances always take priority.
		return snap, ""
	}
	if evidence.Status == "empty" && snap.Count == 0 {
		snap.Status = reset.Ready
		return snap, ""
	}
	if evidence.Status != "offer" || snap.Count > 0 || len(snap.Grants) != 0 {
		return snap, ""
	}
	g := webOffer(snap, evidence, time.Now())
	if g == nil {
		snap.Browser = "ambiguous"
		return snap, ""
	}
	snap.Status = reset.Ready
	snap.Grants = []reset.Grant{*g}
	snap.Count = 1
	if authorize == nil {
		return snap, ""
	}
	key, request := authorize(snap)
	if key != g.Key || request == "" {
		return snap, ""
	}
	if snap.Next(time.Now()) == nil {
		return snap, reset.Refused
	}
	return snap, visit.ConfirmFreeReset(ctx, evidence)
}

func webOffer(snap reset.Snapshot, e browsercontrol.UsageEvidence, now time.Time) *reset.Grant {
	if e.Status != "offer" || e.Expires != 0 && e.Expires <= now.Unix() {
		return nil
	}
	g := reset.Grant{Program: "web", Key: reset.Hash([]any{"private-browser", snap.Identity, e}), Expires: e.Expires, Count: 1}
	need := 0
	for _, required := range []bool{e.FiveHour, e.Weekly, e.Fable} {
		if required {
			need++
		}
	}
	for _, w := range snap.Windows {
		if e.FiveHour && (w.Kind == "five_hour" || w.Kind == "5h") || e.Weekly && (w.Kind == "seven_day" || w.Kind == "weekly") || e.Fable && w.Kind == "seven_day_fable" {
			g.Windows = append(g.Windows, w)
		}
	}
	if need == 0 || len(g.Windows) != need {
		return nil
	}
	peak := g.Peak(now)
	g.Usable = peak > 0
	if slices.ContainsFunc(g.Windows, func(w reset.Window) bool { return w.Kind == "weekly" || w.Kind == "5h" }) {
		g.Usable = peak > 20 || peak > 0 && g.Expires > 0 && g.Expires <= now.Add(48*time.Hour).Unix()
	}
	return &g
}
