//go:build ignore

package main

import (
	"runtime"

	"examples/input"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(800, 516, "Input Example")
	root := win.RootView()

	input.BuildView(root)

	win.Show()
	fltk2go.Run()
}
