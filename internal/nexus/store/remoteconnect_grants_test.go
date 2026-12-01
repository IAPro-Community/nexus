package store

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

func TestRemoteConnectDeviceGrantsSurviveRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "nexus.db")
	host, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hostID, err := remoteconnect.HostID(host)
	if err != nil {
		t.Fatal(err)
	}
	device, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	_, digest, err := remoteconnect.NewRegistryToken()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Truncate(time.Second)
	grant, err := remoteconnect.NewDeviceGrant(hostID, device, digest, "viewer", "Phone", now)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	grants, err := s.RemoteConnectDeviceGrants()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grants.Active(ctx, hostID, grant.DeviceID); !errors.Is(err, remoteconnect.ErrDeviceGrant) {
		t.Fatal("unenrolled grant accepted")
	}
	if err := grants.Enroll(ctx, grant); err != nil {
		t.Fatal(err)
	}
	if got, err := grants.Active(ctx, hostID, grant.DeviceID); err != nil || got != grant {
		t.Fatalf("active grant differs: %v", err)
	}
	if err := grants.Enroll(ctx, grant); !errors.Is(err, remoteconnect.ErrDeviceGrant) {
		t.Fatal("duplicate enrollment accepted")
	}
	otherHost, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	otherID, err := remoteconnect.HostID(otherHost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grants.Active(ctx, otherID, grant.DeviceID); !errors.Is(err, remoteconnect.ErrDeviceGrant) {
		t.Fatal("foreign host could resolve grant")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	grants, err = s.RemoteConnectDeviceGrants()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := grants.Active(ctx, hostID, grant.DeviceID); err != nil || got != grant {
		t.Fatalf("grant lost on restart: %v", err)
	}
	revoked, err := grants.Revoke(ctx, hostID, grant.DeviceID, now.Add(time.Second))
	if err != nil || revoked.RevokedAt != now.Unix()+1 || revoked.RegistryRevoked {
		t.Fatalf("local revocation failed: %v", err)
	}
	if _, err := grants.Active(ctx, hostID, grant.DeviceID); !errors.Is(err, remoteconnect.ErrDeviceGrant) {
		t.Fatal("revoked grant accepted locally")
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	grants, err = s.RemoteConnectDeviceGrants()
	if err != nil {
		t.Fatal(err)
	}
	pending, err := grants.PendingRegistryRevocations(ctx, hostID)
	if err != nil || len(pending) != 1 || pending[0] != revoked {
		t.Fatalf("revocation outbox lost on restart: %v", err)
	}
	if err := grants.Enroll(ctx, grant); !errors.Is(err, remoteconnect.ErrDeviceGrant) {
		t.Fatal("revoked device key was reused")
	}
	otherDevice, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	reused, err := remoteconnect.NewDeviceGrant(hostID, otherDevice, digest, "controller", "Other phone", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := grants.Enroll(ctx, reused); !errors.Is(err, remoteconnect.ErrDeviceGrant) {
		t.Fatal("revoked reader digest was reused")
	}
	if err := grants.AcknowledgeRegistryRevocation(ctx, hostID, grant.DeviceID, digest); err != nil {
		t.Fatal(err)
	}
	again, err := grants.Revoke(ctx, hostID, grant.DeviceID, now.Add(time.Minute))
	if err != nil || !again.RegistryRevoked || again.RevokedAt != revoked.RevokedAt {
		t.Fatalf("idempotent revoke lost acknowledgement: %v", err)
	}
	pending, err = grants.PendingRegistryRevocations(ctx, hostID)
	if err != nil || len(pending) != 0 {
		t.Fatalf("acknowledged revocation still pending: %v", err)
	}
}
