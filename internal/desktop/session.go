package desktop

import (
	"net"
	"os"
	"strings"
	"time"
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

// PreferXWayland picks the X11 backend for the companion window in a Wayland
// login. Wayland lets no window choose its place, stay above the others or
// register a shortcut; XWayland does all three. It must run before GTK starts.
// An explicit GDK_BACKEND wins, and without a reachable X server nothing
// changes.
func PreferXWayland(reachable func(display string) bool) bool {
	if strings.TrimSpace(os.Getenv("GDK_BACKEND")) != "" || desktopSession() != "wayland" {
		return false
	}
	display := strings.TrimSpace(os.Getenv("DISPLAY"))
	if display == "" || !reachable(display) {
		return false
	}
	return os.Setenv("GDK_BACKEND", "x11") == nil
}

// XServerReachable opens and closes the local socket of an X display.
func XServerReachable(display string) bool {
	number, _, _ := strings.Cut(strings.TrimPrefix(display, ":"), ".")
	if number == "" || strings.ContainsAny(number, ":/") {
		return false
	}
	conn, err := net.DialTimeout("unix", "/tmp/.X11-unix/X"+number, time.Second)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
