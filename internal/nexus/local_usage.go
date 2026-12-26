package nexus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/nexus/externalusage"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/IAPro-Community/nexus/internal/profile"
)

const (
	localUsageInterval = 5 * time.Minute
	// While there is a backlog the passes follow each other with a pause, so
	// the first reading of a long history never takes over the machine.
	localUsageBacklogPause = 2 * time.Second
)

// localUsageDirs are the transcript folders of each provider, relative to the
// user's home or to a Nexus profile.
var localUsageDirs = map[string][]string{
	"claude": {".claude/projects"},
	"codex":  {".codex/sessions", "sessions"},
}

// localUsageSources lists the transcript folders of this machine once each:
// profiles normally share the folder of the user's own installation.
func localUsageSources() []externalusage.Source {
	type root struct{ provider, dir string }
	roots := []root{}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, root{"claude", home}, root{"codex", home})
	}
	profiles, _ := profile.List()
	for _, p := range profiles {
		if localUsageDirs[p.Provider] == nil {
			continue
		}
		if home, err := profile.Home(p.Provider, p.Name); err == nil {
			roots = append(roots, root{p.Provider, home})
		}
	}
	sources, seen := []externalusage.Source{}, map[string]bool{}
	for _, r := range roots {
		for _, relative := range localUsageDirs[r.provider] {
			if relative == "sessions" && r.dir == roots[0].dir {
				continue // ~/sessions is not a Codex folder
			}
			dir, err := filepath.EvalSymlinks(filepath.Join(r.dir, filepath.FromSlash(relative)))
			if err != nil || seen[dir] {
				continue
			}
			seen[dir] = true
			sources = append(sources, externalusage.Source{Provider: r.provider, Dir: dir})
		}
	}
	return sources
}

// localUsageRuns turns the runtimes Nexus started into session ownership.
func localUsageRuns(sessions []registry.RuntimeSession) []store.LocalUsageRun {
	runs := []store.LocalUsageRun{}
	for _, s := range sessions {
		provider := strings.ToLower(s.ProviderID)
		if localUsageDirs[provider] == nil || s.ProviderSessionID == "" || s.ProfileID == "" || s.StartedAt.IsZero() {
			continue
		}
		run := store.LocalUsageRun{
			RuntimeID: s.RuntimeID, Provider: provider, Profile: s.ProfileID,
			SessionHash: externalusage.Digest(s.ProviderSessionID), StartedAt: s.StartedAt,
		}
		if !s.IsActive() {
			run.EndedAt = s.UpdatedAt
		}
		runs = append(runs, run)
	}
	return runs
}

// CollectLocalUsage makes one bounded pass over every local transcript folder.
func (n *Nexus) CollectLocalUsage(ctx context.Context) (externalusage.ScanReport, error) {
	var total externalusage.ScanReport
	st := n.Store()
	if enabled, err := st.LocalUsageEnabled(ctx); err != nil {
		return total, err
	} else if !enabled {
		return total, store.ErrLocalUsageDisabled
	}
	if err := st.SaveLocalUsageRuns(ctx, localUsageRuns(registry.DefaultRegistry().List())); err != nil {
		return total, err
	}
	var failures []error
	for _, source := range localUsageSources() {
		report, err := externalusage.Scan(ctx, st, source)
		total.Files += report.Files
		total.Messages += report.Messages
		total.Bytes += report.Bytes
		total.HasMore = total.HasMore || report.HasMore
		if errors.Is(err, store.ErrLocalUsageDisabled) || ctx.Err() != nil {
			return total, err
		}
		if err != nil {
			failures = append(failures, err) // the other folders still count
		}
	}
	if err := st.PruneLocalUsage(ctx, time.Now().Add(-externalusage.Retention)); err != nil {
		failures = append(failures, err)
	}
	return total, errors.Join(failures...)
}

// StartLocalUsage keeps the local token counters up to date while the Nexus
// server runs. Turning the preference off makes every pass a no-op, and
// NEXUS_LOCAL_USAGE=off keeps a test server away from the real transcripts.
func (n *Nexus) StartLocalUsage(ctx context.Context) {
	if n.Store() == nil || strings.EqualFold(os.Getenv("NEXUS_LOCAL_USAGE"), "off") {
		return
	}
	n.localUsageOnce.Do(func() { go n.runLocalUsage(ctx) })
}

// WakeLocalUsage starts a pass now, for example right after enabling it.
func (n *Nexus) WakeLocalUsage() {
	select {
	case n.localUsageWake <- struct{}{}:
	default:
	}
}

func (n *Nexus) runLocalUsage(ctx context.Context) {
	timer := time.NewTimer(localUsageBacklogPause)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-n.localUsageWake:
		case <-timer.C:
		}
		report, _ := n.CollectLocalUsage(ctx) // a failed pass is retried by the next one
		wait := localUsageInterval
		if report.HasMore && report.Bytes > 0 {
			wait = localUsageBacklogPause
		}
		timer.Reset(wait)
	}
}
