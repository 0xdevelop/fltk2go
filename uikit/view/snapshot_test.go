package view_test

import (
	"errors"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/view"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestSnapshot(t *testing.T) { guitest.Run(t, testSnapshot) }

func testSnapshot(t *testing.T) {
	win := window.NewWindowWithRect(&foundation.Rect{Width: 300, Height: 200}, "snapshot")
	defer win.Close()
	title := label.NewUILabel(&foundation.Rect{X: 10, Y: 10, Width: 120, Height: 30}, "hello")
	title.View().SetAutomationID("snapshot.title")
	win.RootView().AddSubview(title)

	root, err := win.RootView().Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	scale := root.Bounds().Dx() / 300
	if scale < 1 || root.Bounds().Dy() != 200*scale {
		t.Fatalf("root image is %v", root.Bounds())
	}
	control, err := view.AutomationScreenshot("snapshot.title", false)
	if err != nil {
		t.Fatal(err)
	}
	if got := control.Bounds(); got.Dx() != 120*scale || got.Dy() != 30*scale {
		t.Fatalf("control image is %v at scale %d", got, scale)
	}
	whole, err := view.AutomationScreenshot("snapshot.title", true)
	if err != nil || whole.Bounds() != root.Bounds() {
		t.Fatalf("window image: %v, %v", whole.Bounds(), err)
	}
}

func TestSnapshotErrors(t *testing.T) {
	if _, err := (*view.UIView)(nil).Snapshot(); !errors.Is(err, fltk_bridge.ErrDestroyed) {
		t.Fatalf("nil view: %v", err)
	}
	if _, err := (&view.UIView{}).Snapshot(); !errors.Is(err, fltk_bridge.ErrDestroyed) {
		t.Fatalf("unbound view: %v", err)
	}
	if _, err := view.AutomationScreenshot("", false); !errors.Is(err, view.ErrAutomationIDRequired) {
		t.Fatalf("empty id: %v", err)
	}
	if _, err := view.AutomationScreenshot("missing", false); !errors.Is(err, view.ErrAutomationNodeNotFound) {
		t.Fatalf("missing id: %v", err)
	}
}
