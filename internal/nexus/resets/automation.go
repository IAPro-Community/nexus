package resets

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/reset"
)

func (s *Service) automatic(p model.Profile, policy Policy) bool {
	if !policy.Automatic || p.Disabled || p.MonitoringOnly || !supported(p) || p.Provider == "claude" && !policy.Claude || slices.Contains(policy.Excluded, name(p)) {
		return false
	}
	prefs, err := s.st.GetCapacityPreferences()
	return err == nil && prefs.Enabled
}

// Exclusions apply to the underlying balance as well as the visible alias.
func (s *Service) excludedIdentity(policy Policy, provider, identity string) bool {
	if len(policy.Excluded) == 0 {
		return false
	}
	ps, err := s.list()
	if err != nil {
		return true
	}
	for _, key := range policy.Excluded {
		if !strings.HasPrefix(key, provider+":") {
			continue
		}
		// Missing evidence cannot prove that an excluded alias has a
		// different balance. Only trust this profile's current generation.
		i := slices.IndexFunc(ps, func(p model.Profile) bool { return name(p) == key })
		if i < 0 {
			return true
		}
		other, _, err := s.cached(ps[i])
		if err != nil || other.Identity == "" || other.Identity == identity {
			return true
		}
	}
	return false
}

func qualifies(g *reset.Grant, trigger string, now time.Time) bool {
	if g == nil || !g.Usable {
		return false
	}
	fableOnly := slices.ContainsFunc(g.Windows, func(w reset.Window) bool { return strings.Contains(w.Kind, "fable") }) && !slices.ContainsFunc(g.Windows, func(w reset.Window) bool { return w.Kind == "seven_day" })
	for _, w := range g.Windows {
		if fableOnly && !strings.Contains(w.Kind, "fable") {
			continue
		}
		if w.Renews <= now.Add(time.Minute).Unix() {
			continue
		}
		switch trigger {
		case "blocked":
			// Only a shared allowance can explain an unscoped quota failure.
			switch w.Kind {
			case "5h", "weekly", "monthly", "five_hour", "seven_day":
				if w.Used == 100 {
					return true
				}
			}
		case "expiry":
			if g.Expires > now.Unix() && g.Expires <= now.Add(time.Hour).Unix() && w.Used >= 75 && w.Renews > g.Expires {
				return true
			}
		}
	}
	return false
}

// Blocked is called only by execution paths with a real, quota-blocked task.
// Scheduled observations and generic HTTP throttling never enter this path.
func (s *Service) Blocked(ctx context.Context, scope model.AccountScope) bool {
	policy, err := s.policy()
	if err != nil || !policy.Automatic {
		return false
	}
	ps, err := s.list()
	if err != nil {
		return false
	}
	for _, p := range ps {
		if !scope.Verifiable() || p.AccountScope != scope || !s.automatic(p, policy) {
			continue
		}
		start := s.now()
		snap, _ := s.probe(ctx, p, nil)
		if s.observe(p, snap, start) != nil {
			return false
		}
		g := snap.Next(s.now())
		if !qualifies(g, "blocked", s.now()) {
			return false
		}
		c := choice{name(p), generation(p), snap.Identity, "", balance(g), policy.Revision, false}
		return s.attempt(ctx, c, "blocked", "") == "restored"
	}
	return false
}

func (s *Service) cancel(account string) error {
	var key string
	err := s.db.QueryRow("UPDATE reset_plans SET state='canceled' WHERE profile=? AND state='planned' RETURNING balance", account).Scan(&key)
	if err != nil {
		return ErrStale
	}
	s.record(Event{Account: account, Kind: "canceled"}, account+key)
	return nil
}

func planKey(g *reset.Grant, p model.Profile) string {
	return reset.Hash([]string{balance(g), generation(p)})
}

func (s *Service) schedule(p model.Profile, snap reset.Snapshot, policy Policy, owner string, ctx context.Context) {
	now := s.now()
	g := snap.Next(now)
	if !s.automatic(p, policy) || g != nil && g.Program == "web" && !policy.Web || !qualifies(g, "expiry", now) || s.excludedIdentity(policy, p.Provider, snap.Identity) {
		_, _ = s.db.Exec("UPDATE reset_plans SET state='void' WHERE profile=? AND state='planned'", name(p))
		return
	}
	key := planKey(g, p)
	var state, profile, previous string
	var due, revision int64
	_ = s.db.QueryRow("SELECT profile,balance,due,state,revision FROM reset_plans WHERE identity=?", snap.Identity).Scan(&profile, &previous, &due, &state, &revision)
	if previous == key {
		if state == "canceled" || state == "executing" {
			return
		}
		if state == "planned" && revision == policy.Revision {
			if profile == name(p) && due <= now.Unix() {
				c := choice{name(p), generation(p), snap.Identity, "", balance(g), policy.Revision, false}
				s.attempt(ctx, c, "expiry", owner)
			}
			return
		}
	}
	if g.Expires <= now.Add(5*time.Minute).Unix() {
		return
	}
	// Reserve the notice first. No notice delivery, no countdown. Start the
	// five minutes after dispatch, including when the OS channel is slow.
	r, err := s.db.Exec(`INSERT INTO reset_plans VALUES(?,?,?,0,'notifying',?)
 ON CONFLICT(identity) DO UPDATE SET profile=excluded.profile,balance=excluded.balance,due=0,state='notifying',revision=excluded.revision
 WHERE reset_plans.balance<>excluded.balance OR reset_plans.state='void' OR
 (reset_plans.revision<>excluded.revision AND reset_plans.state='planned')`, snap.Identity, name(p), key, policy.Revision)
	if err != nil {
		return
	}
	if n, _ := r.RowsAffected(); n != 1 {
		return
	}
	ok := s.record(Event{Account: name(p), Kind: "planned"}, newRequestID())
	due = s.now().Add(5*time.Minute).Unix() + 1
	state = "planned"
	if !ok || due >= g.Expires {
		state = "canceled"
	}
	_, _ = s.db.Exec("UPDATE reset_plans SET state=?,due=? WHERE identity=? AND balance=? AND revision=? AND state='notifying'", state, due, snap.Identity, key, policy.Revision)
	if state == "canceled" {
		s.record(Event{Account: name(p), Kind: "canceled"}, name(p)+key)
	}
}

// Tick is hosted only by the existing capacity lease holder. Normal probes
// run at most every 15 minutes. A countdown gets a shorter local wake-up.
func (s *Service) Tick(ctx context.Context, ps []model.Profile, owner string) time.Duration {
	prefs, err := s.st.GetCapacityPreferences()
	if err != nil || !prefs.Enabled || !prefs.BackgroundEnabled {
		return 0
	}
	policy, err := s.policy()
	if err != nil {
		return 0
	}
	now := s.now()
	var due []model.Profile
	for _, p := range ps {
		if !supported(p) || p.Disabled {
			continue
		}
		_, at, err := s.cached(p)
		if err == nil && now.Sub(time.Unix(0, at)) >= 15*time.Minute {
			due = append(due, p)
		}
	}
	if err = s.refresh(ctx, due, false); err != nil && ctx.Err() != nil {
		return 0
	}
	seen := map[string]bool{}
	for _, p := range ps {
		if !supported(p) || p.Disabled || p.MonitoringOnly {
			continue
		}
		snap, at, err := s.cached(p)
		if err != nil || now.Sub(time.Unix(0, at)) >= 15*time.Minute {
			continue
		}
		if seen[snap.Identity] || snap.Identity == "" {
			continue
		}
		seen[snap.Identity] = true
		s.schedule(p, snap, policy, owner, ctx)
	}
	var pending bool
	if s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM reset_plans WHERE state='planned' AND revision=?)", policy.Revision).Scan(&pending) == nil && pending {
		return 30 * time.Second
	}
	return 0
}

func (s *Service) Enabled() bool {
	p, err := s.policy()
	return err == nil && p.Automatic
}
