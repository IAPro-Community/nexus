// Package resets coordinates the local controller, CLI and capacity leader.
// Only an explicit one-shot confirmation or an opted-in policy may authorize
// the adapter's single mutation on its freshly verified connection.
package resets

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/browsercontrol"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/reset"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

var ErrInvalid = errors.New("invalid reset operation or selection")
var ErrStale = errors.New("expired or changed reset selection")

type Policy struct {
	Revision  int64    `json:"revision"`
	Web       bool     `json:"web"`
	Automatic bool     `json:"automatic"`
	Claude    bool     `json:"claude"`
	Excluded  []string `json:"excluded"`
}
type Request struct {
	// AllowClaudeOnce is CLI-only consent for a named Claude preview, never an automatic policy.
	AllowClaudeOnce bool     `json:"-"`
	Operation       string   `json:"operation"`
	Accounts        []string `json:"accounts,omitempty"`
	All             bool     `json:"all,omitempty"`
	Token           string   `json:"token,omitempty"`
	Policy          *Policy  `json:"policy,omitempty"`
}
type Row struct {
	BrowserState string `json:"browserState,omitempty"`
	digest       string
	Account      string         `json:"account"`
	Status       string         `json:"status"`
	ReadOnly     bool           `json:"readOnly"`
	Count        int            `json:"count"`
	Observed     int64          `json:"observed"`
	Grants       []reset.Grant  `json:"grants"`
	Windows      []reset.Window `json:"windows"`
	Next         *reset.Grant   `json:"next,omitempty"`
	Alias        string         `json:"alias,omitempty"`
	Due          int64          `json:"due,omitempty"`
	Blocked      bool           `json:"blocked"`
	Browser      bool           `json:"browser"`
}
type View struct {
	Policy     Policy            `json:"policy"`
	Monitoring bool              `json:"monitoring"`
	Rows       []Row             `json:"rows"`
	Events     []Event           `json:"events"`
	Month      Report            `json:"month"`
	Token      string            `json:"token,omitempty"`
	Preview    []string          `json:"preview,omitempty"`
	Results    map[string]string `json:"results,omitempty"`
}
type Service struct {
	onRecovery func(model.Profile, reset.Grant, int64)
	st         *store.Store
	db         *sql.DB
	now        func() time.Time
	list       func() ([]model.Profile, error)
	probe      reset.Probe
	admit      func(model.Profile) (func(), error)
	notify     func(Event) bool
}

func New(st *store.Store) *Service {
	return &Service{onRecovery: recoverQuota, st: st, db: st.DB(), now: time.Now, list: profile.List, probe: native, notify: deliver,
		admit: func(p model.Profile) (func(), error) {
			a, err := profilepolicy.AdmitExecution(p.Provider, p.Name)
			if err != nil {
				return nil, err
			}
			return func() { _ = a.Release() }, nil
		}}
}
func name(p model.Profile) string    { return p.Provider + ":" + p.Name }
func supported(p model.Profile) bool { return p.Provider == "claude" || p.Provider == "codex" }
func generation(p model.Profile) string {
	return reset.Hash([]any{p.AccountScope, p.MonitoringRevision, p.Disabled, p.MonitoringOnly})
}
func encode(v any) string { b, _ := json.Marshal(v); return string(b) }
func (s *Service) policy() (Policy, error) {
	var p Policy
	var raw string
	var revision int64
	if err := s.db.QueryRow("SELECT revision,policy FROM reset_policy WHERE id=1").Scan(&revision, &raw); err != nil {
		return p, err
	}
	err := json.Unmarshal([]byte(raw), &p)
	p.Revision = revision
	return p, err
}
func (s *Service) save(p Policy) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec("UPDATE reset_policy SET policy=?,revision=revision+1 WHERE id=1 AND revision=?", encode(p), p.Revision)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n != 1 {
		return ErrStale
	}
	if _, err = tx.Exec("UPDATE reset_plans SET state='void' WHERE state IN ('planned','notifying') AND revision<=?", p.Revision); err != nil {
		return err
	}
	if err = store.AuditResetDecision(tx, "policy", "changed", encode(struct {
		Automatic, Claude, Web bool
		Excluded               int
	}{p.Automatic, p.Claude, p.Web, len(p.Excluded)})); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Service) cached(p model.Profile) (reset.Snapshot, int64, error) {
	var snap reset.Snapshot
	var raw string
	var observed int64
	err := s.db.QueryRow("SELECT snapshot,observed FROM reset_snapshots WHERE profile=? AND generation=?", name(p), generation(p)).Scan(&raw, &observed)
	if errors.Is(err, sql.ErrNoRows) {
		return reset.Snapshot{Status: "unread"}, 0, nil
	}
	if err != nil {
		return snap, 0, err
	}
	return snap, observed, json.Unmarshal([]byte(raw), &snap)
}

func (s *Service) observe(p model.Profile, snap reset.Snapshot, started time.Time) error {
	prev, _, err := s.cached(p)
	if err != nil {
		return err
	}
	result, err := s.db.Exec(`INSERT INTO reset_snapshots(profile,generation,observed,snapshot) VALUES(?,?,?,?)
 ON CONFLICT(profile) DO UPDATE SET generation=excluded.generation,observed=excluded.observed,snapshot=excluded.snapshot
 WHERE reset_snapshots.observed<=excluded.observed`, name(p), generation(p), started.UnixNano(), encode(snap))
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return ErrStale
	}
	s.alerts(p, prev, snap)
	return nil
}

func (s *Service) view(profiles []model.Profile, allowClaude bool) (View, error) {
	var v View
	var err error
	if v.Policy, err = s.policy(); err != nil {
		return v, err
	}
	prefs, err := s.st.GetCapacityPreferences()
	if err != nil {
		return v, err
	}
	v.Monitoring = prefs.Enabled && prefs.BackgroundEnabled
	seen := map[string]string{}
	now := s.now()
	// Prefer an executable alias over its monitoring-only mirror.
	sort.SliceStable(profiles, func(i, j int) bool { return !profiles[i].MonitoringOnly && profiles[j].MonitoringOnly })
	for _, p := range profiles {
		snap, at, err := s.cached(p)
		if err != nil {
			return v, err
		}
		r := Row{BrowserState: snap.Browser, digest: reset.Hash(snap), Account: name(p), ReadOnly: p.MonitoringOnly, Status: snap.Status, Count: snap.Count, Observed: at / 1e9, Grants: snap.Grants, Windows: snap.Windows}
		switch {
		case !supported(p):
			r.Status = "unsupported"
		case p.Disabled:
			r = Row{Account: r.Account, Status: "disabled", ReadOnly: true}
		case snap.Identity != "":
			r.Alias = seen[snap.Identity]
			if r.Alias == "" {
				seen[snap.Identity] = r.Account
			}
			if err = s.db.QueryRow("SELECT EXISTS(SELECT 1 FROM reset_attempts WHERE identity=? AND outcome IN ('pending','uncertain','verifying'))", snap.Identity).Scan(&r.Blocked); err != nil {
				return v, err
			}
			err = s.db.QueryRow("SELECT due FROM reset_plans WHERE identity=? AND profile=? AND state='planned' AND revision=?", snap.Identity, r.Account, v.Policy.Revision).Scan(&r.Due)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return v, err
			}
			r.Browser = !r.ReadOnly && r.Alias == "" && !r.Blocked && p.AccountScope.Verifiable()
			if r.Browser {
				state := browsercontrol.UsageLoginState(browserKey(p, snap))
				if state != "saved" || r.BrowserState == "" || r.BrowserState == "disconnected" || r.BrowserState == "busy" {
					r.BrowserState = state
				}
			}
			if (r.Observed < now.Add(-30*time.Minute).Unix() || slices.ContainsFunc(snap.Grants, func(g reset.Grant) bool { return g.Expires > 0 && g.Expires <= now.Unix() })) && (snap.Status == reset.Ready || snap.Status == reset.Partial) {
				r.Status = "stale"
			}
			if !r.Blocked && !r.ReadOnly && r.Alias == "" && r.Status == reset.Ready && (p.Provider != "claude" || v.Policy.Claude || allowClaude) {
				r.Next = snap.Next(now)
			}
		}
		v.Rows = append(v.Rows, r)
	}
	v.Events, v.Month, err = s.history()
	return v, err
}

func (s *Service) Run(ctx context.Context, req Request) (View, error) {
	ps, err := s.list()
	if err != nil {
		return View{}, err
	}
	var selected []model.Profile
	for _, p := range ps {
		if req.All || slices.Contains(req.Accounts, name(p)) {
			selected = append(selected, p)
		}
	}
	if req.All && len(req.Accounts) > 0 || !req.All && len(selected) != len(req.Accounts) {
		return View{}, ErrInvalid
	}
	if req.AllowClaudeOnce && (req.Operation != "preview" || req.All || slices.ContainsFunc(selected, func(p model.Profile) bool { return p.Provider != "claude" })) {
		return View{}, ErrInvalid
	}
	var results map[string]string
	switch req.Operation {
	case "list", "history":
	case "policy":
		if req.Policy == nil || len(req.Policy.Excluded) > 1000 {
			return View{}, ErrInvalid
		}
		policy := *req.Policy
		current, readErr := s.policy()
		if readErr != nil {
			return View{}, readErr
		}
		if current.Revision != policy.Revision {
			return View{}, ErrStale
		}
		policy.Excluded = nil
		for _, key := range req.Policy.Excluded {
			if !slices.ContainsFunc(ps, func(p model.Profile) bool { return name(p) == key }) {
				if !slices.Contains(current.Excluded, key) {
					return View{}, ErrInvalid
				}
				// Drop obsolete exclusions only when automation is off. An
				// unrelated settings change must not re-enable an alias.
				if !policy.Automatic {
					continue
				}
			}
			if !slices.Contains(policy.Excluded, key) {
				policy.Excluded = append(policy.Excluded, key)
			}
		}
		err = s.save(policy)
	case "browser":
		if req.All || len(selected) != 1 {
			return View{}, ErrInvalid
		}
		p := selected[0]
		snap, _, readErr := s.cached(p)
		if readErr != nil || p.Disabled || p.MonitoringOnly || !p.AccountScope.Verifiable() || !supported(p) || snap.Identity == "" {
			return View{}, ErrInvalid
		}
		v, viewErr := s.view(ps, false)
		if viewErr != nil || !slices.ContainsFunc(v.Rows, func(r Row) bool { return r.Account == name(p) && r.Browser }) {
			return View{}, ErrStale
		}
		err = browsercontrol.UsageWindow(p.Provider, browserKey(p, snap), name(p))
	case "cancel":
		if req.All || len(selected) != 1 {
			return View{}, ErrInvalid
		}
		err = s.cancel(name(selected[0]))
	case "refresh", "preview":
		if !req.All && len(selected) == 0 {
			return View{}, ErrInvalid
		}
		err = s.refresh(ctx, selected, req.Operation == "refresh" && !req.All && len(selected) == 1)
	case "apply":
		if req.Token == "" || req.All || len(selected) != 0 {
			return View{}, ErrInvalid
		}
		results, err = s.apply(ctx, req.Token)
	default:
		return View{}, ErrInvalid
	}
	if err != nil {
		return View{}, err
	}
	v, err := s.view(ps, req.AllowClaudeOnce)
	if err == nil && req.Operation == "preview" {
		err = s.preview(&v, selected, req.AllowClaudeOnce)
	}
	v.Results = results
	return v, err
}

func (s *Service) refresh(ctx context.Context, ps []model.Profile, verifyBrowser bool) error {
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	errs := make(chan error, len(ps))
	for _, p := range ps {
		if p.Disabled || !supported(p) {
			continue
		}
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			start := s.now()
			snap, _ := s.probe(ctx, p, nil)
			// An individual refresh also checks a saved login when the native balance is complete.
			if verifyBrowser && snap.Status == reset.Ready && snap.Browser == "" {
				visitCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
				snap, _ = browserFallback(visitCtx, p, snap, nil)
				cancel()
			}
			if ctx.Err() != nil {
				return
			}
			if err := s.observe(p, snap, start); err != nil {
				errs <- err
				return
			}
			if !p.MonitoringOnly {
				s.reconcile(p, snap)
			}
		})
	}
	wg.Wait()
	close(errs)
	if err := <-errs; err != nil {
		return err
	}
	return ctx.Err()
}

type choice struct {
	Profile, Generation, Identity, State, Balance string
	Revision                                      int64
	ClaudeOnce                                    bool
}

func balance(g *reset.Grant) string { return reset.Hash([]any{g.Key, g.Count, g.Expires}) }
func (s *Service) preview(v *View, selected []model.Profile, allowClaude bool) error {
	var choices []choice
	for _, r := range v.Rows {
		if r.Next == nil {
			continue
		}
		for _, p := range selected {
			if r.Account != name(p) {
				continue
			}
			snap, at, err := s.cached(p)
			if err != nil {
				return err
			}
			if reset.Hash(snap) != r.digest || at/1e9 != r.Observed || reset.Hash(snap.Next(s.now())) != reset.Hash(r.Next) {
				return ErrStale
			}
			choices = append(choices, choice{r.Account, generation(p), snap.Identity, reset.Hash(snap), balance(r.Next), v.Policy.Revision, allowClaude})
			v.Preview = append(v.Preview, r.Account)
		}
	}
	if len(choices) == 0 {
		return nil
	}
	v.Token = rand.Text()
	now := s.now()
	_, _ = s.db.Exec("DELETE FROM reset_previews WHERE expires<=?", now.Unix())
	_, err := s.db.Exec("INSERT INTO reset_previews VALUES(?,?,?)", reset.Hash(v.Token), now.Add(3*time.Minute).Unix(), encode(choices))
	return err
}
