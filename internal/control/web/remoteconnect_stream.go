package web

import (
	"net/http"

	"github.com/IAPro-Community/IAPro-SDK/remoteconnect"
)

// This wire path is fixed by the SDK candidate. Replace the compatibility
// constant with remoteconnect.RemoteStreamPath when the reviewed SDK lands.
const remoteConnectStreamPath = "/remote-connect/v1/stream"

// handleRemoteConnectStream admits transport only for the current ready
// tunnel. The SDK owns origin checks, peer proof, framing and authorization.
// No cookies, bearer sessions, or arbitrary HTTP paths enter this adapter.
func (s *Server) handleRemoteConnectStream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	tm := s.tunnelManager()
	tm.mu.Lock()
	active := !tm.closed && !tm.starting && tm.presenceHost != nil &&
		tunnelIsActive(tm.tunnel) && tm.tunnel != nil &&
		remoteconnect.ValidateQuickTunnelURL(tm.tunnel.URL) == nil &&
		normalizePairingHost(r.Host) == extractTunnelHost(tm.tunnel.URL)
	host := tm.presenceHost
	tm.mu.Unlock()
	if !active || r.Method != http.MethodGet || r.URL.Path != remoteConnectStreamPath {
		http.Error(w, "remote connection unavailable", http.StatusServiceUnavailable)
		return
	}
	// Stop/exit closes the SDK gate synchronously; a handler that raced
	// with deactivation cannot obtain a valid session from a stale gate.
	host.ServeHTTP(w, r)
}
