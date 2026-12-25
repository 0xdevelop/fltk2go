# API 入口

fltk2go 的使用者入口是 Go。窗口用 `window.NewUIWindow` 创建，事件循环用 `fltk2go.Run` 进入。控件从 `uikit/<控件>` 子包引入。

下面这段与 `examples/counter` 的入口相同：创建窗口，放入一个标签和一个按钮，点击按钮后标签文本递增。

```go
package main

import (
	"runtime"
	"strconv"

	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/window"
)

func main() {
	// GUI 调用必须留在创建它的 OS 线程上。
	runtime.LockOSThread()

	win := window.NewUIWindow(600, 400, "Counter")
	root := win.RootView()

	title := label.NewUILabel(&foundation.Rect{X: 20, Y: 20, Width: 560, Height: 40}, "Clicked 0 count")
	btn := button.NewUIButton(&foundation.Rect{X: 20, Y: 80, Width: 160, Height: 44}, "点我 +1")

	count := 0
	btn.OnTouchUpInside(func() {
		count++
		title.SetText("Clicked " + strconv.Itoa(count) + " count")
	})

	root.AddSubview(title)
	root.AddSubview(btn)

	win.Show()
	fltk2go.Run()
}
```

调用顺序固定为四步：

1. `main` 里先调用 `runtime.LockOSThread()`，再创建任何控件。
2. 初始界面在同一条线程上建完。
3. 调用 `win.Show()`。
4. 调用 `fltk2go.Run()` 进入事件循环。`Run` 返回进程退出码。

`fltk2go` 根包另外导出：`RunOnMain` 把函数送到 GUI 线程执行，供其他 goroutine 更新界面，使用前先在主线程调用一次 `Lock`。`Lock` 与 `Unlock` 管理 FLTK 锁，本身不会把调用送回 GUI 线程。`Version` 与 `FltkVersion` 返回库版本和所绑定的 FLTK 版本。`RunUntilQuit` 与 `Quit` 用于最后一扇窗口隐藏后仍要处理事件的应用。使用托盘或 `RunUntilQuit` 时，在创建窗口前调用 `fltk2go.Lock()`。`LockOSThread` 不能代替它。

## 系统托盘

托盘在 `uikit/tray`。它不是窗口内控件。`UIMenuBar` 和 `UIContextMenu` 仍然只属于窗口。

```go
status, err := tray.NewUISystemTray(iconPNG)
if err != nil {
	return err
}
defer status.Close()

if err := status.SetTooltip("应用"); err != nil {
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
appevent.OnReopen(func() { win.Show() })
appevent.OnQuit(func() { fltk2go.Quit() })
fltk2go.RunUntilQuit()
```

`NewUISystemTray` 在图标不是 PNG、平台没有托盘宿主或注册失败时返回错误，并且不留下半成品。`SetIcon` 失败时保留原图标。`Close` 只释放这个托盘，重复调用安全。

`fltk2go.Run` 的行为不变：最后一扇窗口关闭后返回。需要关窗后继续留在托盘时，改用 `RunUntilQuit`。`Quit` 不结束进程。

`RunUntilQuit` 在调用方执行 `Quit`，或 FLTK 置位 `program_should_quit` 时返回。进入循环前已经调用的 `Quit` 会保留。循环返回时消费这次请求并清除该标志，之后可以再次进入。macOS 上，未订阅 `OnQuit` 时，系统退出走 FLTK 原来的 `applicationShouldTerminate:`。FLTK 只在确认已经没有剩余窗口后才置位 `program_should_quit`；窗口拒绝关闭时，这个标志不会置位，`RunUntilQuit` 继续等待。只订阅 `OnReopen` 不会拦截退出。订阅 `OnQuit` 期间，退出请求交给回调，由调用方决定是否 `Quit`；回调里不调用 `Quit` 时，循环继续。取消 `OnQuit` 后，退出菜单项恢复订阅前的目标和动作，本包安装的退出事件处理函数被移除。SDK 不恢复其他代码后来装上的处理函数。

## 应用事件

`appevent.OnReopen` 和 `appevent.OnQuit` 与托盘无关，没有创建托盘时也可以注册。在窗口显示之后注册。

macOS 上，Dock 重新打开触发 `OnReopen`。订阅 `OnQuit` 后，应用菜单退出、Dock 退出和系统要求退出触发 `OnQuit`，不会被当成普通关窗吞掉。回调里由调用方决定显示窗口或调用 `Quit`。尚未订阅时传 nil 没有副作用。取消订阅后，退出菜单项恢复订阅前的目标和动作。Windows 和 Linux 目前不会触发这两个回调。

完整示例见 `examples/tray`。
