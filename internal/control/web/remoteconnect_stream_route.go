package web

import "net/http"

// registerRemoteConnectStream exposes the SDK peer stream unconditionally.
// The SDK validates the exact launcher origin and inner peer TLS; legacy
// cookie/CSRF middleware is not a substitute for peer proof. Before an SDK
// host is installed (or when no owned tunnel is active) the route fails
// closed with 503.
func (s *Server) registerRemoteConnectStream(mux *http.ServeMux) {
	mux.HandleFunc(remoteConnectStreamPath, func(w http.ResponseWriter, r *http.Request) {
		host, _ := s.remoteConnectSnapshot()
		if host == nil {
			w.Header().Set("Cache-Control", "no-store")
			http.Error(w, "remote connection unavailable", http.StatusServiceUnavailable)
			return
		}
		s.handleRemoteConnectStream(w, r)
	})
}
