package host

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func newDiscoveryTestHost(t *testing.T, discoverer SessionIDDiscovererFunc) (*SessionHost, *registry.Registry) {
	t.Helper()
	reg := registry.NewRegistry(filepath.Join(t.TempDir(), "registry.json"))
	sh, err := NewSessionHost(Config{
		Session: registry.RuntimeSession{
			RuntimeID:    "rt-discovery",
			ProviderID:   "codex",
			ProfileID:    "work",
			Workspace:    t.TempDir(),
			State:        registry.StateStarting,
			ControlLevel: registry.ControlLevelTerminal,
		},
		Registry:            reg,
		Binary:              "/bin/true",
		SessionIDDiscoverer: discoverer,
	})
	if err != nil {
		t.Fatalf("NewSessionHost: %v", err)
	}
	return sh, reg
}

func withFastDiscoveryPolling(t *testing.T) {
	t.Helper()
	previousInterval, previousTimeout := sessionDiscoveryPollInterval, sessionDiscoveryProbeTimeout
	sessionDiscoveryPollInterval = 5 * time.Millisecond
	sessionDiscoveryProbeTimeout = 50 * time.Millisecond
	t.Cleanup(func() {
		sessionDiscoveryPollInterval = previousInterval
		sessionDiscoveryProbeTimeout = previousTimeout
	})
}

func TestDiscoverProviderSessionID_AdoptsDiscoveredID(t *testing.T) {
	withFastDiscoveryPolling(t)
	calls := 0
	sh, reg := newDiscoveryTestHost(t, func(ctx context.Context, session registry.RuntimeSession, startedAt time.Time) (string, error) {
		calls++
		if calls < 2 {
			return "", nil
		}
		return "provider-session-1", nil
	})
	// The launcher registers the session before Start(); mirror that here so
	// the registry write has a row to update.
	_ = reg.Register(sh.session)

	done := make(chan struct{})
	go func() {
		sh.discoverProviderSessionID(time.Now())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		close(sh.stopChan)
		t.Fatalf("discovery did not converge")
	}
	close(sh.stopChan)

	if sh.session.ProviderSessionID != "provider-session-1" {
		t.Fatalf("session ProviderSessionID = %q", sh.session.ProviderSessionID)
	}
	persisted, ok := reg.Get("rt-discovery")
	if !ok || persisted.ProviderSessionID != "provider-session-1" {
		t.Fatalf("registry ProviderSessionID = %q (ok=%v)", persisted.ProviderSessionID, ok)
	}
}

func TestDiscoverProviderSessionID_NeverOverwritesStructuredID(t *testing.T) {
	withFastDiscoveryPolling(t)
	sh, _ := newDiscoveryTestHost(t, func(ctx context.Context, session registry.RuntimeSession, startedAt time.Time) (string, error) {
		return "discovered-late", nil
	})
	sh.session.ProviderSessionID = "structured-id"

	done := make(chan struct{})
	go func() {
		sh.discoverProviderSessionID(time.Now())
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("discovery did not exit when id was already known")
	}
	close(sh.stopChan)

	if sh.session.ProviderSessionID != "structured-id" {
		t.Fatalf("structured id was overwritten: %q", sh.session.ProviderSessionID)
	}
}

func TestDiscoverProviderSessionID_StopsOnHostLifecycle(t *testing.T) {
	withFastDiscoveryPolling(t)
	blocked := make(chan struct{})
	sh, _ := newDiscoveryTestHost(t, func(ctx context.Context, session registry.RuntimeSession, startedAt time.Time) (string, error) {
		<-blocked
		return "never", nil
	})

	done := make(chan struct{})
	go func() {
		sh.discoverProviderSessionID(time.Now())
		close(done)
	}()

	time.Sleep(20 * time.Millisecond)
	close(sh.stopChan)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("discovery ignored host stop")
	}
	close(blocked)
}

func TestDiscoverProviderSessionIDRetriesUntilRegistryAccepts(t *testing.T) {
	withFastDiscoveryPolling(t)
	probed := make(chan struct{}, 1)
	sh, reg := newDiscoveryTestHost(t, func(context.Context, registry.RuntimeSession, time.Time) (string, error) {
		select {
		case probed <- struct{}{}:
		default:
		}
		return "provider-session-retry", nil
	})
	done := make(chan struct{})
	go func() { sh.discoverProviderSessionID(time.Now()); close(done) }()
	<-probed
	// The first write has no registry row. Register it later and allow retry.
	time.Sleep(30 * time.Millisecond)
	select {
	case <-done:
		t.Fatal("discovery stopped after failed persistence")
	default:
	}
	if err := reg.Register(sh.session); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		close(sh.stopChan)
		t.Fatal("discovery did not retry")
	}
	close(sh.stopChan)
	persisted, ok := reg.Get("rt-discovery")
	if !ok || persisted.ProviderSessionID != "provider-session-retry" {
		t.Fatalf("session id not persisted: %+v", persisted)
	}
}

func TestDiscoverProviderSessionIDFollowsProvenSessionChanges(t *testing.T) {
	withFastDiscoveryPolling(t)
	previous := sessionProofInterval
	sessionProofInterval = 5 * time.Millisecond
	t.Cleanup(func() { sessionProofInterval = previous })

	var current atomic.Value
	current.Store("")
	sh, reg := newDiscoveryTestHost(t, func(context.Context, registry.RuntimeSession, time.Time) (string, error) {
		return "guessed", nil
	})
	sh.cfg.SessionIDProver = func(context.Context, registry.RuntimeSession) (string, error) {
		return current.Load().(string), nil
	}
	_ = reg.Register(sh.session)

	done := make(chan struct{})
	go func() {
		sh.discoverProviderSessionID(time.Now())
		close(done)
	}()
	t.Cleanup(func() {
		close(sh.stopChan)
		<-done
	})

	waitBinding := func(id, confidence string) {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			row, _ := reg.Get("rt-discovery")
			if row.ProviderSessionID == id && row.Labels["nexus.session_binding"] == confidence {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("binding=%q/%q, want %q/%q", row.ProviderSessionID, row.Labels["nexus.session_binding"], id, confidence)
			}
			time.Sleep(5 * time.Millisecond)
		}
	}

	waitBinding("guessed", "inferred")
	current.Store("first")
	waitBinding("first", "confirmed")
	// The user ran /resume or /clear inside the same process.
	current.Store("second")
	waitBinding("second", "confirmed")
}
