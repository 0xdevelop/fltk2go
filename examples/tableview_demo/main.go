//go:build ignore

package main

import (
	"runtime"

	"examples/tableview_demo"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	runtime.LockOSThread()
	theme.Apply(theme.Light())

	win := window.NewUIWindow(808, 580, "表格视图演示")
	root := win.RootView()

	tableview_demo.BuildView(root)

	win.Show()
	fltk2go.Run()
}
