package webview

/*
#include <stdlib.h>

#include <gtk/gtk.h>

#include "webview.h"

// Whether the page will see prefers-color-scheme: dark. From GTK 4.20 on,
// WebKit follows gtk-interface-color-scheme; before, a dark theme.
static gboolean prefers_dark(void) {
	GtkSettings *settings = gtk_settings_get_default();
	if (settings == NULL) {
		return FALSE;
	}
#if GTK_CHECK_VERSION(4, 20, 0)
	GtkInterfaceColorScheme scheme;
	g_object_get(settings, "gtk-interface-color-scheme", &scheme, NULL);
	return scheme == GTK_INTERFACE_COLOR_SCHEME_DARK;
#else
	gboolean dark = FALSE;
	char *theme = NULL;
	g_object_get(settings, "gtk-application-prefer-dark-theme", &dark,
		"gtk-theme-name", &theme, NULL);
	const char *name = g_getenv("GTK_THEME"); // e.g. "Adwaita:dark"
	if (name == NULL) {
		name = theme;
	}
	if (!dark && name != NULL) {
		dark = g_str_has_suffix(name, "-dark") || g_str_has_suffix(name, ":dark");
	}
	g_free(theme);
	return dark;
#endif
}

static void add_css(void *window, const char *css) {
	GtkCssProvider *provider = gtk_css_provider_new();
#if GTK_CHECK_VERSION(4, 12, 0)
	gtk_css_provider_load_from_string(provider, css);
#else
	gtk_css_provider_load_from_data(provider, css, -1);
#endif
	gtk_style_context_add_provider_for_display(gtk_widget_get_display(GTK_WIDGET(window)),
		GTK_STYLE_PROVIDER(provider), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);
	g_object_unref(provider);
	gtk_widget_add_css_class(GTK_WIDGET(window), "mdreader");
}
*/
import "C"

import "unsafe"

// SetBackground sets the color the window shows until the page is drawn:
// light or dark (CSS colors), whichever scheme the page will be in.
func (v *WebView) SetBackground(light, dark string) {
	window := C.webview_get_window(v.w)
	if window == nil {
		return
	}
	color := light
	if C.prefers_dark() != 0 {
		color = dark
	}
	css := C.CString("window.mdreader { background-color: " + color + "; }")
	defer C.free(unsafe.Pointer(css))
	C.add_css(window, css)
}
