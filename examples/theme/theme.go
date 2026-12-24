package theme

import (
	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/group"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// brand shows how an application defines its own look: copy a built-in theme
// and change what differs. Call Validate in a test to check readability.
func brand() theme.Theme {
	t := theme.Light()
	t.Name = "brand"
	t.Radius = 12
	t.Colors[theme.Accent] = 0x7C3AED
	t.Colors[theme.AccentPressed] = 0x6D28D9
	return t
}

// BuildView shows the color tokens and switches between three themes. No
// control is updated by hand: they all refer to tokens.
func BuildView(parent *view.UIView) view.Viewable {
	parent.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: 24, Y: 24, Width: 660, Height: 32}, "Theme", label.StyleFor(label.Title)))

	for i, choice := range []struct {
		title string
		theme theme.Theme
	}{{"Light", theme.Light()}, {"Dark", theme.Dark()}, {"Brand", brand()}} {
		b := button.NewUIButton(&foundation.Rect{X: 24 + i*112, Y: 72, Width: 100, Height: 36}, choice.title).SetVariant(button.Secondary)
		b.View().SetAutomationID("theme." + choice.theme.Name)
		b.OnTouchUpInside(func() { theme.Apply(choice.theme) })
		parent.AddSubview(b)
	}

	swatches := group.NewUICard(&foundation.Rect{X: 24, Y: 124, Width: 660, Height: 168})
	parent.AddSubview(swatches)
	for i, token := range []struct {
		name  string
		token theme.Token
	}{
		{"Background", theme.Background}, {"Surface", theme.Surface}, {"Field", theme.Field}, {"Border", theme.Border},
		{"Accent", theme.Accent}, {"Danger", theme.Danger}, {"Success", theme.Success}, {"Warning", theme.Warning},
	} {
		x, y := 48+i%4*156, 140+i/4*72
		swatch := group.NewUICard(&foundation.Rect{X: x, Y: y, Width: 144, Height: 32})
		swatch.Raw().SetColor(fltk_bridge.Color(theme.Color(token.token)))
		swatches.AddSubview(swatch)
		swatches.AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: x, Y: y + 34, Width: 144, Height: 20}, token.name, label.StyleFor(label.Caption)))
	}

	controls := group.NewUICard(&foundation.Rect{X: 24, Y: 308, Width: 660, Height: 116})
	parent.AddSubview(controls)
	controls.AddSubview(uikit.NewUITextField(48, 328, 288, 36, "Text field"))
	slider := uikit.NewUISlider(&foundation.Rect{X: 360, Y: 332, Width: 300, Height: 28})
	slider.SetValue(0.6)
	controls.AddSubview(slider)
	for i, b := range []*button.UIButton{
		button.NewUIButton(nil, "Primary").SetVariant(button.Primary),
		button.NewUIButton(nil, "Secondary").SetVariant(button.Secondary),
		button.NewUIButton(nil, "Delete").SetVariant(button.Destructive),
		button.NewUIButton(nil, "Plain").SetVariant(button.Plain),
	} {
		b.Raw().Resize(48+i*112, 376, 100, 32)
		controls.AddSubview(b)
	}
	return nil
}
