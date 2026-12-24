package windowshortcuts

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// SearchShortcut 是聚焦搜索框的快捷键 Ctrl+K。
var SearchShortcut = fltk_bridge.CTRL + int('k')

// View 是示例界面中需要由窗口继续接线的部分。
type View struct {
	Search      *uikit.Input
	Terminal    *uikit.UITerminalView
	FocusSearch func()
}

// BuildView 构建界面。独立运行时，调用方用 UIWindow.OnShortcut 注册窗口级快捷键。
func BuildView(parent *view.UIView) *View {
	title := uikit.NewUILabel(&foundation.Rect{X: 36, Y: 34, Width: 648, Height: 34}, "Window-scoped native shortcut")
	title.SetFontSize(22)
	parent.AddSubview(title)

	hint := uikit.NewUILabel(&foundation.Rect{X: 36, Y: 78, Width: 648, Height: 28}, "Ctrl+K focuses search; Up/Down, Enter and Escape stay native and deterministic")
	parent.AddSubview(hint)

	search := uikit.NewInput(36, 124, 648, 38, "")
	search.View().SetAutomationID("shortcut.search").SetAutomationName("Search saved connections")
	parent.AddSubview(search)

	status := uikit.NewUILabel(&foundation.Rect{X: 36, Y: 178, Width: 648, Height: 28}, "Waiting for Ctrl+K")
	status.SetFrame(fltk_bridge.FLAT_BOX)
	status.SetBackgroundColor(uint(fltk_bridge.BACKGROUND_COLOR))
	status.View().SetAutomationID("shortcut.status")
	parent.AddSubview(status)
	results := []string{"Production SSH", "Staging SSH", "Local Shell"}
	selected := 0
	search.OnNavigation(func(action uikit.InputNavigationAction) bool {
		switch action {
		case uikit.InputNavigationNext:
			if selected < len(results)-1 {
				selected++
			}
			status.SetText("Selected: " + results[selected])
		case uikit.InputNavigationPrevious:
			if selected > 0 {
				selected--
			}
			status.SetText("Selected: " + results[selected])
		case uikit.InputNavigationSubmit:
			status.SetText("Launched: " + results[selected])
		case uikit.InputNavigationCancel:
			if search.Text() == "" {
				return false
			}
			search.SetText("")
			status.SetText("Search cleared")
		}
		return true
	})

	terminal := uikit.NewUITerminalView(&foundation.Rect{X: 36, Y: 220, Width: 648, Height: 164})
	terminal.SetAutomationID("shortcut.terminal")
	terminal.Append("Terminal focused. Ctrl+K must not appear in this stream.\n")
	parent.AddSubview(terminal)

	focusSearch := func() {
		if raw := search.View().Raw(); raw != nil {
			if focusable, ok := raw.(interface{ TakeFocus() int }); ok {
				focusable.TakeFocus()
			}
		}
		status.SetText("Search focused — type to continue")
	}
	terminal.OnShortcut(SearchShortcut, focusSearch)
	terminal.OnInput(func(data []byte) {
		status.SetText("Unexpected terminal input: " + string(data))
	})
	// 嵌入聚合入口时没有 UIWindow，由父视图接收未被焦点控件处理的快捷键。
	parent.On(fltk_bridge.SHORTCUT, func(fltk_bridge.Event) bool {
		if !fltk_bridge.TestShortcut(SearchShortcut) {
			return false
		}
		focusSearch()
		return true
	})

	return &View{Search: search, Terminal: terminal, FocusSearch: focusSearch}
}
