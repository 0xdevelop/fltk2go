//go:build ignore

package main

import (
	"runtime"

	"examples/declarative"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(640, 420, "Declarative UI")
	root := win.RootView()

	declarative.BuildView(root)

	win.Show()
	fltk2go.Run()
}
