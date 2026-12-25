package main

import (
	"log"
	"os"
	"runtime"

	"github.com/0xdevelop/fltk2go"
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit/automation"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"

	example_auth "examples/auth"
	example_closabletabs "examples/closabletabs"
	example_comprehensive "examples/comprehensive"
	example_counter "examples/counter"
	example_dashboard "examples/dashboard"
	example_declarative "examples/declarative"
	example_desktop "examples/desktop"
	example_input "examples/input"
	example_loginview "examples/loginview"
	example_navigationbar "examples/navigationbar"
	example_slider_progress "examples/slider_progress"
	example_splitview "examples/splitview"
	example_tableview "examples/tableview"
	example_tableview_demo "examples/tableview_demo"
	example_tabs "examples/tabs"
	example_terminalview "examples/terminalview"
	example_theme "examples/theme"
	example_tray "examples/tray"
	example_windowshortcuts "examples/windowshortcuts"
)

// example is one entry of the launcher.
type example struct {
	title     string
	summary   string
	points    []string // what the example demonstrates
	note      string   // optional limitation of the preview
	dir       string
	buildFunc func(parent *view.UIView) view.Viewable
}

var examples = []example{
	{
		title:   "Theme",
		summary: "整套界面共用一份主题，可以在运行时切换。",
		points: []string{
			"theme.Apply 切换浅色、深色和自定义主题",
			"theme.Color 按用途取色，已有控件自动跟随",
			"button.SetVariant 与 label.StyleFor 表达层级",
			"group.NewUICard 划分区域",
		},
		note:      "在预览里切换会改变整个窗口。",
		dir:       "./theme",
		buildFunc: example_theme.BuildView,
	},
	{
		title:   "Dashboard",
		summary: "图表、网格布局和分段控件。",
		points: []string{
			"chart：柱状、折线、面积、环形，悬停查看数值",
			"gridview：按行列排布，随窗口缩放",
			"segmentedcontrol：切换时间范围",
		},
		dir:       "./dashboard",
		buildFunc: example_dashboard.BuildView,
	},
	{
		title:   "Declarative UI",
		summary: "用 TypeScript 声明界面，构建期生成普通 Go 代码。",
		points: []string{
			"界面写在 ui/settings.ts，运行时没有脚本",
			"cmd/uikit_generate 生成 ui/settings.go",
			"事件由 Go 方法实现，缺少或写错在编译期失败",
		},
		dir:       "./declarative",
		buildFunc: example_declarative.BuildView,
	},
	{
		title:   "Desktop Services",
		summary: "应用常用的系统能力。",
		points: []string{
			"dialog.OpenFiles / OpenDirectory / SaveFile 系统文件对话框",
			"dialog.Prompt / TitledChoice / PickColor",
			"clipboard.SetText / Text 读写剪贴板",
			"timer.Every / Stop 可取消的定时器",
			"UIComboBox 可输入也可选择",
		},
		dir:       "./desktop",
		buildFunc: example_desktop.BuildView,
	},
	{
		title:   "Counter",
		summary: "基础按钮点击计数器。",
		points: []string{
			"UIButton 点击回调 OnTouchUpInside",
			"UILabel 文本动态更新 SetText",
			"runtime.LockOSThread() 线程绑定",
		},
		dir:       "./counter",
		buildFunc: example_counter.BuildView,
	},
	{
		title:   "Comprehensive",
		summary: "综合控件示例，展示多种按钮类型与 TableView 联动。",
		points: []string{
			"SetVariant 主要、次要、危险与无边框按钮",
			"UIView.SetTooltip native hover help and automation metadata",
			"TableView DataSource / Delegate 模式",
			"动态添加 / 删除行，ReloadData",
		},
		dir:       "./comprehensive",
		buildFunc: example_comprehensive.BuildView,
	},
	{
		title:   "Input",
		summary: "各类输入框示例。",
		points: []string{
			"普通文本输入 input.New",
			"整数输入 input.IntInput",
			"浮点输入 input.FloatInput",
			"密码框 / 多行文本框",
			"Text() 读取输入内容",
		},
		dir:       "./input",
		buildFunc: example_input.BuildView,
	},
	{
		title:   "SplitView",
		summary: "水平与垂直分割视图布局示例。",
		points: []string{
			"splitview.New 水平/垂直模式",
			"SetLeftView / SetRightView 设置子面板",
			"SetLeftViewFixed 固定左侧宽度",
			"跨面板联动更新",
		},
		dir:       "./splitview",
		buildFunc: example_splitview.BuildView,
	},
	{
		title:   "TableView",
		summary: "服务器管理列表，演示 DataSource / Delegate 模式。",
		points: []string{
			"DataSource.NumberOfRows / CellForColumn",
			"Delegate.DidSelectRow / RowHeight",
			"动态添加 / 删除服务器记录",
		},
		dir:       "./tableview",
		buildFunc: example_tableview.BuildView,
	},
	{
		title:   "Slider & Progress",
		summary: "滑块与进度条实时联动控制。",
		points: []string{
			"uikit.NewUISlider 水平滑块",
			"uikit.NewUIProgressView 进度条",
			"OnValueChanged 实时回调",
			"Reset / 50% / Max 三挡按钮",
		},
		dir:       "./slider_progress",
		buildFunc: example_slider_progress.BuildView,
	},
	{
		title:   "Tabs",
		summary: "选项卡容器示例，展示 FLTK begin/end 自动归属机制。",
		points: []string{
			"fltk_bridge.NewTabs + NewGroup begin/end",
			"Choice 下拉颜色选择器",
			"Spinner 整数调节",
			"ValueSlider 浮点调节",
			"多控件联动更新显示",
		},
		dir:       "./tabs",
		buildFunc: example_tabs.BuildView,
	},
	{
		title:   "TableView Demo",
		summary: "从 JSON 文件加载服务器数据的完整 TableView 演示。",
		points: []string{
			"encoding/json 解析 servers.json",
			"ServerTableDataSource / ServerTableDelegate",
			"tableview.New 创建列表",
			"刷新按钮重新加载数据",
		},
		note:      "可通过主入口预览，也可直接调试 tableview_demo/main.go。",
		dir:       "./tableview_demo",
		buildFunc: example_tableview_demo.BuildView,
	},
	{
		title:   "NavigationBar",
		summary: "iOS 风格顶部导航栏组件演示。",
		points: []string{
			"UINavigationBar / UINavigationItem 结构",
			"左右侧 BarButtonItem 动态添加",
			"标题居中与底部分割线",
			"动态修改背景色与导航栈模拟",
		},
		dir:       "./navigationbar",
		buildFunc: example_navigationbar.BuildView,
	},
	{
		title:   "Auth",
		summary: "高仿 iOS/MacOS 的登录视图与导航栏综合演示。",
		points: []string{
			"UIWindow 作为基础窗口承载子视图",
			"UINavigationBar 提供顶部导航",
			"LoginView 提供用户认证界面",
			"组件间通过 AddSubview 组合",
		},
		dir:       "./auth",
		buildFunc: example_auth.BuildView,
	},
	{
		title:   "LoginView",
		summary: "登录面板组件的独立演示。",
		points: []string{
			"LoginView 账号密码输入区域",
			"OnLoginClick 回调直接获取账密",
			"作为普通 UIView 子视图加入页面",
		},
		dir:       "./loginview",
		buildFunc: example_loginview.BuildView,
	},
	{
		title:   "System Tray",
		summary: "系统托盘示例。预览区只显示说明，完整行为请单独运行。",
		points: []string{
			"tray.NewUISystemTray 创建托盘图标",
			"SetMenu 使用 menubar.MenuItem",
			"关闭窗口后进程留在托盘",
			"托盘点击或菜单恢复窗口",
			"退出后移除图标",
		},
		dir:       "./tray",
		buildFunc: example_tray.BuildView,
	},
	{
		title:   "TerminalView",
		summary: "终端视图的回滚与搜索示例，不连接真实 PTY。",
		points: []string{
			"SetHistoryRows 保留历史行，Append 解析 ANSI 颜色与 UTF-8",
			"Shift+PageUp / PageDown 翻页，Shift+Home / End 跳到首尾",
			"SearchText 与 RevealTextMatch 定位历史输出",
			"右键菜单 OnContextMenu：复制、粘贴、查找",
		},
		dir: "./terminalview",
		buildFunc: func(parent *view.UIView) view.Viewable {
			return example_terminalview.BuildView(parent)
		},
	},
	{
		title:   "Closable Tabs",
		summary: "由应用控制关闭、排序和固定的标签页。",
		points: []string{
			"SetTabsClosable 与 OnTabCloseRequested，中键也可关闭",
			"拖动标签触发 OnTabMoveRequested，由应用调用 MoveTab",
			"SetTabPinned 固定标签",
			"标签放不下时用 OnTabListRequested 弹出完整列表",
		},
		dir:       "./closabletabs",
		buildFunc: example_closabletabs.BuildView,
	},
	{
		title:   "Window Shortcuts",
		summary: "Ctrl+K 聚焦搜索框，终端获得焦点时也不会吞掉快捷键。",
		points: []string{
			"UIWindow.OnShortcut 注册窗口级快捷键（独立运行时）",
			"UITerminalView.OnShortcut 先于终端输入处理",
			"Input.OnNavigation 处理上下、回车和 Esc",
		},
		note: "预览区没有自己的窗口，快捷键由示例的父视图接收。",
		dir:  "./windowshortcuts",
		buildFunc: func(parent *view.UIView) view.Viewable {
			return example_windowshortcuts.BuildView(parent).Search
		},
	},
}

func main() {
	runtime.LockOSThread()
	fltk_bridge.EnableTooltips()
	fltk_bridge.SetTooltipDelay(0.4)
	theme.Apply(theme.Light())

	l := newLauncher()
	l.selectIndex(0)

	if automation.Enabled() {
		addr := os.Getenv("FLTK2GO_AUTOMATION_ADDR")
		if addr == "" {
			addr = "127.0.0.1:8765"
		}
		// FLTK requires Fl::lock() before background goroutines can safely wake
		// the UI event loop through Fl::awake().
		fltk_bridge.Lock()
		srv, err := automation.StartDebugServer(automation.Config{Addr: addr})
		if err != nil {
			log.Printf("automation debug server disabled: %v", err)
		} else {
			defer srv.Close()
			log.Printf("automation debug server listening on http://%s", srv.Addr())
		}
	}

	l.win.Show()
	fltk2go.Run()
}
