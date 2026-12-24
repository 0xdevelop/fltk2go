//go:build ignore

package main

import (
	"runtime"

	"examples/slider_progress"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(712, 440, "Slider & Progress Example")
	root := win.RootView()

	slider_progress.BuildView(root)

	win.Show()
	fltk2go.Run()
}
