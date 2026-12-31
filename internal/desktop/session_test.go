package desktop

import (
	"os"
	"testing"
)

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

func TestPreferXWayland(t *testing.T) {
	for name, test := range map[string]struct {
		session, backend, display string
		reachable, want           bool
	}{
		"wayland with an X server":     {session: "wayland", display: ":0", reachable: true, want: true},
		"the X server does not answer": {session: "wayland", display: ":0"},
		"no X server":                  {session: "wayland", reachable: true},
		"explicit choice wins":         {session: "wayland", backend: "wayland", display: ":0", reachable: true},
		"already X11":                  {session: "x11", display: ":0", reachable: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("XDG_SESSION_TYPE", test.session)
			t.Setenv("WAYLAND_DISPLAY", "")
			t.Setenv("DISPLAY", test.display)
			t.Setenv("GDK_BACKEND", test.backend)
			got := PreferXWayland(func(string) bool { return test.reachable })
			if got != test.want {
				t.Fatalf("got %v, want %v", got, test.want)
			}
			if test.want && (os.Getenv("GDK_BACKEND") != "x11" || desktopSession() != "x11") {
				t.Fatal("the window would still open on Wayland")
			}
		})
	}
	for _, display := range []string{"", ":", "host:0", ":../x"} {
		if XServerReachable(display) {
			t.Fatalf("%q must not be reachable", display)
		}
	}
}
