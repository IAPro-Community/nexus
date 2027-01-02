package web

import "net/http"

// requireNexController protects owner-scoped NEX data from viewer sessions.
// Personal memory and saved conversations belong to the local Nexus owner,
// while control sessions are authorized to access them.
func (s *Server) requireNexController(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s == nil || s.auth == nil {
			writeError(w, http.StatusServiceUnavailable, "Nex owner data unavailable")
			return
		}
		session := s.auth.AuthenticateRequest(r)
		if session == nil {
			writeError(w, http.StatusUnauthorized, "authentication required")
			return
		}
		if !session.CanControl() {
			writeError(w, http.StatusForbidden, "Nex owner control permission required")
			return
		}
		next(w, r)
	}
}
