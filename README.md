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
┌─────────────────────────────────────────────────────────────┐
│  编写层（两种写法，共用同一套 uikit 语义）                  │
│                                                             │
│    Go                        TypeScript                     │
│    直接调用 uikit            构建期由 uikit_generator       │
│                              翻译成同样的 Go 调用           │
├─────────────────────────────────────────────────────────────┤
│  uikit          控件语义层：窗口、控件、布局、主题、事件    │
├─────────────────────────────────────────────────────────────┤
│  fltk_bridge    C ABI 与 cgo，回调按 id 表分发              │
├─────────────────────────────────────────────────────────────┤
│  FLTK 1.4.5     静态链接。macOS 走 Quartz，Windows 走 GDI+，│
│                 Linux 走 Xlib                               │
└─────────────────────────────────────────────────────────────┘
```

**分层规矩**

- 渲染、布局、动画、逐帧计算全部在原生侧。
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

## 功能状态

| 功能 | 状态 |
|---|---|
| uikit 控件、主题、桌面能力 | 可用 |
| 系统托盘、应用事件 | 可用。`appevent` 的两个回调只在 macOS 触发 |
| TypeScript 声明界面，构建期生成 Go | 可用 |
| 调试自动化（HTTP、MCP、截图、对话框） | 可用，仅限调试构建 |
| 运行时执行脚本（`quickjs_bridge`） | 实验，未接到 uikit |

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
| `cmd/uikit_generate` | 把 TypeScript 界面声明翻译成 Go |
| `ts_view/`、`uikit_catalog/`、`uikit_generator/` | TypeScript 声明库、控件目录、生成器 |
| `examples/` | 示例，每个都能独立运行 |
| `docs/` | 运行、自动化、API 文档 |

---

## 快速上手

需要 Go 1.26.10 以上和 C++ 编译器。Windows 请用 MSYS2 的 mingw64 工具链。基于 UCRT 的 gcc 无法链接自带的静态库，会报 `undefined reference to __imp__setjmp`。各平台的安装方法见[运行说明](docs/RUNNING.md)。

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

### 发布示例与 SDK

合并到 `main` 后执行一次 `./git_tag.sh`。它和 `./release.sh` 是同一个入口：在本机只触发 Actions 的 `Release_Build`，不改文件，之后可以关机。指定版本用 `./git_tag.sh vX.Y.Z`，不写就自动加一。需要登录过 `gh` 且有写权限，也可以在 Actions 页面手动运行。

| 步骤 | 做什么 | 失败后 |
|---|---|---|
| PreBuild | 四个平台各自编译 FLTK 静态库，有变化才提交到 `main` | 没有版本变化，已提交的静态库保留 |
| Pin | 核对四份静态库来自同一份 FLTK，定下要构建的提交和版本号 | 没有版本变化 |
| Build | 四个平台测试、打正式包和测试包、检查包内容 | 没有版本变化 |
| Release | 建草稿并传完 8 个包；`git_tag.sh` 写版本号和 changelog、提交、打标签，和 `latest` 一次推送；最后公开草稿 | 推送前失败没有版本变化，留下的草稿下次发同一版本时重建；推送后失败，重跑就接着公开 |
| RemoveOldRelease | 只保留最近两个版本 | 不影响发版结果 |

- **失败后怎么办**：临时故障在原运行点 **Re-run failed jobs**；代码有错就修好合并，再执行一次 `./git_tag.sh`，仍用同一个版本号。
- **发版期间不要往 `main` 合并**。构建开始后有新提交，最后的推送会被拒绝。这时要重新执行 `./git_tag.sh`，只重跑失败的任务没有用。
- **只演练**：在 Actions 页面勾选 `dry_run`，四个平台照常编译、测试和打包，不提交、不打标签、不发布，fork 上也能用。
- 安装包里记录的提交是版本提交的前一个，两者只差版本号和 changelog。
- **最后一步，核对线上线下一致**：Release 公开后，在本机 `main` 依次执行。本机的 `origin` 是 fork 时，先同步 fork 再拉取。

  ```shell
  git pull --ff-only
  git fetch https://github.com/0xdevelop/fltk2go.git --tags --force   # latest 会移动，不加 --force 拉不下来
  git log -1 --format='%H %D'
  git ls-remote https://github.com/0xdevelop/fltk2go.git refs/heads/main
  ```

  后两行应是同一个提交，并同时列出 `main`、`origin/main`、新版本标签和 `latest`。`config/config.go` 的版本号和 GitHub 上的 Latest 也应是这个版本。

`release.sh` 负责串联，开头几行是本仓配置；`git_tag.sh` 只在全部通过后收尾；fltk2go 特有的编译、测试和打包在 [fltk.sh](.github/scripts/fltk.sh)。

Mac 没排到机器时，`requeue.yml` 只重排没排到的任务：第 1、3、5、7 次用 GitHub 官方机器，第 2、4、6、8 次用自建机器，自建机器 2 分钟没接单就当它不可用，换回官方。执行失败或断线的不重排。自建机器需要 `self-hosted`、`macOS`、`ARM64` 标签，并装好 Xcode 命令行工具和 Homebrew，缺 CMake、create-dmg 时会自动安装；它打出的 DMG 没有安装窗口的背景图和图标摆放。

修改发版脚本后执行 `python3 .github/scripts/test_release.py` 和 `python3 .github/scripts/test_requeue.py`。

---

## 图表

`uikit/chart` 提供柱状图、折线图、面积图和环形图，支持多系列、图例和悬停查看数值。绘制和悬停都在原生侧完成。

```go
c := chart.NewUIChart(&foundation.Rect{X: 24, Y: 24, Width: 480, Height: 240}, chart.Line)
c.SetCategories([]string{"周一", "周二", "周三"})
c.SetSeries(
	chart.Series{Name: "上传", Values: []float64{12, 18, 9}},
	chart.Series{Name: "下载", Values: []float64{30, 26, 41}},
)
```

- 默认配色按固定顺序分配，相邻颜色对色觉障碍读者也可区分，并随主题切换。最多 8 个系列
- 缺失的数据用 `math.NaN()`，折线会在此断开
- `Table()` 返回数据表文本，自动化快照里也能读到

`uikit/gridview` 按行列排布控件并随窗口缩放，`uikit/segmentedcontrol` 是单选分段控件。示例见 `examples/dashboard`。

---

## TypeScript 声明界面

界面可以用 TypeScript 声明，构建期翻译成调用 uikit 的普通 Go 代码。运行时没有脚本引擎，发布的程序里也没有 TypeScript。开发机需要 [bun](https://bun.sh)，只使用已生成代码的人不需要。

```shell
# 写出声明库，供编辑器补全和声明文件引用
go run github.com/0xdevelop/fltk2go/cmd/uikit_generate -install ui/fltk2go
```

```ts
// ui/settings.ts
import { button, slider, window } from "./fltk2go/index.ts";

export default window({ id: "settings", title: "Settings", width: 400, height: 200 }, [
  slider({ id: "volume", x: 24, y: 24, width: 320, height: 24, maximumValue: 100, onChange: "VolumeChanged" }),
  button({ id: "save", x: 24, y: 72, width: 120, height: 36, title: "Save", variant: "primary", onTap: "Save" }),
]);
```

```shell
go run github.com/0xdevelop/fltk2go/cmd/uikit_generate -package ui -out ui/settings.go ui/settings.ts
```

生成的代码包含 `BuildSettings(parent, handlers)`、每个控件的字段，以及接口 `SettingsHandlers`。事件由 Go 方法实现，缺少方法或参数不对时编译失败。坐标都相对窗口左上角，放在容器里的控件也一样。完整示例见 `examples/declarative`。

可用的控件、属性和事件由 `uikit_catalog` 统一定义，目前有 `label`、`button`、`textField`、`checkbox`、`toggle`、`slider`、`progress`、`dropdown`、`textView`、`group`、`scrollView`、`stackView`、`gridView`、`segmentedControl`、`chart`。增加控件时只改这个目录，再运行 `go generate ./ts_view`。

在运行时执行脚本仍是实验。`quickjs_bridge` 目前能在 macOS 上求值、编译字节码和注册宿主函数，还没有接到 uikit。Linux、Windows 默认不编译它，需先运行 `./build_libs.sh quickjs-ng`，再加 `-tags fltk2go_quickjs`，这两个平台也还没有跑通。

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
