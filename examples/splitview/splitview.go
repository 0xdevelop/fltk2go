package splitview

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/splitview"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func BuildView(parent *view.UIView) view.Viewable {
	parent.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 24, Width: 760, Height: 32}, "Split view", label.StyleFor(label.Title)))

	panel := func(text string) *label.UILabel {
		style := label.StyleFor(label.Heading)
		style.Align = fltk_bridge.ALIGN_CENTER | fltk_bridge.ALIGN_INSIDE
		style.BoxType = fltk_bridge.FLAT_BOX
		style.BgColor = theme.Color(theme.Surface)
		return label.NewUILabelWithOptions(&foundation.Rect{Width: 300, Height: 300}, text, style)
	}
	leftPanel, rightPanel := panel("Left panel"), panel("Right panel")

	horizontal := splitview.New(24, 72, 760, 340, splitview.Horizontal)
	horizontal.SetLeftView(leftPanel)
	horizontal.SetRightView(rightPanel)
	horizontal.SetMinimumSizes(220, 320)
	horizontal.SetDividerSize(6)
	horizontal.SetPosition(0.35)
	horizontal.SetAutomationID("example.workspace")
	parent.AddSubview(horizontal)

	top := button.NewUIButton(&foundation.Rect{Width: 760, Height: 44}, "Top button").SetVariant(button.Primary)
	bottom := button.NewUIButton(&foundation.Rect{Width: 760, Height: 44}, "Bottom button").SetVariant(button.Secondary)
	vertical := splitview.New(24, 428, 760, 96, splitview.Vertical)
	vertical.SetLeftView(top)
	vertical.SetRightView(bottom)
	vertical.SetMinimumSizes(20, 20)
	vertical.SetDividerSize(6)
	vertical.SetPosition(0.5)
	parent.AddSubview(vertical)

	top.OnTouchUpInside(func() { leftPanel.SetText("Top button clicked") })
	bottom.OnTouchUpInside(func() { rightPanel.SetText("Bottom button clicked") })
	return nil
}
