package theme

import (
	"errors"
	"fmt"
	"math"
)

// textPairs lists the text and background tokens that uikit combines.
var textPairs = [][2]Token{
	{Text, Background}, {Text, Surface}, {Text, Field},
	{TextSecondary, Background}, {TextSecondary, Surface}, {TextSecondary, Field},
	{OnAccent, Accent}, {OnAccent, AccentPressed},
	{OnDanger, Danger}, {OnDanger, DangerPressed},
	{AccentText, Surface}, {Success, Surface}, {Warning, Surface},
}

// minTextContrast is the WCAG 2 AA requirement for normal text.
const minTextContrast = 4.5

// Validate reports every text color that is too close to its background to
// read comfortably. Run it in a test when you define your own theme.
func (t Theme) Validate() error {
	var errs []error
	for _, pair := range textPairs {
		if ratio := Contrast(t.Colors[pair[0]], t.Colors[pair[1]]); ratio < minTextContrast {
			errs = append(errs, fmt.Errorf("theme %q: contrast of #%06X on #%06X is %.2f, want at least %.1f",
				t.Name, t.Colors[pair[0]], t.Colors[pair[1]], ratio, minTextContrast))
		}
	}
	return errors.Join(errs...)
}

// Contrast returns the WCAG 2 contrast ratio of two 0xRRGGBB colors, from 1 to 21.
func Contrast(a, b uint32) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func luminance(rgb uint32) float64 {
	linear := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.04045 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	r, g, b := split(rgb)
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
}
