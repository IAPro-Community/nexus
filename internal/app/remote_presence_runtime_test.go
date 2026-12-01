package app

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
)

func TestEnrolledPresenceRequiresRegistryApproval(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "nexus.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	vault := &enrollmentTestVault{}
	var requests atomic.Int32
	var publishes atomic.Int32
	var withdrawals atomic.Int32
	var approved atomic.Bool
	var enrolled remoteconnect.PublicEnrollment
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		switch r.URL.Path {
		case "/v1/enrollment/" + enrolled.HostID:
			if !approved.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		case "/v1/endpoint":
			publishes.Add(1)
			var record remoteconnect.Endpoint
			if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
				t.Error("invalid endpoint body")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			key, _ := base64.RawURLEncoding.DecodeString(enrolled.PublicKey)
			if err := remoteconnect.VerifyEndpoint(record, ed25519.PublicKey(key), time.Now()); err != nil || record.Sequence != 1 {
				t.Error("invalid published endpoint")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		case "/v1/withdraw":
			withdrawals.Add(1)
			var record remoteconnect.Withdrawal
			if err := json.NewDecoder(r.Body).Decode(&record); err != nil {
				t.Error("invalid withdrawal body")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			key, _ := base64.RawURLEncoding.DecodeString(enrolled.PublicKey)
			if err := remoteconnect.VerifyWithdrawal(record, ed25519.PublicKey(key), time.Now()); err != nil || record.Sequence != 2 {
				t.Error("invalid signed withdrawal")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		default:
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	registry, err := remoteconnect.NewRegistryClient(server.URL, server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	locked := false
	p := &enrolledPresence{vault: vault, store: st, registry: registry,
		lock: func() (func(), error) {
			if locked {
				t.Fatal("lock already held")
			}
			locked = true
			return func() { locked = false }, nil
		},
	}
	const address = "https://fixture.trycloudflare.com"
	ctx := context.Background()
	if err := p.Run(ctx, address, nil); err != nil || requests.Load() != 0 {
		t.Fatal("missing local enrollment performed network I/O")
	}
	enrolled, err = localEnrollment(ctx, vault, st, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Run(ctx, address, nil); err == nil || publishes.Load() != 0 || locked {
		t.Fatal("unapproved host published or retained its lock")
	}
	approved.Store(true)
	runCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	err = p.Run(runCtx, address, func(err error) {
		if err != nil {
			t.Error("publication failed")
		}
		cancel()
	})
	if err != nil || publishes.Load() != 1 || withdrawals.Load() != 1 || locked {
		t.Fatalf("approved host lifecycle did not complete: %v", err)
	}
}
