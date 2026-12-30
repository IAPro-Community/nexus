package desktop

import (
	"os"
	"strings"
)

// desktopSession reports the windowing session the HUD actually runs in.
func desktopSession() string {
	// A Wayland login can still run this GTK/Wails window through XWayland.
	// When GTK has one explicit backend, use it for window capabilities rather
	// than the compositor session reported by the login manager.
	switch backend := strings.ToLower(strings.TrimSpace(os.Getenv("GDK_BACKEND"))); backend {
	case "x11", "wayland":
		return backend
	}
	session := strings.ToLower(strings.TrimSpace(os.Getenv("XDG_SESSION_TYPE")))
	if session == "" && strings.TrimSpace(os.Getenv("WAYLAND_DISPLAY")) != "" {
		session = "wayland"
	}
	if session == "" && strings.TrimSpace(os.Getenv("DISPLAY")) != "" {
		session = "x11"
	}
	return session
}
