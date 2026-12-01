package web

import "net/http"

// requireLocalTunnelOwner adds the local-owner boundary to authenticated,
// CSRF-checked tunnel mutations. Remote controller grants allow workspace
// operations, not delegation of the owner's remote-access permissions.
func (s *Server) requireLocalTunnelOwner(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sess := s.auth.AuthenticateRequest(r)
		host := normalizePairingHost(r.Host)
		if sess == nil || sess.Remote || host == "" || !isLoopbackHost(host) {
			writeError(w, http.StatusForbidden, "remote access management requires the local host session")
			return
		}
		next(w, r)
	}
}
