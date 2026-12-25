//go:build ignore

package main

import (
	"runtime"

	"examples/tableview"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(808, 500, "Server Management")
	root := win.RootView()

	tableview.BuildView(root)

	win.Show()
	fltk2go.Run()
}
