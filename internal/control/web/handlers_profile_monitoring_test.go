package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
)

func profileMonitoringMux(auth *AuthManager) *http.ServeMux {
	server := &Server{auth: auth}
	mux := http.NewServeMux()
	handler := &NexusHandler{auth: auth}
	mux.HandleFunc(profileMonitoringPath, server.authMiddleware(handler.handleProfileMonitoring))
	return mux
}

func profileMonitoringRequest(mux *http.ServeMux, session *Session, method, body, csrf string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, profileMonitoringPath, strings.NewReader(body))
	if session != nil {
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session.ID})
	}
	if csrf != "" {
		req.Header.Set(csrfHeaderName, csrf)
	}
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestMonitoringControllerOnlyPersistsRevisionAndHistory(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("NEXUS_DATA_DIR", dataDir)
	profileRoot := filepath.Join(dataDir, "profiles", "codex", "work")
	if err := os.MkdirAll(profileRoot, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(profileRoot, "profile.json"), []byte(`{"provider":"codex","name":"work"}`), 0600); err != nil {
		t.Fatal(err)
	}

	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	controller, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := profileMonitoringMux(auth)
	body := `{"provider":"codex","profile":"work","enabled":true,"expected_revision":0}`

	if response := profileMonitoringRequest(mux, nil, http.MethodPut, body, ""); response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous mutation status = %d, want 401", response.Code)
	}
	if response := profileMonitoringRequest(mux, controller, http.MethodPut, body, ""); response.Code != http.StatusForbidden {
		t.Fatalf("mutation without CSRF status = %d, want 403", response.Code)
	}
	if active, err := profilepolicy.MonitoringOnly("codex", "work"); err != nil || active {
		t.Fatalf("CSRF rejection changed policy: active=%v err=%v", active, err)
	}

	response := profileMonitoringRequest(mux, controller, http.MethodPut, body, controller.CSRFToken)
	if response.Code != http.StatusOK {
		t.Fatalf("controller mutation status = %d body=%s", response.Code, response.Body.String())
	}
	var state profilepolicy.MonitoringPolicy
	if err := json.NewDecoder(response.Body).Decode(&state); err != nil {
		t.Fatal(err)
	}
	if !state.Enabled || state.Revision != 1 || len(state.History) != 1 || state.History[0].Actor != "local-controller" {
		t.Fatalf("persisted policy = %+v", state)
	}
	if state.History[0].ChangedAt.IsZero() || time.Since(state.History[0].ChangedAt) > time.Minute {
		t.Fatalf("change timestamp is not current: %+v", state.History[0])
	}

	stale := profileMonitoringRequest(mux, controller, http.MethodPut, body, controller.CSRFToken)
	if stale.Code != http.StatusConflict {
		t.Fatalf("stale revision status = %d, want 409 body=%s", stale.Code, stale.Body.String())
	}
	var conflict struct {
		Current profilepolicy.MonitoringPolicy `json:"current"`
	}
	if err := json.NewDecoder(stale.Body).Decode(&conflict); err != nil {
		t.Fatal(err)
	}
	if !conflict.Current.Enabled || conflict.Current.Revision != 1 {
		t.Fatalf("stale response did not return current state: %+v", conflict.Current)
	}

	get := httptest.NewRequest(http.MethodGet, profileMonitoringPath+"?provider=codex&profile=work", nil)
	get.AddCookie(&http.Cookie{Name: sessionCookieName, Value: controller.ID})
	getResponse := httptest.NewRecorder()
	mux.ServeHTTP(getResponse, get)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("policy history read status = %d body=%s", getResponse.Code, getResponse.Body.String())
	}
	if err := json.NewDecoder(getResponse.Body).Decode(&state); err != nil {
		t.Fatal(err)
	}
	if len(state.History) != 1 || state.History[0].Revision != 1 {
		t.Fatalf("read did not preserve policy history: %+v", state)
	}
}

func TestMonitoringControllerOnlyRejectsManagerViewerAndUnknownMethods(t *testing.T) {
	for _, role := range []string{RoleManager, RoleViewer} {
		t.Run(role, func(t *testing.T) {
			auth, _, err := NewAuthManager("127.0.0.1", "0")
			if err != nil {
				t.Fatal(err)
			}
			auth.SetTunnelActive(true)
			_, code, err := auth.IssueTunnelInvitationWithRole("example.trycloudflare.com", role)
			if err != nil {
				t.Fatal(err)
			}
			session, ok := auth.ExchangeAccessCode(code, "example.trycloudflare.com")
			if !ok || session == nil {
				t.Fatal("role invitation was not redeemed")
			}
			mux := profileMonitoringMux(auth)
			for _, method := range []string{http.MethodGet, http.MethodPut} {
				response := profileMonitoringRequest(mux, session, method, `{"provider":"codex","profile":"work","enabled":true,"expected_revision":0}`, session.CSRFToken)
				if response.Code != http.StatusForbidden {
					t.Fatalf("%s status = %d, want 403 body=%s", method, response.Code, response.Body.String())
				}
			}
		})
	}

	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	session, err := auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	mux := profileMonitoringMux(auth)
	methodResponse := profileMonitoringRequest(mux, session, http.MethodPost, `{}`, session.CSRFToken)
	if methodResponse.Code != http.StatusMethodNotAllowed {
		t.Fatalf("unsupported method status = %d, want 405", methodResponse.Code)
	}
}
