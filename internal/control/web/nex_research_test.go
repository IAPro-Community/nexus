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
	source  string
}

func (f *researchFixture) NexResearchSourceURL(context.Context, string) (string, error) {
	if f.source != "" {
		return f.source, nil
	}
	return f.page.URL, nil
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
	researchID := strings.Repeat("b", 32)
	sourceTab := &researchFixture{page: browsercontrol.NexResearchPage{Title: "Original page", URL: "https://example.org/"}}
	reviewTab := &researchFixture{page: browsercontrol.NexResearchPage{DocumentID: "one", Title: "test", URL: "https://example.org/"}}
	closedResearch := make([]string, 0)
	createdURL := ""
	createCalls := 0
	svc.list = func(string) []browsercontrol.Info {
		return []browsercontrol.Info{{ID: id, ProjectID: project}, {ID: id, ProjectID: project, OwnerRuntimeID: "agent"}, {ID: id, ProjectID: "other"}}
	}
	svc.get = func(browserID string) researchTab {
		if browserID == id {
			return sourceTab
		}
		if browserID == researchID {
			return reviewTab
		}
		return nil
	}
	svc.create = func(_ context.Context, _, pageURL string) (string, error) {
		createCalls++
		createdURL = pageURL
		return researchID, nil
	}
	svc.close = func(browserID string) bool {
		closedResearch = append(closedResearch, browserID)
		return browserID == researchID
	}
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
	if createdURL != "" || createCalls != 0 || sourceTab.reads != 0 {
		t.Fatal("preflight created or navigated an isolated session before consent")
	}
	send(api.session(t, ""), "read", ticket, 409)
	send(owner, "cancel", ticket, 200)
	if reviewTab.cancels != 0 || sourceTab.cancels != 0 || createCalls != 0 || len(closedResearch) != 0 {
		t.Fatal("cancel started an isolated browser session")
	}
	send(owner, "read", ticket, 409)
	expired := svc.issue(researchGrant{owner: owner.ID, project: project, browser: id}, time.Now().Add(-2*time.Minute))
	send(owner, "read", expired, 409)
	if reviewTab.reads != 0 {
		t.Fatal("read without consent")
	}
	ticket = send(owner, "preview", "", 200)
	sourceTab.page.URL = "https://changed.example.org/"
	if strings.Contains(send(owner, "read", ticket, 409), "private fixture") {
		t.Fatal("read accepted a changed source URL")
	}
	if createCalls != 0 {
		t.Fatal("read created an isolated session after the source URL changed")
	}
	sourceTab.page.URL = "https://example.org/"
	ticket = send(owner, "preview", "", 200)
	if !strings.Contains(send(owner, "read", ticket, 200), "private fixture") {
		t.Fatal("missing source")
	}
	if createCalls != 1 || createdURL != sourceTab.page.URL || sourceTab.reads != 0 || reviewTab.reads != 1 || len(closedResearch) != 1 {
		t.Fatal("explicit read did not create, use, and close one isolated browser session")
	}
	send(owner, "read", ticket, 409)
	if reviewTab.reads != 1 || sourceTab.reads != 0 || calls.Load() != 0 {
		t.Fatal("unexpected dispatch")
	}
}

func TestNexResearchGrantExpiryDoesNotStartBrowser(t *testing.T) {
	closed := make([]string, 0)
	expires := time.Now().Add(-time.Second)
	svc := &researchService{
		grants: map[string]researchGrant{
			"ticket": {expires: expires},
		},
		close: func(id string) bool {
			closed = append(closed, id)
			return true
		},
	}
	svc.expire("ticket", expires)
	if len(closed) != 0 || len(svc.grants) != 0 {
		t.Fatalf("expired preflight unexpectedly created/closed a browser: closed=%v grants=%v", closed, svc.grants)
	}
}
