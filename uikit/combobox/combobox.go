// Package combobox provides a text field with a list of suggestions.
package combobox

import (
	"slices"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit/theme"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

// UIComboBox accepts any text and offers options to pick from. Use
// dropdown.UIDropdown when only the options are valid.
type UIComboBox struct {
	v        view.UIView
	raw      *fltk_bridge.InputChoice
	options  []string
	onChange func(text string)
}

// NewUIComboBox creates an empty combo box.
func NewUIComboBox(r *foundation.Rect) *UIComboBox {
	if r == nil {
		r = &foundation.Rect{Width: 160, Height: 30}
	}
	c := &UIComboBox{raw: fltk_bridge.NewInputChoice(r.X, r.Y, r.Width, r.Height)}
	c.raw.Input().SetColor(fltk_bridge.Color(theme.Or(theme.Field, uint(fltk_bridge.BACKGROUND2_COLOR))))
	c.raw.SetCallbackCondition(fltk_bridge.WhenChanged)
	c.raw.SetCallback(c.notify)

	c.v.BindRaw(c.raw)
	c.v.SetAutomationRole("combobox")
	c.v.SetAutomationTextHandlers(func(text string) error {
		c.pick(text)
		return nil
	}, func() (string, bool) { return c.Text(), true })
	c.v.SetAutomationValueHandler(func() (string, bool) { return c.Text(), true })
	return c
}

// View returns the underlying view.
func (c *UIComboBox) View() *view.UIView {
	if c == nil {
		return nil
	}
	return &c.v
}

// Raw returns the underlying FLTK control.
func (c *UIComboBox) Raw() *fltk_bridge.InputChoice {
	if c == nil {
		return nil
	}
	return c.raw
}

// SetOptions replaces the suggestions and keeps the text.
func (c *UIComboBox) SetOptions(options []string) {
	if c == nil {
		return
	}
	text := c.Text()
	c.options = slices.Clone(options)
	c.raw.Clear()
	for _, option := range c.options {
		c.raw.MenuButton().Add(fltk_bridge.EscapeMenuLabel(option), func() { c.pick(option) })
	}
	c.raw.Input().SetValue(text)
}

// Options returns a copy of the suggestions.
func (c *UIComboBox) Options() []string {
	if c == nil {
		return nil
	}
	return slices.Clone(c.options)
}

// Text returns what the user typed or picked.
func (c *UIComboBox) Text() string {
	if c == nil {
		return ""
	}
	return c.raw.Input().Value()
}

// SetText changes the text without calling the OnChange handler.
func (c *UIComboBox) SetText(text string) {
	if c != nil {
		c.raw.Input().SetValue(text)
	}
}

// OnChange calls handler after the user types or picks an option.
func (c *UIComboBox) OnChange(handler func(text string)) {
	if c != nil {
		c.onChange = handler
	}
}

func (c *UIComboBox) pick(text string) {
	c.SetText(text)
	c.notify()
}

func (c *UIComboBox) notify() {
	if c.onChange != nil {
		c.onChange(c.Text())
	}
}
