package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestSessionCheckDoesNotDowngradeExistingPersistentCookie(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/session", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session.ID})
	recorder := httptest.NewRecorder()
	(&APIHandler{auth: auth}).handleSession(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("session check status=%d body=%s", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Set-Cookie"); got != "" {
		t.Fatalf("session check replaced the existing persistent cookie: %q", got)
	}
}

func TestSessionCheckIssuesPersistentCookieForBearerSession(t *testing.T) {
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/session", nil)
	request.Header.Set("Authorization", "Bearer "+session.ID)
	recorder := httptest.NewRecorder()
	(&APIHandler{auth: auth}).handleSession(recorder, request)
	cookie := recorder.Result().Cookies()
	if len(cookie) != 1 || cookie[0].Name != sessionCookieName {
		t.Fatalf("bearer session cookie=%v", cookie)
	}
	if cookie[0].MaxAge < 1 || !cookie[0].Expires.After(time.Now()) {
		t.Fatalf("session check issued a non-persistent/expired cookie: %#v", cookie[0])
	}
}
