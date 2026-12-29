package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/browsercontrol"
)

type researchFixture struct {
	page    browsercontrol.NexResearchPage
	reads   int
	cancels int
}

func (f *researchFixture) NexResearchPreview(context.Context, string) (browsercontrol.NexResearchPage, error) {
	return f.page, nil
}
func (f *researchFixture) NexResearchRead(_ context.Context, _ string, expected browsercontrol.NexResearchPage) (browsercontrol.NexResearchPage, error) {
	f.reads++
	page := f.page
	page.Text = "private fixture"
	return page, nil
}
func (f *researchFixture) NexResearchCancel(context.Context, string) error {
	f.cancels++
	return nil
}

func TestNexResearchConsent(t *testing.T) {
	t.Setenv("NEXUS_REMOTE_ORIGIN", "")
	h, project, calls := nexDispatchFixture(t)
	auth, _, err := NewAuthManager("127.0.0.1", "0")
	if err != nil {
		t.Fatal(err)
	}
	h.auth = auth
	server := &Server{auth: auth}
	svc := newResearchService(server, h)
	id := strings.Repeat("a", 32)
	tab := &researchFixture{page: browsercontrol.NexResearchPage{DocumentID: "one", Title: "test", URL: "https://example.org/"}}
	svc.list = func(string) []browsercontrol.Info {
		return []browsercontrol.Info{{ID: id, ProjectID: project}, {ID: id, ProjectID: project, OwnerRuntimeID: "agent"}, {ID: id, ProjectID: "other"}}
	}
	svc.get = func(string) researchTab { return tab }
	api := &nexCompatibilityAPI{mux: http.NewServeMux(), auth: auth, project: project}
	api.mux.HandleFunc(nexResearchPath, server.authMiddleware(svc.serve))
	owner := api.session(t, "")
	request := func(sess *Session, body string) *http.Request {
		r := nexCompatibilityRequest("POST", "research", body, sess)
		r.RemoteAddr = "127.0.0.1:4321"
		return r
	}
	send := func(sess *Session, op, ticket string, status int) string {
		req := nexResearchRequest{Operation: op, Project: project, Browser: id, Ticket: ticket}
		if op == "list" {
			req.Browser = ""
		}
		body, _ := json.Marshal(req)
		w := api.expect(t, request(sess, string(body)), status)
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("cacheable research")
		}
		if op == "preview" && status == 200 {
			var out struct{ Ticket string }
			if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Ticket == "" || strings.Contains(w.Body.String(), "private fixture") {
				t.Fatal("invalid preview")
			}
			return out.Ticket
		}
		return w.Body.String()
	}
	if strings.Count(send(owner, "list", "", 200), id) != 1 {
		t.Fatal("wrong sessions")
	}
	for _, header := range []string{csrfHeaderName, "X-Forwarded-For"} {
		r := request(owner, "{}")
		r.Header.Set(header, "192.0.2.1")
		api.expect(t, r, 403)
	}
	api.expect(t, request(owner, `{"operation":"list","project_id":"other","query":"secret"}`), 400)
	withQuery := request(owner, `{"operation":"list","project_id":"`+project+`"}`)
	withQuery.URL.RawQuery = "q=secret"
	api.expect(t, withQuery, 400)
	api.expect(t, request(owner, `{"operation":"list","project_id":"other"}`), 404)
	api.expect(t, request(api.session(t, "controller"), "{}"), 403)
	ticket := send(owner, "preview", "", 200)
	send(api.session(t, ""), "read", ticket, 409)
	send(owner, "cancel", ticket, 200)
	if tab.cancels != 1 {
		t.Fatal("cancel did not restore browser network settings")
	}
	send(owner, "read", ticket, 409)
	expired := svc.issue(researchGrant{owner: owner.ID, project: project, browser: id}, time.Now().Add(-2*time.Minute))
	send(owner, "read", expired, 409)
	if tab.reads != 0 {
		t.Fatal("read without consent")
	}
	ticket = send(owner, "preview", "", 200)
	tab.page.DocumentID = "two"
	if strings.Contains(send(owner, "read", ticket, 409), "private fixture") {
		t.Fatal("leaked changed document")
	}
	ticket = send(owner, "preview", "", 200)
	if !strings.Contains(send(owner, "read", ticket, 200), "private fixture") {
		t.Fatal("missing source")
	}
	send(owner, "read", ticket, 409)
	if tab.reads != 2 || calls.Load() != 0 {
		t.Fatal("unexpected dispatch")
	}
}
