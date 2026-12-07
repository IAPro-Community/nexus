// Candidate-only integration test. Copied into the web package by the
// release integration workflow, never compiled into the product.
package web

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	rc "github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/IAPro-SDK/remoteconnect/wsadapter"
	"github.com/IAPro-Community/nexus/internal/control/workspace"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/nexus/store"
	"github.com/coder/websocket"
)

// Only registry delivery is simulated. The real SDK publisher signs the
// endpoint using the OS vault identity and allocates a durable sequence.
type remoteCandidateRegistry struct {
	published chan rc.Endpoint
}

func (r *remoteCandidateRegistry) Publish(_ context.Context, e rc.Endpoint, _ ed25519.PublicKey, _ string) error {
	select {
	case r.published <- e:
	default:
	}
	return nil
}

func (r *remoteCandidateRegistry) Withdraw(context.Context, rc.Withdrawal, ed25519.PublicKey, string) error {
	return nil
}

func (*remoteCandidateRegistry) ChangeGrant(context.Context, rc.RegistryGrant, ed25519.PublicKey, string) error {
	// Simulate registry outage to exercise the durable local outbox.
	return errors.New("fixture grant registry unavailable")
}

func TestRemoteConnectCandidateWindowsPersistence(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	dir := t.TempDir()
	path := filepath.Join(dir, "nexus.db")
	vault, err := security.NewWindowsRemoteIdentityVault(dir)
	if err != nil {
		t.Fatal(err)
	}
	identity, err := rc.ProvisionIdentity(ctx, vault)
	if err != nil {
		t.Fatal(err)
	}
	enrollment, err := identity.Enrollment()
	if err != nil {
		t.Fatal(err)
	}
	hostKey, err := base64.RawURLEncoding.Strict().DecodeString(enrollment.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	deviceKey, devicePrivate, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	_, readerHash, err := rc.NewRegistryToken()
	if err != nil {
		t.Fatal(err)
	}
	grant, err := rc.NewDeviceGrant(enrollment.HostID, deviceKey, readerHash, RoleViewer, "Test phone", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	seq, err := st.RemoteConnectSequences()
	if err != nil {
		t.Fatal(err)
	}
	if err := seq.RegisterNewIdentity(ctx, enrollment.HostID); err != nil {
		t.Fatal(err)
	}
	grants, err := st.RemoteConnectDeviceGrants()
	if err != nil {
		t.Fatal(err)
	}
	// Enrollment is an explicitly approved test fixture, not a production
	// pairing bypass. Real pairing is covered by the SDK Chromium E2E.
	if err := grants.Enroll(ctx, grant); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	projects := workspace.NewStore(filepath.Join(dir, "projects.json"))
	project, err := projects.Add(t.TempDir(), "Remote certification workspace")
	if err != nil {
		t.Fatal(err)
	}
	const origin = "https://connect.nexus.iapro.club"
	previous := uint64(0)
	for _, address := range []string{"https://first.trycloudflare.com", "https://second.trycloudflare.com"} {
		func() {
			// Reopen actual Windows DPAPI and Nexus SQLite on each generation.
			v, err := security.NewWindowsRemoteIdentityVault(dir)
			if err != nil {
				t.Fatal(err)
			}
			id, err := rc.LoadIdentity(ctx, v)
			if err != nil {
				t.Fatal(err)
			}
			public, err := id.Enrollment()
			if err != nil || public != enrollment {
				t.Fatal("host identity changed")
			}
			db, err := store.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			sequences, err := db.RemoteConnectSequences()
			if err != nil {
				t.Fatal(err)
			}
			ledger, err := db.RemoteConnectDeviceGrants()
			if err != nil {
				t.Fatal(err)
			}
			registry := &remoteCandidateRegistry{published: make(chan rc.Endpoint, 1)}
			router, err := rc.NewOperationRouter([]rc.Operation{
				{Name: "workspace.list", Scopes: []string{RoleViewer, RoleController}, Handle: func(ctx context.Context, g rc.DeviceGrant, p json.RawMessage) (json.RawMessage, error) {
					return remoteWorkspaceList(ctx, g, p, projects.List)
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			upgrade, err := wsadapter.Upgrade(origin)
			if err != nil {
				t.Fatal(err)
			}
			host, err := rc.NewHostRuntime(id, ledger, registry, sequences, origin, upgrade, router,
				func(context.Context, rc.PairingApproval) (string, bool) { return "", false })
			if err != nil {
				t.Fatal(err)
			}
			var _ RemoteConnectHost = host
			if remoteConnectStreamPath != rc.RemoteStreamPath {
				t.Fatal("SDK wire path differs from Nexus")
			}
			auth, _, err := NewAuthManager("127.0.0.1", "13000")
			if err != nil {
				t.Fatal(err)
			}
			auth.SetTunnelActive(true)
			product := &Server{auth: auth, tunnelHost: extractTunnelHost(address), remotePresence: host, remoteConnect: host}
			tunnel := &Tunnel{URL: address}
			if err := product.AttachExternalTunnel(tunnel); err != nil {
				t.Fatal(err)
			}
			defer func() {
				tunnel.OnExit()
				tm := product.tunnelManager()
				tm.mu.Lock()
				done := tm.presenceDone
				tm.mu.Unlock()
				select {
				case <-done:
				case <-ctx.Done():
					t.Error("SDK withdrawal did not finish")
				}
			}()
			var endpoint rc.Endpoint
			select {
			case endpoint = <-registry.published:
			case <-ctx.Done():
				t.Fatal("presence unavailable")
			}
			if endpoint.Sequence <= previous || endpoint.HostID != enrollment.HostID {
				t.Fatal("durable sequence did not advance")
			}
			previous = endpoint.Sequence
			// The registry fixture emits before the SDK finishes installing
			// the confirmed endpoint. Await a real, matching owner offer.
			ready := false
			for !ready && ctx.Err() == nil {
				offer, err := host.IssuePairingOffer(RoleViewer)
				if err == nil {
					if offer.Endpoint != endpoint {
						t.Fatal("offer not bound to published endpoint")
					}
					ready = true
				} else {
					time.Sleep(10 * time.Millisecond)
				}
			}
			if !ready {
				t.Fatal("SDK host did not become ready")
			}
			// Synthetic loopback edge preserves the advertised tunnel host;
			// the actual SDK handler and Nexus route are used unchanged.
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				r.Host = extractTunnelHost(address)
				product.handleRemoteConnectStream(w, r)
			}))
			defer server.Close()
			connect := func() (*rc.OperationClient, func(), error) {
				nonce, err := rc.NewPeerNonce()
				if err != nil {
					return nil, nil, err
				}
				peer, err := rc.NewPeerContext(endpoint, hostKey, deviceKey, origin, rc.PeerResume, nonce, time.Now())
				if err != nil {
					return nil, nil, err
				}
				binding := rc.ChannelContext{PeerContext: peer, Scope: RoleViewer}
				selector, err := json.Marshal(binding)
				if err != nil {
					return nil, nil, err
				}
				socket, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+rc.RemoteStreamPath, &websocket.DialOptions{
					HTTPHeader:   http.Header{"Origin": []string{origin}},
					Subprotocols: []string{rc.RemoteStreamSubprotocol},
				})
				if err != nil {
					return nil, nil, err
				}
				closeSocket := func() { _ = socket.CloseNow() }
				if err := socket.Write(ctx, websocket.MessageBinary, selector); err != nil {
					closeSocket()
					return nil, nil, err
				}
				stream := websocket.NetConn(ctx, socket, websocket.MessageBinary)
				conn, err := rc.DialAuthorizedResume(ctx, stream, rc.ClientPeerConfig{
					Endpoint: endpoint, HostKey: hostKey, Signer: devicePrivate, Context: binding, MinSequence: previous,
				})
				if err != nil {
					closeSocket()
					return nil, nil, err
				}
				client, err := rc.NewOperationClient(conn)
				if err != nil {
					closeSocket()
					return nil, nil, err
				}
				return client, closeSocket, nil
			}
			client, closeClient, err := connect()
			if err != nil {
				t.Fatal(err)
			}
			defer closeClient()
			response, err := client.Call(ctx, "workspace.list", json.RawMessage("null"))
			if err != nil || response.Status != rc.OperationOK {
				t.Fatalf("workspace read unavailable: %v", err)
			}
			var rows []workspace.Project
			if err := json.Unmarshal(response.Payload, &rows); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, row := range rows {
				found = found || row.ID == project.ID && row.Name == project.Name
			}
			if !found {
				t.Fatal("actual Nexus workspace missing")
			}
			denied, err := client.Call(ctx, "workspace.delete", json.RawMessage("null"))
			if err != nil || denied.Status != rc.OperationDenied {
				t.Fatal("unregistered mutation not denied")
			}
			if address == "https://second.trycloudflare.com" {
				if _, err := host.Revoke(ctx, grant.DeviceID); err != nil {
					t.Fatal(err)
				}
				if _, err := client.Call(ctx, "workspace.list", json.RawMessage("null")); err == nil {
					t.Fatal("revoked channel retained access")
				}
				if _, closeRejected, err := connect(); err == nil {
					closeRejected()
					t.Fatal("revoked device readmitted")
				}
			}
			tunnel.OnExit()
			if _, err := client.Call(ctx, "workspace.list", json.RawMessage("null")); err == nil {
				t.Fatal("tunnel exit left the authenticated operation channel alive")
			}
		}()
	}
	db, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ledger, err := db.RemoteConnectDeviceGrants()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ledger.Active(ctx, enrollment.HostID, grant.DeviceID); !errors.Is(err, rc.ErrDeviceGrant) {
		t.Fatal("revocation did not survive restart")
	}
	pending, err := ledger.PendingRegistryRevocations(ctx, enrollment.HostID)
	if err != nil || len(pending) != 1 || pending[0].DeviceID != grant.DeviceID {
		t.Fatal("durable registry revocation outbox missing")
	}
}
