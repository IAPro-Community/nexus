package web

import "net/http"

// This compatibility path is asserted against the candidate SDK in CI;
// consume remoteconnect.OwnerAPIPath directly after the dependency update.
const remoteConnectOwnerPath = "/api/v1/remote-connect/owner/"

func (s *Server) registerRemoteConnectOwnerRoutes(mux *http.ServeMux) {
	if s.remoteConnect == nil || s.remoteConnectOwner == nil {
		return
	}
	// The SDK handler is intentionally transport-only. Nexus remains the
	// authority for local owner identity, exact origin and CSRF. Do not
	// reuse this handler on the authenticated remote peer stream.
	mux.HandleFunc(remoteConnectOwnerPath, s.authMiddleware(s.requireLocalTunnelOwner(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		s.remoteConnectOwner.ServeHTTP(w, r)
	})))
}
