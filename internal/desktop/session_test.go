package desktop

import "testing"

func TestDesktopSessionFollowsTheBackendActuallyInUse(t *testing.T) {
	for name, tc := range map[string]struct{ gdk, session, wayland, x11, want string }{
		"explicit x11 backend under a wayland login": {gdk: "x11", session: "wayland", want: "x11"},
		"explicit wayland backend":                   {gdk: "wayland", session: "x11", want: "wayland"},
		"login manager session":                      {session: "wayland", want: "wayland"},
		"wayland socket only":                        {wayland: "wayland-0", want: "wayland"},
		"display only":                               {x11: ":0", want: "x11"},
	} {
		t.Setenv("GDK_BACKEND", tc.gdk)
		t.Setenv("XDG_SESSION_TYPE", tc.session)
		t.Setenv("WAYLAND_DISPLAY", tc.wayland)
		t.Setenv("DISPLAY", tc.x11)
		if got := desktopSession(); got != tc.want {
			t.Errorf("%s: session=%q, want %q", name, got, tc.want)
		}
	}
}
