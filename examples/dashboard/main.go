//go:build ignore

package main

import (
	"runtime"

	"examples/dashboard"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(708, 532, "Dashboard")
	root := win.RootView()

	dashboard.BuildView(root)

	win.Show()
	fltk2go.Run()
}
