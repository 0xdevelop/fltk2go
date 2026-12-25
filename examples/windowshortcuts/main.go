//go:build ignore

package main

import (
	"runtime"

	"examples/windowshortcuts"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/theme"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := uikit.NewUIWindow(720, 420, "Window Shortcut Example")
	content := windowshortcuts.BuildView(win.RootView())
	win.OnShortcut(windowshortcuts.SearchShortcut, content.FocusSearch)

	win.Show()
	if raw := content.Terminal.Raw(); raw != nil {
		raw.TakeFocus()
	}
	fltk2go.Run()
}
