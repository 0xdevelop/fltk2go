// Package clipboard exchanges text with other applications. All functions must
// be called on the UI thread.
package clipboard

import "github.com/0xdevelop/fltk2go/fltk_bridge"

// SetText replaces the contents of the clipboard.
func SetText(text string) { fltk_bridge.CopyToClipboard(text) }

// HasText reports whether the clipboard holds text.
func HasText() bool { return fltk_bridge.ClipboardHasText() }

// Text calls fn on the UI thread with the text in the clipboard, or with an
// empty string if there is none. On Linux fn may run after Text returns,
// because the application that owns the clipboard has to send its contents.
func Text(fn func(text string)) { fltk_bridge.ReadClipboard(fn) }
