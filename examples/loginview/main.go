//go:build ignore

package main

import (
	"runtime"

	"examples/loginview"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(400, 300, "Login Example")
	root := win.RootView()

	loginview.BuildView(root)

	win.Show()
	fltk2go.Run()
}
