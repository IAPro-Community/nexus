package web

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

const connectTestURL = "https://fixture.trycloudflare.com"

func connectTestServer(t *testing.T) *Server {
	t.Helper()
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	auth.SetTunnelActive(true)
	srv := &Server{auth: auth}
	address := connectTestURL
	srv.tunnelManager().connectURL.Store(&address)
	return srv
}

func connectToken(t *testing.T, session RemoteConnectSession) string {
	t.Helper()
	token, ok := strings.CutPrefix(session.URL, connectTestURL+"/#nexus_bootstrap=")
	// embed=1 tells the Connect app that this computer may be shown in a frame.
	token, embeddable := strings.CutSuffix(strings.Split(token, "&route=")[0], "&embed=1")
	if !ok || !embeddable || token == "" {
		t.Fatalf("unexpected session address: %s", session.URL)
	}
	return token
}

func TestConnectSessionCarriesTheApprovedRole(t *testing.T) {
	for _, role := range []string{RoleViewer, RoleController} {
		srv := connectTestServer(t)
		opened, err := srv.OpenConnectSession(role, "device", "")
		if err != nil {
			t.Fatal(err)
		}
		token := connectToken(t, opened)
		if _, ok := srv.auth.ExchangeBootstrapTokenForHost(token, "other.trycloudflare.com"); ok {
			t.Fatal("invitation accepted on another host")
		}
		sess, ok := srv.auth.ExchangeBootstrapTokenForHost(token, "fixture.trycloudflare.com")
		if !ok || !sess.Remote || sess.Role != role || sess.ConnectDeviceID != "device" {
			t.Fatalf("session does not match the grant: %+v", sess)
		}
		if _, ok := srv.auth.ExchangeBootstrapTokenForHost(token, "fixture.trycloudflare.com"); ok {
			t.Fatal("invitation was reusable")
		}
	}
}

func TestConnectSessionExpiresAndReplacesPendingInvitation(t *testing.T) {
	srv := connectTestServer(t)
	now := time.Now()
	srv.auth.clock = func() time.Time { return now }
	first, err := srv.OpenConnectSession(RoleViewer, "device", "")
	if err != nil {
		t.Fatal(err)
	}
	for range 20 {
		if _, err := srv.OpenConnectSession(RoleViewer, "device", ""); err != nil {
			t.Fatalf("a device exhausted its own invitations: %v", err)
		}
	}
	if len(srv.auth.remoteInvitations) != 1 {
		t.Fatalf("pending invitations = %d", len(srv.auth.remoteInvitations))
	}
	if _, ok := srv.auth.ExchangeBootstrapTokenForHost(connectToken(t, first), "fixture.trycloudflare.com"); ok {
		t.Fatal("replaced invitation still works")
	}
	last, _ := srv.OpenConnectSession(RoleViewer, "device", "")
	now = now.Add(connectInvitationTTL)
	if _, ok := srv.auth.ExchangeBootstrapTokenForHost(connectToken(t, last), "fixture.trycloudflare.com"); ok {
		t.Fatal("expired invitation still works")
	}
}

func TestConnectSessionNeedsAnActiveConnection(t *testing.T) {
	srv := connectTestServer(t)
	srv.tunnelManager().mu.Lock()
	srv.tunnelManager().cancelPresenceLocked()
	srv.tunnelManager().mu.Unlock()
	if _, err := srv.OpenConnectSession(RoleViewer, "device", ""); err == nil {
		t.Fatal("session opened without a connection")
	}
	srv = connectTestServer(t)
	srv.auth.SetTunnelActive(false)
	if _, err := srv.OpenConnectSession(RoleViewer, "device", ""); err == nil {
		t.Fatal("session opened after the tunnel stopped")
	}
}

// Product operations run inside the SDK gate. Stopping a tunnel holds the
// manager lock while closing that gate, so waiting here would deadlock both.
func TestConnectSessionDoesNotWaitForTunnelManager(t *testing.T) {
	srv := connectTestServer(t)
	tm := srv.tunnelManager()
	tm.mu.Lock()
	defer tm.mu.Unlock()
	done := make(chan error, 1)
	go func() {
		_, err := srv.OpenConnectSession(RoleViewer, "device", "")
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("session opener waited for the tunnel manager")
	}
}

// Revoking a device in the owner panel must also end its web sessions, even
// when the SDK reports an ambiguous result, and must not touch other devices.
func TestRevokingConnectDeviceEndsItsWebSessions(t *testing.T) {
	for _, status := range []int{http.StatusNoContent, http.StatusConflict} {
		srv := connectTestServer(t)
		open := func(device string) *Session {
			opened, err := srv.OpenConnectSession(RoleController, device, "")
			if err != nil {
				t.Fatal(err)
			}
			sess, ok := srv.auth.ExchangeBootstrapTokenForHost(connectToken(t, opened), "fixture.trycloudflare.com")
			if !ok {
				t.Fatal("exchange failed")
			}
			return sess
		}
		revoked, kept := open("lost"), open("kept")
		rotated, err := srv.auth.RotateSession(revoked.ID)
		if err != nil {
			t.Fatal(err)
		}
		pending, err := srv.OpenConnectSession(RoleController, "lost", "")
		if err != nil {
			t.Fatal(err)
		}
		ended, _, ok := srv.auth.WatchSession(rotated.ID)
		if !ok {
			t.Fatal("session is not active")
		}

		var seen string
		owner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				DeviceID string `json:"device_id"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			seen = body.DeviceID
			w.WriteHeader(status)
		})
		rec := httptest.NewRecorder()
		srv.serveRemoteConnectOwner(owner, rec, httptest.NewRequest(http.MethodPost,
			remoteConnectOwnerPath+"revoke", strings.NewReader(`{"device_id":"lost"}`)))
		if rec.Code != status || seen != "lost" {
			t.Fatalf("owner request was not forwarded: status=%d device=%q", rec.Code, seen)
		}
		select {
		case <-ended:
		default:
			t.Fatal("open terminals of the revoked device were not notified")
		}
		if srv.auth.SessionActive(rotated.ID) {
			t.Fatal("revoked device kept its web session")
		}
		if _, ok := srv.auth.ExchangeBootstrapTokenForHost(connectToken(t, pending), "fixture.trycloudflare.com"); ok {
			t.Fatal("revoked device kept a pending invitation")
		}
		if !srv.auth.SessionActive(kept.ID) {
			t.Fatal("another device lost its session")
		}
	}
}

func TestRemoteSessionOpenEnforcesGrant(t *testing.T) {
	calls := 0
	open := func(role, device, _ string) (RemoteConnectSession, error) {
		calls++
		return RemoteConnectSession{URL: role + ":" + device, Machine: "pc"}, nil
	}
	raw, err := remoteSessionOpen(context.Background(), remoteconnect.DeviceGrant{Scope: RoleViewer, DeviceID: "d"}, json.RawMessage("null"), open)
	if err != nil || string(raw) != `{"url":"viewer:d","machine":"pc"}` {
		t.Fatalf("unexpected response %s: %v", raw, err)
	}
	for name, tc := range map[string]struct {
		grant   remoteconnect.DeviceGrant
		payload string
	}{
		"manager scope": {remoteconnect.DeviceGrant{Scope: RoleManager, DeviceID: "d"}, "null"},
		"revoked":       {remoteconnect.DeviceGrant{Scope: RoleViewer, DeviceID: "d", RevokedAt: 1}, "null"},
		"no device":     {remoteconnect.DeviceGrant{Scope: RoleViewer}, "null"},
		"payload":       {remoteconnect.DeviceGrant{Scope: RoleViewer, DeviceID: "d"}, `{"role":"controller"}`},
	} {
		if _, err := remoteSessionOpen(context.Background(), tc.grant, json.RawMessage(tc.payload), open); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
	for _, route := range []string{"https://evil.example", "//evil.example", "/p/../terminals/x", "/settings", "/p/a/terminals/b?x=1", "/p/a/terminals/b#c"} {
		payload, _ := json.Marshal(map[string]string{"route": route})
		if _, err := remoteSessionOpen(context.Background(), remoteconnect.DeviceGrant{Scope: RoleViewer, DeviceID: "d"}, payload, open); err == nil {
			t.Fatalf("route %q was accepted", route)
		}
	}
	if calls != 1 {
		t.Fatal("denied request opened a session")
	}
}

func TestAutoConnectBacksOffAndRecovers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	results := []error{errors.New("offline"), errors.New("offline"), nil, errors.New("offline")}
	var waits []time.Duration
	step := 0
	runAutoConnect(ctx, func(context.Context) error {
		step++
		return results[step-1]
	}, func(_ context.Context, d time.Duration) bool {
		waits = append(waits, d)
		return step < len(results)
	})
	want := []time.Duration{autoConnectMinBackoff, 2 * autoConnectMinBackoff, autoConnectCheckInterval, autoConnectMinBackoff}
	if len(waits) != len(want) {
		t.Fatalf("waits = %v", waits)
	}
	for i := range want {
		if waits[i] != want[i] {
			t.Fatalf("waits = %v, want %v", waits, want)
		}
	}
}

type busyConnectHost struct{ remoteConnectStubHost }

func (*busyConnectHost) Available() bool { return false }

func TestAutoConnectLeavesAnotherProcessAlone(t *testing.T) {
	srv := &Server{remoteConnect: &busyConnectHost{}, remoteConnectOwner: &remoteConnectStubOwner{}}
	if err := srv.autoConnectStep(context.Background()); err != nil {
		t.Fatal(err)
	}
	tm := srv.tunnelManager()
	if tm.startSeq != 0 {
		t.Fatal("a tunnel was started for an installation owned by another process")
	}
}

func TestTunnelPreferenceIsPersistedAndOffByDefault(t *testing.T) {
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	srv := &Server{}
	if remoteAutoConnectEnabled() {
		t.Fatal("automatic connection must be opt-in")
	}
	put := func(body string) int {
		rec := httptest.NewRecorder()
		srv.handleTunnelPreferences(rec, httptest.NewRequest(http.MethodPut, "/api/v1/tunnel/preferences", strings.NewReader(body)))
		return rec.Code
	}
	if put(`{}`) != http.StatusBadRequest {
		t.Fatal("empty preference accepted")
	}
	if put(`{"auto_connect":true}`) != http.StatusOK || !remoteAutoConnectEnabled() {
		t.Fatal("preference was not saved")
	}
	if !remoteKeepAwakeEnabled() {
		t.Fatal("remote access must keep the computer awake by default")
	}
	if put(`{"keep_awake":false}`) != http.StatusOK || remoteKeepAwakeEnabled() || !remoteAutoConnectEnabled() {
		t.Fatal("keep awake was not saved on its own")
	}
	if srv.autoConnect.cancel != nil {
		t.Fatal("loop started without a Remote Connect host")
	}
	if put(`{"auto_connect":false}`) != http.StatusOK || remoteAutoConnectEnabled() {
		t.Fatal("preference was not turned off")
	}
}

func TestRemoteSessionOpensTheStartForMissionNotifications(t *testing.T) {
	var opened []string
	open := func(_, _, route string) (RemoteConnectSession, error) {
		opened = append(opened, route)
		return RemoteConnectSession{URL: "https://nexus.example/#ok"}, nil
	}
	for _, route := range []string{"/", "/agents"} {
		payload, _ := json.Marshal(map[string]string{"route": route})
		if _, err := remoteSessionOpen(context.Background(), remoteconnect.DeviceGrant{Scope: RoleViewer, DeviceID: "d"}, payload, open); err != nil {
			t.Fatalf("route %q was refused: %v", route, err)
		}
	}
	if len(opened) != 2 || opened[0] != "" || opened[1] != "/agents" {
		t.Fatalf("unexpected routes %q", opened)
	}
}
