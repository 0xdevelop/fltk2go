package fltk_bridge

/*
#include "clipboard.h"
*/
import "C"

// clipboardTimeout limits, in seconds, the wait for the application that owns the
// clipboard on X11 and Wayland.
const clipboardTimeout = 1.0

var (
	clipboardReaders []func(string)
	clipboardTimer   TimeoutID
)

// ClipboardHasText reports whether the clipboard holds text.
func ClipboardHasText() bool { return C.go_fltk_clipboard_has_text() != 0 }

// ReadClipboard calls fn on the UI thread with the text in the clipboard, or
// with an empty string if there is none. On Linux the text may arrive after
// ReadClipboard returns, because the owning application has to send it.
func ReadClipboard(fn func(text string)) {
	if fn == nil {
		return
	}
	clipboardReaders = append(clipboardReaders, fn)
	if len(clipboardReaders) > 1 {
		return
	}
	clipboardTimer = StartTimeout(clipboardTimeout, func() { finishClipboardRead("") })
	C.go_fltk_clipboard_request_text()
}

func finishClipboardRead(text string) {
	RemoveTimeout(clipboardTimer)
	readers := clipboardReaders
	clipboardReaders = nil
	for _, fn := range readers {
		fn(text)
	}
}

//export _go_clipboardHandler
func _go_clipboardHandler(text *C.char, length C.int) {
	finishClipboardRead(C.GoStringN(text, length))
}
