package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthManagerSessionWatcher(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	watch, cleanup, active := auth.WatchSession(session.ID)
	if !active {
		t.Fatal("fresh session was not watchable")
	}
	if !auth.TouchSession(session.ID) {
		t.Fatal("fresh session could not be touched")
	}
	auth.RevokeSession(session.ID)
	select {
	case <-watch:
	case <-time.After(time.Second):
		t.Fatal("revoking session did not notify active watchers")
	}
	cleanup()
	if auth.SessionActive(session.ID) {
		t.Fatal("revoked session remained active")
	}
}

func TestAuthManagerSessionWatcherNotifiedOnExpiry(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	auth.clock = func() time.Time { return now }
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	watch, cleanup, active := auth.WatchSession(session.ID)
	if !active {
		t.Fatal("fresh session was not watchable")
	}
	now = session.ExpiresAt.Add(time.Second)
	if auth.SessionActive(session.ID) {
		t.Fatal("expired session remained active")
	}
	select {
	case <-watch:
	case <-time.After(time.Second):
		t.Fatal("expiring session did not notify active watchers")
	}
	cleanup()
}

func TestAuthManagerSessionRotationKeepsExistingSocketsUntilFinalRevocation(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	first, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	watch, cleanup, active := auth.WatchSession(first.ID)
	if !active {
		t.Fatal("fresh session was not watchable")
	}
	defer cleanup()

	second, err := auth.RotateSession(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("GET", "http://localhost/", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: first.ID})
	if auth.AuthenticateRequest(request) != nil {
		t.Fatal("rotated bearer cookie was accepted for a new HTTP request")
	}
	select {
	case <-watch:
		t.Fatal("rotation interrupted an already-open socket")
	default:
	}
	if auth.SessionActive(first.ID) != true || !auth.TouchSession(first.ID) {
		t.Fatal("socket bound before rotation no longer touches its replacement session")
	}
	if auth.SessionActive(second.ID) != true {
		t.Fatal("replacement session is inactive")
	}

	third, err := auth.RotateSession(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.TouchSession(first.ID) {
		t.Fatal("original socket alias was not advanced through the second rotation")
	}
	auth.RevokeSession(third.ID)
	select {
	case <-watch:
	case <-time.After(time.Second):
		t.Fatal("explicit revocation did not close sockets from earlier rotations")
	}
	if auth.SessionActive(first.ID) || auth.SessionActive(second.ID) || auth.SessionActive(third.ID) {
		t.Fatal("revoked session or one of its socket aliases remained active")
	}
}

func TestAuthManagerSameWebSocketSessionFollowsRotatedAliasUntilAdmissionWatcherCloses(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "13000")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	other, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	_, stopSocketWatch, active := auth.WatchSession(owner.ID)
	if !active {
		t.Fatal("owner session was not watchable")
	}
	defer stopSocketWatch()
	_, stopAdmissionWatch, active := auth.WatchSession(owner.ID)
	if !active {
		t.Fatal("admission session was not watchable")
	}
	defer stopAdmissionWatch()

	rotated, err := auth.RotateSession(owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.SameWebSocketSession(owner.ID, rotated.ID) {
		t.Fatal("rotated session was not recognized as the existing owner's WebSocket session")
	}
	if auth.SameWebSocketSession(owner.ID, other.ID) {
		t.Fatal("another authenticated device was recognized as the owner session")
	}

	stopSocketWatch()
	if !auth.SameWebSocketSession(owner.ID, rotated.ID) {
		t.Fatal("admission watcher did not keep the rotated owner alias alive")
	}
	stopAdmissionWatch()
	if auth.SameWebSocketSession(owner.ID, rotated.ID) {
		t.Fatal("rotated alias remained usable after all existing sockets closed")
	}
}
