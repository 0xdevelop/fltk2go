// Package gridview arranges views in rows and columns.
package gridview

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// UIGridView gives its subviews equal cells and resizes them with itself. The
// size a view has when it is added is its minimum size.
type UIGridView struct {
	v                   view.UIView
	raw                 *fltk_bridge.Grid
	rows, columns       int
	nextRow, nextColumn int
}

// NewUIGridView creates a grid. Rows are added as needed.
func NewUIGridView(r *foundation.Rect, columns int) *UIGridView {
	if r == nil {
		r = &foundation.Rect{Width: 320, Height: 200}
	}
	g := &UIGridView{raw: fltk_bridge.NewGrid(r.X, r.Y, r.Width, r.Height), rows: 1, columns: max(columns, 1)}
	g.raw.End()
	g.raw.SetBox(fltk_bridge.NO_BOX)
	g.v.BindRaw(g.raw)
	g.v.BindHost(g.raw)
	g.raw.SetLayout(g.rows, g.columns, 0, 0)
	return g
}

func (g *UIGridView) View() *view.UIView {
	if g == nil {
		return nil
	}
	return &g.v
}

func (g *UIGridView) Raw() *fltk_bridge.Grid {
	if g == nil {
		return nil
	}
	return g.raw
}

// AddArrangedSubview puts child into the next cell, from left to right and top
// to bottom.
func (g *UIGridView) AddArrangedSubview(child view.Viewable) {
	if g != nil {
		g.AddSubviewAt(child, g.nextRow, g.nextColumn, 1, 1)
	}
}

// AddSubviewAt puts child at a zero based row and column and lets it cover
// several cells. The next arranged subview follows after it.
func (g *UIGridView) AddSubviewAt(child view.Viewable, row, column, rowSpan, columnSpan int) {
	if g == nil || child == nil || row < 0 || column < 0 || column >= g.columns {
		return
	}
	cv := child.View()
	if cv == nil || cv.Raw() == nil {
		return
	}
	rowSpan = max(rowSpan, 1)
	columnSpan = min(max(columnSpan, 1), g.columns-column)
	if row+rowSpan > g.rows {
		g.rows = row + rowSpan
		g.raw.SetLayout(g.rows, g.columns, -1, -1)
	}
	g.raw.Add(cv.Raw())
	g.raw.SetWidgetWithSpan(cv.Raw(), row, column, rowSpan, columnSpan, fltk_bridge.GridFill)
	cv.BindHost(g.raw)
	g.v.AddAutomationChild(child)
	g.nextRow, g.nextColumn = row, column+columnSpan
	if g.nextColumn >= g.columns {
		g.nextRow, g.nextColumn = row+1, 0
	}
	g.raw.Layout()
}

// SetBackgroundColor fills the grid. It is transparent by default.
func (g *UIGridView) SetBackgroundColor(color uint) {
	if g != nil {
		g.raw.SetColor(fltk_bridge.Color(color))
		g.raw.SetBox(fltk_bridge.FLAT_BOX)
		g.raw.Redraw()
	}
}

// SetSpacing sets the space between cells in pixels.
func (g *UIGridView) SetSpacing(spacing int) {
	if g != nil {
		g.raw.SetLayout(g.rows, g.columns, -1, max(spacing, 0))
		g.raw.Layout()
	}
}

// SetMargin sets the space around all cells in pixels.
func (g *UIGridView) SetMargin(margin int) {
	if g != nil {
		g.raw.SetLayout(g.rows, g.columns, max(margin, 0), -1)
		g.raw.Layout()
	}
}

// SetColumnWeight sets how much of the extra width a column gets, compared to
// the other columns. The default is 50, and 0 keeps the minimum width.
func (g *UIGridView) SetColumnWeight(column, weight int) {
	if g != nil && column >= 0 && column < g.columns {
		g.raw.SetColumnWeight(column, max(weight, 0))
		g.raw.Layout()
	}
}

// SetRowWeight is SetColumnWeight for the height of a row that has views.
func (g *UIGridView) SetRowWeight(row, weight int) {
	if g != nil && row >= 0 && row < g.rows {
		g.raw.SetRowWeight(row, max(weight, 0))
		g.raw.Layout()
	}
}
