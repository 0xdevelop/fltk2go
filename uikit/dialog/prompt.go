package dialog

import "github.com/0xdevelop/fltk2go/fltk_bridge"

// Prompt asks for one line of text. It returns false if the user cancelled.
func Prompt(title, message, initial string) (string, bool) {
	return fltk_bridge.InputDialog(title, message, initial)
}

// PromptPassword asks for a secret and hides it while typing.
func PromptPassword(title, message string) (string, bool) {
	return fltk_bridge.PasswordDialog(title, message)
}

// PickColor asks for a color, starting from initial. The result works with any
// uikit color setter. It returns initial and false if the user cancelled.
func PickColor(title string, initial uint) (uint, bool) {
	r, g, b := fltk_bridge.ColorRGB(fltk_bridge.Color(initial))
	nr, ng, nb, ok := fltk_bridge.ColorDialog(title, r, g, b)
	if !ok {
		return initial, false
	}
	return uint(nr)<<24 | uint(ng)<<16 | uint(nb)<<8, true
}
