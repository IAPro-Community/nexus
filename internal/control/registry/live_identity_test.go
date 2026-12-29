package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/IAPro-Community/nexus/internal/control/protocol"
)

func TestValidateLiveProcessIdentity(t *testing.T) {
	session := RuntimeSession{
		RuntimeID:          "rt-identity",
		PID:                os.Getpid(),
		ProviderGeneration: 55,
		HostPID:            os.Getppid(),
		HostGeneration:     44,
	}
	matching := protocol.StatusData{
		RuntimeID:          session.RuntimeID,
		PID:                session.PID,
		ProviderGeneration: session.ProviderGeneration,
		HostPID:            session.HostPID,
		HostGeneration:     session.HostGeneration,
	}
	if err := ValidateLiveProcessIdentity(session, matching); err != nil {
		t.Fatalf("matching live identity rejected: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*protocol.StatusData)
		want   string
	}{
		{name: "runtime id", mutate: func(s *protocol.StatusData) { s.RuntimeID = "rt-other" }, want: "answered for"},
		{name: "provider pid", mutate: func(s *protocol.StatusData) { s.PID++ }, want: "provider PID"},
		{name: "missing provider pid", mutate: func(s *protocol.StatusData) { s.PID = 0 }, want: "provider PID"},
		{name: "provider generation", mutate: func(s *protocol.StatusData) { s.ProviderGeneration = 56 }, want: "provider generation"},
		{name: "missing provider generation", mutate: func(s *protocol.StatusData) { s.ProviderGeneration = 0 }, want: "provider generation"},
		{name: "host pid", mutate: func(s *protocol.StatusData) { s.HostPID++ }, want: "host PID"},
		{name: "missing host pid", mutate: func(s *protocol.StatusData) { s.HostPID = 0 }, want: "host PID"},
		{name: "host generation", mutate: func(s *protocol.StatusData) { s.HostGeneration = 45 }, want: "host generation"},
		{name: "missing host generation", mutate: func(s *protocol.StatusData) { s.HostGeneration = 0 }, want: "host generation"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status := matching
			tc.mutate(&status)
			err := ValidateLiveProcessIdentity(session, status)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected error containing %q, got %v", tc.want, err)
			}
		})
	}
}

func TestRecoverStaleLiveRuntimeRequiresExactIdentity(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	session := RuntimeSession{
		RuntimeID:          "rt-recover",
		PID:                123,
		ProviderGeneration: 45,
		HostPID:            456,
		HostGeneration:     67,
		State:              StateStale,
	}
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}

	recovered, err := reg.RecoverStaleLiveRuntime(session.RuntimeID, session, StateWaiting)
	if err != nil || !recovered {
		t.Fatalf("recover matching stale row: recovered=%v err=%v", recovered, err)
	}
	stored, ok := reg.Get(session.RuntimeID)
	if !ok || stored.State != StateWaiting {
		t.Fatalf("expected recovered WAITING row, got %+v (found=%v)", stored, ok)
	}

	// A row that moved on is never overwritten by a delayed recovery.
	if recovered, err := reg.RecoverStaleLiveRuntime(session.RuntimeID, session, StateRunning); err != nil || recovered {
		t.Fatalf("recovered non-stale row: recovered=%v err=%v", recovered, err)
	}
	if stored, _ := reg.Get(session.RuntimeID); stored.State != StateWaiting {
		t.Fatalf("delayed recovery overwrote state: %s", stored.State)
	}

	// A replaced generation must not inherit the stale row recovery.
	stale := session
	stale.RuntimeID = "rt-recover-replaced"
	if err := reg.Register(stale); err != nil {
		t.Fatal(err)
	}
	changed := stale
	changed.HostGeneration++
	if recovered, err := reg.RecoverStaleLiveRuntime(changed.RuntimeID, changed, StateRunning); err != nil || recovered {
		t.Fatalf("recovered with mismatched generation: recovered=%v err=%v", recovered, err)
	}
	if stored, _ := reg.Get(changed.RuntimeID); stored.State != StateStale {
		t.Fatalf("mismatched recovery changed state: %s", stored.State)
	}

	if _, err := reg.RecoverStaleLiveRuntime(session.RuntimeID, session, StateStopped); err == nil {
		t.Fatal("expected inactive recovery target to be rejected")
	}
}

func TestMarkStaleIfProcessIdentityRequiresMatchingActiveRow(t *testing.T) {
	reg := NewRegistry(filepath.Join(t.TempDir(), "runtimes.json"))
	session := RuntimeSession{
		RuntimeID:          "rt-mark-stale",
		State:              StateRunning,
		PID:                os.Getpid(),
		ProviderGeneration: 45,
		HostPID:            os.Getpid(),
		HostGeneration:     67,
	}
	if err := reg.Register(session); err != nil {
		t.Fatal(err)
	}
	mismatched := session
	mismatched.HostGeneration++
	if marked, err := reg.MarkStaleIfProcessIdentity(session.RuntimeID, mismatched); err != nil || marked {
		t.Fatalf("mismatched identity marked stale: marked=%v err=%v", marked, err)
	}
	if stored, _ := reg.Get(session.RuntimeID); stored.State != StateRunning {
		t.Fatalf("mismatched identity changed state: %s", stored.State)
	}
	if marked, err := reg.MarkStaleIfProcessIdentity(session.RuntimeID, session); err != nil || !marked {
		t.Fatalf("matching identity not marked stale: marked=%v err=%v", marked, err)
	}
	if stored, _ := reg.Get(session.RuntimeID); stored.State != StateStale {
		t.Fatalf("matching identity left state %s", stored.State)
	}
	// A terminal state is never rewritten by a late identity mismatch.
	stopped := session
	stopped.RuntimeID = "rt-mark-stale-stopped"
	stopped.State = StateStopped
	if err := reg.Register(stopped); err != nil {
		t.Fatal(err)
	}
	if marked, err := reg.MarkStaleIfProcessIdentity(stopped.RuntimeID, stopped); err != nil || marked {
		t.Fatalf("terminal state marked stale: marked=%v err=%v", marked, err)
	}
	if stored, _ := reg.Get(stopped.RuntimeID); stored.State != StateStopped {
		t.Fatalf("terminal state changed to %s", stored.State)
	}
}
