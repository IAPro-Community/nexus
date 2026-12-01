package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

func TestRemoteConnectSequencesSurviveRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "nexus.db")
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id, err := remoteconnect.HostID(pub)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	seqs, err := s.RemoteConnectSequences()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := seqs.NextSequence(ctx, id); err == nil {
		t.Fatal("unenrolled identity unexpectedly allocated a sequence")
	}
	if err := seqs.RegisterNewIdentity(ctx, id); err != nil {
		t.Fatal(err)
	}
	first, err := seqs.NextSequence(ctx, id)
	if err != nil || first != 1 {
		t.Fatalf("first sequence = %d, err = %v", first, err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	seqs, err = reopened.RemoteConnectSequences()
	if err != nil {
		t.Fatal(err)
	}
	if err := seqs.RegisterNewIdentity(ctx, id); err == nil {
		t.Fatal("duplicate enrollment reset the high-water mark")
	}
	second, err := seqs.NextSequence(ctx, id)
	if err != nil || second != 2 {
		t.Fatalf("after restart sequence = %d, err = %v", second, err)
	}
	now := time.Now()
	a, err := remoteconnect.SignEndpoint(priv, "https://first.trycloudflare.com", first, now, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	b, err := remoteconnect.SignEndpoint(priv, "https://second.trycloudflare.com", second, now, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if a.HostID != b.HostID || remoteconnect.VerifyAdvance(b, pub, a.Sequence, now) != nil ||
		remoteconnect.VerifyAdvance(a, pub, b.Sequence, now) == nil {
		t.Fatal("endpoint rotation did not preserve identity and reject replay")
	}
}

func TestRemoteConnectSequenceConcurrentAllocation(t *testing.T) {
	ctx := context.Background()
	s, err := Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	seqs, err := s.RemoteConnectSequences()
	if err != nil {
		t.Fatal(err)
	}
	pub, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	id, err := remoteconnect.HostID(pub)
	if err != nil {
		t.Fatal(err)
	}
	if err := seqs.RegisterNewIdentity(ctx, id); err != nil {
		t.Fatal(err)
	}
	const total = 24
	values := make(chan uint64, total)
	errs := make(chan error, total)
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v, err := seqs.NextSequence(ctx, id)
			if err != nil {
				errs <- fmt.Errorf("allocate: %w", err)
				return
			}
			values <- v
		}()
	}
	wg.Wait()
	close(values)
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	seen := make(map[uint64]bool, total)
	for v := range values {
		if v == 0 || v > total || seen[v] {
			t.Errorf("invalid or duplicate sequence: %d", v)
		}
		seen[v] = true
	}
	if len(seen) != total {
		t.Fatalf("allocated %d of %d unique sequences", len(seen), total)
	}
}
