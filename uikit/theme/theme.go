// Package theme gives an application one consistent, switchable look.
//
// A theme names colors by purpose, such as Accent or Border. Each Token
// occupies one free slot of the FLTK color map, and controls store the slot
// instead of a fixed color. Apply rewrites the slots and redraws, so every
// existing control follows a switch between light and dark without being
// touched one by one.
//
// Nothing changes until Apply is called: applications that do not use this
// package keep the look they had. Controls pick their themed defaults when
// they are created, so call Apply before building the interface. All
// functions must run on the UI thread.
package theme

import "github.com/0xdevelop/fltk2go/fltk_bridge"

// Token names a color by purpose.
type Token uint8

const (
	Background    Token = iota // window background
	Surface                    // cards, buttons and bars
	Field                      // text fields, lists and tables
	Border                     // outlines and separators
	Text                       // primary text
	TextSecondary              // hints and captions
	Accent                     // primary action, focus and selection
	AccentPressed              // Accent while pressed
	OnAccent                   // text on Accent
	Danger                     // destructive action and errors
	DangerPressed              // Danger while pressed
	OnDanger                   // text on Danger
	Success                    // positive status
	Warning                    // status that needs attention
	Track                      // unfilled part of sliders and progress bars
	AccentText                 // accent colored text on Surface, such as links
	tokenCount
)

// firstSlot is FL_FREE_COLOR, the first of 16 map entries FLTK leaves to
// applications. An application that also uses them must not apply a theme.
const firstSlot = 16

// Palette holds one 0xRRGGBB value per Token.
type Palette [tokenCount]uint32

// Theme is a complete look. Copy Light or Dark and change what you need.
type Theme struct {
	Name   string
	Dark   bool
	Colors Palette
	// Radius is the corner radius of buttons, fields and frames in pixels.
	Radius int
	// ScrollbarSize is the scrollbar thickness in pixels.
	ScrollbarSize int
}

// Spacing steps shared by layouts, in pixels.
const (
	SpaceXS = 4
	SpaceS  = 8
	SpaceM  = 12
	SpaceL  = 16
	SpaceXL = 24
)

// Light returns the built-in light theme.
func Light() Theme {
	return Theme{
		Name: "light", Radius: 6, ScrollbarSize: 12,
		Colors: Palette{
			Background: 0xF5F6F8, Surface: 0xFFFFFF, Field: 0xFFFFFF, Border: 0xD0D5DD,
			Text: 0x1D2433, TextSecondary: 0x596275,
			Accent: 0x2563EB, AccentPressed: 0x1D4ED8, OnAccent: 0xFFFFFF,
			Danger: 0xC9302C, DangerPressed: 0xA82622, OnDanger: 0xFFFFFF,
			Success: 0x1A7F4B, Warning: 0x9A5B00, Track: 0xE1E5EB, AccentText: 0x2563EB,
		},
	}
}

// Dark returns the built-in dark theme.
func Dark() Theme {
	return Theme{
		Name: "dark", Dark: true, Radius: 6, ScrollbarSize: 12,
		Colors: Palette{
			Background: 0x181A1F, Surface: 0x24272E, Field: 0x1F2228, Border: 0x434956,
			Text: 0xECEEF2, TextSecondary: 0xA7AFBD,
			Accent: 0x3B6FE0, AccentPressed: 0x2F5CC2, OnAccent: 0xFFFFFF,
			Danger: 0xD04545, DangerPressed: 0xB23838, OnDanger: 0xFFFFFF,
			Success: 0x4CC38A, Warning: 0xE5A13B, Track: 0x3A404B, AccentText: 0x82AAFF,
		},
	}
}

var (
	current   *Theme
	saved     *savedLook
	observers = map[uint64]func(Theme){}
	nextID    uint64
)

// savedLook is what Reset puts back.
type savedLook struct {
	colors        [256][3]uint8
	scrollbarSize int
}

// Apply makes t the look of the whole application and redraws it.
func Apply(t Theme) {
	if saved == nil {
		saved = &savedLook{scrollbarSize: fltk_bridge.ScrollbarSize()}
		for i := range saved.colors {
			c := &saved.colors[i]
			c[0], c[1], c[2] = fltk_bridge.ColorRGB(fltk_bridge.Color(i))
		}
	}
	for token, rgb := range t.Colors {
		r, g, b := split(rgb)
		fltk_bridge.SetColor(fltk_bridge.Color(firstSlot+token), r, g, b)
	}
	// FLTK's own colors follow, so controls without a uikit wrapper match.
	fltk_bridge.SetBackgroundColor(split(t.Colors[Surface]))
	fltk_bridge.SetBackground2Color(split(t.Colors[Field]))
	fltk_bridge.SetForegroundColor(split(t.Colors[Text]))
	r, g, b := split(t.Colors[Accent])
	fltk_bridge.SetColor(fltk_bridge.SELECTION_COLOR, r, g, b)
	fltk_bridge.InstallFlatBoxes(t.Radius, fltk_bridge.Color(firstSlot+Border))
	if t.ScrollbarSize > 0 {
		fltk_bridge.SetScrollbarSize(t.ScrollbarSize)
	}

	current = &t
	fltk_bridge.RedrawAll()
	for _, observer := range observers {
		observer(t)
	}
}

// Reset puts back the look from before the first Apply. Controls created with
// themed defaults keep pointing at the theme slots, so Reset is meant for
// tests and for hosts that embed a themed view for a limited time.
func Reset() {
	if saved == nil {
		return
	}
	for i, c := range saved.colors {
		fltk_bridge.SetColor(fltk_bridge.Color(i), c[0], c[1], c[2])
	}
	fltk_bridge.UninstallFlatBoxes()
	fltk_bridge.SetScrollbarSize(saved.scrollbarSize)
	saved, current = nil, nil
	fltk_bridge.RedrawAll()
}

// Current returns the applied theme, and false if there is none.
func Current() (Theme, bool) {
	if current == nil {
		return Theme{}, false
	}
	return *current, true
}

// OnChange calls observer after every Apply. Use it for content that FLTK does
// not draw, such as images. The returned function removes the observer.
func OnChange(observer func(Theme)) func() {
	if observer == nil {
		return func() {}
	}
	nextID++
	id := nextID
	observers[id] = observer
	return func() { delete(observers, id) }
}

// Color returns a value for any uikit color setter. With a theme applied it is
// a live reference that follows later changes. Without one it is the fixed
// color of the light theme.
func Color(token Token) uint {
	if token >= tokenCount {
		token = Text
	}
	if current == nil {
		return uint(Light().Colors[token]) << 8
	}
	return uint(firstSlot + token)
}

// Or returns Color(token) with a theme applied, and fallback otherwise.
// Controls use it to keep their original defaults for unthemed applications.
func Or(token Token, fallback uint) uint {
	if current == nil {
		return fallback
	}
	return Color(token)
}

func split(rgb uint32) (r, g, b uint8) {
	return uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb)
}
