package resets

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/cooldown"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/reset"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

func (s *Service) apply(ctx context.Context, token string) (map[string]string, error) {
	var raw string
	err := s.db.QueryRow("DELETE FROM reset_previews WHERE digest=? AND expires>? RETURNING selection", reset.Hash(token), s.now().Unix()).Scan(&raw)
	var choices []choice
	if err != nil || json.Unmarshal([]byte(raw), &choices) != nil {
		return nil, ErrStale
	}
	results := map[string]string{}
	for _, c := range choices {
		if ctx.Err() != nil {
			results[c.Profile] = "skipped"
			continue
		}
		results[c.Profile] = s.attempt(ctx, c, "manual", "")
	}
	return results, nil
}

func (s *Service) current(c choice) (model.Profile, bool) {
	ps, err := s.list()
	if err == nil {
		for _, p := range ps {
			if name(p) == c.Profile && supported(p) && !p.Disabled && !p.MonitoringOnly && p.AccountScope.Verifiable() && generation(p) == c.Generation {
				return p, true
			}
		}
	}
	return model.Profile{}, false
}

func newRequestID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = b[6]&15 | 64
	b[8] = b[8]&63 | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// claim serializes all aliases and all processes, including the CLI. A crash
// after the insert leaves a durable fence, never an automatically retried POST.
func (s *Service) claim(c choice, trigger, owner, id string, g *reset.Grant, now time.Time) bool {
	tx, err := s.db.Begin()
	if err != nil {
		return false
	}
	defer tx.Rollback()
	result, err := tx.Exec(`INSERT INTO reset_attempts(request,identity,profile,balance,before_state,trigger_kind,started,outcome)
 SELECT ?,?,?,?,?,?,?,'pending' WHERE (SELECT revision FROM reset_policy WHERE id=1)=?
 AND NOT EXISTS (SELECT 1 FROM reset_attempts WHERE identity=? AND balance=? AND outcome='refused' AND ?!='manual')`,
		id, c.Identity, c.Profile, c.Balance, encode(g), trigger, now.Unix(), c.Revision, c.Identity, c.Balance, trigger)
	if err != nil {
		return false
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return false
	}
	if trigger == "expiry" {
		var expires string
		if tx.QueryRow("SELECT expires_at FROM capacity_monitor_lease WHERE owner=?", owner).Scan(&expires) != nil {
			return false
		}
		until, err := time.Parse(time.RFC3339Nano, expires)
		if err != nil || !until.After(now) {
			return false
		}
		result, err = tx.Exec(`UPDATE reset_plans SET state='executing' WHERE identity=? AND profile=? AND balance=? AND revision=? AND state='planned' AND due<=?`, c.Identity, c.Profile, reset.Hash([]string{c.Balance, c.Generation}), c.Revision, now.Unix())
		if err != nil {
			return false
		}
		if n, _ := result.RowsAffected(); n != 1 {
			return false
		}
	} else {
		if _, err = tx.Exec("UPDATE reset_plans SET state='void' WHERE identity=? AND state='planned'", c.Identity); err != nil {
			return false
		}
	}
	if store.AuditResetDecision(tx, c.Identity, "pending", trigger) != nil {
		return false
	}
	return tx.Commit() == nil
}

func (s *Service) attempt(ctx context.Context, c choice, trigger, owner string) string {
	p, ok := s.current(c)
	if !ok {
		return "changed"
	}
	release, err := s.admit(p)
	if err != nil {
		return "skipped"
	}
	defer release()
	id := newRequestID()
	start := s.now()
	claimed := false
	before, outcome := s.probe(ctx, p, func(snap reset.Snapshot) (string, string) {
		now := s.now()
		g := snap.Next(now)
		policy, err := s.policy()
		if err != nil || policy.Revision != c.Revision || g == nil || snap.Identity != c.Identity || balance(g) != c.Balance ||
			ctx.Err() != nil || p.Provider == "claude" && !policy.Claude && (trigger != "manual" || !c.ClaudeOnce) {
			return "", ""
		}
		if _, ok := s.current(c); !ok {
			return "", ""
		}
		switch trigger {
		case "manual":
			if reset.Hash(snap) != c.State {
				return "", ""
			}
		case "expiry", "blocked":
			if g.Program == "web" && !policy.Web || !s.automatic(p, policy) || s.excludedIdentity(policy, p.Provider, snap.Identity) || !qualifies(g, trigger, now) {
				return "", ""
			}
			if trigger == "expiry" {
				prefs, prefErr := s.st.GetCapacityPreferences()
				if prefErr != nil || !prefs.BackgroundEnabled {
					return "", ""
				}
			}
			if trigger == "blocked" && !s.record(Event{Account: c.Profile, Kind: "starting"}, id) {
				return "", ""
			}
		default:
			return "", ""
		}
		claimed = s.claim(c, trigger, owner, id, g, s.now())
		if !claimed {
			return "", ""
		}
		return g.Key, id
	})
	if !claimed {
		_ = s.observe(p, before, start)
		return "changed"
	}
	if outcome == reset.Used {
		outcome = "verifying"
	} else if outcome != reset.Refused {
		outcome = reset.Uncertain
	}
	if !s.finish(id, c.Identity, "pending", outcome, trigger) {
		return reset.Uncertain
	}
	if outcome == reset.Refused {
		_ = s.observe(p, before, start)
		s.record(Event{Account: c.Profile, Kind: outcome}, id)
		return outcome
	}
	// A transport failure may follow a successful mutation. Resolve only with
	// independent evidence. Never start another transport or replay a command.
	verifyAt := s.now()
	after, _ := s.probe(ctx, p, nil)
	_ = s.observe(p, after, verifyAt)
	if s.reconcile(p, after) && trigger == "blocked" {
		return "restored"
	}
	var final string
	if s.db.QueryRow("SELECT outcome FROM reset_attempts WHERE request=?", id).Scan(&final) == nil && final == reset.Used {
		return reset.Used
	}
	s.record(Event{Account: c.Profile, Kind: reset.Uncertain}, id)
	return reset.Uncertain
}

func (s *Service) finish(id, identity, previous, outcome, trigger string) bool {
	tx, err := s.db.Begin()
	if err != nil {
		return false
	}
	defer tx.Rollback()
	result, err := tx.Exec("UPDATE reset_attempts SET outcome=? WHERE request=? AND outcome=?", outcome, id, previous)
	if err != nil {
		return false
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return false
	}
	if store.AuditResetDecision(tx, identity, outcome, trigger) != nil {
		return false
	}
	return tx.Commit() == nil
}

func (s *Service) reconcile(p model.Profile, after reset.Snapshot) bool {
	if after.Identity == "" || after.Status != reset.Ready {
		return false
	}
	var raw, id, outcome, trigger, account string
	var started int64
	err := s.db.QueryRow(`SELECT request,before_state,outcome,trigger_kind,started,profile FROM reset_attempts WHERE identity=? AND outcome IN ('pending','uncertain','verifying')`, after.Identity).Scan(&id, &raw, &outcome, &trigger, &started, &account)
	if err != nil || outcome == "pending" && s.now().Unix()-started < 90 {
		return false
	}
	var g reset.Grant
	if json.Unmarshal([]byte(raw), &g) != nil {
		return false
	}
	if slices.ContainsFunc(after.Grants, func(a reset.Grant) bool { return a.Key == g.Key && a.Count >= g.Count }) {
		return false
	}
	recovered := float64(0)
	for _, w := range g.Windows {
		for _, fresh := range after.Windows {
			if w.Kind == fresh.Kind && fresh.Used < w.Used && w.Renews > s.now().Unix() {
				recovered = max(recovered, w.Used-fresh.Used)
			}
		}
	}
	if outcome != "verifying" && (recovered <= 0 || g.Expires != 0 && g.Expires <= s.now().Unix()) {
		return false
	}
	if !s.finish(id, after.Identity, outcome, reset.Used, trigger) {
		return false
	}
	s.record(Event{Account: account, Kind: reset.Used, Recovered: recovered}, id)
	if recovered <= 0 || p.Provider == "codex" && (after.Allowed == nil || !*after.Allowed) {
		return false
	}
	for _, w := range after.Windows {
		if w.Used >= 100 {
			return false
		}
	}
	if s.onRecovery != nil {
		s.onRecovery(p, g, started)
	}
	if trigger == "blocked" {
		s.record(Event{Account: account, Kind: "restored"}, id)
	}
	return true
}

// Account cooldowns are coarser than provider windows. Only remove a matching
// pre-existing deadline if the fresh evidence left no other exhausted window.
func recoverQuota(p model.Profile, g reset.Grant, started int64) {
	tracker := cooldown.NewTracker()
	if blocked, rec := tracker.IsRateLimitedForScope(p.AccountScope); blocked && rec != nil && rec.RateLimitedAt.Unix() <= started {
		for _, w := range g.Windows {
			if w.Used >= 100 && w.Renews == rec.ResetAt.Unix() {
				tracker.ClearForScope(p.AccountScope)
				break
			}
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	profile.RefreshUsageSnapshotContext(ctx, p.Provider, p.Name)
}
