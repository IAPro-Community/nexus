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

// proxyHeaders are added by Cloudflare and by common reverse proxies. Any of
// them means the client is not necessarily on this computer.
var proxyHeaders = []string{
	"Cf-Connecting-Ip", "Cf-Ray", "Cf-Visitor", "Cdn-Loop",
	"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto", "X-Real-Ip", "Forwarded", "Via",
}

// directLocalRequest reports whether a browser on this computer reached the
// loopback listener without a proxy or tunnel in between. A configured remote
// origin may rewrite Host, so it never qualifies.
func (a *AuthManager) directLocalRequest(r *http.Request) bool {
	if r == nil || a == nil || !a.isLoopbackListen() || remoteOriginConfigured() ||
		!clientIsLoopback(r) || !isLoopbackHost(normalizePairingHost(r.Host)) {
		return false
	}
	for _, name := range proxyHeaders {
		if len(r.Header.Values(name)) > 0 {
			return false
		}
	}
	return true
}
