//go:build ignore

package main

import (
	"fmt"
	"os"
	"runtime"

	"examples/tray"
	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/uikit/appevent"
	"github.com/0xdevelop/fltk2go/uikit/menubar"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	uiTray "github.com/0xdevelop/fltk2go/uikit/tray"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	if err := runTray(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func runTray() error {
	runtime.LockOSThread()
	theme.Apply(theme.Light())
	if !fltk2go.Lock() {
		return fmt.Errorf("FLTK lock failed")
	}
	defer fltk2go.Unlock()

	win := window.NewUIWindow(480, 240, "System Tray")
	tray.BuildView(win.RootView())

	status, err := uiTray.NewUISystemTray(tray.IconPNG())
	if err != nil {
		return err
	}
	defer status.Close()

	if err := status.SetTooltip("fltk2go tray"); err != nil {
		return err
	}
	status.OnClick(func() { win.Show() })
	if err := status.SetMenu([]menubar.MenuItem{
		{Title: "显示窗口", Callback: func() { win.Show() }},
		{Title: "-"},
		{Title: "退出", Callback: func() { fltk2go.Quit() }},
	}); err != nil {
		return err
	}

	win.OnCloseRequest(func() bool {
		win.Hide()
		return false
	})

	win.Show()
	// 应用事件要在窗口显示、系统菜单就绪之后注册。
	appevent.OnReopen(func() { win.Show() })
	appevent.OnQuit(func() { fltk2go.Quit() })
	fltk2go.RunUntilQuit()
	return nil
}
