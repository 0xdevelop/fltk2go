package colors

import (
	"fmt"
	"strings"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
)

var (
	// System colors
	Foreground  = colorByName("foreground")
	Background  = colorByName("background")
	Background2 = colorByName("background2")
	Inactive    = colorByName("inactive")
	Selection   = colorByName("selection")

	// Grays
	Gray0  = colorByName("gray0")
	Dark3  = colorByName("dark3")
	Dark2  = colorByName("dark2")
	Dark1  = colorByName("dark1")
	Light1 = colorByName("light1")
	Light2 = colorByName("light2")
	Light3 = colorByName("light3")

	// Base colors
	Black   = colorByName("black")
	White   = colorByName("white")
	Red     = colorByName("red")
	Green   = colorByName("green")
	Blue    = colorByName("blue")
	Yellow  = colorByName("yellow")
	Magenta = colorByName("magenta")
	Cyan    = colorByName("cyan")

	// Dark variants
	DarkRed     = colorByName("dark-red")
	DarkGreen   = colorByName("dark-green")
	DarkYellow  = colorByName("dark-yellow")
	DarkBlue    = colorByName("dark-blue")
	DarkMagenta = colorByName("dark-magenta")
	DarkCyan    = colorByName("dark-cyan")
)

type Color struct {
	Rgb       uint   // 0xRRGGBB
	RgbHex    string // "#RRGGBB"
	RgbStr    string // "rgb(r,g,b)"
	ColorName string // optional, for display
}

// ColorWithRGB converts one of these forms to a Color:
//   - 3 or 4 integers: r, g, b and an optional alpha, clamped to 0-255
//   - an integer 0xRRGGBB, or 0xRRGGBBAA if it is above 0xFFFFFF
//   - "#RGB", "#RGBA", "#RRGGBB" or "#RRGGBBAA", with "#", "0x" or no prefix
//   - "rgb(r,g,b)", "rgba(r,g,b,a)", "r,g,b" or "r,g,b,a"; components may be
//     percentages
//   - a color name such as "dark-red"
//
// Alpha is ignored. Anything else returns white.
func ColorWithRGB(args ...any) Color {
	def := Color{Rgb: packRGB(255, 255, 255), RgbHex: rgbToHex(255, 255, 255), RgbStr: rgbToStr(255, 255, 255), ColorName: "rgb"}

	if len(args) == 3 || len(args) == 4 {
		r, ok := toByte(args[0])
		if !ok {
			return def
		}
		g, ok := toByte(args[1])
		if !ok {
			return def
		}
		b, ok := toByte(args[2])
		if !ok {
			return def
		}
		return Color{Rgb: packRGB(r, g, b), RgbHex: rgbToHex(r, g, b), RgbStr: rgbToStr(r, g, b), ColorName: "rgb"}
	}

	if len(args) == 1 {
		switch v := args[0].(type) {
		case string:
			if c, ok := parseColorString(v); ok {
				return c
			}
			return colorByName(strings.ToLower(strings.TrimSpace(v)))
		case uint:
			if c, ok := parseColorUint64(uint64(v)); ok {
				return c
			}
		case uint32:
			if c, ok := parseColorUint64(uint64(v)); ok {
				return c
			}
		case uint64:
			if c, ok := parseColorUint64(v); ok {
				return c
			}
		case int:
			if v < 0 {
				return def
			}
			if c, ok := parseColorUint64(uint64(v)); ok {
				return c
			}
		case int64:
			if v < 0 {
				return def
			}
			if c, ok := parseColorUint64(uint64(v)); ok {
				return c
			}
		}
	}

	return def
}

func rgbToStr(r, g, b uint8) string {
	return fmt.Sprintf("rgb(%d,%d,%d)", r, g, b)
}

func rgbToHex(r, g, b uint8) string {
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

func packRGB(r, g, b uint8) uint {
	return (uint(r) << 16) | (uint(g) << 8) | uint(b)
}

func unpackRGB(rgb uint) (r, g, b uint8) {
	r = uint8((rgb >> 16) & 0xFF)
	g = uint8((rgb >> 8) & 0xFF)
	b = uint8(rgb & 0xFF)
	return
}

func colorByName(name string) Color {
	ac := ColorWithRGB(255, 255, 255)

	var fltkColor fltk_bridge.Color

	switch name {
	case "foreground":
		fltkColor = fltk_bridge.FOREGROUND_COLOR
	case "background":
		fltkColor = fltk_bridge.BACKGROUND_COLOR
	case "background2":
		fltkColor = fltk_bridge.BACKGROUND2_COLOR
	case "inactive":
		fltkColor = fltk_bridge.INACTIVE_COLOR
	case "selection":
		fltkColor = fltk_bridge.SELECTION_COLOR

	case "gray0":
		fltkColor = fltk_bridge.GRAY0
	case "dark3":
		fltkColor = fltk_bridge.DARK3
	case "dark2":
		fltkColor = fltk_bridge.DARK2
	case "dark1":
		fltkColor = fltk_bridge.DARK1
	case "light1":
		fltkColor = fltk_bridge.LIGHT1
	case "light2":
		fltkColor = fltk_bridge.LIGHT2
	case "light3":
		fltkColor = fltk_bridge.LIGHT3

	case "black":
		fltkColor = fltk_bridge.BLACK
	case "white":
		fltkColor = fltk_bridge.WHITE
	case "red":
		fltkColor = fltk_bridge.RED
	case "green":
		fltkColor = fltk_bridge.GREEN
	case "blue":
		fltkColor = fltk_bridge.BLUE
	case "yellow":
		fltkColor = fltk_bridge.YELLOW
	case "magenta":
		fltkColor = fltk_bridge.MAGENTA
	case "cyan":
		fltkColor = fltk_bridge.CYAN

	case "dark-red":
		fltkColor = fltk_bridge.DARK_RED
	case "dark-green":
		fltkColor = fltk_bridge.DARK_GREEN
	case "dark-yellow":
		fltkColor = fltk_bridge.DARK_YELLOW
	case "dark-blue":
		fltkColor = fltk_bridge.DARK_BLUE
	case "dark-magenta":
		fltkColor = fltk_bridge.DARK_MAGENTA
	case "dark-cyan":
		fltkColor = fltk_bridge.DARK_CYAN
	default:
		return ac
	}

	r, g, b := unpackRGB(uint(fltkColor))
	ac.Rgb = uint(fltkColor)
	ac.RgbHex = rgbToHex(r, g, b)
	ac.RgbStr = rgbToStr(r, g, b)
	return ac
}
