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

`fltk2go` 根包另外导出三个函数：`Lock` 与 `Unlock` 用于从其他 goroutine 回到 GUI 线程，`Version` 与 `FltkVersion` 返回库版本和所绑定的 FLTK 版本。
