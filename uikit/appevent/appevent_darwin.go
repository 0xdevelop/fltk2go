//go:build darwin

package appevent

/*
#cgo LDFLAGS: -framework Cocoa
void fltk2go_appevent_set_reopen(int enabled);
void fltk2go_appevent_set_quit(int enabled);
*/
import "C"

func installReopen(enabled bool) {
	if enabled {
		C.fltk2go_appevent_set_reopen(1)
		return
	}
	C.fltk2go_appevent_set_reopen(0)
}

func installQuit(enabled bool) {
	if enabled {
		C.fltk2go_appevent_set_quit(1)
		return
	}
	C.fltk2go_appevent_set_quit(0)
}

//export fltk2goAppReopen
func fltk2goAppReopen() {
	if handler := reopenHandler(); handler != nil {
		handler()
	}
}

//export fltk2goAppQuit
func fltk2goAppQuit() {
	if handler := quitHandler(); handler != nil {
		handler()
	}
}
