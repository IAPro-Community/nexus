package main

import (
	"context"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/nexus"
)

// hudAttentionMonitor reads only the canonical SessionHost registry. It keeps
// operating when both Wails windows are hidden or the browser is minimized.
// The OS notifier receives the project/agent identity (a name, never terminal
// output or secrets) so the toast is actionable: "which task blocked?".
type hudAttentionMonitor struct {
	source  func() []registry.RuntimeSession
	deliver func(notify.Payload) error
	seen    map[string]struct{}
}

func newHUDAttentionMonitor() *hudAttentionMonitor {
	return &hudAttentionMonitor{
		source: func() []registry.RuntimeSession { return registry.DefaultRegistry().List() },
		deliver: func(payload notify.Payload) error {
			return notify.Default().Notify(payload)
		},
		seen: make(map[string]struct{}),
	}
}
func (m *hudAttentionMonitor) poll() {
	items := nexus.BuildHUDRuntimeAttention(m.source(), "")
	active := make(map[string]struct{}, len(items))
	for _, item := range items {
		if item.Fingerprint == "" || item.RuntimeID == "" {
			continue
		}
		key := item.RuntimeID + ":" + item.Fingerprint
		_, wasPresent := m.seen[key]
		category := notify.CategoryActionRequired
		if !notify.CategoryEnabled(category) || notify.ShouldSuppressFallback(category) {
			// A user opt-out, quiet period, or active NEX hub is a temporary
			// suppression, not delivery. Preserve already-attempted episodes, but
			// leave new ones eligible when that suppression ends.
			if wasPresent {
				active[key] = struct{}{}
			}
			continue
		}
		active[key] = struct{}{}
		if !wasPresent {
			// Failure to post an OS toast must not flood an inaccessible
			// notification center. The HUD badge persists independently.
			// The payload keeps names only (no terminal output, no secrets)
			// and a stable episode key so repeated attention does not spam.
			_ = m.deliver(notify.Payload{
				Title:      localization.T("hud.waiting_for_you"),
				Body:       nexus.HUDAttentionPayload(item),
				Tag:        key,
				Category:   notify.CategoryActionRequired,
				EpisodeKey: key,
			})
		}
	}
	m.seen = active
}

func (m *hudAttentionMonitor) run(ctx context.Context) {
	const interval = 5 * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	m.poll()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.poll()
		}
	}
}
