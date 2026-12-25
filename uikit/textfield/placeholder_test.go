package textfield_test

import (
	"image"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/input"
	"github.com/0xdevelop/fltk2go/uikit/textfield"
	"github.com/0xdevelop/fltk2go/uikit/view"
)

func TestMain(m *testing.M) { guitest.Main(m) }

type textControl interface {
	view.Viewable
	SetText(string)
	SetPlaceholder(string)
	SetFontSize(int)
	SetTextColor(uint)
}

func controls() map[string]func(placeholder string) textControl {
	return map[string]func(string) textControl{
		"UITextField":       func(p string) textControl { return textfield.NewUITextField(0, 0, 160, 34, p) },
		"UISecretTextField": func(p string) textControl { return textfield.NewUISecretTextField(0, 0, 160, 34, p) },
		"Input":             func(p string) textControl { return input.New(0, 0, 160, 34, p) },
		"SecretInput": func(p string) textControl {
			return input.NewWithType(0, 0, 160, 34, p, input.SecretInput)
		},
		"IntInput": func(p string) textControl { return input.NewWithType(0, 0, 160, 34, p, input.IntInput) },
	}
}

func render(t *testing.T, c textControl) *image.NRGBA {
	t.Helper()
	img, err := c.View().Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func same(a, b *image.NRGBA) bool { return string(a.Pix) == string(b.Pix) }

func TestPlaceholderIsDrawnOnlyWhileEmpty(t *testing.T) { guitest.Run(t, testPlaceholder) }

func testPlaceholder(t *testing.T) {
	for name, create := range controls() {
		func() {
			hinted, plain := create("Username"), create("")
			defer hinted.View().Raw().(interface{ Destroy() }).Destroy()
			defer plain.View().Raw().(interface{ Destroy() }).Destroy()

			empty := render(t, plain)
			if same(render(t, hinted), empty) {
				t.Errorf("%s: the placeholder is not visible", name)
			}
			hinted.SetText("12")
			plain.SetText("12")
			if !same(render(t, hinted), render(t, plain)) {
				t.Errorf("%s: the placeholder is still drawn behind text", name)
			}
			hinted.SetText("")
			if same(render(t, hinted), empty) {
				t.Errorf("%s: the placeholder did not return after clearing the text", name)
			}
			hinted.SetPlaceholder("")
			if !same(render(t, hinted), empty) {
				t.Errorf("%s: a removed placeholder is still drawn", name)
			}
		}()
	}
}

func TestAppearanceAppliesToEnteredText(t *testing.T) { guitest.Run(t, testAppearance) }

func testAppearance(t *testing.T) {
	for name, create := range controls() {
		func() {
			c := create("")
			defer c.View().Raw().(interface{ Destroy() }).Destroy()
			c.SetText("12")
			before := render(t, c)
			c.SetFontSize(22)
			larger := render(t, c)
			if same(before, larger) {
				t.Errorf("%s: SetFontSize did not change the text", name)
			}
			c.SetTextColor(uint(fltk_bridge.ColorFromRgb(220, 0, 0)))
			if same(larger, render(t, c)) {
				t.Errorf("%s: SetTextColor did not change the text", name)
			}
		}()
	}
}
