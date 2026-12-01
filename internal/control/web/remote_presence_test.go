package web

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

type presenceSequence struct {
	next uint64
}

func (s *presenceSequence) NextSequence(_ context.Context, _ string) (uint64, error) {
	s.next++
	return s.next, nil
}

type presenceEvent struct {
	address  string
	sequence uint64
}

type presenceRegistryFixture struct {
	events          chan presenceEvent
	firstWithdrawal chan struct{}
}

func (r *presenceRegistryFixture) Publish(ctx context.Context, endpoint remoteconnect.Endpoint, key ed25519.PublicKey, _ string) error {
	if err := remoteconnect.VerifyEndpoint(endpoint, key, time.Now()); err != nil {
		return err
	}
	r.events <- presenceEvent{address: endpoint.URL, sequence: endpoint.Sequence}
	return nil
}

func (r *presenceRegistryFixture) Withdraw(ctx context.Context, record remoteconnect.Withdrawal, key ed25519.PublicKey, _ string) error {
	if err := remoteconnect.VerifyWithdrawal(record, key, time.Now()); err != nil {
		return err
	}
	r.events <- presenceEvent{sequence: record.Sequence}
	if record.Sequence == 2 {
		select {
		case <-r.firstWithdrawal:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func requirePresenceEvent(t *testing.T, events <-chan presenceEvent, expected presenceEvent) {
	t.Helper()
	select {
	case got := <-events:
		if got != expected {
			t.Fatalf("event = %+v, want %+v", got, expected)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("presence event did not arrive")
	}
}

func TestRemotePresenceTunnelGenerations(t *testing.T) {
	const first = "https://first.trycloudflare.com"
	const second = "https://second.trycloudflare.com"
	a, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	token, _, err := remoteconnect.NewRegistryToken()
	if err != nil {
		t.Fatal(err)
	}
	registry := &presenceRegistryFixture{
		events:          make(chan presenceEvent, 10),
		firstWithdrawal: make(chan struct{}),
	}
	released := false
	defer func() {
		if !released {
			close(registry.firstWithdrawal)
		}
	}()
	publisher, err := remoteconnect.NewPublisher(registry, &presenceSequence{}, key, token)
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{auth: a, tunnelHost: extractTunnelHost(first), remotePresence: publisher}
	tm := s.tunnelManager()
	defer func() {
		tm.mu.Lock()
		tm.cancelPresenceLocked()
		done := tm.presenceDone
		tm.mu.Unlock()
		if done != nil {
			select {
			case <-done:
			case <-time.After(3 * time.Second):
			}
		}
	}()

	a.SetTunnelActive(true)
	old := &Tunnel{URL: first}
	if err := s.AttachExternalTunnel(old); err != nil {
		t.Fatal(err)
	}
	requirePresenceEvent(t, registry.events, presenceEvent{address: first, sequence: 1})
	w := httptest.NewRecorder()
	s.handleTunnelStop(w, httptest.NewRequest(http.MethodPost, "/api/v1/tunnel/stop", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("tunnel stop: %d", w.Code)
	}
	requirePresenceEvent(t, registry.events, presenceEvent{sequence: 2})
	a.SetTunnelActive(true)
	s.tunnelHost = extractTunnelHost(second)
	next := &Tunnel{URL: second}
	if err := s.AttachExternalTunnel(next); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-registry.events:
		t.Fatalf("replacement published before previous withdrawal: %+v", got)
	case <-time.After(50 * time.Millisecond):
	}
	close(registry.firstWithdrawal)
	released = true
	requirePresenceEvent(t, registry.events, presenceEvent{address: second, sequence: 3})

	// A delayed process-exit callback for the old generation must not
	// invalidate or withdraw the newly attached generation.
	old.OnExit()
	if !a.IsTunnelActive() {
		t.Fatal("old process exit invalidated the new tunnel")
	}
	next.OnExit()
	requirePresenceEvent(t, registry.events, presenceEvent{sequence: 4})
	if a.IsTunnelActive() {
		t.Fatal("process exit did not revoke remote authentication")
	}
}

type rejectingPresencePublisher struct {
	started chan string
}

func (p *rejectingPresencePublisher) Run(_ context.Context, address string, _ func(error)) error {
	p.started <- address
	return fmt.Errorf("unexpected presence call")
}

func TestRemotePresenceSkipsNamedAndClosedTunnels(t *testing.T) {
	p := &rejectingPresencePublisher{started: make(chan string, 1)}
	tm := &tunnelManager{}
	tm.mu.Lock()
	tm.startPresenceLocked(p, "https://stable.example.com")
	if tm.presenceDone != nil {
		tm.mu.Unlock()
		t.Fatal("named tunnel started Quick Tunnel discovery")
	}
	tm.closed = true
	tm.startPresenceLocked(p, "https://ready.trycloudflare.com")
	started := tm.presenceDone != nil
	tm.mu.Unlock()
	if started {
		t.Fatal("closed server started publication")
	}
}
