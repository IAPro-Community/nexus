package web

import "net/http"

// This compatibility path is asserted against the candidate SDK in CI;
// consume remoteconnect.OwnerAPIPath directly after the dependency update.
const remoteConnectOwnerPath = "/api/v1/remote-connect/owner/"

// remoteConnectMu guards the SDK host installation, which may happen after
// server startup. Readers always take the read lock: the SDK transport, the
// owner API and the system info projection must observe a consistent pair.

func (s *Server) remoteConnectSnapshot() (RemoteConnectHost, http.Handler) {
	s.remoteConnectMu.RLock()
	defer s.remoteConnectMu.RUnlock()
	return s.remoteConnect, s.remoteConnectOwner
}

// InstallRemoteConnect attaches the SDK host runtime and owner API after the
// server is listening. It is intended for the asynchronous opt-in composition
// whose credential-store access may block. Installing twice is refused to
// preserve single host ownership; the legacy flow keeps its publisher when no
// host is ever installed.
func (s *Server) InstallRemoteConnect(host RemoteConnectHost, owner http.Handler) error {
	if host == nil || owner == nil {
		return errRemoteConnectHostRequired
	}
	// All publisher reads occur under tm.mu, including tunnel attach/start.
	// Use that same lock before changing ownership; never install after
	// shutdown, or leave a ready tunnel bound to the superseded publisher.
	tm := s.tunnelManager()
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tm.closed {
		return errRemoteConnectServerClosed
	}
	s.remoteConnectMu.Lock()
	defer s.remoteConnectMu.Unlock()
	if s.remoteConnect != nil || s.remoteConnectOwner != nil {
		return errRemoteConnectAlreadyInstalled
	}
	s.remoteConnect = host
	s.remoteConnectOwner = owner
	s.remotePresence = host
	s.startAutoConnect()
	if !tm.starting && tunnelIsActive(tm.tunnel) {
		// The presence lifecycle cancels the prior generation and waits
		// for its signed withdrawal before starting the replacement.
		tm.startPresenceLocked(host, tm.tunnel.URL)
	}
	return nil
}

var (
	errRemoteConnectHostRequired     = httpErrServiceUnavailable("remote connect host and owner handler are required")
	errRemoteConnectAlreadyInstalled = httpErrServiceUnavailable("remote connect host already installed")
	errRemoteConnectServerClosed     = httpErrServiceUnavailable("remote connect server closed")
)

func httpErrServiceUnavailable(message string) error { return &remoteConnectError{message: message} }

type remoteConnectError struct{ message string }

func (e *remoteConnectError) Error() string { return e.message }

func (s *Server) registerRemoteConnectOwnerRoutes(mux *http.ServeMux) {
	// Registered unconditionally: the host may be installed asynchronously
	// after startup. Until then the route fails closed with 503 so a pending
	// composition never exposes a half-configured owner API.
	mux.HandleFunc(remoteConnectOwnerPath, s.authMiddleware(s.requireLocalTunnelOwner(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		_, owner := s.remoteConnectSnapshot()
		if owner == nil {
			writeError(w, http.StatusServiceUnavailable, "remote connect owner API unavailable")
			return
		}
		s.serveRemoteConnectOwner(owner, w, r)
	})))
}
