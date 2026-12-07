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
	// No grant is pre-enrolled: the first generation must complete the
	// actual TLS pairing and local owner API decision.
	if _, err := grants.Active(ctx, enrollment.HostID, grant.DeviceID); !errors.Is(err, rc.ErrDeviceGrant) {
		t.Fatal("device unexpectedly pre-enrolled")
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
			queue := rc.NewOwnerApprovalQueue()
			host, err := rc.NewHostRuntime(id, ledger, registry, sequences, origin, upgrade, router, queue.Request)
			if err != nil {
				t.Fatal(err)
			}
			var _ RemoteConnectHost = host
			if remoteConnectStreamPath != rc.RemoteStreamPath || remoteConnectOwnerPath != rc.OwnerAPIPath {
				t.Fatal("SDK wire path differs from Nexus")
			}
			auth, _, err := NewAuthManager("127.0.0.1", "13000")
			if err != nil {
				t.Fatal(err)
			}
			ownerSession, err := auth.CreateSession()
			if err != nil {
				t.Fatal(err)
			}
			auth.SetTunnelActive(true)
			remoteSession, err := auth.CreateSession()
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := auth.AnnotateDevice(remoteSession.ID, "Remote", "mobile"); !ok {
				t.Fatal("remote session fixture unavailable")
			}
			ownerAPI, err := rc.NewOwnerHandler(host, queue, []string{RoleViewer, RoleController})
			if err != nil {
				t.Fatal(err)
			}
			product := &Server{auth: auth, tunnelHost: extractTunnelHost(address), remotePresence: host, remoteConnect: host, remoteConnectOwner: ownerAPI}
			mux := http.NewServeMux()
			product.registerRemoteConnectOwnerRoutes(mux)
			ownerRequest := func(method, path, body string, session *Session, csrf bool) *httptest.ResponseRecorder {
				request := httptest.NewRequest(method, "http://127.0.0.1:13000"+remoteConnectOwnerPath+path, strings.NewReader(body)).WithContext(ctx)
				request.Header.Set("Origin", "http://127.0.0.1:13000")
				request.Header.Set("Content-Type", "application/json")
				if session != nil {
					request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session.ID})
					if csrf {
						request.Header.Set(csrfHeaderName, session.CSRFToken)
					}
				}
				result := httptest.NewRecorder()
				mux.ServeHTTP(result, request)
				return result
			}
			if ownerRequest(http.MethodGet, "state", "", nil, false).Code != http.StatusUnauthorized ||
				ownerRequest(http.MethodGet, "state", "", remoteSession, true).Code != http.StatusForbidden ||
				ownerRequest(http.MethodPost, "offer", `{"scope":"viewer"}`, ownerSession, false).Code != http.StatusForbidden {
				t.Fatal("owner route accepted unauthorized request")
			}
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
			// Request the owner offer through the actual authenticated API.
			var offer struct {
				ID          string `json:"id"`
				LauncherURL string `json:"launcher_url"`
			}
			for ctx.Err() == nil {
				response := ownerRequest(http.MethodPost, "offer", `{"scope":"viewer"}`, ownerSession, true)
				if response.Code == http.StatusOK {
					if err := json.Unmarshal(response.Body.Bytes(), &offer); err != nil || offer.ID == "" {
						t.Fatal("invalid owner offer")
					}
					break
				}
				time.Sleep(10 * time.Millisecond)
			}
			if offer.ID == "" {
				t.Fatal("SDK host did not become ready")
			}
			// Synthetic loopback edge preserves the advertised tunnel host;
			// the actual SDK handler and Nexus route are used unchanged.
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				r.Host = extractTunnelHost(address)
				product.handleRemoteConnectStream(w, r)
			}))
			defer server.Close()
			if address == "https://first.trycloudflare.com" {
				fragment := strings.TrimPrefix(offer.LauncherURL, origin+"/#rc1=")
				raw, err := base64.RawURLEncoding.Strict().DecodeString(fragment)
				if err != nil {
					t.Fatal("invalid owner QR")
				}
				var fields []json.RawMessage
				var secret string
				if json.Unmarshal(raw, &fields) != nil || len(fields) != 11 || json.Unmarshal(fields[2], &secret) != nil {
					t.Fatal("invalid pairing fragment")
				}
				nonce, err := rc.NewPeerNonce()
				if err != nil {
					t.Fatal(err)
				}
				peer, err := rc.NewPeerContext(endpoint, hostKey, deviceKey, origin, rc.PeerPair, nonce, time.Now())
				if err != nil {
					t.Fatal(err)
				}
				binding := rc.ChannelContext{PeerContext: peer, Scope: RoleViewer}
				selector, err := json.Marshal(struct {
					rc.ChannelContext
					OfferID         string `json:"offer_id"`
					DevicePublicKey string `json:"device_public_key"`
				}{binding, offer.ID, base64.RawURLEncoding.EncodeToString(deviceKey)})
				if err != nil {
					t.Fatal(err)
				}
				socket, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(server.URL, "http")+rc.RemoteStreamPath, &websocket.DialOptions{
					HTTPHeader:   http.Header{"Origin": []string{origin}},
					Subprotocols: []string{rc.RemoteStreamSubprotocol},
				})
				if err != nil {
					t.Fatal(err)
				}
				defer socket.CloseNow()
				if err := socket.Write(ctx, websocket.MessageBinary, selector); err != nil {
					t.Fatal(err)
				}
				codes := make(chan string, 1)
				paired := make(chan error, 1)
				go func() {
					paired <- rc.PairOverBoundStream(ctx, websocket.NetConn(ctx, socket, websocket.MessageBinary), rc.ClientPeerConfig{
						Endpoint: endpoint, HostKey: hostKey, Signer: devicePrivate, Context: binding, MinSequence: previous,
					}, offer.ID, secret, readerHash, func(code string) { codes <- code })
				}()
				var phoneCode string
				select {
				case phoneCode = <-codes:
				case <-ctx.Done():
					t.Fatal("device comparison unavailable")
				}
				var pending rc.PendingOwnerApproval
				for ctx.Err() == nil {
					response := ownerRequest(http.MethodGet, "state", "", ownerSession, false)
					var state struct {
						Pending []rc.PendingOwnerApproval `json:"pending"`
						Devices []rc.OwnerDevice          `json:"devices"`
					}
					if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &state) != nil {
						t.Fatal("local owner state unavailable")
					}
					if len(state.Devices) != 0 {
						t.Fatal("device granted before approval")
					}
					if len(state.Pending) == 1 {
						pending = state.Pending[0]
						break
					}
					time.Sleep(10 * time.Millisecond)
				}
				if pending.ID != offer.ID || pending.DeviceID != grant.DeviceID || pending.VerificationCode != phoneCode {
					t.Fatal("device and owner comparison differ")
				}
				decision, err := json.Marshal(map[string]any{"id": pending.ID, "device_id": pending.DeviceID, "scope": pending.RequestedScope, "compared_code": phoneCode, "label": "Test phone", "approve": true})
				if err != nil {
					t.Fatal(err)
				}
				if ownerRequest(http.MethodPost, "decision", string(decision), remoteSession, true).Code != http.StatusForbidden {
					t.Fatal("remote device could approve pairing")
				}
				if ownerRequest(http.MethodPost, "decision", string(decision), ownerSession, true).Code != http.StatusAccepted {
					t.Fatal("local decision rejected")
				}
				select {
				case err := <-paired:
					if err != nil {
						t.Fatal(err)
					}
				case <-ctx.Done():
					t.Fatal("pairing did not finish")
				}
			}
			list := ownerRequest(http.MethodGet, "state", "", ownerSession, false)
			var devices struct {
				Devices []rc.OwnerDevice `json:"devices"`
			}
			if list.Code != http.StatusOK || json.Unmarshal(list.Body.Bytes(), &devices) != nil ||
				len(devices.Devices) != 1 || devices.Devices[0].ID != grant.DeviceID ||
				strings.Contains(list.Body.String(), readerHash) {
				t.Fatal("durable device projection invalid")
			}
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
				body, err := json.Marshal(map[string]string{"device_id": grant.DeviceID})
				if err != nil {
					t.Fatal(err)
				}
				if ownerRequest(http.MethodPost, "revoke", string(body), ownerSession, true).Code != http.StatusNoContent {
					t.Fatal("local owner revocation rejected")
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
