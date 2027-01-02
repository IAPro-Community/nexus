package web

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/originpolicy"
	"github.com/IAPro-Community/nexus/internal/nexus/resets"
)

func (s *Server) localController(r *http.Request) bool {
	session := s.auth.AuthenticateRequest(r)
	desktop := s.auth.GetDesktopSession()
	trusted := desktop != nil && session != nil && session.ID == desktop.ID && originpolicy.IsTrustedDesktopRequest(r.Host, r.Header.Get("Origin"), r.Header.Get("Referer"))
	return session != nil && !session.Remote && session.CanControl() && !s.managerInternal && (trusted || s.auth.directLocalRequest(r))
}
func (s *Server) resetHandler(h *NexusHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		if !s.localController(r) {
			writeError(w, 403, "local controller required")
			return
		}
		if h == nil || h.nexus == nil || h.nexus.Store() == nil {
			writeError(w, 503, "capacity store unavailable")
			return
		}
		var req resets.Request
		switch r.Method {
		case http.MethodGet:
			req.Operation = "list"
		case http.MethodPost:
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
			d.DisallowUnknownFields()
			if d.Decode(&req) != nil || d.Decode(new(any)) != io.EOF {
				writeError(w, 400, "invalid request")
				return
			}
			_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(5 * time.Minute))
		default:
			writeError(w, 405, "method not allowed")
			return
		}
		view, err := resets.New(h.nexus.Store()).Run(r.Context(), req)
		switch {
		case errors.Is(err, resets.ErrInvalid):
			writeError(w, 400, err.Error())
		case errors.Is(err, resets.ErrStale):
			writeError(w, 409, err.Error())
		case err != nil:
			writeError(w, 503, "resets unavailable")
		default:
			writeJSON(w, 200, view)
		}
	}
}
