package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/nexus"
)

// Run the production route registrations and middleware in memory. The only
// model available to the fixture is the local httptest stub in nexDispatchFixture.
type nexCompatibilityAPI struct {
	mux     *http.ServeMux
	auth    *AuthManager
	handler *NexusHandler
	project string
	calls   *atomic.Int32
}

func newNexCompatibilityAPI(t *testing.T) *nexCompatibilityAPI {
	t.Helper()
	t.Setenv("NEXUS_REMOTE_ORIGIN", "")
	h, project, calls := nexDispatchFixture(t)
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	h.auth = auth
	mux := http.NewServeMux()
	registerSystemRoutes(mux, routeDependencies{server: &Server{auth: auth}, nexusHandler: h})
	return &nexCompatibilityAPI{mux: mux, auth: auth, handler: h, project: project, calls: calls}
}

func (api *nexCompatibilityAPI) session(t *testing.T, remoteRole string) *Session {
	t.Helper()
	session, err := api.auth.CreateSession()
	if err != nil {
		t.Fatal(err)
	}
	if remoteRole != "" {
		session.Remote = true
		session.Role = remoteRole
	}
	return session
}

func nexCompatibilityRequest(method, endpoint, payload string, session *Session) *http.Request {
	req := httptest.NewRequest(method, "http://127.0.0.1/api/v1/nex/"+endpoint, strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if session != nil {
		req.Header.Set("Authorization", "Bearer "+session.ID)
		if method != http.MethodGet {
			req.Header.Set(csrfHeaderName, session.CSRFToken)
		}
	}
	return req
}

func (api *nexCompatibilityAPI) expect(t *testing.T, req *http.Request, status int) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	api.mux.ServeHTTP(w, req)
	if w.Code != status || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("%s %s: expected one JSON response with status %d, got %d (%s)", req.Method, req.URL.Path, status, w.Code, w.Header().Get("Content-Type"))
	}
	return w
}

func TestNexCompatibilityOriginalAssistantJSON(t *testing.T) {
	api := newNexCompatibilityAPI(t)
	session := api.session(t, "")
	req := nexCompatibilityRequest(http.MethodGet, "assistant?project_id="+api.project, "", nil)
	req.Header.Set("X-Nexus-Session", session.ID)
	w := api.expect(t, req, http.StatusOK)
	// Use the original wire fields, independent of the current Go response types.
	var view struct {
		Schema      string            `json:"schema"`
		Project     string            `json:"project_id"`
		Generated   string            `json:"generated_at"`
		Suggestions []json.RawMessage `json:"suggestions"`
		Agents      *int              `json:"agent_count"`
		Runs        *int              `json:"run_count"`
		Pending     *int              `json:"needs_user"`
		Alerts      *int              `json:"alerts"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &view); err != nil ||
		view.Schema != "nexus.nex.assistant.v1" || view.Project != api.project || view.Generated == "" ||
		view.Suggestions == nil || view.Agents == nil || view.Runs == nil || view.Pending == nil || view.Alerts == nil {
		t.Fatalf("original v1 overview unavailable: %+v (%v)", view, err)
	}
	for _, tc := range []struct{ message, accept, source string }{
		{"status", "", "nexus_snapshot"},
		{"status", "application/x-ndjson, application/json", "nexus_snapshot"},
		{"Explain this concept", "application/json", "configured_model"},
	} {
		// No persist, request_id, conversation_id, or streaming opt-in for
		// older clients. A local answer also stays JSON for newer clients.
		body := fmt.Sprintf(`{"project_id":%q,"message":%q,"history":[{"role":"user","content":"old draft"}],"include_project_context":false}`, api.project, tc.message)
		chat := nexCompatibilityRequest(http.MethodPost, "assistant", body, session)
		chat.Header.Del("Authorization")
		chat.AddCookie(&http.Cookie{Name: sessionCookieName, Value: session.ID})
		if tc.accept != "" {
			chat.Header.Set("Accept", tc.accept)
		}
		result := api.expect(t, chat, http.StatusOK)
		var reply struct {
			Answer   string `json:"answer"`
			Source   string `json:"source"`
			Sequence *int64 `json:"user_sequence"`
		}
		if err := json.Unmarshal(result.Body.Bytes(), &reply); err != nil || reply.Answer == "" || reply.Source != tc.source || reply.Sequence != nil {
			t.Fatalf("unexpected original response: %+v (%v)", reply, err)
		}
	}
	history := api.expect(t, nexCompatibilityRequest(http.MethodGet, "conversation?project_id="+api.project, "", session), http.StatusOK)
	var saved struct {
		Persisted bool              `json:"persisted"`
		Turns     []json.RawMessage `json:"turns"`
	}
	if err := json.Unmarshal(history.Body.Bytes(), &saved); err != nil || !saved.Persisted || saved.Turns == nil || len(saved.Turns) != 0 || api.calls.Load() != 1 {
		t.Fatalf("implicit persistence or unexpected dispatch: turns=%v calls=%d err=%v", saved.Turns, api.calls.Load(), err)
	}
}

func TestNexCompatibilitySavedReplyAcrossSessionRotation(t *testing.T) {
	api := newNexCompatibilityAPI(t)
	previous := api.session(t, "")
	const message = "Explain this concept"
	body := fmt.Sprintf(`{"project_id":%q,"message":%q,"persist":true,"request_id":"early-client-1"}`, api.project, message)
	submit := func(session *Session) *http.Request {
		return nexCompatibilityRequest(http.MethodPost, "assistant", body, session)
	}
	var original, replay struct {
		Source   string `json:"source"`
		Answer   string `json:"answer"`
		Sequence int64  `json:"user_sequence"`
	}
	w := api.expect(t, submit(previous), http.StatusOK)
	if err := json.Unmarshal(w.Body.Bytes(), &original); err != nil || original.Source != "configured_model" || original.Answer != "fixture response" || original.Sequence <= 0 {
		t.Fatalf("first answer: %+v, %v", original, err)
	}
	next, err := api.auth.RotateSession(previous.ID)
	if err != nil {
		t.Fatal(err)
	}
	api.expect(t, submit(previous), http.StatusUnauthorized)
	stale := submit(next)
	stale.Header.Set(csrfHeaderName, previous.CSRFToken)
	api.expect(t, stale, http.StatusForbidden)

	retry := submit(next)
	retry.Header.Set("Accept", "application/x-ndjson, application/json")
	w = api.expect(t, retry, http.StatusOK)
	if err := json.Unmarshal(w.Body.Bytes(), &replay); err != nil || replay.Source != "stored" || replay.Answer != original.Answer || replay.Sequence != original.Sequence {
		t.Fatalf("retry did not recover the same exchange: %+v, %v", replay, err)
	}
	conflict := strings.Replace(body, message, "a different request", 1)
	api.expect(t, nexCompatibilityRequest(http.MethodPost, "assistant", conflict, next), http.StatusConflict)
	endpoint := "conversation?project_id=" + api.project
	w = api.expect(t, nexCompatibilityRequest(http.MethodGet, endpoint, "", next), http.StatusOK)
	var saved struct {
		Persisted bool `json:"persisted"`
		Turns     []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"turns"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &saved); err != nil ||
		!saved.Persisted || len(saved.Turns) != 2 ||
		saved.Turns[0].Role != "user" || saved.Turns[0].Content != message ||
		saved.Turns[1].Role != "assistant" || saved.Turns[1].Content != original.Answer ||
		api.calls.Load() != 1 || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("inconsistent saved exchange: %+v calls=%d, %v", saved, api.calls.Load(), err)
	}
	w = api.expect(t, nexCompatibilityRequest(http.MethodDelete, endpoint, "", next), http.StatusOK)
	var deleted struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &deleted); err != nil || deleted.Status != "deleted" {
		t.Fatal("legacy delete response changed", err)
	}
}

func TestNexCompatibilityRouteProtection(t *testing.T) {
	api := newNexCompatibilityAPI(t)
	owner := api.session(t, "")
	viewer := api.session(t, RoleViewer)
	manager := api.session(t, RoleManager)
	for _, endpoint := range []string{
		"assistant", "conversation", "conversation?export=true", "conversation?preview=true",
		"conversation?request_id=early-client-1", "events", "hub-status", "models/watch",
		"memory", "actions", "proactivity", "threads/conversation?conversation_id=sample",
		"threads/conversation?conversation_id=sample&export=true", "threads/assistant",
	} {
		t.Run("read/"+endpoint, func(t *testing.T) {
			req := nexCompatibilityRequest(http.MethodGet, endpoint, "", nil)
			// HTTP clients must never use a session ID in a URL.
			query := req.URL.Query()
			query.Set("session", owner.ID)
			req.URL.RawQuery = query.Encode()
			api.expect(t, req, http.StatusUnauthorized)
			api.expect(t, nexCompatibilityRequest(http.MethodGet, endpoint, "", manager), http.StatusForbidden)
		})
	}
	for _, route := range []struct{ method, path string }{
		{http.MethodPost, "assistant"},
		{http.MethodPost, "writing"},
		{http.MethodPost, "threads/assistant"},
		{http.MethodPost, "threads/conversation?conversation_id=sample"},
		{http.MethodPost, "threads/conversation?conversation_id=sample&recovery=true"},
		{http.MethodDelete, "threads/conversation?conversation_id=sample"},
		{http.MethodPost, "intelligence/auto-configure"},
		{http.MethodPost, "conversation"},
		{http.MethodPost, "conversation?recovery=true"},
		{http.MethodPost, "conversation?import=true"},
		{http.MethodPost, "hub-status"},
		{http.MethodPost, "memory"},
		{http.MethodPost, "actions/propose"},
		{http.MethodPost, "actions/confirm"},
		{http.MethodPost, "proactivity"},
		{http.MethodDelete, "conversation"},
		{http.MethodDelete, "memory"},
	} {
		t.Run(route.method+"/"+route.path, func(t *testing.T) {
			send := func(session *Session) *http.Request {
				return nexCompatibilityRequest(route.method, route.path, `{"message":"Explain this concept"}`, session)
			}
			api.expect(t, send(nil), http.StatusUnauthorized)
			api.expect(t, send(viewer), http.StatusForbidden)
			api.expect(t, send(manager), http.StatusForbidden)
			noCSRF := send(owner)
			noCSRF.Header.Del(csrfHeaderName)
			api.expect(t, noCSRF, http.StatusForbidden)
			crossOrigin := send(owner)
			crossOrigin.Header.Set("Origin", "https://unrelated.invalid")
			api.expect(t, crossOrigin, http.StatusForbidden)
		})
	}
	if api.calls.Load() != 0 {
		t.Fatalf("rejected requests dispatched %d model calls", api.calls.Load())
	}
}

func TestNexPersonalMemoryRouteRequiresController(t *testing.T) {
	api := newNexCompatibilityAPI(t)
	owner := api.session(t, "")
	controller := api.session(t, RoleController)
	viewer := api.session(t, RoleViewer)
	manager := api.session(t, RoleManager)
	api.handler.nexMemory = nexus.NewNexPersonalMemoryStore(filepath.Join(t.TempDir(), "memory.json"))
	entry, err := api.handler.nexMemory.Upsert("language", "private-value", "test", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name    string
		session *Session
		status  int
	}{
		{name: "owner can read personal memory", session: owner, status: http.StatusOK},
		{name: "remote controller can read personal memory", session: controller, status: http.StatusOK},
		{name: "viewer cannot read personal memory", session: viewer, status: http.StatusForbidden},
		{name: "manager cannot read personal memory", session: manager, status: http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := api.expect(t, nexCompatibilityRequest(http.MethodGet, "memory", "", tc.session), tc.status)
			if tc.status == http.StatusForbidden && strings.Contains(w.Body.String(), entry.Value) {
				t.Fatal("denied viewer response exposed personal memory")
			}
			if tc.status == http.StatusOK && !strings.Contains(w.Body.String(), entry.Value) {
				t.Fatal("controller response did not include personal memory")
			}
		})
	}
}

func TestNexConversationRoutesRequireController(t *testing.T) {
	api := newNexCompatibilityAPI(t)
	owner := api.session(t, "")
	controller := api.session(t, RoleController)
	viewer := api.session(t, RoleViewer)
	manager := api.session(t, RoleManager)

	base := "conversation?project_id=" + api.project
	created := api.expect(t, nexCompatibilityRequest(http.MethodPost, base, `{"operation":"create","title":"private-thread-marker"}`, owner), http.StatusOK)
	var result struct {
		ID string `json:"conversation_id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &result); err != nil || result.ID == "" {
		t.Fatalf("create private thread: id=%q err=%v", result.ID, err)
	}
	defaultReply := fmt.Sprintf(`{"project_id":%q,"message":"private-default-marker","persist":true,"request_id":"owner-default-request"}`, api.project)
	api.expect(t, nexCompatibilityRequest(http.MethodPost, "assistant", defaultReply, owner), http.StatusOK)
	namedReply := fmt.Sprintf(`{"project_id":%q,"conversation_id":%q,"message":"private-named-marker","persist":true,"request_id":"owner-named-request"}`, api.project, result.ID)
	api.expect(t, nexCompatibilityRequest(http.MethodPost, "threads/assistant", namedReply, owner), http.StatusOK)

	named := "threads/conversation?project_id=" + api.project + "&conversation_id=" + result.ID
	for _, tc := range []struct {
		name   string
		path   string
		marker string
	}{
		{name: "default history", path: base, marker: "private-default-marker"},
		{name: "conversation list", path: base + "&list=true", marker: "private-thread-marker"},
		{name: "default export", path: base + "&export=true", marker: "private-default-marker"},
		{name: "named history", path: named, marker: "private-named-marker"},
		{name: "named export", path: named + "&export=true", marker: "private-named-marker"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ownerResponse := api.expect(t, nexCompatibilityRequest(http.MethodGet, tc.path, "", controller), http.StatusOK)
			if !strings.Contains(ownerResponse.Body.String(), tc.marker) {
				t.Fatalf("controller response missing private marker %q", tc.marker)
			}
			for role, session := range map[string]*Session{"viewer": viewer, "manager": manager} {
				denied := api.expect(t, nexCompatibilityRequest(http.MethodGet, tc.path, "", session), http.StatusForbidden)
				if strings.Contains(denied.Body.String(), tc.marker) {
					t.Fatalf("%s response exposed private conversation marker", role)
				}
			}
		})
	}
}

func TestNexCompatibilityNamedRoutes(t *testing.T) {
	api := newNexCompatibilityAPI(t)
	owner := api.session(t, "")
	request := func(method, endpoint, payload string, status int) *httptest.ResponseRecorder {
		t.Helper()
		return api.expect(t, nexCompatibilityRequest(method, endpoint, payload, owner), status)
	}
	base := "conversation?project_id=" + api.project
	w := request(http.MethodPost, base, `{"operation":"create","title":"named"}`, http.StatusOK)
	var created struct {
		ID string `json:"conversation_id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatal("missing new thread", err)
	}
	original := base + "&conversation_id=" + created.ID
	named := "threads/" + original
	defaultBody := fmt.Sprintf(`{"project_id":%q,"message":"status","persist":true,"request_id":"original-request"}`, api.project)
	namedBody := fmt.Sprintf(`{"project_id":%q,"conversation_id":%q,"message":"status","persist":true,"request_id":"separate-request"}`, api.project, created.ID)
	request(http.MethodPost, "assistant", defaultBody, http.StatusOK)
	request(http.MethodPost, "threads/assistant", namedBody, http.StatusOK)
	// An incomplete or ambiguous named request must not degrade to the original
	// conversation, including when a write could otherwise call the provider.
	request(http.MethodGet, "threads/assistant", "", http.StatusMethodNotAllowed)
	request(http.MethodPost, "threads/assistant", strings.Replace(defaultBody, "status", "Explain this concept", 1), http.StatusBadRequest)
	request(http.MethodPost, "threads/assistant", `{"conversation_id":"test","message":"Explain this concept"}`, http.StatusBadRequest)
	request(http.MethodPost, "threads/assistant", `{"persist":true,"conversation_id":"test","cost_preview":true}`, http.StatusBadRequest)
	for _, suffix := range []string{"", "&conversation_id=", "&conversation_id=+", "&conversation_id=&conversation_id=" + created.ID, "&conversation_id=" + created.ID + "&conversation_id="} {
		request(http.MethodDelete, "threads/"+base+suffix, "", http.StatusBadRequest)
	}
	request(http.MethodGet, "threads/"+base, "", http.StatusBadRequest)
	request(http.MethodPost, named, `{"operation":"create","title":"wrong scope"}`, http.StatusBadRequest)
	request(http.MethodGet, named+"&list=true", "", http.StatusBadRequest)
	request(http.MethodDelete, "threads/conversation?conversation_id="+created.ID, "", http.StatusNotFound)
	request(http.MethodPost, named, `{"operation":"rename","title":"saved"}`, http.StatusOK)
	check := func(endpoint, id, status string) {
		t.Helper()
		w := request(http.MethodGet, endpoint+"&request_id="+id, "", http.StatusOK)
		var reply struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || reply.Status != status {
			t.Fatalf("%s: expected %s for %s, got %s (%v)", endpoint, status, id, reply.Status, err)
		}
	}
	check(named, "separate-request", "completed")
	check(named, "original-request", "unknown")
	check(original, "separate-request", "completed") // Earlier thread-aware clients still work.
	check(base, "separate-request", "unknown")
	request(http.MethodDelete, named, "", http.StatusOK)
	check(named, "separate-request", "unknown")
	check(base, "original-request", "completed")
	if api.calls.Load() != 0 {
		t.Fatal("unexpected provider dispatch")
	}
}

func TestNexCompatibilityWritingSession(t *testing.T) {
	api := newNexCompatibilityAPI(t)
	owner := api.session(t, "")
	controller := api.session(t, RoleController)
	preview := fmt.Sprintf(`{"project_id":%q,"cost_preview":true}`, api.project)
	post := func(session *Session, body string) *http.Request {
		return nexCompatibilityRequest(http.MethodPost, "writing", body, session)
	}
	approval := func(session *Session) string {
		t.Helper()
		w := api.expect(t, post(session, preview), http.StatusOK)
		var result struct {
			Binding string `json:"writing_binding"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || len(result.Binding) != 64 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("missing private writing preview", err)
		}
		return result.Binding
	}
	draft := func(binding string) string {
		return fmt.Sprintf(`{"project_id":%q,"message":"[NEX-WRITING]\nRevise this draft","writing_provider":"openai-compatible","writing_model":"fixture","writing_binding":%q}`, api.project, binding)
	}

	binding := approval(owner)
	renew := fmt.Sprintf(`{"project_id":%q,"cost_preview":true,"writing_binding":%q}`, api.project, binding)
	message := draft(binding)
	for _, payload := range []string{preview, renew, message} {
		api.expect(t, post(nil, payload), http.StatusUnauthorized)
		for _, role := range []string{RoleViewer, RoleManager} {
			api.expect(t, post(api.session(t, role), payload), http.StatusForbidden)
		}
		missing := post(owner, payload)
		missing.Header.Del(csrfHeaderName)
		api.expect(t, missing, http.StatusForbidden)
		wrong := post(owner, payload)
		wrong.Header.Set(csrfHeaderName, controller.CSRFToken)
		api.expect(t, wrong, http.StatusForbidden)
	}
	// An authorized controller can request its own preview, but cannot
	// revalidate or consume the local owner's approval.
	api.expect(t, post(controller, renew), http.StatusConflict)
	api.expect(t, post(controller, message), http.StatusConflict)
	api.expect(t, post(owner, renew), http.StatusOK)
	next, err := api.auth.RotateSession(owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	api.expect(t, post(owner, message), http.StatusUnauthorized)
	api.expect(t, post(next, renew), http.StatusConflict)
	api.expect(t, post(next, message), http.StatusConflict)
	if api.calls.Load() != 0 {
		t.Fatal("preview or rejected requests reached the model")
	}
	for _, session := range []*Session{controller, next} {
		body := draft(approval(session))
		w := api.expect(t, post(session, body), http.StatusOK)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("writing response must not be cached")
		}
		api.expect(t, post(session, body), http.StatusConflict)
	}
	if api.calls.Load() != 2 {
		t.Fatalf("expected one dispatch per fresh authorization, got %d", api.calls.Load())
	}
}
