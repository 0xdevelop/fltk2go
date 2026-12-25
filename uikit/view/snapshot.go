package view

import (
	"image"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
)

// Snapshot renders the view and its subviews off screen. A root view renders
// its window. It needs no screen recording permission and works while the
// window is covered. Call it on the UI thread.
func (v *UIView) Snapshot() (*image.NRGBA, error) {
	if v == nil {
		return nil, fltk_bridge.ErrDestroyed
	}
	if v.raw != nil {
		return fltk_bridge.CaptureWidget(v.raw)
	}
	if host, ok := v.host.(fltk_bridge.Widget); ok {
		return fltk_bridge.CaptureWidget(host)
	}
	return nil, fltk_bridge.ErrDestroyed
}

// AutomationScreenshot renders a registered view, or the whole window that
// contains it when window is true.
func AutomationScreenshot(id string, window bool) (*image.NRGBA, error) {
	if id == "" {
		return nil, ErrAutomationIDRequired
	}
	v, ok := AutomationLookup(id)
	if !ok {
		return nil, ErrAutomationNodeNotFound
	}
	if window && v.raw != nil {
		return fltk_bridge.CaptureWindow(v.raw)
	}
	return v.Snapshot()
}
