package web

import "net/http"

// connectAppOrigin is the only site allowed to show this computer in a frame.
const connectAppOrigin = "https://connect.nexus.iapro.club"

// connectFrameable reports whether host is the tunnel that Nexus Connect is
// currently handing out. Loopback and private addresses are never frameable.
func (s *Server) connectFrameable(host string) bool {
	if s.auth == nil {
		return false
	}
	address := s.tunnelManager().connectURL.Load()
	if address == nil {
		return false
	}
	host = normalizePairingHost(host)
	return host != "" && host == normalizePairingHost(extractTunnelHost(*address))
}

// MarkEmbedded records that a Connect session lives inside the Connect frame,
// so its cookie must travel cross-site. Other sessions are never marked.
func (a *AuthManager) MarkEmbedded(sessionID string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	sess := a.sessions[sessionID]
	if sess == nil || !sess.Remote || sess.ConnectDeviceID == "" {
		return false
	}
	sess.Embedded = true
	return true
}

// frameCookie adapts a session cookie to the Connect frame. Partitioned keeps
// it bound to the pair "Connect outside, this computer inside": no other site
// can send it. The CSRF header and Origin checks still apply.
func frameCookie(cookie *http.Cookie, sess *Session) *http.Cookie {
	if sess != nil && sess.Embedded {
		cookie.SameSite = http.SameSiteNoneMode
		cookie.Secure = true
		cookie.Partitioned = true
	}
	return cookie
}
