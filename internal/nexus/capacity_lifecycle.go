package nexus

import (
	"context"
	"log/slog"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/events"
	"github.com/IAPro-Community/nexus/internal/nexus/capacitymonitor"
	"github.com/IAPro-Community/nexus/internal/nexus/resets"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// The hosted monitor consumes the canonical quota observation cache through a
// read-only ProbeRegistry. QuotaMonitorService remains the single live
// collector, avoiding duplicate provider/API/app-server probes.
// StartCapacityMonitor hosts the capacity Monitor loop in the Nexus process
// exactly once, mirroring StartQuotaMonitor. Consent-gated: it starts only
// when preferences exist with Enabled AND BackgroundEnabled (default OFF).
// Idempotent, lease-gated across processes, safe after restart (the store
// lease, not memory, decides leadership). Never autostarts OS login items:
// that is AutoStartManager's separate, explicit surface.
func (n *Nexus) StartCapacityMonitor(ctx context.Context) {
	n.mu.Lock()
	if n.capacityMonitorCancel != nil {
		n.mu.Unlock()
		return
	}
	st := n.st
	n.mu.Unlock()
	if st == nil {
		return
	}
	prefs, err := st.GetCapacityPreferences()
	if err != nil || !prefs.Enabled || !prefs.BackgroundEnabled {
		return
	}
	gate := capacitymonitor.NewCoordinator(nil)
	// Single dispatcher, process-wide: the legacy loop and the new loop
	// share one gate from the moment the new loop is hosted.
	DefaultQuotaDropMonitor().SetDispatchGate(gate)
	mon := capacitymonitor.NewMonitor(capacitymonitor.Dependencies{
		Profiles:      profile.List,
		ResetTick:     resets.New(st).Tick,
		ProbeRegistry: profile.NewCapacityProbeRegistry(),
		Store:         st,
		Bus:           events.DefaultBus(),
		Clock:         capacitymonitor.RealClock{},
		JitterSource:  capacitymonitor.RealJitter{},
		Recommender: &CapacityRecommender{Accounts: func() []ProviderAccount {
			accs, _ := NewResourceApplicationService(n).List(context.Background())
			return accs
		}},
		Dispatcher: gate,
	})
	n.startCapacityMonitorLoop(ctx, mon, mon.Run)
}

func (n *Nexus) startCapacityMonitorLoop(ctx context.Context, mon *capacitymonitor.Monitor, run func(context.Context)) bool {
	n.capacityMonitorLifecycleMu.Lock()
	defer n.capacityMonitorLifecycleMu.Unlock()
	n.mu.Lock()
	if n.capacityMonitorCancel != nil {
		n.mu.Unlock()
		return false
	}
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	n.capacityMonitor = mon
	n.capacityMonitorCancel = cancel
	n.capacityMonitorDone = done
	n.mu.Unlock()
	go func() {
		defer close(done)
		run(runCtx)
	}()
	return true
}

// StopCapacityMonitor stops the hosted loop without affecting runtimes or
// the legacy quota service. Safe to call when never started.
func (n *Nexus) StopCapacityMonitor() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := n.stopCapacityMonitor(ctx); err != nil {
		slog.Warn("capacity monitor did not stop cleanly", "error", err)
	}
}

func (n *Nexus) stopCapacityMonitor(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	n.capacityMonitorLifecycleMu.Lock()
	defer n.capacityMonitorLifecycleMu.Unlock()
	n.mu.RLock()
	cancel, done := n.capacityMonitorCancel, n.capacityMonitorDone
	n.mu.RUnlock()
	if cancel == nil {
		return nil
	}
	cancel()
	select {
	case <-done:
		n.mu.Lock()
		if n.capacityMonitorDone == done {
			n.capacityMonitor = nil
			n.capacityMonitorCancel = nil
			n.capacityMonitorDone = nil
		}
		n.mu.Unlock()
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// CapacityMonitorRunning reports whether this process hosts the loop.
func (n *Nexus) CapacityMonitorRunning() bool {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return n.capacityMonitorCancel != nil
}
