//go:build linux && cgo && gtk3

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>

extern void nexScreensChanged(void);

// The panel of the desktop takes its strip a little after the screen appears,
// so the free area is read again once everything has settled.
static guint nex_screen_reads[2];

static gboolean nex_read_screens(gpointer slot) {
	nex_screen_reads[GPOINTER_TO_INT(slot)] = 0;
	nexScreensChanged();
	return G_SOURCE_REMOVE;
}

static void nex_on_screens(GdkScreen *screen, gpointer _) {
	for (int i = 0; i < 2; i++) {
		if (nex_screen_reads[i]) g_source_remove(nex_screen_reads[i]);
		nex_screen_reads[i] = g_timeout_add(i ? 2500 : 250, nex_read_screens, GINT_TO_POINTER(i));
	}
}

static void nex_watch_screens(void) {
	GdkScreen *screen = gdk_screen_get_default();
	if (!screen) return;
	g_signal_connect(screen, "monitors-changed", G_CALLBACK(nex_on_screens), NULL);
	g_signal_connect(screen, "size-changed", G_CALLBACK(nex_on_screens), NULL);
}

static int nex_screen_count(void) {
	GdkDisplay *display = gdk_display_get_default();
	return display ? gdk_display_get_n_monitors(display) : 0;
}

static int nex_read_screen(int index, GdkRectangle *bounds, GdkRectangle *work, int *primary) {
	GdkMonitor *monitor = gdk_display_get_monitor(gdk_display_get_default(), index);
	if (!monitor) return 0;
	gdk_monitor_get_geometry(monitor, bounds);
	gdk_monitor_get_workarea(monitor, work);
	*primary = gdk_monitor_is_primary(monitor);
	return gdk_monitor_get_scale_factor(monitor);
}
*/
import "C"

import (
	"strconv"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var nexScreensListener atomic.Pointer[func([]*application.Screen)]

// watchNexScreens reports the screens whenever one is plugged in, unplugged or
// resized, as happens on every remote desktop connection. Wails reads them only
// once, at startup. It runs, and answers, on the main thread.
func watchNexScreens(changed func([]*application.Screen)) {
	if nexScreensListener.Swap(&changed) == nil {
		C.nex_watch_screens()
	}
}

//export nexScreensChanged
func nexScreensChanged() {
	if changed := nexScreensListener.Load(); changed != nil {
		(*changed)(readNexScreens())
	}
}

// readNexScreens answers in the same terms Wails uses at startup.
func readNexScreens() []*application.Screen {
	screens := make([]*application.Screen, 0, int(C.nex_screen_count()))
	hasPrimary := false
	for index := range cap(screens) {
		var bounds, work C.GdkRectangle
		var primary C.int
		scale := int(C.nex_read_screen(C.int(index), &bounds, &work, &primary))
		if scale == 0 {
			continue
		}
		rect := func(r C.GdkRectangle, by int) application.Rect {
			return application.Rect{X: int(r.x) * by, Y: int(r.y) * by, Width: int(r.width) * by, Height: int(r.height) * by}
		}
		hasPrimary = hasPrimary || primary != 0
		screens = append(screens, &application.Screen{
			ID: strconv.Itoa(index), ScaleFactor: float32(scale), IsPrimary: primary != 0,
			X: int(bounds.x), Y: int(bounds.y),
			Size:   application.Size{Width: int(bounds.width), Height: int(bounds.height)},
			Bounds: rect(bounds, 1), PhysicalBounds: rect(bounds, scale),
			WorkArea: rect(work, 1), PhysicalWorkArea: rect(work, scale),
		})
	}
	if !hasPrimary && len(screens) > 0 {
		screens[0].IsPrimary = true
	}
	return screens
}
