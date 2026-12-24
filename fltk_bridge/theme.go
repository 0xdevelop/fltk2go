package fltk_bridge

/*
#include "fltk.h"
#include "theme.h"
*/
import "C"

// InstallFlatBoxes replaces the standard raised, sunken and round box types
// with flat rounded ones for the whole process. The drawing stays in C++.
func InstallFlatBoxes(radius int, border Color) {
	C.go_fltk_flat_boxes_install(C.int(radius), C.uint(border))
}

// UninstallFlatBoxes puts back the box types that InstallFlatBoxes replaced.
func UninstallFlatBoxes() { C.go_fltk_flat_boxes_uninstall() }

// RedrawAll schedules every window for redrawing.
func RedrawAll() { C.go_fltk_redraw_all() }

// ColorRGB returns the components of a color. Indexed colors are looked up in
// the current color map.
func ColorRGB(col Color) (r, g, b uint8) {
	var cr, cg, cb C.uchar
	C.go_fltk_get_color(C.uint(col), &cr, &cg, &cb)
	return uint8(cr), uint8(cg), uint8(cb)
}
