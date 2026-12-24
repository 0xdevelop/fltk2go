# fltk2go

![Go Version](https://img.shields.io/badge/Go-1.26.10+-00ADD8?style=flat&logo=go)
![FLTK](https://img.shields.io/badge/FLTK-1.4.5-blue)

用 Go 写跨平台原生 GUI 的 SDK。底层用 CGo 绑定 C++ FLTK，上层提供类 iOS UIKit 的 API：`addSubview` 加块回调。

产物是单个原生可执行文件，不带浏览器引擎，无运行时依赖。

* Use FLTK like the Cocoa Framework for iOS/Mac.
* [FLTK Resource Doc](https://www.fltk.org/doc-1.4/index.html)

---

## 架构

```text
┌────────────────────────────────────────────────────────────┐
│  编写层（两种写法，共用同一套语义，互不分叉）               │
│                                                             │
│    纯 Go（已交付）              TypeScript（开发中）         │
│    直接调 uikit                 bun 打包 → 字节码 → 内嵌     │
└──────────┬──────────────────────────────┬──────────────────┘
           │                              │
           │                     ┌────────▼────────┐
           │                     │  js_host        │  解释器宿主
           │                     │  js_uikit       │  绑定面
           │                     └────────┬────────┘
           │                              │  绑定面由 uikit_catalog
           │                              │  单一事实源生成，不手抄
┌──────────▼──────────────────────────────▼──────────────────┐
│  uikit          控件语义层：窗口、控件、布局、事件           │
├─────────────────────────────────────────────────────────────┤
│  fltk_bridge    C ABI 与 cgo，回调按 id 表分发               │
├─────────────────────────────────────────────────────────────┤
│  FLTK 1.4.5     静态链接。macOS 走 Quartz，Windows 走 GDI+， │
│                 Linux 走 Xlib                                │
└─────────────────────────────────────────────────────────────┘
```

图中的 `js_host`、`js_uikit` 是待实现的运行时层，目前尚无对应包。

**分层规矩**

- 渲染、布局、动画、逐帧计算全部在原生侧。脚本只在用户操作发生时被叫醒，不参与每一帧。
- `*_bridge` 包只做 cgo 与 C 类型转换，里面不出现任何脚本值。
- 两种写法共用同一套 uikit 语义，不允许长出第二套控件行为。

**实测基线**（macOS arm64，一个标签加一个按钮的最小应用）

| 项 | fltk2go | 同机同口径的 Electron |
|---|---|---|
| 分发体积 | 8.4 MB | 288 MB |
| 启动到窗口可显示 | 112～142 ms | 295～304 ms |
| 物理内存 | 26 MB | 78～110 MB |
| 进程数 | 1 | 5 |

---

## 目录

| 目录 | 职责 |
|---|---|
| `uikit/` | 控件语义层，按控件分子包。`uikit/theme` 是主题 |
| `fltk_bridge/` | C ABI 与 cgo 绑定 |
| `foundation/` | `Rect` 等基础值类型 |
| `libs/` | 各平台预编译静态库与产物清单 |
| `fltk_build/` | 构建 FLTK 静态库 |
| `libs_build/` | 构建 FLTK 之外的原生库 |
| `examples/` | 示例，每个都能独立运行 |
| `docs/` | 运行、自动化、API 文档 |

---

## 快速上手

```shell
go get github.com/0xdevelop/fltk2go@latest
```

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
	// 必需：绑定主线程。GUI 调用被调度到别的 OS 线程会崩。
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

控件从 `uikit/<控件>` 子包引入，也可以从 `uikit` 门面包统一引入。

---

## 主题

```go
theme.Apply(theme.Light())   // 在创建窗口和控件之前调用
theme.Apply(theme.Dark())    // 运行中随时切换，已有控件自动跟随
```

主题按用途给颜色命名，例如 `theme.Accent`、`theme.Danger`。控件记录的是用途，不是固定颜色，所以切换时不需要逐个更新。

- 自定义主题：复制 `theme.Light()` 或 `theme.Dark()`，改需要的颜色和圆角。在测试里调用 `Validate`，可以发现看不清的文字配色
- 取色：`theme.Color(theme.Accent)` 的结果可以传给任何 uikit 颜色方法
- 层级：`button.SetVariant` 区分主要、次要、危险和无边框按钮，`label.StyleFor` 区分标题、正文和说明，`group.NewUICard` 划分区域
- 不调用 `Apply` 时，控件保持原来的外观
- 主题占用 FLTK 留给应用的 16 个颜色编号（16–31）。应用自己也用这些编号时，不要启用主题

示例见 `examples/theme`。

---

## 桌面能力

| 包 | 能力 |
|---|---|
| `uikit/dialog` | 系统文件对话框 `OpenFile`、`OpenFiles`、`OpenDirectory`、`SaveFile`，用户取消时返回 `ErrCancelled`。另有消息、最多三个选项的选择、文本与密码输入、颜色选择 |
| `uikit/clipboard` | 读写剪贴板文本。读取用回调返回结果，因为 Linux 上内容可能稍后才到 |
| `uikit/timer` | `After` 执行一次，`Every` 重复执行，都可以用 `Stop` 取消 |
| `uikit/combobox` | 可以输入也可以选择的组合框 |

示例见 `examples/desktop`。

界面只能在主线程上修改。从其他 goroutine 更新界面时，先在主线程调用一次 `fltk2go.Lock()`，再用 `fltk2go.RunOnMain`：

```go
fltk2go.Lock() // 在 fltk2go.Run 之前

go func() {
	result := download()
	fltk2go.RunOnMain(func() { title.SetText(result) })
}()
```

---

## 运行示例

```shell
cd examples
go run .                      # 聚合入口：左侧选择示例，右侧预览
go run ./counter/main.go      # 单个示例，可在 IDE 里断点调试
```

---

## 构建原生库

```shell
./build_fltk.sh               # FLTK 静态库
./build_libs.sh quickjs-ng    # FLTK 之外的原生库
```

产物落在 `libs/<库名>/<系统>/<架构>/`，每份带一个清单文件，记录上游版本与构建信息。

发版跑 `./release.sh`。它先触发线上 `FLTK_Prebuild`。各平台编完后，直接把该平台的 `libs/fltk` 目录、共享头文件和对应 cgo 提交并推到 `main`。四端都推完、钉住同一个提交并核对后，再调用现有的 `./git_tag.sh`。`git_tag.sh` 本身不改。

---

## TypeScript 支持边界

TypeScript 目前是三块各自独立的实验，没有接成一条能跑应用的链路。运行应用用上面的 Go 入口。

运行时走解释器，还是构建期把声明翻译成 Go，两条都没有最终拍板。在拍板之前，三块保持现状，不合并，也不互相接线。

| 层 | 今天能做 | 今天不能做 |
|---|---|---|
| 生成器 `ts_view` → `uikit_declaration` → `uikit_generator` | 构建期把一个窗口的 `label`、`button` 声明翻译成普通的 uikit 调用。事件写成 Go 方法名，缺方法在 Go 编译期失败 | 没有面向应用的 CLI。不接受 `label`、`button` 以外的控件 |
| 控件目录 `uikit_catalog` | 描述 12 个控件：`label`、`button`、`textField`、`checkbox`、`toggle`、`slider`、`progress`、`dropdown`、`textView`、`group`、`scrollView`、`stackView`。一致性测试核对构造函数、setter、事件方法是否还在 | 没有被生成链或运行时引用。描述了不等于能生成，也不等于能在脚本里用 |
| QuickJS 桥 `quickjs_bridge` | 在 macOS 上求值、编译字节码、注册宿主函数、建句柄类和句柄对象。句柄槽里存的是整数编号，不是指针 | `js_host`、`js_uikit` 这两个包不存在。Linux、Windows 默认不编译，需先 `./build_libs.sh quickjs-ng`，再用 `-tags fltk2go_quickjs` 打开，且这两端还没有跑通 |

依赖管理与打包只支持 bun，不支持 npm、yarn、pnpm，也不需要 Node.js 运行时。依赖浏览器 API 的代码（`document`、DOM、React/Vue 的渲染部分）不能用，二进制里没有浏览器。渲染、布局、动画、逐帧计算留在原生侧。

---

## 调试自动化

给 agent 和测试用的语义化控件通道，不靠屏幕坐标点击。只在设置 `FLTK2GO_AUTOMATION_DEBUG=1` 时启动；用 `-tags release` 构建会编进一个禁用桩，发布版无法暴露该服务。

```shell
FLTK2GO_AUTOMATION_DEBUG=1 go run .
curl -s http://127.0.0.1:8765/debug/automation/snapshot
```

给控件加稳定 ID：

```go
startButton.View().
	SetAutomationID("app.start").
	SetAutomationName("Start mapping")
```

接口清单、MCP 用法、agent 工作流见 [`docs/AUTOMATION_AGENT_GUIDE.md`](docs/AUTOMATION_AGENT_GUIDE.md)。

---

## 文档

- [运行说明](docs/RUNNING.md) — 环境、运行、测试、常见问题
- [Agent 自动化指南](docs/AUTOMATION_AGENT_GUIDE.md)
- [Playwright 接入](docs/PLAYWRIGHT_INTEGRATION.md)
- [API 文档](docs/API_DOCUMENTATION.md)

---

## 许可

fltk2go 以 BSD-3 发布，见 [LICENSE](LICENSE)。

底层 FLTK 采用 LGPL 加静态链接豁免：静态链接不构成衍生作品，不要求公开应用源码。若修改 FLTK 本身，改动须按 LGPL 提供。本仓库对 FLTK 的唯一改动是 `fltk_build/fltk-1.4.patch`，已随仓库公开。使用本库的程序需声明用到了 FLTK。
