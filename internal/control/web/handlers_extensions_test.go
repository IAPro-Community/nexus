package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestExtensionsLocalControllerAndReview(t *testing.T) {
	t.Setenv("NEXUS_DATA_DIR", t.TempDir())
	t.Setenv("NEXUS_REAL_HOME", t.TempDir())
	t.Setenv("NEXUS_CONFIG_DIR", t.TempDir())
	t.Setenv("NEXUS_REMOTE_ORIGIN", "")
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	srv := &Server{auth: auth}
	sess, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	request := func(method, body string, authenticated, csrf, remote bool) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1/api/v1/extensions", strings.NewReader(body))
		r.RemoteAddr = "127.0.0.1:9901"
		if remote {
			r.Header.Set("X-Forwarded-For", "192.0.2.1")
		}
		if authenticated {
			r.AddCookie(&http.Cookie{Name: sessionCookieName, Value: sess.ID})
		}
		if csrf {
			r.Header.Set(csrfHeaderName, sess.CSRFToken)
		}
		w := httptest.NewRecorder()
		srv.authMiddleware(srv.handleExtensions)(w, r)
		return w
	}
	if w := request("GET", "", false, false, false); w.Code != 401 {
		t.Fatal(w.Code)
	}
	if w := request("GET", "", true, false, true); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := request("POST", "{}", true, false, false); w.Code != 403 {
		t.Fatal(w.Code)
	}
	if w := request("POST", `{"operation":"sync","path":"/"}`, true, true, false); w.Code != 400 {
		t.Fatal(w.Code)
	}
	w := request("POST", `{"operation":"sync"}`, true, true, false)
	var v struct {
		Token    string
		Revision int
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Token == "" || v.Revision != 0 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := request("POST", `{"operation":"sync","token":"stale"}`, true, true, false); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w := request("POST", `{"operation":"sync","token":"`+v.Token+`"}`, true, true, false); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
