package input

import (
	"strings"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/uikit"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/group"
	uiinput "github.com/0xdevelop/fltk2go/uikit/input"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

const emptyPreview = "Input values will appear here"

func BuildView(parent *view.UIView) view.Viewable {
	text := func(parent view.Viewable, x, y, width int, content string, role label.TextRole) {
		parent.View().AddSubview(label.NewUILabelWithOptions(&foundation.Rect{X: x, Y: y, Width: width, Height: 28}, content, label.StyleFor(role)))
	}
	text(parent, 24, 24, 760, "Input", label.Title)

	form := group.NewUICard(&foundation.Rect{X: 24, Y: 72, Width: 368, Height: 368})
	parent.AddSubview(form)
	text(form, 48, 84, 320, "Form fields", label.Heading)

	field := func(row int, id, name, placeholder string, inputType uiinput.InputType) *uiinput.Input {
		y := 118 + row*76
		text(form, 48, y, 320, name, label.Caption)
		in := uiinput.NewWithType(48, y+28, 320, 36, placeholder, inputType)
		in.View().SetAutomationID(id).SetAutomationName(name + " input")
		form.AddSubview(in)
		return in
	}
	textInput := field(0, "input.text", "Text", "Any text", uiinput.TextInput)
	intInput := field(1, "input.integer", "Integer", "42", uiinput.IntInput)
	floatInput := field(2, "input.float", "Float", "3.14", uiinput.FloatInput)
	secretInput := field(3, "input.password", "Password", "Hidden while typing", uiinput.SecretInput)

	preview := group.NewUICard(&foundation.Rect{X: 408, Y: 72, Width: 368, Height: 368})
	parent.AddSubview(preview)
	text(preview, 432, 84, 320, "Live preview", label.Heading)
	text(preview, 432, 118, 320, "Multiline note", label.Caption)
	note := uikit.NewUITextView(&foundation.Rect{X: 432, Y: 146, Width: 320, Height: 112})
	note.View().SetAutomationID("input.note").SetAutomationName("Multiline note")
	preview.AddSubview(note)

	style := label.StyleFor(label.Body)
	style.Align |= fltk_bridge.ALIGN_TOP
	display := label.NewUILabelWithOptions(&foundation.Rect{X: 432, Y: 276, Width: 320, Height: 148}, emptyPreview, style)
	display.View().SetAutomationID("input.preview").SetAutomationName("Input preview")
	preview.AddSubview(display)

	update := button.NewUIButton(&foundation.Rect{X: 24, Y: 456, Width: 152, Height: 36}, "Update preview").SetVariant(button.Primary)
	update.View().SetAutomationID("input.update_preview").SetAutomationName("Update preview")
	update.OnTouchUpInside(func() {
		display.SetText(strings.Join([]string{
			"Text: " + textInput.Text(),
			"Integer: " + intInput.Text(),
			"Float: " + floatInput.Text(),
			"Password: " + strings.Repeat("•", len([]rune(secretInput.Text()))),
			"Note: " + note.Text(),
		}, "\n"))
	})
	parent.AddSubview(update)

	clearAll := button.NewUIButton(&foundation.Rect{X: 188, Y: 456, Width: 120, Height: 36}, "Clear").SetVariant(button.Secondary)
	clearAll.View().SetAutomationID("input.clear").SetAutomationName("Clear form")
	clearAll.OnTouchUpInside(func() {
		for _, in := range []interface{ SetText(string) }{textInput, intInput, floatInput, secretInput, note} {
			in.SetText("")
		}
		display.SetText(emptyPreview)
	})
	parent.AddSubview(clearAll)

	return nil
}
