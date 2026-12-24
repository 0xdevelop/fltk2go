package fltk_bridge

/*
#include <stdlib.h>
#include "plot.h"
*/
import "C"
import "unsafe"

// PlotKind is the form of a Plot.
type PlotKind int

const (
	PlotBar PlotKind = iota
	PlotLine
	PlotArea
	PlotDonut
)

// Plot draws bar, line, area and donut charts with axes, a legend and values
// on hover. Unlike Chart, it supports several series and labels of any length.
type Plot struct {
	widget
}

func NewPlot(x, y, w, h int) *Plot {
	p := &Plot{}
	initWidget(p, unsafe.Pointer(C.go_fltk_new_Plot(C.int(x), C.int(y), C.int(w), C.int(h))))
	return p
}

func (p *Plot) raw() *C.GPlot { return (*C.GPlot)(unsafe.Pointer(p.ptr())) }

func (p *Plot) SetKind(kind PlotKind) { C.go_fltk_Plot_set_kind(p.raw(), C.int(kind)) }

// SetTextColors sets the colors of names, of axis labels and of grid lines.
// SetColor sets the background.
func (p *Plot) SetTextColors(text, secondary, grid Color) {
	C.go_fltk_Plot_set_colors(p.raw(), C.uint(text), C.uint(secondary), C.uint(grid))
}

// SetRange fixes the value axis. ClearRange derives it from the values again.
func (p *Plot) SetRange(low, high float64) {
	C.go_fltk_Plot_set_range(p.raw(), 1, C.double(low), C.double(high))
}

func (p *Plot) ClearRange() { C.go_fltk_Plot_set_range(p.raw(), 0, 0, 1) }

// Clear removes all categories and series.
func (p *Plot) Clear() { C.go_fltk_Plot_clear(p.raw()) }

// AddCategory adds a position on the axis, or a segment of a donut. Only
// donuts use the color.
func (p *Plot) AddCategory(name string, color Color) {
	nameStr := C.CString(name)
	defer C.free(unsafe.Pointer(nameStr))
	C.go_fltk_Plot_add_category(p.raw(), nameStr, C.uint(color))
}

// AddSeries adds one value per category. NaN marks a missing value.
func (p *Plot) AddSeries(name string, color Color, values []float64) {
	nameStr := C.CString(name)
	defer C.free(unsafe.Pointer(nameStr))
	var first *C.double
	if len(values) > 0 {
		first = (*C.double)(unsafe.Pointer(&values[0]))
	}
	C.go_fltk_Plot_add_series(p.raw(), nameStr, C.uint(color), first, C.int(len(values)))
}

// IndexAt returns the category at a window position, or -1.
func (p *Plot) IndexAt(x, y int) int {
	return int(C.go_fltk_Plot_index_at(p.raw(), C.int(x), C.int(y)))
}
