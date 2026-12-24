package extensions

import (
	"context"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
)

func (l *library) choose(req Request) (Policy, error) {
	p := l.state.Policy
	if req.Revision != nil && *req.Revision != l.state.Revision {
		return p, ErrStale
	}
	switch req.Operation {
	case "rollback":
		if l.state.Previous == nil || req.Policy != nil {
			return p, ErrInvalid
		}
		p = *l.state.Previous
		if err := l.includeStored(p); err != nil {
			return p, err
		}
	case "save":
		if req.Policy == nil || req.Policy.Items == nil {
			return p, ErrInvalid
		}
		p = *req.Policy
		for _, provider := range p.Providers {
			if !slices.Contains(providers, provider) {
				return p, ErrInvalid
			}
		}
		for id, c := range p.Items {
			item := l.items[id]
			if item == nil || !slices.ContainsFunc(item.Variants, func(v Variant) bool { return v.Digest == c.Digest }) {
				return p, ErrStale
			}
		}
	case "sync", "status":
		if req.Policy != nil {
			return p, ErrInvalid
		}
	default:
		return p, ErrInvalid
	}
	return p, nil
}

func (l *library) plan(req Request) (View, error) {
	if err := l.includeStored(l.state.Policy); err != nil {
		return View{}, err
	}
	p, err := l.choose(req)
	if err != nil {
		return View{}, err
	}
	v := l.view(p)
	// Bind approval to the exact set of targets, current packages and account
	// generations. None of the provider's internal account identifiers leave Go.
	generations := map[string]string{}
	for _, t := range l.targets {
		generations[t.ID] = t.generation
		included := p.includes(t)
		// An explicit rollback also undoes installations made when a provider
		// joined the distribution. Ordinary exclusions leave local copies alone.
		if !included && (req.Operation != "rollback" || !l.state.Policy.includes(t)) {
			continue
		}
		ids := map[string]bool{}
		if included {
			for id := range p.Items {
				ids[id] = true
			}
		}
		for id, r := range l.state.Owned[t.ID] {
			if included || r.Since == l.state.Revision {
				ids[id] = true
			}
		}
		for _, j := range l.state.Journal {
			if j.Target == t.ID {
				ids[j.Item] = true
			}
		}
		for _, id := range slices.Sorted(maps.Keys(ids)) {
			i, err := itemFor(id)
			if err != nil {
				return View{}, err
			}
			c, selected := p.Items[id]
			selected = selected && included
			if (i.Provider != "" && i.Provider != t.Provider) || (selected && slices.Contains(c.Except, t.ID)) {
				continue
			}
			seen := l.observed[t.ID][id]
			r, managed := l.state.Owned[t.ID][id]
			status := "ready"
			switch {
			case l.state.Journal[t.ID+"|"+id].Item != "":
				status = "recover"
			case !selected:
				status = "remove"
				if seen != "" && seen != r.Digest && seen != "!" {
					status = "conflict"
				}
			case seen == "!":
				status = "verify"
			case seen == "":
				status = "install"
			case seen == c.Digest:
			case managed && seen == r.Digest:
				status = "update"
			case i.Provider == "" && (req.Operation == "save" || l.state.Replacements[t.ID+"|"+id] == seen):
				status = "replace"
			default:
				status = "conflict"
			}
			if i.Provider != "" && sharedPluginLink(t) && status == "install" {
				status = "isolate"
			}
			if req.Operation == "status" && (status != "ready" || i.Provider != "") {
				for _, a := range l.state.Last {
					if a.Target == t.ID && a.Item == id {
						status = a.Status
						break
					}
				}
			}
			v.Actions = append(v.Actions, Action{t.ID, id, status})
		}
	}
	v.Token = hash([]any{req.Operation, l.state.Revision, p, generations, l.observed, v.Actions, v.Warnings, v.Items, l.claudeCommits})
	return v, nil
}

// Preview never executes native plugin commands or writes extension state.
func Preview(req Request) (View, error) {
	l, err := load()
	if err != nil {
		return View{}, err
	}
	if err = l.scan("", "", true); err != nil {
		return View{}, err
	}
	return l.plan(req)
}

func (l *library) storeApproved(p Policy) error {
	dir, err := privateDir(l.dir, "packages", true)
	if err != nil {
		return err
	}
	for id, c := range p.Items {
		item := l.items[id]
		if item.Provider != "" {
			continue
		}
		for _, v := range item.Variants {
			if v.Digest != c.Digest {
				continue
			}
			if v.path == filepath.Join(dir, c.Digest) && !ordinaryDir(v.path) {
				return ErrStale
			}
			if err := l.snapshot(v.path, c.Digest); err != nil {
				return err
			}
		}
	}
	return nil
}

func Apply(ctx context.Context, req Request) (View, error) {
	if req.Token == "" || req.Operation == "status" {
		return View{}, ErrInvalid
	}
	return reconcile(ctx, req, "", "", false)
}

func reconcile(ctx context.Context, req Request, provider, name string, automatic bool) (View, error) {
	l, err := load()
	if err != nil {
		return View{}, err
	}
	if automatic && (!l.state.Policy.Automatic || provider != "" && !slices.Contains(l.state.Policy.Providers, provider)) {
		return View{}, nil
	}
	// Same nonblocking OS lease as provider maintenance, in a separate directory.
	// A second server or CLI cannot apply a stale preview concurrently.
	if err = os.MkdirAll(l.dir, 0700); err != nil {
		return View{}, err
	}
	lock, ok, err := codex.TryAcquireMaintenanceLock(l.dir)
	if err != nil {
		return View{}, err
	}
	if !ok {
		return View{}, ErrBusy
	}
	defer lock.Release()
	l, err = load()
	if err != nil {
		return View{}, err
	}
	if automatic && !l.state.Policy.Automatic {
		return View{}, nil
	}
	if err = l.scan(provider, name, !automatic); err != nil {
		return View{}, err
	}
	v, err := l.plan(req)
	if err != nil {
		return View{}, err
	}
	if !automatic && v.Token != req.Token {
		return View{}, ErrStale
	}
	if err := ctx.Err(); err != nil {
		return View{}, err
	}
	changed := hash(v.Policy) != hash(l.state.Policy)
	if !automatic {
		l.approveClaudePins(v.Policy)
	}
	if req.Operation == "save" || req.Operation == "rollback" {
		l.state.Replacements = map[string]string{}
		for _, a := range v.Actions {
			if a.Status == "replace" {
				l.state.Replacements[a.Target+"|"+a.Item] = l.observed[a.Target][a.Item]
			}
		}
	}
	if changed {
		if err = l.storeApproved(v.Policy); err != nil {
			return View{}, err
		}
		prev := l.state.Policy
		l.state.Previous = &prev
		l.state.Policy = v.Policy
		l.state.Revision++
	}
	if changed || req.Operation == "save" {
		if err = l.save(); err != nil {
			return View{}, err
		}
	}
	for _, t := range l.targets {
		if err := ctx.Err(); err != nil {
			return View{}, err
		}
		if err := l.applyTarget(ctx, t, &v, automatic, provider != ""); err != nil {
			return View{}, err
		}
	}
	event := Event{At: time.Now().UTC(), Operation: req.Operation, Revision: l.state.Revision}
	var pending []Action
	for _, a := range l.state.Last {
		if !slices.ContainsFunc(l.targets, func(t Target) bool { return a.Target == t.ID }) {
			pending = append(pending, a)
		}
	}
	for _, a := range v.Actions {
		switch a.Status {
		case "applied", "removed":
			event.Changes++
		case "ready":
		default:
			event.Pending++
			pending = append(pending, a)
		}
	}
	sort.Slice(pending, func(i, j int) bool {
		if pending[i].Target == pending[j].Target {
			return pending[i].Item < pending[j].Item
		}
		return pending[i].Target < pending[j].Target
	})
	if changed || event.Changes > 0 || hash(pending) != hash(l.state.Last) || !automatic {
		l.state.Last = pending
		l.state.History = append([]Event{event}, l.state.History...)
		if len(l.state.History) > 60 {
			l.state.History = l.state.History[:60]
		}
		if err := l.save(); err != nil {
			return View{}, err
		}
	}
	v.Revision = l.state.Revision
	v.History = l.state.History
	v.CanRollback = l.state.Previous != nil
	v.Token = ""
	return v, nil
}

// Prepare is a bounded best-effort preflight, before the launch reservation.
// Only locally approved snapshots are used. A network install never delays
// a handoff or an interactive launch.
func Prepare(ctx context.Context, provider, name string) {
	if provider == "" || name == "" {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	_, _ = reconcile(ctx, Request{Operation: "sync"}, provider, name, true)
}

func Watch(ctx context.Context) {
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			_, err := reconcile(ctx, Request{Operation: "sync"}, "", "", true)
			if errors.Is(err, context.Canceled) {
				return
			}
			timer.Reset(2 * time.Minute)
		}
	}
}
