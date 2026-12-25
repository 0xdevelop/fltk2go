package tableview

import (
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestSelectRowIsHighlighted(t *testing.T) { guitest.Run(t, testSelectRowIsHighlighted) }

func testSelectRowIsHighlighted(t *testing.T) {
	win := fltk_bridge.NewWindow(300, 400)
	defer win.Destroy()
	tv, err := New(0, 0, 300, 400)
	if err != nil {
		t.Fatal(err)
	}
	win.End()
	source := countSource(3)
	tv.SetDataSource(&source)
	tv.SetCustomDraw(nil)

	// The top right corner of a cell holds no text, only its background.
	background := func(row int) [3]uint8 {
		x, y, w, _, err := tv.Raw().(*bridgeTableImpl).table.FindCell(fltk_bridge.ContextCell, row, 0)
		if err != nil {
			t.Fatal(err)
		}
		img, err := fltk_bridge.CaptureWidget(tv.Raw().Widget())
		if err != nil {
			t.Fatal(err)
		}
		c := img.NRGBAAt(x+w-6, y+4)
		return [3]uint8{c.R, c.G, c.B}
	}
	before := background(2)
	tv.SelectRow(2)
	if after := background(2); after == before {
		t.Fatalf("row 2 is drawn as %v whether or not it is selected", after)
	}
}

func TestCellsFollowColumnAlignment(t *testing.T) {
	left := fltk_bridge.ALIGN_LEFT | fltk_bridge.ALIGN_CLIP
	tv := newWithBridgeTable(&fakeBridgeTable{})
	tv.AddColumn(TableColumn{Title: "a"})
	tv.AddColumn(TableColumn{Title: "b", Align: left})
	cell := NewCell("cell")
	if got := tv.cellAlign(cell, 0); got != fltk_bridge.ALIGN_CENTER|fltk_bridge.ALIGN_CLIP {
		t.Fatalf("default alignment = %v, want centered", got)
	}
	if got := tv.cellAlign(cell, 1); got != left {
		t.Fatalf("alignment = %v, want the column's %v", got, left)
	}
	cell.Align = fltk_bridge.ALIGN_RIGHT
	if got := tv.cellAlign(cell, 1); got != fltk_bridge.ALIGN_RIGHT {
		t.Fatalf("alignment = %v, want the cell's own", got)
	}
}
