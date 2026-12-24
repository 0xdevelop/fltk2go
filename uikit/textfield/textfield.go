package textfield

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// UITextField 普通输入框组件 (UIKit 风格封装)
type UITextField struct {
	raw *fltk_bridge.Input
	v   view.UIView
}

// defaultBox 返回输入框边框。ROUNDED_BOX 固定为黑色描边，启用主题时改用
// 由主题绘制的边框。
func defaultBox() fltk_bridge.BoxType {
	if _, themed := theme.Current(); themed {
		return fltk_bridge.DOWN_BOX
	}
	return fltk_bridge.ROUNDED_BOX
}

// NewUITextField 创建一个新的普通输入框
func NewUITextField(x, y, width, height int, placeholder string) *UITextField {
	input := fltk_bridge.NewInput(x, y, width, height)
	input.SetPlaceholder(placeholder)

	// 默认样式调整，使其更贴近 iOS 风格
	input.SetBox(defaultBox())
	input.SetColor(fltk_bridge.Color(theme.Or(theme.Field, 0xFFFFFF00)))

	tf := &UITextField{
		raw: input,
	}

	// 绑定到底层视图
	tf.v.BindRaw(input)
	tf.v.SetAutomationName(placeholder)

	return tf
}

// View 返回基础视图，实现 view.Viewable 接口
func (tf *UITextField) View() *view.UIView {
	return &tf.v
}

// Raw 返回底层的 FLTK 组件
func (tf *UITextField) Raw() fltk_bridge.Widget {
	return tf.raw
}

// Text 获取输入框内容
func (tf *UITextField) Text() string {
	if tf.raw != nil {
		return tf.raw.Value()
	}
	return ""
}

// SetText 设置输入框内容
func (tf *UITextField) SetText(text string) {
	if tf.raw != nil {
		tf.raw.SetValue(text)
	}
}

// Placeholder 获取占位符文本
func (tf *UITextField) Placeholder() string {
	if tf.raw != nil {
		return tf.raw.Placeholder()
	}
	return ""
}

// SetPlaceholder 设置占位符文本
func (tf *UITextField) SetPlaceholder(placeholder string) {
	if tf.raw != nil {
		tf.raw.SetPlaceholder(placeholder)
	}
}

// SetFontSize 设置字体大小
func (tf *UITextField) SetFontSize(size int) {
	if tf.raw != nil {
		tf.raw.SetTextSize(size)
	}
}

// SetFont 设置字体
func (tf *UITextField) SetFont(font fltk_bridge.Font) {
	if tf.raw != nil {
		tf.raw.SetTextFont(font)
	}
}

// SetTextColor 设置文本颜色
func (tf *UITextField) SetTextColor(color uint) {
	if tf.raw != nil {
		tf.raw.SetTextColor(fltk_bridge.Color(color))
	}
}

// SetBackgroundColor 设置背景颜色
func (tf *UITextField) SetBackgroundColor(color uint) {
	if tf.raw != nil {
		tf.raw.SetColor(fltk_bridge.Color(color))
	}
}

// SetEnabled 设置是否可用
func (tf *UITextField) SetEnabled(enabled bool) {
	if tf.raw != nil {
		if enabled {
			tf.raw.Activate()
		} else {
			tf.raw.Deactivate()
		}
	}
}

// IsEnabled 获取是否可用
func (tf *UITextField) IsEnabled() bool {
	if tf.raw != nil {
		return tf.raw.IsActive()
	}
	return false
}

// OnChange 设置文本内容变化时的回调函数
func (tf *UITextField) OnChange(callback func()) {
	if tf.raw != nil {
		tf.raw.SetCallback(callback)
		tf.raw.SetCallbackCondition(fltk_bridge.WhenChanged)
	}
}

// SetCornerRadius 模拟 iOS 设置圆角 (通过 FLTK 盒模型模拟)
func (tf *UITextField) SetCornerRadius() {
	if tf.raw != nil {
		tf.raw.SetBox(defaultBox())
	}
}

// SetBorderStyle 模拟 iOS 设置边框样式
func (tf *UITextField) SetBorderStyle(box fltk_bridge.BoxType) {
	if tf.raw != nil {
		tf.raw.SetBox(box)
	}
}
