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

业务提交先在本机跑 `./build.sh`，通过后提交并同步 `main`。在干净且与远端一致的 `main` 运行一次 `./release.sh` 或 `./git_tag.sh`。两者使用同一个升版入口，只向 `main` 推送配置版本和本版 changelog。升版提交标题是 `Prepare release vX.Y.Z_YYYY-MM-DD_HH:MM:SS_UTC`，只表示申请发版。旧标题 `Release:--: v...` 仍可恢复。是否发布成功，以回读 GitHub Latest、最高正式标签和 `latest` 为准。changelog 从远端 `latest` 起算，只略过完整匹配的新旧升版标题。后续由 Actions 独立完成，可以关机。

1. `PreBuild` 分别在 macOS、Windows、Linux amd64 和 Linux arm64 原生编译 FLTK。各平台直接写回自己的静态库、配置、清单和 cgo，校验共享头文件。遇到业务提交或不一致的头文件立即停止，保留已成功的库提交。无需中转 artifact。
2. `Prepare` 锁定四端写回后的同一提交和 FLTK 上游版本。`Build` 按平台复核静态库、执行测试、分别打正式包和测试包。正式包使用 Go 的 `release` 构建标签关闭调试服务。两个 universal DMG、六个 ZIP 逐个检查架构、源码提交和构建模式，上传草稿后下载比对。
3. 八个包全部通过才公开 Release 和版本标签。回读 GitHub Latest 和最高正式标签后更新 `latest`，再按实际成功版本保留两版。三处都核对成功后，只删除本仓发布流程生成、版本不高于成功版本且对应运行已结束的草稿。人工草稿、仍在运行、将来版本和核对不清的草稿都保留。草稿清理失败不影响已经发布的结果，可用 `cleanup` 补跑。下一次开发前用 `git pull --ff-only` 取回线上写入的库。

默认用 GitHub 托管机。自托管 Mac 需有 `self-hosted`、`macOS`、`ARM64` 标签并装好 Xcode 工具、CMake、create-dmg、gh、jq。设置仓库变量 `USE_SELF_HOSTED_MAC=true` 后，SDK 和示例打包都走该机器。普通 PR 测试继续用托管机。

排队失败且确认未拿到 runner 时，`Requeue` 自动只重排失败作业，发版上限 40 次，普通测试上限 4 次。Actions 列表里的标题写成 `Release_Build #60 · 第 4 次 · success · 无需重排` 或 `Release_Build #60 · 第 1 次 · failure · 检查是否重排`，用上游工作流名、运行序号、次数和结论。取消、跳过、升版提交跳过 `Test` 和次数用尽都会写明原因。标题不表示已经重排，实际结果看作业日志。`Requeue` 靠运行的 `name` 区分 `Test`，`test.yml` 不宜另设 `run-name`。编译、测试和验包失败保留错误。临时故障排除后在 Actions 原运行选择 **Re-run failed jobs**。本机已有 gh 时也可以运行 `./release.sh --resume [run-id]`。不带编号时取最近一次推送触发的发布。原提交之后出现其他代码时拒绝续跑。

手动运行 `Release_Build` 时，`full` 可补跑完整发布，`prebuild` 仅编译检查 SDK，`release` 和 `test` 只打指定包，`verify` 本次跑完整验包且不上传，`latest` 修复已发布版本的别名，`cleanup` 单独清理。代码出错保留版本号，修复后发下一版。

发布参数见 [release.json](.github/release.json)，由已安装 xjb-coding 的 `scripts/release/render.mjs` 在临时目录生成后对照合并。开发本仓无需安装插件，项目专属编译和写回集中在 [fltk.sh](.github/scripts/fltk.sh)。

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
