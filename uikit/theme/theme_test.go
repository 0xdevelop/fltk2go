package theme_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
	"github.com/0xdevelop/fltk2go/foundation"
	"github.com/0xdevelop/fltk2go/internal/guitest"
	"github.com/0xdevelop/fltk2go/uikit/button"
	"github.com/0xdevelop/fltk2go/uikit/label"
	"github.com/0xdevelop/fltk2go/uikit/progress"
	"github.com/0xdevelop/fltk2go/uikit/slider"
	"github.com/0xdevelop/fltk2go/uikit/textfield"
	"github.com/0xdevelop/fltk2go/uikit/theme"
)

func TestMain(m *testing.M) { guitest.Main(m) }

func TestBuiltInThemesAreReadable(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		if err := th.Validate(); err != nil {
			t.Error(err)
		}
	}
}

func TestValidateReportsUnreadableText(t *testing.T) {
	th := theme.Light()
	th.Colors[theme.Text] = 0xEEEEEE
	if th.Validate() == nil {
		t.Fatal("light gray text on white was accepted")
	}
	if got := theme.Contrast(0x000000, 0xFFFFFF); got < 20.9 || got > 21.1 {
		t.Fatalf("contrast of black on white = %f, want 21", got)
	}
}

func TestDefaultsWithoutTheme(t *testing.T) { guitest.Run(t, testDefaultsWithoutTheme) }

func testDefaultsWithoutTheme(t *testing.T) {
	theme.Reset()
	if got := theme.Or(theme.Accent, 0x12345600); got != 0x12345600 {
		t.Fatalf("Or = %#x without a theme", got)
	}
	if got := theme.Color(theme.Accent); got != uint(theme.Light().Colors[theme.Accent])<<8 {
		t.Fatalf("Color = %#x, want the fixed light accent", got)
	}
	if s := slider.DefaultSliderStyle(); s.Color != 0xE0E0E000 || s.SelectionColor != 0x42A5F500 {
		t.Fatalf("slider defaults changed: %+v", s)
	}
	if s := progress.DefaultProgressStyle(); s.Color != 0xE0E0E000 || s.SelectionColor != 0x4CAF5000 {
		t.Fatalf("progress defaults changed: %+v", s)
	}
	if s := label.DefaultLabelStyle(); s.TextColor != 0 || s.FontSize != 14 {
		t.Fatalf("label defaults changed: %+v", s)
	}
}

func TestSwitchRecolorsExistingControls(t *testing.T) { guitest.Run(t, testSwitch) }

func testSwitch(t *testing.T) {
	defer theme.Reset()
	theme.Apply(theme.Light())
	btn := button.NewUIButton(&foundation.Rect{Width: 80, Height: 32}, "").SetVariant(button.Primary)
	field := textfield.NewUITextField(0, 0, 120, 32, "")
	defer btn.Raw().Destroy()
	defer field.Raw().(*fltk_bridge.Input).Destroy()

	for _, th := range []theme.Theme{theme.Light(), theme.Dark(), theme.Light()} {
		theme.Apply(th)
		wantCenter(t, th.Name+" button", snapshot(t, btn.View().Snapshot), th.Colors[theme.Accent])
		wantCenter(t, th.Name+" field", snapshot(t, field.View().Snapshot), th.Colors[theme.Field])
	}
}

func TestResetRestoresOriginalLook(t *testing.T) { guitest.Run(t, testReset) }

func testReset(t *testing.T) {
	theme.Reset()
	btn := button.NewUIButton(&foundation.Rect{Width: 80, Height: 32}, "OK")
	defer btn.Raw().Destroy()
	before := snapshot(t, btn.View().Snapshot)
	size := fltk_bridge.ScrollbarSize()

	theme.Apply(theme.Dark())
	theme.Apply(theme.Light())
	if same(before, snapshot(t, btn.View().Snapshot)) {
		t.Fatal("theme did not change an unstyled button")
	}
	theme.Reset()
	if !same(before, snapshot(t, btn.View().Snapshot)) {
		t.Fatal("Reset did not restore the original button")
	}
	if got := fltk_bridge.ScrollbarSize(); got != size {
		t.Fatalf("scrollbar size = %d, want %d", got, size)
	}
	if _, ok := theme.Current(); ok {
		t.Fatal("a theme is still applied after Reset")
	}
}

func TestOnChange(t *testing.T) { guitest.Run(t, testOnChange) }

func testOnChange(t *testing.T) {
	defer theme.Reset()
	var seen []string
	stop := theme.OnChange(func(th theme.Theme) { seen = append(seen, th.Name) })
	theme.Apply(theme.Dark())
	stop()
	theme.Apply(theme.Light())
	if len(seen) != 1 || seen[0] != "dark" {
		t.Fatalf("observer saw %v, want [dark]", seen)
	}
	theme.OnChange(nil)()
}

func snapshot(t *testing.T, take func() (*image.NRGBA, error)) *image.NRGBA {
	t.Helper()
	img, err := take()
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func same(a, b *image.NRGBA) bool { return a.Bounds() == b.Bounds() && string(a.Pix) == string(b.Pix) }

func wantCenter(t *testing.T, name string, img *image.NRGBA, rgb uint32) {
	t.Helper()
	b := img.Bounds()
	got := img.NRGBAAt(b.Dx()/2, b.Dy()/2)
	want := color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8), B: uint8(rgb), A: 255}
	near := func(a, b uint8) bool { d := int(a) - int(b); return d <= 6 && d >= -6 }
	if !near(got.R, want.R) || !near(got.G, want.G) || !near(got.B, want.B) {
		t.Errorf("%s: center color = %v, want about %v", name, got, want)
	}
}
