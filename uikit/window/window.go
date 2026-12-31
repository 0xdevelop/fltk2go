package window

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/screen"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

type UIWindow struct {
	raw            *fltk_bridge.Window
	root           *view.UIView
	closed         bool
	onClose        func()
	onCloseRequest func() bool
	shortcuts      []windowShortcut
}

type windowShortcut struct {
	shortcut int
	handler  func()
}

func NewUIWindow(width, height int, title string) *UIWindow {
	sSize := screen.GetScreenSize()
	aRect := &foundation.Rect{X: sSize.Width/2 - width/2, Y: sSize.Height/2 - height/2, Width: width, Height: height}

	return NewWindowWithRect(aRect, title)
}

func NewWindowWithRect(rect *foundation.Rect, title string) *UIWindow {
	sSize := screen.GetScreenSize()
	if rect == nil {
		rect = &foundation.Rect{X: sSize.Width/2 - screen.DefaultWindowSize.Width/2, Y: sSize.Height/2 - screen.DefaultWindowSize.Height/2, Width: 800, Height: 600}
	}
	if rect.Width <= 0 {
		rect.Width = 800
	}
	if rect.Height <= 0 {
		rect.Height = 600
	}

	win := fltk_bridge.NewWindowWithPosition(rect.X, rect.Y, rect.Width, rect.Height, title)
	win.Resizable(win)
	if _, themed := theme.Current(); themed {
		win.SetColor(fltk_bridge.Color(theme.Color(theme.Background)))
	}

	u := &UIWindow{
		raw:  win,
		root: &view.UIView{},
	}
	win.SetCallback(func() { u.RequestClose() })
	win.SetEventHandler(func(event fltk_bridge.Event) bool {
		if event != fltk_bridge.SHORTCUT {
			return false
		}
		return u.dispatchShortcut(fltk_bridge.TestShortcut)
	})

	u.root.BindHost(win)

	return u
}

func (w *UIWindow) RootView() *view.UIView {
	if w == nil {
		return nil
	}
	return w.root
}

func (w *UIWindow) Show() {
	if w == nil || w.raw == nil {
		return
	}
	w.raw.Show()
}

// Hide conceals the window without destroying it. Show brings the same window back.
// Close, not Hide, ends the window lifecycle.
func (w *UIWindow) Hide() {
	if w == nil || w.raw == nil || w.closed {
		return
	}
	w.raw.Hide()
}

func (w *UIWindow) SetResizable(resizable bool) {
	if w == nil || w.raw == nil {
		return
	}
	if resizable {
		w.raw.Resizable(w.raw)
	} else {
		w.raw.Resizable(nil)
	}
}

func (w *UIWindow) Raw() *fltk_bridge.Window {
	if w == nil {
		return nil
	}
	return w.raw
}

// OnShortcut registers a keyboard command for the window. It runs only if the focused
// control does not handle the key. Registering a shortcut again replaces its command.
func (w *UIWindow) OnShortcut(shortcut int, handler func()) {
	if w == nil || w.closed || shortcut == 0 || handler == nil {
		return
	}
	for i := range w.shortcuts {
		if w.shortcuts[i].shortcut == shortcut {
			w.shortcuts[i].handler = handler
			return
		}
	}
	w.shortcuts = append(w.shortcuts, windowShortcut{shortcut: shortcut, handler: handler})
}

func (w *UIWindow) dispatchShortcut(matches func(int) bool) bool {
	if w == nil || w.closed || matches == nil {
		return false
	}
	for _, shortcut := range w.shortcuts {
		if matches(shortcut.shortcut) {
			shortcut.handler()
			return true
		}
	}
	return false
}

// OnClose sets a function that runs once when the window closes, whether through
// Close or by the user.
func (w *UIWindow) OnClose(callback func()) {
	if w == nil || w.closed {
		return
	}
	w.onClose = callback
}

// OnCloseRequest sets a function that runs when the user closes the window or
// RequestClose is called. Return false to keep the window open. Close does not call
// it.
func (w *UIWindow) OnCloseRequest(callback func() bool) {
	if w == nil || w.closed {
		return
	}
	w.onCloseRequest = callback
}

// RequestClose closes the window unless OnCloseRequest refuses. It reports whether
// the window is closed.
func (w *UIWindow) RequestClose() bool {
	if w == nil || w.closed {
		return true
	}
	if w.onCloseRequest != nil && !w.onCloseRequest() {
		return false
	}
	w.Close()
	return true
}

// Close hides and destroys the native window. It is safe to call repeatedly.
// The window must be recreated after Close; Raw returns nil once closed.
func (w *UIWindow) Close() {
	if w == nil || w.closed {
		return
	}
	w.closed = true
	raw := w.raw
	w.raw = nil
	callback := w.onClose
	w.onClose = nil
	w.onCloseRequest = nil
	w.shortcuts = nil
	if raw != nil {
		raw.Hide()
		raw.Destroy()
	}
	if callback != nil {
		callback()
	}
}

// IsClosed reports whether the window is closed.
func (w *UIWindow) IsClosed() bool { return w == nil || w.closed }
