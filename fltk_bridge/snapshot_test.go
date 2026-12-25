package fltk_bridge

import (
	"errors"
	"image/color"
	"testing"

	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestCaptureDrawsWidgetAtItsOwnOrigin(t *testing.T) { guitest.Run(t, testCapture) }

func testCapture(t *testing.T) {
	win := NewWindow(200, 100)
	win.SetColor(ColorFromRgb(255, 255, 255))
	red := NewBox(FLAT_BOX, 120, 40, 50, 30)
	red.SetColor(ColorFromRgb(200, 10, 20))
	win.End()
	defer win.Destroy()

	// The window is never shown.
	img, err := CaptureWidget(red)
	if err != nil {
		t.Fatal(err)
	}
	b := img.Bounds()
	if b.Dx() < 50 || b.Dx()*30 != b.Dy()*50 {
		t.Fatalf("widget image is %v, want a multiple of 50x30", b)
	}
	for _, p := range [][2]int{{0, 0}, {b.Dx() / 2, b.Dy() / 2}, {b.Dx() - 1, b.Dy() - 1}} {
		wantColor(t, img.NRGBAAt(p[0], p[1]), color.NRGBA{R: 200, G: 10, B: 20, A: 255})
	}

	for _, shown := range []bool{false, true} {
		if shown {
			win.Show()
			Check()
		}
		checkWindowCapture(t, red)
	}
}

func checkWindowCapture(t *testing.T, red *Box) {
	t.Helper()
	img, err := CaptureWindow(red)
	if err != nil {
		t.Fatal(err)
	}
	scale := img.Bounds().Dx() / 200
	if scale < 1 || img.Bounds().Dy() != 100*scale {
		t.Fatalf("window image is %v, want a multiple of 200x100", img.Bounds())
	}
	wantColor(t, img.NRGBAAt(10*scale, 10*scale), color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	wantColor(t, img.NRGBAAt(140*scale, 50*scale), color.NRGBA{R: 200, G: 10, B: 20, A: 255})
}

func TestCaptureErrors(t *testing.T) { guitest.Run(t, testCaptureErrors) }

func testCaptureErrors(t *testing.T) {
	box := NewBox(FLAT_BOX, 0, 0, 0, 0)
	if _, err := CaptureWidget(box); !errors.Is(err, ErrCaptureFailed) {
		t.Fatalf("empty widget: %v", err)
	}
	if _, err := CaptureWindow(box); !errors.Is(err, ErrCaptureFailed) {
		t.Fatalf("widget without window: %v", err)
	}
	box.Destroy()
	Check() // FLTK deletes widgets on the next event loop pass.
	if _, err := CaptureWidget(box); !errors.Is(err, ErrDestroyed) {
		t.Fatalf("destroyed widget: %v", err)
	}
}

// wantColor allows for display color management.
func wantColor(t *testing.T, got, want color.NRGBA) {
	t.Helper()
	near := func(a, b uint8) bool { d := int(a) - int(b); return d <= 6 && d >= -6 }
	if !near(got.R, want.R) || !near(got.G, want.G) || !near(got.B, want.B) || got.A != 255 {
		t.Fatalf("color = %v, want about %v", got, want)
	}
}
