package label

import (
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestChangesRepaintBackground(t *testing.T) { guitest.Run(t, testChangesRepaintBackground) }

// A label has no background of its own. Unless the area behind it is painted
// again, new text ends up on top of the old one.
func testChangesRepaintBackground(t *testing.T) {
	painted := 0
	fltk_bridge.SetBoxType(fltk_bridge.SHADOW_BOX, func(x, y, w, h int, c fltk_bridge.Color) {
		painted++
		fltk_bridge.DrawRectfWithColor(x, y, w, h, c)
	})
	win := fltk_bridge.NewWindow(200, 100)
	defer win.Destroy()
	panel := fltk_bridge.NewGroup(0, 0, 200, 100)
	panel.SetBox(fltk_bridge.SHADOW_BOX)
	l := NewUILabel(&foundation.Rect{X: 10, Y: 10, Width: 100, Height: 30}, "first")
	if l.Text() != "first" {
		t.Fatalf("Text = %q, want first", l.Text())
	}
	panel.End()
	win.End()
	win.Show()
	settle := func() {
		for i := 0; i < 10; i++ {
			fltk_bridge.Wait(0.02)
		}
	}
	settle()
	if painted == 0 {
		t.Skip("the window is not drawn in this environment")
	}

	for name, change := range map[string]func(){
		"SetText":      func() { l.SetText("second") },
		"SetTextColor": func() { l.SetTextColor(0xFF000000) },
		"SetFontSize":  func() { l.SetFontSize(18) },
		"SetAlignment": func() { l.SetAlignment(fltk_bridge.ALIGN_LEFT) },
		"ApplyStyle":   func() { l.ApplyStyle(DefaultLabelStyle()) },
	} {
		before := painted
		change()
		settle()
		if painted == before {
			t.Errorf("%s did not repaint the background", name)
		}
	}
}
