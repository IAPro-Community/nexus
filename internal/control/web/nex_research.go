package web

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/browsercontrol"
)

const nexResearchPath = "/api/v1/nex/research"

type nexResearchRequest struct {
	Operation string `json:"operation"`
	Project   string `json:"project_id"`
	Browser   string `json:"browser_id"`
	Ticket    string `json:"ticket"`
}

type researchTab interface {
	NexResearchSourceURL(context.Context, string) (string, error)
	NexResearchPreview(context.Context, string) (browsercontrol.NexResearchPage, error)
	NexResearchRead(context.Context, string, browsercontrol.NexResearchPage) (browsercontrol.NexResearchPage, error)
	NexResearchCancel(context.Context, string) error
}

type researchGrant struct {
	owner, project, browser string
	page                    browsercontrol.NexResearchPage
	expires                 time.Time
}

// A preview is a short-lived, single-use reference to an existing document.
// No text, file contents, search terms or browser credentials are stored.
type researchService struct {
	auth    *AuthManager
	handler *NexusHandler
	list    func(string) []browsercontrol.Info
	get     func(string) researchTab
	create  func(context.Context, string, string) (string, error)
	close   func(string) bool
	mu      sync.Mutex
	grants  map[string]researchGrant
}

func newResearchService(s *Server, h *NexusHandler) *researchService {
	service := &researchService{auth: s.auth, handler: h, grants: make(map[string]researchGrant)}
	if s.browsers != nil {
		service.list = s.browsers.List
		service.create = func(ctx context.Context, project, pageURL string) (string, error) {
			info, err := s.browsers.CreateNexResearchSession(ctx, project, pageURL)
			return info.ID, err
		}
		service.close = s.browsers.Close
		service.get = func(id string) researchTab {
			session, ok := s.browsers.Get(id)
			if !ok {
				return nil
			}
			return session
		}
	}
	return service
}

func (s *researchService) issue(grant researchGrant, now time.Time) string {
	s.mu.Lock()
	for id, entry := range s.grants {
		if !now.Before(entry.expires) {
			delete(s.grants, id)
		}
	}
	if len(s.grants) >= 128 {
		s.mu.Unlock()
		return ""
	}
	grant.expires = now.Add(90 * time.Second)
	id := rand.Text()
	s.grants[id] = grant
	s.mu.Unlock()
	time.AfterFunc(time.Until(grant.expires), func() {
		s.expire(id, grant.expires)
	})
	return id
}

func (s *researchService) take(req nexResearchRequest, owner string, now time.Time) (researchGrant, bool) {
	s.mu.Lock()
	grant, ok := s.grants[req.Ticket]
	if !ok || grant.owner != owner || grant.project != req.Project || grant.browser != req.Browser {
		s.mu.Unlock()
		return researchGrant{}, false
	}
	delete(s.grants, req.Ticket)
	valid := now.Before(grant.expires)
	s.mu.Unlock()
	return grant, valid
}

func (s *researchService) expire(ticket string, expires time.Time) {
	s.mu.Lock()
	grant, ok := s.grants[ticket]
	if !ok || !grant.expires.Equal(expires) || time.Now().Before(grant.expires) {
		s.mu.Unlock()
		return
	}
	delete(s.grants, ticket)
	s.mu.Unlock()
}

func (s *researchService) closeResearchSessions(ids []string) {
	if s.close == nil {
		return
	}
	for _, id := range ids {
		if id != "" {
			s.close(id)
		}
	}
}

func (s *researchService) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost {
		writeError(w, 405, "POST required")
		return
	}
	sess := s.auth.AuthenticateRequest(r)
	if sess == nil || sess.Remote || !s.auth.directLocalRequest(r) || sess.CSRFToken == "" || r.Header.Get(csrfHeaderName) != sess.CSRFToken {
		writeError(w, 403, "local controller required")
		return
	}
	var req nexResearchRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
	decoder.DisallowUnknownFields()
	if r.URL.RawQuery != "" || decoder.Decode(&req) != nil || decoder.Decode(&struct{}{}) != io.EOF || len(req.Project) == 0 || len(req.Project) > 128 || len(req.Ticket) > 128 {
		writeError(w, 400, "invalid request")
		return
	}
	if _, err := s.handler.nexAssistantQueryStore(r.Context(), req.Project); err != nil {
		writeError(w, 404, "project unavailable")
		return
	}
	if s.list == nil || s.get == nil {
		writeError(w, 503, "browser unavailable")
		return
	}
	if req.Operation == "list" && req.Browser == "" && req.Ticket == "" {
		ids := []string{}
		for _, info := range s.list(req.Project) {
			if info.ProjectID == req.Project && info.OwnerRuntimeID == "" && len(info.ID) == 32 {
				ids = append(ids, info.ID)
			}
		}
		writeJSON(w, 200, map[string]any{"sessions": ids})
		return
	}
	if len(req.Browser) != 32 {
		writeError(w, 400, "invalid browser")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if req.Operation == "preview" && req.Ticket == "" {
		source := s.get(req.Browser)
		if source == nil || s.create == nil {
			writeError(w, 409, "page unavailable")
			return
		}
		pageURL, err := source.NexResearchSourceURL(ctx, req.Project)
		if err != nil || pageURL == "" {
			writeError(w, 409, "page unavailable")
			return
		}
		page := browsercontrol.NexResearchPage{URL: pageURL}
		ticket := s.issue(researchGrant{owner: sess.ID, project: req.Project, browser: req.Browser, page: page}, time.Now())
		if ticket == "" {
			writeError(w, 429, "too many previews")
			return
		}
		writeJSON(w, 200, map[string]string{"ticket": ticket, "url": page.URL})
		return
	}
	if (req.Operation != "read" && req.Operation != "cancel") || req.Ticket == "" {
		writeError(w, 400, "invalid operation")
		return
	}
	grant, ok := s.take(req, sess.ID, time.Now())
	if !ok {
		writeError(w, 409, "preview expired")
		return
	}
	if req.Operation == "cancel" {
		writeJSON(w, 200, map[string]bool{"canceled": true})
		return
	}
	if s.create == nil {
		writeError(w, 503, "browser unavailable")
		return
	}
	source := s.get(req.Browser)
	if source == nil {
		writeError(w, 409, "page changed or unavailable")
		return
	}
	currentURL, err := source.NexResearchSourceURL(ctx, req.Project)
	if err != nil || currentURL != grant.page.URL {
		writeError(w, 409, "page changed or unavailable")
		return
	}
	researchBrowser, err := s.create(ctx, req.Project, grant.page.URL)
	if err != nil || researchBrowser == "" {
		writeError(w, 409, "page unavailable")
		return
	}
	defer s.closeResearchSessions([]string{researchBrowser})
	tab := s.get(researchBrowser)
	if tab == nil {
		writeError(w, 409, "page unavailable")
		return
	}
	preview, err := tab.NexResearchPreview(ctx, req.Project)
	if err != nil || preview.DocumentID == "" || preview.URL != grant.page.URL || preview.Text != "" {
		writeError(w, 409, "page changed or unavailable")
		return
	}
	page, err := tab.NexResearchRead(ctx, req.Project, preview)
	if err != nil || page.DocumentID != preview.DocumentID || page.URL != preview.URL || page.Title != preview.Title || page.Text == "" {
		writeError(w, 409, "page changed or unavailable")
		return
	}
	writeJSON(w, 200, map[string]any{"url": page.URL, "title": page.Title, "text": page.Text, "truncated": page.Truncated, "captured_at": time.Now().UTC(), "untrusted": true})
}
