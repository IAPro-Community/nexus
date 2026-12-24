package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
	"github.com/IAPro-Community/nexus/internal/core/extensions"
)

func (s *Server) handleExtensions(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	session := s.auth.AuthenticateRequest(r)
	desktop := s.auth.GetDesktopSession()
	trustedDesktop := desktop != nil && session != nil && session.ID == desktop.ID &&
		originpolicy.IsTrustedDesktopRequest(r.Host, r.Header.Get("Origin"), r.Header.Get("Referer"))
	if session == nil || session.Remote || !session.CanControl() || s.managerInternal || (!trustedDesktop && !s.auth.directLocalRequest(r)) {
		writeError(w, http.StatusForbidden, "local controller required")
		return
	}
	var view extensions.View
	var err error
	switch r.Method {
	case http.MethodGet:
		view, err = extensions.Preview(extensions.Request{Operation: "status"})
	case http.MethodPost:
		var req extensions.Request
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF || req.Operation == "status" {
			writeError(w, http.StatusBadRequest, "invalid extensions request")
			return
		}
		if req.Token == "" {
			view, err = extensions.Preview(req)
		} else {
			// A reviewed batch can involve several sequential native installations.
			_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(10 * time.Minute))
			view, err = extensions.Apply(r.Context(), req)
		}
	default:
		w.Header().Set("Allow", "GET, POST")
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	switch {
	case errors.Is(err, extensions.ErrBusy), errors.Is(err, extensions.ErrStale):
		writeError(w, http.StatusConflict, "inventory changed or in use")
	case errors.Is(err, extensions.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid extensions selection")
	case err != nil:
		writeError(w, http.StatusServiceUnavailable, "extension library unavailable")
	default:
		writeJSON(w, http.StatusOK, view)
	}
}
