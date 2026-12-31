package main

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// previewPane 在聚合窗口的一块区域里显示示例。示例比预览区大时可以滚动。
type previewPane struct {
	scroll  *fltk_bridge.Scroll
	content *fltk_bridge.Group
	view    *view.UIView
}

func newPreviewPane(x, y, width, height int) *previewPane {
	scroll := fltk_bridge.NewScroll(x, y, width, height)
	scroll.SetType(fltk_bridge.SCROLL_BOTH)
	scroll.End()

	pane := &previewPane{scroll: scroll, view: &view.UIView{}}
	pane.view.BindRaw(scroll)
	return pane
}

// show 用 build 的结果替换当前示例，旧控件随之销毁。
func (p *previewPane) show(build func(parent *view.UIView) view.Viewable) {
	p.scroll.ScrollTo(0, 0)
	p.view.ClearAutomationChildren()
	if p.content != nil {
		p.scroll.Remove(p.content)
		p.content.Destroy()
		p.content = nil
	}

	p.scroll.Begin()
	content := fltk_bridge.NewGroup(0, 0, 0, 0)
	content.Resizable(nil)
	contentView := &view.UIView{}
	contentView.BindRaw(content)
	p.view.AddAutomationChild(contentView)
	if build != nil {
		build(contentView)
	}
	content.End()
	p.scroll.End()

	width, height := 0, 0
	for _, child := range content.Children() {
		width = max(width, child.X()+child.W())
		height = max(height, child.Y()+child.H())
	}
	content.Resize(0, 0, width, height)
	content.SetPosition(p.scroll.X(), p.scroll.Y())

	p.content = content
	p.scroll.Redraw()
}
