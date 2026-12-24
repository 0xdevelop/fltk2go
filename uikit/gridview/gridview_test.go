package gridview

import (
	"testing"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/button"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestCellsFillTheGrid(t *testing.T) { guitest.Run(t, testCells) }

func testCells(t *testing.T) {
	g := NewUIGridView(&foundation.Rect{X: 10, Y: 20, Width: 210, Height: 100}, 2)
	defer g.Raw().Destroy()
	g.SetSpacing(10)
	var cells []*button.UIButton
	add := func() *button.UIButton {
		b := button.NewUIButton(&foundation.Rect{Width: 20, Height: 20}, "")
		cells = append(cells, b)
		return b
	}
	g.AddArrangedSubview(add())
	g.AddArrangedSubview(add())
	g.AddSubviewAt(add(), 1, 0, 1, 2)
	want := func(i, x, y, w, h int) {
		t.Helper()
		raw := cells[i].Raw()
		if raw.X() != x || raw.Y() != y || raw.W() != w || raw.H() != h {
			t.Errorf("cell %d = %d,%d %dx%d, want %d,%d %dx%d", i, raw.X(), raw.Y(), raw.W(), raw.H(), x, y, w, h)
		}
	}
	want(0, 10, 20, 100, 45)
	want(1, 120, 20, 100, 45)
	want(2, 10, 75, 210, 45)

	g.Raw().Resize(0, 0, 410, 100)
	want(0, 0, 0, 200, 45)
	want(1, 210, 0, 200, 45)

	g.SetColumnWeight(0, 0)
	want(0, 0, 0, 20, 45)

	// The next arranged view starts a new row.
	g.AddArrangedSubview(add())
	if x, y := cells[3].Raw().X(), cells[3].Raw().Y(); x != 0 || y <= cells[2].Raw().Y() {
		t.Errorf("the next view is at %d,%d", x, y)
	}
}
