package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
	"github.com/IAPro-Community/nexus/internal/control/workspace"
)

type remoteConnectStubHost struct {
	deactivated bool
}

func (h *remoteConnectStubHost) Run(context.Context, string, func(error)) error { return nil }
func (h *remoteConnectStubHost) ServeHTTP(http.ResponseWriter, *http.Request)   {}
func (h *remoteConnectStubHost) Deactivate()                                    { h.deactivated = true }

type remoteConnectStubOwner struct{ called bool }

func (o *remoteConnectStubOwner) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	o.called = true
	w.WriteHeader(http.StatusNoContent)
}

// Installation is the only mutation point of the asynchronous opt-in path.
// It must refuse a half pair and a second host, and the stream route must
// fail closed before any host exists.
func TestInstallRemoteConnectRequiresCompleteSingleHost(t *testing.T) {
	srv := &Server{}
	owner := &remoteConnectStubOwner{}
	if err := srv.InstallRemoteConnect(nil, owner); err == nil {
		t.Fatal("installation accepted a missing host")
	}
	host := &remoteConnectStubHost{}
	if err := srv.InstallRemoteConnect(host, nil); err == nil {
		t.Fatal("installation accepted a missing owner handler")
	}
	if got, gotOwner := srv.remoteConnectSnapshot(); got != nil || gotOwner != nil {
		t.Fatal("refused installation mutated the host pair")
	}

	if err := srv.InstallRemoteConnect(host, owner); err != nil {
		t.Fatalf("installation: %v", err)
	}
	if got, gotOwner := srv.remoteConnectSnapshot(); got != host || gotOwner != owner {
		t.Fatal("installed host pair is not visible to readers")
	}
	if srv.remotePresence != RemotePresencePublisher(host) {
		t.Fatal("installed host did not become the presence publisher")
	}

	if err := srv.InstallRemoteConnect(&remoteConnectStubHost{}, &remoteConnectStubOwner{}); err == nil {
		t.Fatal("second installation was accepted")
	}
}

func TestRemoteConnectStreamFailsClosedBeforeInstall(t *testing.T) {
	srv := &Server{}
	mux := http.NewServeMux()
	srv.registerRemoteConnectStream(mux)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, remoteConnectStreamPath, nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("stream before install status=%d want=%d", rec.Code, http.StatusServiceUnavailable)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("fail-closed stream response is cacheable: %q", rec.Header().Get("Cache-Control"))
	}
}

// The first product operation is read-only and explicit: only the workspace
// listing is exposed, only to viewer/controller grants, and only for the null
// payload. Anything else is denied instead of forwarded.
func TestRemoteWorkspaceListEnforcesGrantAndPayload(t *testing.T) {
	projects := []workspace.Project{{ID: "p1", Name: "Project One"}}
	list := func() []workspace.Project { return projects }

	allowed := remoteconnect.DeviceGrant{Scope: RoleViewer}
	raw, err := remoteWorkspaceList(context.Background(), allowed, json.RawMessage("null"), list)
	if err != nil {
		t.Fatalf("viewer listing denied: %v", err)
	}
	var decoded []workspace.Project
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("listing payload: %v", err)
	}
	if len(decoded) != 1 || decoded[0].ID != "p1" {
		t.Fatalf("listing payload mismatch: %s", raw)
	}
	if _, err := remoteWorkspaceList(context.Background(),
		remoteconnect.DeviceGrant{Scope: RoleController}, json.RawMessage("null"), list); err != nil {
		t.Fatalf("controller listing denied: %v", err)
	}

	denied := []struct {
		name    string
		ctx     context.Context
		grant   remoteconnect.DeviceGrant
		payload json.RawMessage
		list    func() []workspace.Project
	}{
		{"unknown scope", context.Background(), remoteconnect.DeviceGrant{Scope: "admin"}, json.RawMessage("null"), list},
		{"revoked grant", context.Background(), remoteconnect.DeviceGrant{Scope: RoleViewer, RevokedAt: 1}, json.RawMessage("null"), list},
		{"non-null payload", context.Background(), allowed, json.RawMessage(`{"all":true}`), list},
		{"missing store", context.Background(), allowed, json.RawMessage("null"), nil},
	}
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	denied = append(denied, struct {
		name    string
		ctx     context.Context
		grant   remoteconnect.DeviceGrant
		payload json.RawMessage
		list    func() []workspace.Project
	}{"canceled context", canceled, allowed, json.RawMessage("null"), list})

	for _, tc := range denied {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := remoteWorkspaceList(tc.ctx, tc.grant, tc.payload, tc.list); err == nil {
				t.Fatal("operation was not denied")
			}
		})
	}
}

func TestRemoteConnectOperationsAreExplicit(t *testing.T) {
	open := RemoteConnectServices{
		Open: func(string, string, string) (RemoteConnectSession, error) { return RemoteConnectSession{}, nil },
		Push: &Server{},
	}
	if _, err := RemoteConnectOperations(workspace.NewStore(t.TempDir()+"/workspace.json"), RemoteConnectServices{}); err == nil {
		t.Fatal("operations accepted a missing session opener")
	}
	if _, err := RemoteConnectOperations(nil, open); err == nil {
		t.Fatal("operations accepted a missing workspace store")
	}
	operations, err := RemoteConnectOperations(workspace.NewStore(t.TempDir()+"/workspace.json"), open)
	if err != nil {
		t.Fatalf("operations: %v", err)
	}
	names := make([]string, 0, len(operations))
	for _, operation := range operations {
		names = append(names, operation.Name)
	}
	if got := strings.Join(names, " "); got != "workspace.list session.open push.state push.subscribe push.unsubscribe" {
		t.Fatalf("unexpected operation surface: %s", got)
	}
	for _, operation := range operations {
		scopes := map[string]bool{}
		for _, scope := range operation.Scopes {
			scopes[scope] = true
		}
		if !scopes[RoleViewer] || !scopes[RoleController] || len(scopes) != 2 {
			t.Fatalf("unexpected scopes for %s: %v", operation.Name, operation.Scopes)
		}
	}
}

func TestInstallRemoteConnectTransfersReadyTunnel(t *testing.T) {
	const address = "https://fixture.trycloudflare.com"
	old := &remoteHostFixture{started: make(chan struct{})}
	next := &remoteHostFixture{started: make(chan struct{})}
	srv := &Server{remotePresence: old}
	tm := srv.tunnelManager()
	tm.mu.Lock()
	tm.tunnel = &Tunnel{URL: address}
	tm.startPresenceLocked(old, address)
	oldDone := tm.presenceDone
	tm.mu.Unlock()
	defer func() {
		tm.mu.Lock()
		tm.cancelPresenceLocked()
		tm.mu.Unlock()
	}()
	select {
	case <-old.started:
	case <-time.After(2 * time.Second):
		t.Fatal("old publisher did not start")
	}
	if err := srv.InstallRemoteConnect(next, &remoteConnectStubOwner{}); err != nil {
		t.Fatal(err)
	}
	select {
	case <-next.started:
	case <-time.After(2 * time.Second):
		t.Fatal("ready tunnel did not transfer to installed SDK host")
	}
	select {
	case <-oldDone:
	default:
		t.Fatal("replacement started before old withdrawal completed")
	}
	tm.mu.Lock()
	owned := tm.presenceHost == next
	tm.mu.Unlock()
	if !owned || old.deactivated.Load() != 1 {
		t.Fatal("old host retained ownership")
	}
}

func TestInstallRemoteConnectRefusesClosedServer(t *testing.T) {
	srv := &Server{}
	tm := srv.tunnelManager()
	tm.mu.Lock()
	tm.closed = true
	tm.mu.Unlock()
	if err := srv.InstallRemoteConnect(&remoteConnectStubHost{}, &remoteConnectStubOwner{}); err == nil {
		t.Fatal("closed server accepted asynchronous installation")
	}
	if host, owner := srv.remoteConnectSnapshot(); host != nil || owner != nil {
		t.Fatal("closed server installed a partial host")
	}
}
