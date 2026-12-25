package button

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

type UIButton struct {
	v   view.UIView
	raw *fltk_bridge.Button
}

func NewUIButton(r *foundation.Rect, title string) *UIButton {
	if r == nil {
		r = &foundation.Rect{X: 0, Y: 0, Width: 120, Height: 36}
	}

	btn := fltk_bridge.NewButton(r.X, r.Y, r.Width, r.Height, title)

	b := &UIButton{raw: btn}
	b.v.BindRaw(btn)
	b.v.SetAutomationRole("button").SetAutomationName(title)
	return b
}

func (b *UIButton) View() *view.UIView {
	if b == nil {
		return nil
	}
	return &b.v
}

func (b *UIButton) SetTitle(s string) {
	if b != nil && b.raw != nil {
		b.raw.SetLabel(s)
		b.v.SetAutomationName(s)
	}
}

func (b *UIButton) SetBackgroundColor(rgb uint) {
	if b != nil && b.raw != nil {
		b.raw.SetColor(fltk_bridge.Color(rgb))
	}
}

// Variant is the visual weight of a button.
type Variant int

const (
	// Secondary is a neutral button for most actions.
	Secondary Variant = iota
	// Primary marks the main action of a view. Use one per view.
	Primary
	// Destructive marks an action that deletes or cannot be undone.
	Destructive
	// Plain has no outline, for toolbars and low priority actions.
	Plain
)

// SetVariant styles the button from the current theme. It also works without
// a theme, using the colors of the light theme.
func (b *UIButton) SetVariant(variant Variant) *UIButton {
	if b == nil || b.raw == nil {
		return b
	}
	fill, pressed, text, box := theme.Surface, theme.Track, theme.Text, fltk_bridge.UP_BOX
	switch variant {
	case Primary:
		fill, pressed, text = theme.Accent, theme.AccentPressed, theme.OnAccent
	case Destructive:
		fill, pressed, text = theme.Danger, theme.DangerPressed, theme.OnDanger
	case Plain:
		text, box = theme.AccentText, fltk_bridge.FLAT_BOX
	}
	b.raw.SetBox(box)
	b.raw.SetColor(fltk_bridge.Color(theme.Color(fill)))
	b.raw.SetSelectionColor(fltk_bridge.Color(theme.Color(pressed)))
	b.raw.SetLabelColor(fltk_bridge.Color(theme.Color(text)))
	b.raw.Redraw()
	return b
}

func (b *UIButton) OnTouchUpInside(cb func()) {
	if b != nil && b.raw != nil {
		b.raw.SetCallback(cb)
		b.v.OnAutomationClick(func() error {
			if cb != nil {
				cb()
			}
			return nil
		})
	}
}

func (b *UIButton) SetTitleColor(rgb uint) {
	if b != nil && b.raw != nil {
		b.raw.SetLabelColor(fltk_bridge.Color(rgb))
	}
}

func (b *UIButton) Raw() *fltk_bridge.Button {
	if b == nil {
		return nil
	}
	return b.raw
}

// ButtonType 按钮类型
type ButtonType int

func (t ButtonType) String() string {
	switch t {
	case CheckboxButton:
		return "checkbox"
	case RadioButton:
		return "radio"
	case ToggleButton:
		return "toggle"
	default:
		return "system"
	}
}

const (
	SystemButton   ButtonType = iota // 普通按钮
	CheckboxButton                   // 复选框按钮
	RadioButton                      // 单选按钮
	ToggleButton                     // 切换按钮
)

// NewUIButtonWithType 创建指定类型的按钮
func NewUIButtonWithType(r *foundation.Rect, title string, buttonType ButtonType) *UIButton {
	if r == nil {
		r = &foundation.Rect{X: 0, Y: 0, Width: 120, Height: 36}
	}

	var rawBtn *fltk_bridge.Button
	switch buttonType {
	case CheckboxButton:
		cb := fltk_bridge.NewCheckButton(r.X, r.Y, r.Width, r.Height, title)
		rawBtn = &cb.Button
	case RadioButton:
		rb := fltk_bridge.NewRadioButton(r.X, r.Y, r.Width, r.Height, title)
		rawBtn = &rb.Button
	case ToggleButton:
		tb := fltk_bridge.NewToggleButton(r.X, r.Y, r.Width, r.Height, title)
		rawBtn = &tb.Button
	default:
		rawBtn = fltk_bridge.NewButton(r.X, r.Y, r.Width, r.Height, title)
	}

	b := &UIButton{raw: rawBtn}
	b.v.BindRaw(rawBtn)
	b.v.SetAutomationRole("button").SetAutomationName(title)
	b.v.SetAutomationProperty("buttonType", buttonType.String())
	return b
}
