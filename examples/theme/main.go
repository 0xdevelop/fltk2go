//go:build ignore

package main

import (
	"runtime"

	themeexample "examples/theme"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(708, 448, "Theme")
	root := win.RootView()

	themeexample.BuildView(root)

	win.Show()
	fltk2go.Run()
}
