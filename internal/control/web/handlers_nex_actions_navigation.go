package web

import (
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

// The Wails client uses explicit headers unavailable to the browser WebSocket
// API. Even an authenticated local receiver can observe only navigation enums.
func (h *NexusHandler) handleDesktopNavigation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || !websocket.IsWebSocketUpgrade(r) || r.URL.RawQuery != "" ||
		h.auth == nil || !h.auth.directLocalRequest(r) || !requireExactOrigin(r) {
		writeError(w, http.StatusForbidden, "local Desktop connection required")
		return
	}
	session := h.auth.AuthenticateRequest(r)
	if session == nil || session.Remote || !session.CanControl() || session.CSRFToken == "" ||
		r.Header.Get(csrfHeaderName) != session.CSRFToken || r.Header.Get("Authorization") != "Bearer "+session.ID {
		writeError(w, http.StatusForbidden, "local Desktop credentials required")
		return
	}
	id := session.ID
	revoked, cleanup, ok := h.auth.WatchSession(id)
	defer cleanup()
	if !ok {
		writeError(w, http.StatusForbidden, "inactive Desktop session")
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-revoked:
			case <-ticker.C:
				if h.auth.SessionActive(id) {
					continue
				}
			}
			_ = conn.Close()
			return
		}
	}()
	h.desktopBridge.Serve(conn, func() bool { return h.auth.SessionActive(id) })
}
