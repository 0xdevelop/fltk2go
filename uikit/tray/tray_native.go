//go:build darwin || windows

package tray

/*
#include <stdlib.h>
int fltk2go_tray_set_tooltip(int tray_id, const char *tooltip);
void fltk2go_tray_menu_begin(int tray_id);
int fltk2go_tray_menu_add(int tray_id, int parent_id, int item_id, const char *title, int separator, int enabled);
int fltk2go_tray_menu_attach(int tray_id, int item_id);
int fltk2go_tray_menu_commit(int tray_id);
void fltk2go_tray_menu_abort(int tray_id);
void fltk2go_tray_close(int tray_id);
*/
import "C"

import "unsafe"

type nativeTray struct {
	id int
}

func (t *nativeTray) setTooltip(text string) error {
	value := C.CString(text)
	defer C.free(unsafe.Pointer(value))
	if C.fltk2go_tray_set_tooltip(C.int(t.id), value) == 0 {
		return ErrUnavailable
	}
	return nil
}

func (t *nativeTray) setMenu(items []nativeMenuItem) error {
	C.fltk2go_tray_menu_begin(C.int(t.id))
	if !addNativeMenu(t.id, 0, items) || C.fltk2go_tray_menu_commit(C.int(t.id)) == 0 {
		C.fltk2go_tray_menu_abort(C.int(t.id))
		return ErrUnavailable
	}
	return nil
}

func addNativeMenu(trayID int, parentID int, items []nativeMenuItem) bool {
	for _, item := range items {
		title := C.CString(item.title)
		separator := C.int(0)
		if item.separator {
			separator = 1
		}
		enabled := C.int(0)
		if item.enabled {
			enabled = 1
		}
		ok := C.fltk2go_tray_menu_add(C.int(trayID), C.int(parentID), C.int(item.id), title, separator, enabled)
		C.free(unsafe.Pointer(title))
		if ok == 0 {
			return false
		}
		if len(item.children) > 0 {
			if C.fltk2go_tray_menu_attach(C.int(trayID), C.int(item.id)) == 0 {
				return false
			}
			if !addNativeMenu(trayID, item.id, item.children) {
				return false
			}
		}
	}
	return true
}

func (t *nativeTray) close() {
	C.fltk2go_tray_close(C.int(t.id))
}

//export fltk2goTrayClick
func fltk2goTrayClick(trayID C.int) {
	dispatchTrayClick(int(trayID))
}

//export fltk2goTrayAction
func fltk2goTrayAction(trayID C.int, itemID C.int) {
	dispatchTrayAction(int(trayID), int(itemID))
}
