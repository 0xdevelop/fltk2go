//go:build ignore

package main

import (
	"runtime"

	"examples/closabletabs"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/theme"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())
	fltk_bridge.EnableTooltips()
	fltk_bridge.SetTooltipDelay(0.2)

	win := uikit.NewUIWindow(760, 460, "Closable TabView Example")
	closabletabs.BuildView(win.RootView())

	win.Show()
	fltk2go.Run()
}
