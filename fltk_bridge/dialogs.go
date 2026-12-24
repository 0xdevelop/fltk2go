package fltk_bridge

/*
#include <stdlib.h>
#include "dialogs.h"
*/
import "C"
import (
	"strings"
	"unsafe"
)

func MessageBox(title, message string) {
	titleStr := C.CString(title)
	defer C.free(unsafe.Pointer(titleStr))
	messageStr := C.CString(message)
	defer C.free(unsafe.Pointer(messageStr))
	C.go_fltk_message_box(titleStr, messageStr)
}

func ChoiceDialog(message string, options ...string) int {
	return choiceDialog("", message, options...)
}

// TitledChoiceDialog presents a native modal choice with an explicit window
// title. Security and destructive confirmations should prefer this over the
// legacy title-less ChoiceDialog so window managers and assistive tools expose
// the purpose of the prompt.
func TitledChoiceDialog(title, message string, options ...string) int {
	return choiceDialog(title, message, options...)
}

func choiceDialog(title, message string, options ...string) int {
	if len(options) == 0 || len(options) > 3 {
		panic("Unsupported number of ChoiceDialog options")
	}
	messageStr := C.CString(message)
	defer C.free(unsafe.Pointer(messageStr))
	option0 := C.CString(options[0])
	defer C.free(unsafe.Pointer(option0))
	option1 := (*C.char)(nil)
	if len(options) > 1 {
		option1 = C.CString(options[1])
		defer C.free(unsafe.Pointer(option1))
	}
	option2 := (*C.char)(nil)
	if len(options) > 2 {
		option2 = C.CString(options[2])
		defer C.free(unsafe.Pointer(option2))
	}
	if title == "" {
		return int(C.go_fltk_choice_dialog(messageStr, option0, option1, option2))
	}
	titleStr := C.CString(title)
	defer C.free(unsafe.Pointer(titleStr))
	return int(C.go_fltk_titled_choice_dialog(titleStr, messageStr, option0, option1, option2))
}

// InputDialog asks for one line of text. It returns false if the user cancelled.
func InputDialog(title, message, initial string) (string, bool) {
	return inputDialog(title, message, initial, false)
}

// PasswordDialog is InputDialog with hidden text.
func PasswordDialog(title, message string) (string, bool) {
	return inputDialog(title, message, "", true)
}

func inputDialog(title, message, initial string, secret bool) (string, bool) {
	titleStr := C.CString(title)
	defer C.free(unsafe.Pointer(titleStr))
	messageStr := C.CString(message)
	defer C.free(unsafe.Pointer(messageStr))
	initialStr := C.CString(initial)
	defer C.free(unsafe.Pointer(initialStr))
	hide := C.int(0)
	if secret {
		hide = 1
	}
	text := C.go_fltk_input_dialog(titleStr, messageStr, initialStr, hide)
	if text == nil {
		return "", false
	}
	defer C.free(unsafe.Pointer(text))
	return C.GoString(text), true
}

// ColorDialog asks for a color. It returns false if the user cancelled.
func ColorDialog(title string, r, g, b uint8) (uint8, uint8, uint8, bool) {
	titleStr := C.CString(title)
	defer C.free(unsafe.Pointer(titleStr))
	cr, cg, cb := C.uchar(r), C.uchar(g), C.uchar(b)
	ok := C.go_fltk_color_dialog(titleStr, &cr, &cg, &cb) != 0
	return uint8(cr), uint8(cg), uint8(cb), ok
}

// ModalDialog describes the open modal FLTK window: its title and the labels
// of its buttons. ok is false if there is none.
func ModalDialog() (title string, buttons []string, ok bool) {
	info := C.go_fltk_modal_info()
	if info == nil {
		return "", nil, false
	}
	defer C.free(unsafe.Pointer(info))
	lines := strings.Split(C.GoString(info), "\n")
	return lines[0], lines[1:], true
}

// PressModalButton presses a button in the open modal FLTK dialog and reports
// whether there was one. A modal dialog blocks its caller, so call this from a
// timeout or Awake. It does not reach system dialogs such as file choosers.
func PressModalButton(label string) bool {
	labelStr := C.CString(label)
	defer C.free(unsafe.Pointer(labelStr))
	return C.go_fltk_press_modal_button(labelStr) != 0
}

// CloseModal closes the open modal FLTK dialog as its close button would.
func CloseModal() bool { return C.go_fltk_close_modal() != 0 }
