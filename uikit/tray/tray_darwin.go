//go:build darwin

package tray

/*
#cgo LDFLAGS: -framework Cocoa
#include <stdlib.h>
int fltk2go_tray_create(int tray_id, const unsigned char *icon, int icon_len);
int fltk2go_tray_set_icon(int tray_id, const unsigned char *icon, int icon_len);
*/
import "C"

import "unsafe"

func openNativeTray(id int, iconPNG []byte) (trayNative, error) {
	var icon *C.uchar
	if len(iconPNG) > 0 {
		icon = (*C.uchar)(unsafe.Pointer(&iconPNG[0]))
	}
	if C.fltk2go_tray_create(C.int(id), icon, C.int(len(iconPNG))) == 0 {
		return nil, ErrUnavailable
	}
	return &nativeTray{id: id}, nil
}

func (t *nativeTray) setIcon(iconPNG []byte) error {
	var icon *C.uchar
	if len(iconPNG) > 0 {
		icon = (*C.uchar)(unsafe.Pointer(&iconPNG[0]))
	}
	if C.fltk2go_tray_set_icon(C.int(t.id), icon, C.int(len(iconPNG))) == 0 {
		return ErrInvalidIcon
	}
	return nil
}
