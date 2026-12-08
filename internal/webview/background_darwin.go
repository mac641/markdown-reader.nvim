package webview

/*
#include <objc/message.h>
#include <objc/runtime.h>

#include "webview.h"

// AppKit's appearance names, from the Cocoa framework linked in webview.go.
extern id NSAppearanceNameAqua;
extern id NSAppearanceNameDarkAqua;

// Whether the web view will show the page with prefers-color-scheme: dark,
// i.e. whether its effective appearance is closer to dark than to light
// Aqua.
static int prefers_dark(void *view) {
	id appearance = ((id (*)(id, SEL))objc_msgSend)((id)view, sel_registerName("effectiveAppearance"));
	id names[] = {NSAppearanceNameAqua, NSAppearanceNameDarkAqua};
	id list = ((id (*)(id, SEL, const id *, unsigned long))objc_msgSend)(
		(id)objc_getClass("NSArray"), sel_registerName("arrayWithObjects:count:"), names, 2);
	id match = ((id (*)(id, SEL, id))objc_msgSend)(
		appearance, sel_registerName("bestMatchFromAppearancesWithNames:"), list);
	return match != nil && ((signed char (*)(id, SEL, id))objc_msgSend)(
		match, sel_registerName("isEqualToString:"), NSAppearanceNameDarkAqua);
}

// Shows the color behind the web view until it draws, and lets it show:
// a WKWebView shows the system's window color (#1e1e1e in dark mode)
// until its first frame otherwise.
static void set_background(void *window, void *view, double r, double g, double b) {
	id pool = ((id (*)(id, SEL))objc_msgSend)(
		(id)objc_getClass("NSAutoreleasePool"), sel_registerName("new"));
	id color = ((id (*)(id, SEL, double, double, double, double))objc_msgSend)(
		(id)objc_getClass("NSColor"), sel_registerName("colorWithSRGBRed:green:blue:alpha:"), r, g, b, 1.0);
	((void (*)(id, SEL, id))objc_msgSend)((id)window, sel_registerName("setBackgroundColor:"), color);
	// [view setValue:@NO forKey:@"drawsBackground"]: not public API, but
	// the long-standing way to make a WKWebView transparent. The page's
	// own background covers the window once it is drawn.
	id no = ((id (*)(id, SEL, signed char))objc_msgSend)(
		(id)objc_getClass("NSNumber"), sel_registerName("numberWithBool:"), 0);
	id key = ((id (*)(id, SEL, const char *))objc_msgSend)(
		(id)objc_getClass("NSString"), sel_registerName("stringWithUTF8String:"), "drawsBackground");
	((void (*)(id, SEL, id, id))objc_msgSend)((id)view, sel_registerName("setValue:forKey:"), no, key);
	((void (*)(id, SEL))objc_msgSend)(pool, sel_registerName("drain"));
}
*/
import "C"

import "strconv"

// SetBackground sets the color the window shows until the page is drawn:
// light or dark (CSS colors as #rrggbb), whichever scheme the page will be
// in.
func (v *WebView) SetBackground(light, dark string) {
	window := C.webview_get_window(v.w)
	view := v.nativeView()
	if window == nil || view == nil {
		return
	}
	color := light
	if C.prefers_dark(view) != 0 {
		color = dark
	}
	r, g, b, ok := parseHex(color)
	if !ok {
		return
	}
	C.set_background(window, view, C.double(r), C.double(g), C.double(b))
}

// parseHex parses a #rrggbb color into components from 0 to 1.
func parseHex(color string) (r, g, b float64, ok bool) {
	if len(color) != 7 || color[0] != '#' {
		return 0, 0, 0, false
	}
	n, err := strconv.ParseUint(color[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return float64(n>>16) / 255, float64(n>>8&0xff) / 255, float64(n&0xff) / 255, true
}
