//go:build linux && cgo && gtk3

package main

/*
#cgo pkg-config: gtk+-3.0
#include <gtk/gtk.h>
#include <string.h>

extern int nexGrabbed(int x, int y);

// The drag starts here rather than in the page: on a slow machine the page may
// answer after the button is already up, and Nex would stay behind.
static struct { int button; guint32 time; double x, y, rx, ry; } nex_press;

static gboolean nex_on_press(GtkWidget *w, GdkEventButton *e, gpointer _) {
	nex_press.button = (e->type == GDK_BUTTON_PRESS && e->button == 1) ? 1 : 0;
	nex_press.time = e->time;
	nex_press.x = e->x; nex_press.y = e->y;
	nex_press.rx = e->x_root; nex_press.ry = e->y_root;
	return FALSE;
}

static gboolean nex_on_release(GtkWidget *w, GdkEventButton *e, gpointer _) {
	nex_press.button = 0;
	return FALSE;
}

static gboolean nex_start_drag(gpointer window) {
	gtk_window_begin_move_drag(GTK_WINDOW(window), 1, (int)nex_press.rx, (int)nex_press.ry, nex_press.time);
	return G_SOURCE_REMOVE;
}

static gboolean nex_on_motion(GtkWidget *w, GdkEventMotion *e, gpointer window) {
	double dx = e->x_root - nex_press.rx, dy = e->y_root - nex_press.ry;
	if (!nex_press.button || !(e->state & GDK_BUTTON1_MASK) || dx * dx + dy * dy < 25) return FALSE;
	nex_press.button = 0;
	if (!nexGrabbed((int)nex_press.x, (int)nex_press.y)) return FALSE;
	// After this event is done: WebKit still holds the pointer while it runs.
	g_idle_add_full(G_PRIORITY_HIGH, nex_start_drag, g_object_ref(window), g_object_unref);
	return FALSE;
}

// When the window changes size, WebKit keeps painting its last picture from the
// top left corner until the page answers, and Nex would jump there. The last
// picture stays where it was on the desktop until the page says it is ready.
static struct { GtkWidget *web; cairo_surface_t *picture; int x, y; guint timeout; } nex_held;

static gboolean nex_on_draw(GtkWidget *w, cairo_t *cr, gpointer _) {
	if (!nex_held.picture) return FALSE;
	// WebKit still has to take its frames, or the page would stop drawing.
	cairo_push_group(cr);
	GTK_WIDGET_GET_CLASS(w)->draw(w, cr);
	cairo_pattern_destroy(cairo_pop_group(cr));
	cairo_set_source_surface(cr, nex_held.picture, nex_held.x, nex_held.y);
	cairo_paint(cr);
	return TRUE;
}

static void nex_release_picture(void) {
	if (nex_held.timeout) g_source_remove(nex_held.timeout);
	nex_held.timeout = 0;
	g_clear_pointer(&nex_held.picture, cairo_surface_destroy);
	if (nex_held.web) gtk_widget_queue_draw(nex_held.web);
}

static gboolean nex_waited_enough(gpointer _) {
	nex_held.timeout = 0;
	nex_release_picture();
	return G_SOURCE_REMOVE;
}

static void nex_hold_picture(int x, int y) {
	GtkWidget *web = nex_held.web;
	if (!web || !gtk_widget_get_mapped(web)) return;
	if (nex_held.picture) {
		nex_held.x += x; nex_held.y += y;
	} else {
		cairo_surface_t *picture = gdk_window_create_similar_surface(gtk_widget_get_window(web),
			CAIRO_CONTENT_COLOR_ALPHA, gtk_widget_get_allocated_width(web), gtk_widget_get_allocated_height(web));
		cairo_t *cr = cairo_create(picture);
		gtk_widget_draw(web, cr);
		cairo_destroy(cr);
		nex_held.picture = picture; nex_held.x = x; nex_held.y = y;
	}
	if (nex_held.timeout) g_source_remove(nex_held.timeout);
	nex_held.timeout = g_timeout_add(10000, nex_waited_enough, NULL);
}

// Size and place in one request. Moving first makes the window manager push the
// old, larger window back inside the display, and Nex is seen in the wrong spot.
static gboolean nex_place(void *handle, int x, int y, int width, int height) {
	GdkWindow *window = gtk_widget_get_window(GTK_WIDGET(handle));
	if (!window || !gtk_widget_get_mapped(GTK_WIDGET(handle))) return FALSE;
	gdk_window_move_resize(window, x, y, width, height);
	return TRUE;
}

static void nex_web_gone(GtkWidget *w, gpointer _) {
	if (nex_held.web != w) return;
	nex_held.web = NULL;
	nex_release_picture();
}

static void nex_connect(GtkWidget *w, gpointer window) {
	if (strcmp(G_OBJECT_TYPE_NAME(w), "WebKitWebView") == 0) {
		nex_held.web = w;
		g_signal_connect(w, "draw", G_CALLBACK(nex_on_draw), NULL);
		g_signal_connect(w, "destroy", G_CALLBACK(nex_web_gone), NULL);
		g_signal_connect(w, "button-press-event", G_CALLBACK(nex_on_press), window);
		g_signal_connect(w, "button-release-event", G_CALLBACK(nex_on_release), window);
		g_signal_connect(w, "motion-notify-event", G_CALLBACK(nex_on_motion), window);
	} else if (GTK_IS_CONTAINER(w)) {
		gtk_container_forall(GTK_CONTAINER(w), nex_connect, window);
	}
}

// A companion is not a document: it stays out of the taskbar and Alt+Tab,
// follows the person across workspaces and never takes the keyboard by
// appearing. Clicking it still focuses it, so the panel accepts typing.
static void nex_companion_hints(void *handle) {
	GtkWindow *window = GTK_WINDOW(handle);
	gtk_window_set_type_hint(window, GDK_WINDOW_TYPE_HINT_UTILITY);
	gtk_window_set_skip_taskbar_hint(window, TRUE);
	gtk_window_set_skip_pager_hint(window, TRUE);
	gtk_window_set_focus_on_map(window, FALSE);
	gtk_window_stick(window);
	nex_connect(GTK_WIDGET(window), window);
}
*/
import "C"

import (
	"sync/atomic"

	"github.com/IAPro-Community/nexus/internal/desktop"
	"github.com/wailsapp/wails/v3/pkg/application"
)

var nexGrabController atomic.Pointer[desktop.NexV2Controller]

//export nexGrabbed
func nexGrabbed(x, y C.int) C.int {
	if controller := nexGrabController.Load(); controller != nil && controller.GrabAt(int(x), int(y)) {
		return 1
	}
	return 0
}

func applyNexCompanionHints(win application.Window, controller *desktop.NexV2Controller) {
	if win == nil {
		return
	}
	nexGrabController.Store(controller)
	controller.UseNativeDrag()
	if handle := win.NativeWindow(); handle != nil {
		C.nex_companion_hints(handle)
	}
}

// holdNexPicture keeps what is on screen in place while the window changes to
// rect; it runs on the main thread. releaseNexPicture shows the page again.
func holdNexPicture(win application.Window, rect application.Rect, positioned bool) {
	width, height := win.Size()
	x, y := rect.Width-width, rect.Height-height
	if positioned {
		left, top := win.Position()
		x, y = left-rect.X, top-rect.Y
	}
	C.nex_hold_picture(C.int(x), C.int(y))
}

// placeNexWindow answers false when the window still has to be moved as usual.
func placeNexWindow(win application.Window, rect application.Rect) bool {
	handle := win.NativeWindow()
	return handle != nil && C.nex_place(handle, C.int(rect.X), C.int(rect.Y), C.int(rect.Width), C.int(rect.Height)) != 0
}

func releaseNexPicture() {
	application.InvokeAsync(func() { C.nex_release_picture() })
}

// keepFocusWhile needs nothing here: focus_on_map already leaves focus alone.
func keepFocusWhile(show func()) { show() }
