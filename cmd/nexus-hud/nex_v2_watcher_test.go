package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/notify"
	"github.com/IAPro-Community/nexus/internal/desktop"
)

type fakeWindowHost struct {
	mu         sync.Mutex
	open       bool
	openErr    error
	openCalls  int
	closeCalls int
}

func (f *fakeWindowHost) IsOpen() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.open
}

func (f *fakeWindowHost) EnsureVisible() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.openCalls++
	if f.openErr != nil {
		return f.openErr
	}
	f.open = true
	return nil
}

func (f *fakeWindowHost) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closeCalls++
	f.open = false
	return nil
}

func floatPtr(v float64) *float64 { return &v }

// awakePresence is the default state without the nightly silence (equal times
// turn it off), so no result depends on the hour or time zone of the machine.
func awakePresence() desktop.NexV2PresenceState {
	state := desktop.DefaultNexV2PresenceState()
	state.QuietStart, state.QuietEnd = "00:00", "00:00"
	return state
}

func TestNexV2AlertWatcherWakesOnQualifyingAlert(t *testing.T) {
	host := &fakeWindowHost{}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand

	var lastHub, lastDnd string
	now := time.Unix(1000, 0)
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD: func(_ context.Context, hubHeader, dndHeader string) (*nexV2HudPayload, error) {
			lastHub = hubHeader
			lastDnd = dndHeader
			return &nexV2HudPayload{
				RuntimeAttention: []nexV2RuntimeAttention{{
					RuntimeID:   "rt-1",
					ProjectName: "nexus",
					Provider:    "codex",
					Reason:      "APPROVAL_REQUIRED",
					Fingerprint: "fp-1",
				}},
			}, nil
		},
		Now: func() time.Time { return now },
	})

	watcher.step(context.Background())

	if lastHub != "active" || lastDnd != "0" {
		t.Fatalf("unexpected hub headers: hub=%q dnd=%q", lastHub, lastDnd)
	}
	if !host.IsOpen() || host.openCalls != 1 {
		t.Fatalf("expected hibernated window to wake on runtime attention (open=%v calls=%d)", host.IsOpen(), host.openCalls)
	}
}

func TestNexV2AlertWatcherQuietAndCriticalKeepHubActiveWithoutOpeningWindow(t *testing.T) {
	host := &fakeWindowHost{}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelQuiet
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand

	var lastHub, lastDnd string
	var fallbacks []notify.Payload
	now := time.Unix(1000, 0)
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD: func(_ context.Context, hubHeader, dndHeader string) (*nexV2HudPayload, error) {
			lastHub = hubHeader
			lastDnd = dndHeader
			return &nexV2HudPayload{
				Alerts: []nexV2HudAlert{{
					Fingerprint:      "quota-35",
					Category:         "quota_low",
					Severity:         "WARNING",
					Provider:         "codex",
					RemainingPercent: floatPtr(35),
				}},
			}, nil
		},
		NotifyFallback: func(p notify.Payload) error {
			fallbacks = append(fallbacks, p)
			return nil
		},
		Now: func() time.Time { return now },
	})

	watcher.step(context.Background())
	if lastHub != "active" || lastDnd != "1" {
		t.Fatalf("quiet mode must keep NEX hub active and mark dnd=1 (hub=%q dnd=%q)", lastHub, lastDnd)
	}
	if host.IsOpen() || host.openCalls != 0 {
		t.Fatalf("quiet mode should not wake WebView (open=%v calls=%d)", host.IsOpen(), host.openCalls)
	}
	if len(fallbacks) != 0 {
		t.Fatalf("quiet mode must suppress OS fallback, got %d fallbacks", len(fallbacks))
	}

	state.NotificationLevel = desktop.NexV2NotifLevelCritical
	watcher.step(context.Background())
	if host.IsOpen() || host.openCalls != 0 {
		t.Fatalf("critical-only mode must not wake WebView on 35%% WARNING quota alert")
	}
}

func TestNexV2AlertWatcherCooldownSuppressionAndCriticalBypass(t *testing.T) {
	host := &fakeWindowHost{}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	state.NotificationCooldownSec = 120

	now := time.Unix(1000, 0)
	alerts := &nexV2HudPayload{
		RuntimeAttention: []nexV2RuntimeAttention{{
			RuntimeID: "rt-1", Provider: "claude", Reason: "APPROVAL", Fingerprint: "fp-1",
		}},
	}
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD:    func(context.Context, string, string) (*nexV2HudPayload, error) { return alerts, nil },
		Now:         func() time.Time { return now },
	})

	watcher.step(context.Background())
	if host.openCalls != 1 {
		t.Fatalf("expected initial open, got %d", host.openCalls)
	}

	// Simulate user closing/hibernating within cooldown, then another non-critical alert arrives.
	_ = host.Close()
	now = now.Add(30 * time.Second)
	watcher.step(context.Background())
	if host.IsOpen() || host.openCalls != 1 {
		t.Fatalf("non-critical alert within cooldown should not reopen window (open=%v calls=%d)", host.IsOpen(), host.openCalls)
	}

	// Critical alert bypasses cooldown immediately.
	alerts = &nexV2HudPayload{
		Alerts: []nexV2HudAlert{{
			Fingerprint: "crit-1", Category: "critical_failure", Severity: "CRITICAL", Provider: "codex",
		}},
	}
	watcher.step(context.Background())
	if !host.IsOpen() || host.openCalls != 2 {
		t.Fatalf("critical alert must bypass cooldown and wake HUD (open=%v calls=%d)", host.IsOpen(), host.openCalls)
	}
}

func TestNexV2FinishedAlertDoesNotReopenAfterDismissal(t *testing.T) {
	host := &fakeWindowHost{}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand
	state.NotificationCooldownSec = 30
	now := time.Unix(1000, 0)
	payload := &nexV2HudPayload{
		RuntimeFinished: []nexV2RuntimeAttention{{
			RuntimeID: "rt-finished", Provider: "codex", Reason: "TASK_COMPLETED", Fingerprint: "episode-1",
		}},
	}
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD:    func(context.Context, string, string) (*nexV2HudPayload, error) { return payload, nil },
		Now:         func() time.Time { return now },
	})
	watcher.step(context.Background())
	if host.openCalls != 1 {
		t.Fatalf("new finish should open the HUD once, got %d", host.openCalls)
	}
	_ = host.Close()
	now = now.Add(time.Minute)
	watcher.step(context.Background())
	if host.IsOpen() || host.openCalls != 1 {
		t.Fatalf("the same finish must not reopen after cooldown: open=%v calls=%d", host.IsOpen(), host.openCalls)
	}
}

func TestNexV2OnDemandWindowHibernatesWhileFinishedAlertRemains(t *testing.T) {
	host := &fakeWindowHost{open: true}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand
	now := time.Unix(1000, 0)
	payload := &nexV2HudPayload{
		RuntimeFinished: []nexV2RuntimeAttention{{
			RuntimeID: "rt-finished", Provider: "claude", Reason: "TASK_COMPLETED", Fingerprint: "episode-1",
		}},
	}
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader:          func() desktop.NexV2PresenceState { return state },
		WindowHost:           host,
		FetchHUD:             func(context.Context, string, string) (*nexV2HudPayload, error) { return payload, nil },
		IdleHibernateTimeout: 30 * time.Second,
		Now:                  func() time.Time { return now },
	})
	watcher.step(context.Background())
	now = now.Add(31 * time.Second)
	watcher.step(context.Background())
	if host.IsOpen() || host.closeCalls != 1 {
		t.Fatalf("persistent finished item must not defeat on-demand hibernation: open=%v closes=%d", host.IsOpen(), host.closeCalls)
	}
}

func TestNexV2OnDemandWindowStaysOpenForUnresolvedRuntimeAttention(t *testing.T) {
	host := &fakeWindowHost{}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand
	now := time.Unix(1100, 0)
	payload := &nexV2HudPayload{
		RuntimeAttention: []nexV2RuntimeAttention{{
			RuntimeID: "rt-waiting", Reason: "APPROVAL_REQUIRED", Fingerprint: "approval-1",
		}},
	}
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader:          func() desktop.NexV2PresenceState { return state },
		WindowHost:           host,
		FetchHUD:             func(context.Context, string, string) (*nexV2HudPayload, error) { return payload, nil },
		IdleHibernateTimeout: 30 * time.Second,
		Now:                  func() time.Time { return now },
	})

	watcher.step(context.Background())
	if !host.IsOpen() {
		t.Fatal("runtime attention should open the on-demand HUD")
	}
	now = now.Add(31 * time.Second)
	watcher.step(context.Background())
	if !host.IsOpen() || host.closeCalls != 0 {
		t.Fatalf("unresolved approval must keep the HUD available: open=%v closes=%d", host.IsOpen(), host.closeCalls)
	}

	payload.RuntimeAttention = nil
	now = now.Add(31 * time.Second)
	watcher.step(context.Background())
	if host.IsOpen() || host.closeCalls != 1 {
		t.Fatalf("resolved attention should allow idle hibernation: open=%v closes=%d", host.IsOpen(), host.closeCalls)
	}
}

func TestNexV2OnDemandWindowKeepsUnresolvedAttentionAtCriticalAndQuietLevels(t *testing.T) {
	for _, test := range []struct {
		name    string
		level   string
		payload *nexV2HudPayload
	}{
		{
			name:  "critical runtime approval",
			level: desktop.NexV2NotifLevelCritical,
			payload: &nexV2HudPayload{RuntimeAttention: []nexV2RuntimeAttention{{
				RuntimeID: "rt-critical", Reason: "APPROVAL_REQUIRED", Fingerprint: "approval-critical",
			}}},
		},
		{
			name:  "quiet mission intervention",
			level: desktop.NexV2NotifLevelQuiet,
			payload: &nexV2HudPayload{Missions: []nexV2MissionAttention{{
				RunID: "run-quiet", NeedsUser: true, InterventionReason: "approval",
			}}},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			host := &fakeWindowHost{open: true}
			state := awakePresence()
			state.NotificationLevel = test.level
			state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand
			now := time.Unix(1200, 0)
			watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
				StateReader:          func() desktop.NexV2PresenceState { return state },
				WindowHost:           host,
				FetchHUD:             func(context.Context, string, string) (*nexV2HudPayload, error) { return test.payload, nil },
				IdleHibernateTimeout: 30 * time.Second,
				Now:                  func() time.Time { return now },
			})

			watcher.step(context.Background())
			now = now.Add(31 * time.Second)
			watcher.step(context.Background())
			if !host.IsOpen() || host.closeCalls != 0 {
				t.Fatalf("pending attention must keep the HUD available: open=%v closes=%d", host.IsOpen(), host.closeCalls)
			}
		})
	}
}

func TestNexV2AlertWatcherStaysClosedDuringNexQuietHours(t *testing.T) {
	host := &fakeWindowHost{}
	state := desktop.DefaultNexV2PresenceState()
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand
	clock := time.Date(2026, 12, 31, 23, 0, 0, 0, time.Local)
	payload := &nexV2HudPayload{RuntimeFinished: []nexV2RuntimeAttention{{
		RuntimeID: "rt-night", Reason: "TASK_COMPLETED", Fingerprint: "night-completion",
	}}}
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader:          func() desktop.NexV2PresenceState { return state },
		WindowHost:           host,
		FetchHUD:             func(context.Context, string, string) (*nexV2HudPayload, error) { return payload, nil },
		IdleHibernateTimeout: 30 * time.Second,
		Now:                  func() time.Time { return clock },
	})

	watcher.step(context.Background())
	if host.openCalls != 0 {
		t.Fatalf("Nex must stay closed at night, got %d opens", host.openCalls)
	}

	clock = clock.Add(10 * time.Hour)
	watcher.step(context.Background())
	if host.openCalls != 1 {
		t.Fatalf("the finish kept at night should show in the morning, got %d opens", host.openCalls)
	}
}

func TestNexV2QuietHoursKeepFinishedHUDItemsWithoutOpeningWindow(t *testing.T) {
	now := time.Now().UTC()
	quietPolicy := notify.Policy{
		Categories:                map[notify.Category]bool{notify.CategoryCompletionRecovery: true},
		QuietHoursEnabled:         true,
		QuietHoursStartUTC:        now.Add(-time.Minute).Format("15:04"),
		QuietHoursEndUTC:          now.Add(time.Minute).Format("15:04"),
		ExhaustedBypassQuietHours: false,
	}
	notify.SetCategoryPolicy(quietPolicy)
	t.Cleanup(func() {
		notify.SetCategoryPolicy(notify.Policy{Categories: map[notify.Category]bool{
			notify.CategoryActionRequired: true, notify.CategoryAuthPermission: true,
			notify.CategoryCriticalFailure: true, notify.CategoryQuotaExhausted: true,
			notify.CategoryQuotaLow: false, notify.CategoryCompletionRecovery: true,
			notify.CategoryRuntimeConnection: false,
		}})
	})

	host := &fakeWindowHost{}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand
	clock := now
	payload := &nexV2HudPayload{RuntimeFinished: []nexV2RuntimeAttention{{
		RuntimeID: "rt-finished-quiet", Reason: "TASK_COMPLETED", Fingerprint: "quiet-completion",
	}}}
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader:          func() desktop.NexV2PresenceState { return state },
		WindowHost:           host,
		FetchHUD:             func(context.Context, string, string) (*nexV2HudPayload, error) { return payload, nil },
		IdleHibernateTimeout: 30 * time.Second,
		Now:                  func() time.Time { return clock },
	})

	watcher.step(context.Background())
	if host.openCalls != 0 {
		t.Fatalf("quiet hours must suppress a completion-triggered wake, got %d opens", host.openCalls)
	}
	if !notify.CategoryPreferenceEnabled(notify.CategoryCompletionRecovery) {
		t.Fatal("quiet hours must preserve the category preference for HUD display")
	}

	notify.SetCategoryPolicy(notify.Policy{Categories: map[notify.Category]bool{
		notify.CategoryCompletionRecovery: true,
	}})
	clock = clock.Add(3 * time.Minute)
	watcher.step(context.Background())
	if host.openCalls != 1 || !host.IsOpen() {
		t.Fatalf("a wake suppressed during quiet hours should remain eligible later: calls=%d open=%v", host.openCalls, host.IsOpen())
	}
}

func TestNexV2AlertWatcherFailSafeFallbackWhenOpenFails(t *testing.T) {
	host := &fakeWindowHost{openErr: errors.New("wayland display unavailable")}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant

	var hubCanNotify = true
	var hubReason string
	var fallbacks []notify.Payload

	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD: func(context.Context, string, string) (*nexV2HudPayload, error) {
			return &nexV2HudPayload{
				RuntimeAttention: []nexV2RuntimeAttention{{
					RuntimeID:   "rt-9",
					ProjectName: "nexus",
					Provider:    "codex",
					Reason:      "AUTH_REQUIRED",
					Fingerprint: "fp-9",
				}},
			}, nil
		},
		ReportHub: func(_ context.Context, canNotify, _ bool, reason string) error {
			hubCanNotify = canNotify
			hubReason = reason
			return nil
		},
		NotifyFallback: func(p notify.Payload) error {
			fallbacks = append(fallbacks, p)
			return nil
		},
	})

	watcher.step(context.Background())

	if hubCanNotify || hubReason != "webview_open_failed" {
		t.Fatalf("expected hub lease released on EnsureVisible failure (canNotify=%v reason=%q)", hubCanNotify, hubReason)
	}
	if len(fallbacks) != 1 || !fallbacks[0].ForceFallback {
		t.Fatalf("expected 1 forced OS fallback notification, got %+v", fallbacks)
	}
}

func TestNexV2AlertWatcherRetriesFallbackAfterDeliveryFailure(t *testing.T) {
	host := &fakeWindowHost{openErr: errors.New("wayland display unavailable")}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	var fallbackAttempts int
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD: func(context.Context, string, string) (*nexV2HudPayload, error) {
			return &nexV2HudPayload{RuntimeAttention: []nexV2RuntimeAttention{{
				RuntimeID: "rt-retry", Reason: "QUESTION", Fingerprint: "fp-retry",
			}}}, nil
		},
		NotifyFallback: func(notify.Payload) error {
			fallbackAttempts++
			if fallbackAttempts == 1 {
				return errors.New("notification service unavailable")
			}
			return nil
		},
	})

	watcher.step(context.Background())
	watcher.step(context.Background())
	if fallbackAttempts != 2 {
		t.Fatalf("failed fallback should retry on the next poll, got %d attempts", fallbackAttempts)
	}
}

func TestNexV2AlertWatcherFallbackDoesNotDiscardOtherEpisodes(t *testing.T) {
	host := &fakeWindowHost{openErr: errors.New("wayland display unavailable")}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	payload := &nexV2HudPayload{
		RuntimeAttention: []nexV2RuntimeAttention{{
			RuntimeID: "rt-one", Provider: "codex", Reason: "QUESTION", Fingerprint: "one",
		}},
		RuntimeFinished: []nexV2RuntimeAttention{{
			RuntimeID: "rt-two", Provider: "claude", Reason: "TASK_COMPLETED", Fingerprint: "two",
		}},
		Alerts: []nexV2HudAlert{{
			Fingerprint: "three", Category: "critical_failure", Severity: "CRITICAL", Provider: "codex",
		}},
	}
	var attempts []string
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD: func(context.Context, string, string) (*nexV2HudPayload, error) {
			return payload, nil
		},
		NotifyFallback: func(p notify.Payload) error {
			attempts = append(attempts, p.Tag)
			if len(attempts) == 1 {
				return errors.New("first notification failed")
			}
			return nil
		},
	})

	watcher.step(context.Background())
	if len(attempts) != 3 {
		t.Fatalf("fallback should attempt each enabled episode, got %v", attempts)
	}
	watcher.step(context.Background())
	if len(attempts) != 4 || attempts[3] != attempts[0] {
		t.Fatalf("only the undelivered episode should retry: %v", attempts)
	}
}

func TestNexV2AlertWatcherDoesNotConsumeDisabledFallbackCategory(t *testing.T) {
	notify.SetCategoryPolicy(notify.Policy{Categories: map[notify.Category]bool{
		notify.CategoryActionRequired: false,
	}})
	t.Cleanup(func() {
		notify.SetCategoryPolicy(notify.Policy{Categories: map[notify.Category]bool{
			notify.CategoryActionRequired: true, notify.CategoryAuthPermission: true,
			notify.CategoryCriticalFailure: true, notify.CategoryQuotaExhausted: true,
			notify.CategoryQuotaLow: false, notify.CategoryCompletionRecovery: true,
			notify.CategoryRuntimeConnection: false,
		}})
	})

	host := &fakeWindowHost{openErr: errors.New("wayland display unavailable")}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	deliveries := 0
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		FetchHUD: func(context.Context, string, string) (*nexV2HudPayload, error) {
			return &nexV2HudPayload{RuntimeAttention: []nexV2RuntimeAttention{{
				RuntimeID: "rt-opt-out", Reason: "QUESTION", Fingerprint: "fp-opt-out",
			}}}, nil
		},
		NotifyFallback: func(notify.Payload) error { deliveries++; return nil },
	})

	watcher.step(context.Background())
	if deliveries != 0 {
		t.Fatalf("disabled category should not be delivered, got %d", deliveries)
	}
	if host.openCalls != 0 {
		t.Fatalf("disabled category should not wake the HUD window, got %d calls", host.openCalls)
	}
	notify.SetCategoryPolicy(notify.Policy{Categories: map[notify.Category]bool{
		notify.CategoryActionRequired: true,
	}})
	watcher.step(context.Background())
	if deliveries != 1 {
		t.Fatalf("disabled category should remain retryable if enabled later, got %d", deliveries)
	}
	if host.openCalls != 1 {
		t.Fatalf("enabling the category should make the HUD wake eligible, got %d calls", host.openCalls)
	}
}

func TestNexV2AlertWatcherRetriesWindowOpenAfterBackoff(t *testing.T) {
	host := &fakeWindowHost{openErr: errors.New("window host unavailable")}
	state := awakePresence()
	state.NotificationLevel = desktop.NexV2NotifLevelImportant
	now := time.Unix(4000, 0)
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: func() desktop.NexV2PresenceState { return state },
		WindowHost:  host,
		Now:         func() time.Time { return now },
		FetchHUD: func(context.Context, string, string) (*nexV2HudPayload, error) {
			return &nexV2HudPayload{RuntimeAttention: []nexV2RuntimeAttention{{
				RuntimeID: "rt-open-retry", Reason: "QUESTION", Fingerprint: "open-retry",
			}}}, nil
		},
		NotifyFallback: func(notify.Payload) error { return errors.New("fallback unavailable") },
	})

	watcher.step(context.Background())
	watcher.step(context.Background())
	if host.openCalls != 1 {
		t.Fatalf("window host should be backed off between polls, got %d calls", host.openCalls)
	}
	now = now.Add(defaultNexV2OpenRetryDelay + time.Second)
	watcher.step(context.Background())
	if host.openCalls != 2 {
		t.Fatalf("window host should retry after backoff, got %d calls", host.openCalls)
	}
}

func TestNexV2AlertWatcherIdleHibernateRespectsInteraction(t *testing.T) {
	host := &fakeWindowHost{open: true}
	state := awakePresence()
	state.HudMemoryMode = desktop.NexV2HudMemoryOnDemand
	interactionOpen := true
	now := time.Unix(2000, 0)

	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader:          func() desktop.NexV2PresenceState { return state },
		InteractionOpen:      func() bool { return interactionOpen },
		WindowHost:           host,
		IdleHibernateTimeout: 60 * time.Second,
		FetchHUD:             func(context.Context, string, string) (*nexV2HudPayload, error) { return &nexV2HudPayload{}, nil },
		Now:                  func() time.Time { return now },
	})

	watcher.step(context.Background())
	now = now.Add(120 * time.Second)
	watcher.step(context.Background())
	if !host.IsOpen() || host.closeCalls != 0 {
		t.Fatalf("must not hibernate while panel/settings open")
	}

	// User closes panel; idle timer starts counting from now.
	interactionOpen = false
	watcher.step(context.Background())
	if !host.IsOpen() || host.closeCalls != 0 {
		t.Fatalf("must not hibernate before timeout elapses")
	}

	now = now.Add(61 * time.Second)
	watcher.step(context.Background())
	if host.IsOpen() || host.closeCalls != 1 {
		t.Fatalf("expected clean hibernation after idle timeout (open=%v closes=%d)", host.IsOpen(), host.closeCalls)
	}
}

func TestShouldOpenNexV2OnSecondInstance(t *testing.T) {
	if shouldOpenNexV2OnSecondInstance([]string{"--linked"}, desktop.NexV2HudMemoryOnDemand, false) {
		t.Fatal("linked companion respawn in on-demand mode must stay hibernated")
	}
	if !shouldOpenNexV2OnSecondInstance(nil, desktop.NexV2HudMemoryOnDemand, false) {
		t.Fatal("direct user launch in on-demand mode should open HUD window")
	}
	if !shouldOpenNexV2OnSecondInstance([]string{"--linked"}, desktop.NexV2HudMemoryPersistent, false) {
		t.Fatal("persistent mode should show window on second instance launch")
	}
}

func TestFinishedAgentsReachTheHUDQueue(t *testing.T) {
	payload := &nexV2HudPayload{
		RuntimeFinished:  []nexV2RuntimeAttention{{RuntimeID: "r", Provider: "claude", ProjectName: "loja", Reason: "TASK_COMPLETED", Fingerprint: "f"}},
		RuntimeAttention: []nexV2RuntimeAttention{{RuntimeID: "q", Provider: "codex", Reason: "QUESTION", Fingerprint: "g"}},
	}
	got := extractQualifyingNexV2Alerts(payload, "important")
	if len(got) != 2 || got[0].Category != "runtime_attention" || got[1].Category != "runtime_finished" {
		t.Fatalf("a question comes before an end, and both appear: %+v", got)
	}
	if mapNexAlertToNotifyCategory(got[1]) != notify.CategoryCompletionRecovery {
		t.Fatal("an end follows the completion choice")
	}
	errorAlerts := extractQualifyingNexV2Alerts(&nexV2HudPayload{
		RuntimeFinished: []nexV2RuntimeAttention{{
			RuntimeID: "r2", Provider: "claude", Reason: "ERROR", Fingerprint: "f2",
		}},
	}, "critical")
	if len(errorAlerts) != 1 || errorAlerts[0].Severity != "CRITICAL" ||
		mapNexAlertToNotifyCategory(errorAlerts[0]) != notify.CategoryCriticalFailure {
		t.Fatalf("agent errors must survive critical-only mode: %+v", errorAlerts)
	}
	if len(extractQualifyingNexV2Alerts(payload, "critical")) != 0 {
		t.Fatal("critical-only level must stay quiet")
	}
}

// The page reads the HUD again when something changed, and only then. The first
// reading is what the page already loaded by itself.
func TestNexTellsThePageOnlyWhenFactsChange(t *testing.T) {
	status := "WORKING"
	told := 0
	watcher := newNexV2AlertWatcher(nexV2WatcherConfig{
		StateReader: desktop.DefaultNexV2PresenceState,
		WindowHost:  &fakeWindowHost{open: true},
		FetchHUD: func(context.Context, string, string) (*nexV2HudPayload, error) {
			return &nexV2HudPayload{Agents: []nexV2AgentStatus{{ID: "a", Status: status}}}, nil
		},
		OnFactsChanged: func() { told++ },
	})
	watcher.step(context.Background())
	watcher.step(context.Background())
	if told != 0 {
		t.Fatalf("told the page %d times without a change", told)
	}
	status = "IDLE"
	watcher.step(context.Background())
	if told != 1 {
		t.Fatalf("told the page %d times, want 1", told)
	}
}
