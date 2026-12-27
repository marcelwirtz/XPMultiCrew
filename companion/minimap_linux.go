package main

/*
#cgo pkg-config: gtk+-3.0 x11
#include <gtk/gtk.h>
#include <gdk/gdkx.h>
#include <X11/Xatom.h>
#include <stdio.h>
#include <string.h>

typedef struct { int x, y, w, h; } MiniRect;
typedef struct {
	int op, ok, done;
	MiniRect r;       // in: where the mini map goes; out (op 0): monitor
	MiniRect work;    // out: the monitor without panels
	MiniRect sim;     // out: X-Plane's window, w = 0 if there is none
	GMutex mu;
	GCond cond;
} MiniCall;

static int savedX, savedY, savedW, savedH, savedMax;

static GtkWindow *miniOwnWindow(void) {
	GtkWindow *found = NULL;
	GList *all = gtk_window_list_toplevels();
	for (GList *l = all; l; l = l->next) {
		GtkWindow *w = GTK_WINDOW(l->data);
		if (gtk_window_get_window_type(w) == GTK_WINDOW_TOPLEVEL && gtk_widget_get_visible(GTK_WIDGET(w)) &&
			!gtk_window_get_transient_for(w)) { found = w; break; }
	}
	g_list_free(all);
	return found;
}

static unsigned char *miniProp(Display *d, Window w, const char *name, Atom type, unsigned long *n) {
	Atom actual; int format; unsigned long after; unsigned char *data = NULL;
	*n = 0;
	if (XGetWindowProperty(d, w, XInternAtom(d, name, False), 0, 4096, False, type, &actual, &format, n, &after, &data) != Success)
		return NULL;
	return data;
}

// X-Plane by its process name, else by its window title.
static int miniIsSim(Display *d, Window w) {
	unsigned long n; int is = 0;
	unsigned char *p = miniProp(d, w, "_NET_WM_PID", XA_CARDINAL, &n);
	if (p && n == 1) {
		char path[64], comm[32] = "";
		snprintf(path, sizeof path, "/proc/%lu/comm", *(unsigned long *)p);
		FILE *f = fopen(path, "r");
		if (f) { if (fgets(comm, sizeof comm, f)) is = !strncmp(comm, "X-Plane", 7); fclose(f); }
	}
	if (p) XFree(p);
	if (is) return 1;
	p = miniProp(d, w, "_NET_WM_NAME", AnyPropertyType, &n);
	if (p) { is = !strncmp((char *)p, "X-Plane", 7) || !strcmp((char *)p, "X-System"); XFree(p); }
	return is;
}

static MiniRect miniFindSim(GdkDisplay *gd, int scale) {
	MiniRect best = {0, 0, 0, 0};
	Display *d = gdk_x11_display_get_xdisplay(gd);
	Window root = DefaultRootWindow(d), child;
	unsigned long n;
	gdk_x11_display_error_trap_push(gd); // windows may vanish meanwhile
	unsigned char *list = miniProp(d, root, "_NET_CLIENT_LIST", XA_WINDOW, &n);
	for (unsigned long i = 0; list && i < n; i++) {
		Window w = ((Window *)list)[i];
		XWindowAttributes at; int x, y;
		if (!miniIsSim(d, w) || !XGetWindowAttributes(d, w, &at) || at.map_state != IsViewable) continue;
		if (!XTranslateCoordinates(d, w, root, 0, 0, &x, &y, &child)) continue;
		if ((long)at.width * at.height > (long)best.w * best.h * scale * scale)
			best = (MiniRect){x / scale, y / scale, at.width / scale, at.height / scale};
	}
	if (list) XFree(list);
	gdk_x11_display_error_trap_pop_ignored(gd);
	return best;
}

// KWin keeps "always on top" windows below an active fullscreen window, but
// (critical) notifications above it. It only looks at the type when a window
// is mapped, hence the hide/show around this.
static void miniSetType(GdkWindow *gw, int mini) {
	Display *d = GDK_WINDOW_XDISPLAY(gw);
	Atom a[2] = {XInternAtom(d, "_NET_WM_WINDOW_TYPE_NORMAL", False), 0};
	if (mini) {
		a[0] = XInternAtom(d, "_KDE_NET_WM_WINDOW_TYPE_CRITICAL_NOTIFICATION", False);
		a[1] = XInternAtom(d, "_NET_WM_WINDOW_TYPE_NOTIFICATION", False);
	}
	XChangeProperty(d, GDK_WINDOW_XID(gw), XInternAtom(d, "_NET_WM_WINDOW_TYPE", False), XA_ATOM, 32,
		PropModeReplace, (unsigned char *)a, mini ? 2 : 1);
}

static void miniDo(MiniCall *c) {
	GtkWindow *w = miniOwnWindow();
	GdkWindow *gw = w ? gtk_widget_get_window(GTK_WIDGET(w)) : NULL;
	if (!gw) return;
	int x11 = GDK_IS_X11_WINDOW(gw);
	GdkDisplay *gd = gdk_window_get_display(gw);
	switch (c->op) {
	case 0: {
		GdkMonitor *m = NULL;
		if (x11) c->sim = miniFindSim(gd, gdk_window_get_scale_factor(gw));
		if (c->sim.w) m = gdk_display_get_monitor_at_point(gd, c->sim.x + c->sim.w / 2, c->sim.y + c->sim.h / 2);
		if (!m) m = gdk_display_get_primary_monitor(gd);
		if (!m) m = gdk_display_get_monitor_at_window(gd, gw);
		if (!m) return;
		GdkRectangle g;
		gdk_monitor_get_geometry(m, &g); c->r = (MiniRect){g.x, g.y, g.width, g.height};
		gdk_monitor_get_workarea(m, &g); c->work = (MiniRect){g.x, g.y, g.width, g.height};
		break;
	}
	case 1:
		savedMax = gtk_window_is_maximized(w);
		gtk_window_get_position(w, &savedX, &savedY);
		gtk_window_get_size(w, &savedW, &savedH);
		if (savedMax) gtk_window_unmaximize(w);
		gtk_widget_hide(GTK_WIDGET(w));
		gtk_window_set_decorated(w, FALSE);
		if (x11) miniSetType(gw, 1);
		gtk_widget_show(GTK_WIDGET(w));
		gtk_window_set_keep_above(w, TRUE);
		// fall through
	case 2:
		gtk_window_resize(w, c->r.w, c->r.h);
		gtk_window_move(w, c->r.x, c->r.y);
		break;
	case 3:
		gtk_widget_hide(GTK_WIDGET(w));
		gtk_window_set_keep_above(w, FALSE);
		gtk_window_set_decorated(w, TRUE);
		if (x11) miniSetType(gw, 0);
		gtk_widget_show(GTK_WIDGET(w));
		if (savedMax) {
			gtk_window_move(w, savedX, savedY); // the monitor it was maximised on
			gtk_window_maximize(w);
		} else {
			gtk_window_resize(w, savedW, savedH);
			gtk_window_move(w, savedX, savedY);
		}
		gtk_window_present(w);
		break;
	}
	c->ok = 1;
}

static gboolean miniIdle(gpointer p) {
	MiniCall *c = p;
	miniDo(c);
	g_mutex_lock(&c->mu);
	c->done = 1;
	g_cond_signal(&c->cond);
	g_mutex_unlock(&c->mu);
	return G_SOURCE_REMOVE;
}

// Runs on GTK's main thread and waits for it.
static void miniRun(MiniCall *c) {
	g_mutex_init(&c->mu);
	g_cond_init(&c->cond);
	g_idle_add(miniIdle, c);
	g_mutex_lock(&c->mu);
	while (!c->done) g_cond_wait(&c->cond, &c->mu);
	g_mutex_unlock(&c->mu);
	g_mutex_clear(&c->mu);
	g_cond_clear(&c->cond);
}
*/
import "C"

import "os"

// preferX11 runs the app through XWayland on a Wayland desktop: Wayland
// itself lets no app place its window or keep it in front. Must run before
// GTK starts; GDK_BACKEND set by the user wins.
func preferX11() {
	if os.Getenv("GDK_BACKEND") == "" && os.Getenv("WAYLAND_DISPLAY") != "" && os.Getenv("DISPLAY") != "" {
		_ = os.Setenv("GDK_BACKEND", "x11")
	}
}

func miniCall(op int, r screenRect) (C.MiniCall, error) {
	c := C.MiniCall{op: C.int(op), r: C.MiniRect{C.int(r.X), C.int(r.Y), C.int(r.W), C.int(r.H)}}
	C.miniRun(&c)
	if c.ok == 0 {
		return c, errMiniMapWindow
	}
	return c, nil
}

// miniWindowArea is the part of X-Plane's monitor the mini map may use: all
// of it in fullscreen, else without panels. GTK handles the scaling.
func miniWindowArea() (screenRect, float64, error) {
	c, err := miniCall(0, screenRect{})
	if err != nil {
		return screenRect{}, 1, err
	}
	conv := func(r C.MiniRect) screenRect { return screenRect{int(r.x), int(r.y), int(r.w), int(r.h)} }
	monitor := conv(c.r)
	if conv(c.sim).covers(monitor) {
		return monitor, 1, nil
	}
	return conv(c.work), 1, nil
}

func miniWindowEnter(r screenRect) error { _, err := miniCall(1, r); return err }
func miniWindowMove(r screenRect) error  { _, err := miniCall(2, r); return err }
func miniWindowLeave() error             { _, err := miniCall(3, screenRect{}); return err }
