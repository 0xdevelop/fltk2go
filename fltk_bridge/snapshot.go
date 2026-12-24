package fltk_bridge

/*
#include <stdlib.h>
#include "snapshot.h"
*/
import "C"
import (
	"errors"
	goimage "image"
	"unsafe"
)

// ErrCaptureFailed is returned when a widget has no size, has no window, or
// the platform cannot render it off screen.
var ErrCaptureFailed = errors.New("widget cannot be captured")

// CaptureWidget draws a widget and its children off screen. It reads no screen
// content, so it needs no screen recording permission and works while the
// window is covered. The image is larger than the widget on high-DPI displays.
//
// Call it on the UI thread.
func CaptureWidget(w Widget) (*goimage.NRGBA, error) {
	if w == nil || !w.getWidget().exists() {
		return nil, ErrDestroyed
	}
	return captureWidget(w.getWidget().ptr())
}

// CaptureWindow is CaptureWidget for the top-level window that contains w.
func CaptureWindow(w Widget) (*goimage.NRGBA, error) {
	if w == nil || !w.getWidget().exists() {
		return nil, ErrDestroyed
	}
	top := C.go_fltk_Widget_top_window(w.getWidget().ptr())
	if top == nil {
		return nil, ErrCaptureFailed
	}
	return captureWidget(top)
}

func captureWidget(w *C.Fl_Widget) (*goimage.NRGBA, error) {
	var width, height C.int
	pixels := C.go_fltk_Widget_capture(w, &width, &height)
	if pixels == nil {
		return nil, ErrCaptureFailed
	}
	defer C.free(unsafe.Pointer(pixels))
	img := goimage.NewNRGBA(goimage.Rect(0, 0, int(width), int(height)))
	copy(img.Pix, unsafe.Slice((*byte)(unsafe.Pointer(pixels)), len(img.Pix)))
	return img, nil
}
