package slider_progress

import (
	"fmt"

	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/group"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// level is a card with a slider, a progress bar and the current value.
type level struct {
	slider *uikit.UISlider
	bar    *uikit.UIProgressView
	value  *label.UILabel
	format string
}

func newLevel(parent *view.UIView, id, name, format string, y int, initial float64) *level {
	card := group.NewUICard(&foundation.Rect{X: 24, Y: y, Width: 664, Height: 132})
	parent.AddSubview(card)
	card.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 48, Y: y + 16, Width: 300, Height: 24}, name, label.StyleFor(label.Heading)))

	l := &level{format: format}
	l.value = label.NewUILabelWithOptions(&foundation.Rect{X: 48, Y: y + 42, Width: 300, Height: 20}, "", label.StyleFor(label.Caption))
	l.value.View().SetAutomationID("slider." + id + ".label").SetAutomationName(name + " value label")
	card.AddSubview(l.value)

	l.slider = uikit.NewUISlider(&foundation.Rect{X: 48, Y: y + 68, Width: 616, Height: 28})
	l.slider.View().SetAutomationID("slider." + id).SetAutomationName(name + " slider")
	l.slider.SetMaximumValue(100)
	l.slider.SetStep(1)
	l.slider.OnValueChanged(l.show)
	card.AddSubview(l.slider)

	l.bar = uikit.NewUIProgressView(&foundation.Rect{X: 48, Y: y + 106, Width: 616, Height: 10})
	l.bar.View().SetAutomationID("slider." + id + ".progress").SetAutomationName(name + " progress")
	l.bar.SetMaximumValue(100)
	card.AddSubview(l.bar)

	l.set(initial)
	return l
}

func (l *level) set(value float64) {
	l.slider.SetValue(value)
	l.show(value)
}

func (l *level) show(value float64) {
	l.bar.SetProgress(value)
	l.value.SetText(fmt.Sprintf(l.format, value))
}

func BuildView(parent *view.UIView) view.Viewable {
	parent.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 24, Width: 664, Height: 32}, "Slider & Progress", label.StyleFor(label.Title)))

	volume := newLevel(parent, "volume", "Volume", "%.0f", 76, 50)
	brightness := newLevel(parent, "brightness", "Brightness", "%.0f%%", 224, 75)

	for i, action := range []struct {
		id, name, title string
		value           float64
		variant         button.Variant
	}{
		{"slider.reset", "Reset sliders", "Reset", 0, button.Secondary},
		{"slider.set_half", "Set sliders to 50 percent", "Set 50%", 50, button.Secondary},
		{"slider.max", "Max sliders", "Max", 100, button.Primary},
	} {
		b := button.NewUIButton(&foundation.Rect{X: 24 + i*132, Y: 380, Width: 120, Height: 36}, action.title).SetVariant(action.variant)
		b.View().SetAutomationID(action.id).SetAutomationName(action.name)
		b.OnTouchUpInside(func() {
			volume.set(action.value)
			brightness.set(action.value)
		})
		parent.AddSubview(b)
	}
	return nil
}
