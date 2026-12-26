package main

import (
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func TestHUDAttentionMonitorTracksNewAndResolvedRequests(t *testing.T) {
	wait := registry.RuntimeSession{
		RuntimeID: "rt-agy", ProviderID: "agy", ProjectID: "project-b",
		Transport: "mock", State: registry.StateWaiting,
		AttentionKind: "needs_user", AttentionReason: "QUESTION",
		PromptKind: "choice", AttentionContext: "private prompt",
		AttentionFingerprint: "fingerprint-v1", UpdatedAt: time.Now(),
	}
	sessions := []registry.RuntimeSession{wait}
	var emitted []string
	monitor := &hudAttentionMonitor{
		source: func() []registry.RuntimeSession { return sessions },
		deliver: func(payload notify.Payload) error {
			emitted = append(emitted, payload.Tag)
			return nil
		},
		seen: map[string]struct{}{},
	}
	monitor.poll()
	monitor.poll()
	if len(emitted) != 1 || emitted[0] != "rt-agy:fingerprint-v1" {
		t.Fatalf("same AGY wait should produce one OS notification, got %v", emitted)
	}
	// Answered wait clears the active set, even with the HUD fully hidden.
	sessions[0].State = registry.StateRunning
	sessions[0].AttentionKind = "working"
	monitor.poll()
	if len(monitor.seen) != 0 {
		t.Fatalf("resolved attention remained active: %v", monitor.seen)
	}
	// The same question in another turn is a new actionable transition.
	sessions[0] = wait
	monitor.poll()
	if len(emitted) != 2 {
		t.Fatalf("new wait transition should be noticed: %v", emitted)
	}
}

func TestHUDAttentionMonitorIgnoresNoiseAndStaleSessions(t *testing.T) {
	var emitted int
	monitor := &hudAttentionMonitor{
		source: func() []registry.RuntimeSession {
			return []registry.RuntimeSession{
				{RuntimeID: "tty-shortcut", Transport: "mock", State: registry.StateRunning,
					AttentionKind: "working", AttentionContext: "? for shortcuts"},
				{RuntimeID: "dead", State: registry.StateWaiting, ProviderID: "codex",
					AttentionKind: "needs_user", PromptKind: "yn", AttentionContext: "prompt",
					HostPID: 0},
			}
		},
		deliver: func(_ notify.Payload) error { emitted++; return nil },
		seen:    map[string]struct{}{},
	}
	monitor.poll()
	if emitted != 0 {
		t.Fatalf("non-actionable or dead sessions must never generate OS alerts: %d", emitted)
	}
}

func TestHUDAttentionMonitorRetriesWhenCategoryIsEnabledLater(t *testing.T) {
	setHUDActionRequiredEnabled(t, false)
	wait := registry.RuntimeSession{
		RuntimeID: "rt-disabled", ProviderID: "codex", Transport: "mock", State: registry.StateWaiting,
		AttentionKind: "needs_user", AttentionReason: "QUESTION", PromptKind: "choice", AttentionContext: "approval needed", AttentionFingerprint: "fp-disabled",
	}
	var emitted int
	monitor := &hudAttentionMonitor{
		source:  func() []registry.RuntimeSession { return []registry.RuntimeSession{wait} },
		deliver: func(notify.Payload) error { emitted++; return nil },
		seen:    map[string]struct{}{},
	}
	monitor.poll()
	monitor.poll()
	if emitted != 0 || len(monitor.seen) != 0 {
		t.Fatalf("disabled attention must remain eligible for a later opt-in: emitted=%d seen=%v", emitted, monitor.seen)
	}
	setHUDActionRequiredEnabled(t, true)
	monitor.poll()
	if emitted != 1 {
		t.Fatalf("enabling the category should deliver the still-active attention once, got %d", emitted)
	}
}

func TestHUDAttentionMonitorRetriesAfterNexHubStopsSuppressingFallback(t *testing.T) {
	setHUDActionRequiredEnabled(t, true)
	notify.ReportNexHubHeartbeat(true, false, "nex_active", time.Minute)
	t.Cleanup(func() { notify.ReportNexHubHeartbeat(false, false, "test_cleanup", 0) })
	wait := registry.RuntimeSession{
		RuntimeID: "rt-hub", ProviderID: "codex", Transport: "mock", State: registry.StateWaiting,
		AttentionKind: "needs_user", AttentionReason: "QUESTION", PromptKind: "choice", AttentionContext: "approval needed", AttentionFingerprint: "fp-hub",
	}
	var emitted int
	monitor := &hudAttentionMonitor{
		source:  func() []registry.RuntimeSession { return []registry.RuntimeSession{wait} },
		deliver: func(notify.Payload) error { emitted++; return nil },
		seen:    map[string]struct{}{},
	}
	monitor.poll()
	if emitted != 0 || len(monitor.seen) != 0 {
		t.Fatalf("active NEX hub should suppress and defer fallback delivery: emitted=%d seen=%v", emitted, monitor.seen)
	}
	notify.ReportNexHubHeartbeat(false, false, "nex_offline", 0)
	monitor.poll()
	if emitted != 1 {
		t.Fatalf("attention should reach the OS after NEX stops handling notifications, got %d", emitted)
	}
}

func TestHUDAttentionMonitorKeepsDeliveredEpisodeDeduplicatedDuringSuppression(t *testing.T) {
	for _, suppression := range []string{"category", "nex hub"} {
		t.Run(suppression, func(t *testing.T) {
			setHUDActionRequiredEnabled(t, true)
			notify.ReportNexHubHeartbeat(false, false, "nex_offline", 0)
			t.Cleanup(func() { notify.ReportNexHubHeartbeat(false, false, "test_cleanup", 0) })
			wait := registry.RuntimeSession{
				RuntimeID: "rt-already-delivered", ProviderID: "codex", Transport: "mock", State: registry.StateWaiting,
				AttentionKind: "needs_user", AttentionReason: "QUESTION", PromptKind: "choice", AttentionContext: "approval needed", AttentionFingerprint: "fp-delivered",
			}
			var emitted int
			monitor := &hudAttentionMonitor{
				source:  func() []registry.RuntimeSession { return []registry.RuntimeSession{wait} },
				deliver: func(notify.Payload) error { emitted++; return nil },
				seen:    map[string]struct{}{},
			}
			monitor.poll()
			if emitted != 1 {
				t.Fatalf("first active episode should be delivered, got %d", emitted)
			}
			if suppression == "category" {
				setHUDActionRequiredEnabled(t, false)
			} else {
				notify.ReportNexHubHeartbeat(true, false, "nex_active", time.Minute)
			}
			monitor.poll()
			if suppression == "category" {
				setHUDActionRequiredEnabled(t, true)
			} else {
				notify.ReportNexHubHeartbeat(false, false, "nex_offline", 0)
			}
			monitor.poll()
			if emitted != 1 {
				t.Fatalf("already delivered episode must stay deduplicated after %s suppression, got %d", suppression, emitted)
			}
		})
	}
}

func setHUDActionRequiredEnabled(t *testing.T, enabled bool) {
	t.Helper()
	notify.SetCategoryPolicy(notify.Policy{Categories: map[notify.Category]bool{
		notify.CategoryActionRequired: enabled,
	}})
	t.Cleanup(func() {
		notify.SetCategoryPolicy(notify.Policy{Categories: map[notify.Category]bool{
			notify.CategoryActionRequired: true, notify.CategoryAuthPermission: true,
			notify.CategoryCriticalFailure: true, notify.CategoryQuotaExhausted: true,
			notify.CategoryQuotaLow: false, notify.CategoryCompletionRecovery: true,
			notify.CategoryRuntimeConnection: false,
		}})
	})
}
