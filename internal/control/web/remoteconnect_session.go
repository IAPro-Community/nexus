package web

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

const (
	// remoteConnectSessionOperation is the name the Connect launcher calls
	// after admission to open the Nexus web interface.
	remoteConnectSessionOperation = "session.open"
	// connectInvitationTTL only has to cover the navigation that follows the
	// operation response, so it is much shorter than a human pairing link.
	connectInvitationTTL = time.Minute
)

// RemoteConnectSession is what an admitted device needs to open Nexus: a
// single-use address on the current tunnel and the name of this computer.
type RemoteConnectSession struct {
	URL     string `json:"url"`
	Machine string `json:"machine"`
}

// RemoteConnectSessionOpener mints one web session entry for an admitted
// device. It runs inside the SDK gate: it must be short and never wait for
// the tunnel manager.
//
// route is the screen to open, empty for the start.
type RemoteConnectSessionOpener func(role, connectDeviceID, route string) (RemoteConnectSession, error)

func remoteSessionOpen(ctx context.Context, grant remoteconnect.DeviceGrant, payload json.RawMessage, open RemoteConnectSessionOpener) (json.RawMessage, error) {
	if open == nil {
		return nil, errors.New("remote session operation denied")
	}
	op, err := remoteconnect.NewSessionOpenOperation([]string{RoleViewer, RoleController}, func(_ context.Context, g remoteconnect.DeviceGrant, route string) (remoteconnect.SessionOpenResponse, error) {
		// Notifications about missions lead to the start, like opening without one.
		if route == "/" {
			route = ""
		}
		if route != "" && !validPushRoute(route) {
			return remoteconnect.SessionOpenResponse{}, errors.New("remote session operation denied")
		}
		session, openErr := open(g.Scope, g.DeviceID, route)
		if openErr != nil {
			return remoteconnect.SessionOpenResponse{}, openErr
		}
		return remoteconnect.SessionOpenResponse{URL: session.URL, Machine: session.Machine}, nil
	})
	if err != nil {
		return nil, err
	}
	return op.Handle(ctx, grant, payload)
}

// decodeOperationPayload accepts null or an object with only known fields.
func decodeOperationPayload(payload json.RawMessage, into any) error {
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	return decoder.Decode(into)
}

// OpenConnectSession mints a single-use web invitation for a device already
// authenticated by the SDK gate. The permission is the one the owner approved
// for that device and the invitation only works on the current tunnel.
func (s *Server) OpenConnectSession(role, connectDeviceID, route string) (RemoteConnectSession, error) {
	address := s.tunnelManager().connectURL.Load()
	if s.auth == nil || address == nil {
		return RemoteConnectSession{}, errors.New("remote connection is not active")
	}
	token, err := s.auth.IssueConnectInvitation(extractTunnelHost(*address), role, connectDeviceID)
	if err != nil {
		return RemoteConnectSession{}, err
	}
	// embed=1 lets the Connect app show this computer in a frame.
	link := *address + "/#nexus_bootstrap=" + token + "&embed=1"
	if route != "" {
		link += "&route=" + url.QueryEscape(route)
	}
	return RemoteConnectSession{URL: link, Machine: machineName()}, nil
}

func machineName() string {
	name, err := os.Hostname()
	if err != nil {
		return ""
	}
	name = strings.TrimSpace(name)
	for utf8.RuneCountInString(name) > 64 {
		_, size := utf8.DecodeLastRuneInString(name)
		name = name[:len(name)-size]
	}
	return name
}

// IssueConnectInvitation creates the invitation behind OpenConnectSession. A
// device holds at most one: asking again replaces the previous one, so a
// device cannot exhaust the shared invitation limit.
func (a *AuthManager) IssueConnectInvitation(host, role, connectDeviceID string) (string, error) {
	if (role != RoleViewer && role != RoleController) || connectDeviceID == "" {
		return "", errors.New("unsupported remote role")
	}
	host = normalizePairingHost(host)
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.tunnelActive || host == "" {
		return "", errors.New("remote connection is not active")
	}
	secret := make([]byte, 32)
	if _, err := io.ReadFull(a.entropyReader(), secret); err != nil {
		return "", err
	}
	now := a.now()
	for token, grant := range a.remoteInvitations {
		if grant.ConnectDeviceID == connectDeviceID || !now.Before(grant.ExpiresAt) {
			delete(a.remoteInvitations, token)
		}
	}
	if a.remoteInvitations == nil {
		a.remoteInvitations = make(map[string]remoteInvitation)
	}
	token := hex.EncodeToString(secret)
	a.remoteInvitations[token] = remoteInvitation{
		Host: host, ExpiresAt: now.Add(connectInvitationTTL),
		Role: role, ConnectDeviceID: connectDeviceID,
	}
	return token, nil
}

// RevokeConnectDevice ends every web session and pending invitation opened by
// one Remote Connect device.
func (a *AuthManager) RevokeConnectDevice(connectDeviceID string) {
	if connectDeviceID == "" {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	for token, grant := range a.remoteInvitations {
		if grant.ConnectDeviceID == connectDeviceID {
			delete(a.remoteInvitations, token)
		}
	}
	for id, sess := range a.sessions {
		if sess != nil && sess.ConnectDeviceID == connectDeviceID {
			delete(a.sessions, id)
			a.notifySessionRevokedLocked(id)
		}
	}
}

// serveRemoteConnectOwner forwards the owner request to the SDK and makes a
// device revocation cover the web sessions too. The SDK closes the gate for
// the device before returning, so no invitation can appear after the cleanup.
// The cleanup runs even when the SDK reports a failure: an ambiguous
// revocation must never leave the device connected.
func (s *Server) serveRemoteConnectOwner(owner http.Handler, w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != remoteConnectOwnerPath+"revoke" {
		owner.ServeHTTP(w, r)
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	var request struct {
		DeviceID string `json:"device_id"`
	}
	_ = json.Unmarshal(body, &request)
	r.Body = io.NopCloser(bytes.NewReader(body))
	result := newBufferedHTTPResponse()
	owner.ServeHTTP(result, r)
	s.auth.RevokeConnectDevice(request.DeviceID)
	s.forgetPush(func(owner PushOwner) bool {
		return request.DeviceID != "" && owner.ConnectDeviceID == request.DeviceID
	})
	if err := s.revokeRemoteResumeByConnectDevice(r.Context(), request.DeviceID); err != nil {
		writeError(w, http.StatusServiceUnavailable, "device sessions were revoked, but persistent resume revocation failed")
		return
	}
	result.copyTo(w)
}

type bufferedHTTPResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func newBufferedHTTPResponse() *bufferedHTTPResponse {
	return &bufferedHTTPResponse{header: make(http.Header)}
}

func (r *bufferedHTTPResponse) Header() http.Header { return r.header }

func (r *bufferedHTTPResponse) WriteHeader(status int) {
	if r.status == 0 {
		r.status = status
	}
}

func (r *bufferedHTTPResponse) Write(body []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}
	return r.body.Write(body)
}

func (r *bufferedHTTPResponse) copyTo(w http.ResponseWriter) {
	for name, values := range r.header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}
	status := r.status
	if status == 0 {
		status = http.StatusOK
	}
	w.WriteHeader(status)
	_, _ = io.Copy(w, &r.body)
}
