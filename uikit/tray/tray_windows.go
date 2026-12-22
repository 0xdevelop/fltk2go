//go:build windows

package tray

/*
#cgo LDFLAGS: -lshell32 -luser32 -lgdi32
#include <stdlib.h>
int fltk2go_tray_create(int tray_id, const unsigned char *pixels, int width, int height);
int fltk2go_tray_set_icon(int tray_id, const unsigned char *pixels, int width, int height);
*/
import "C"

import "unsafe"

func openNativeTray(id int, iconPNG []byte) (trayNative, error) {
	pixels, width, height := windowsIconPixels(iconPNG)
	if pixels == nil {
		return nil, ErrInvalidIcon
	}
	if C.fltk2go_tray_create(C.int(id), (*C.uchar)(unsafe.Pointer(&pixels[0])), C.int(width), C.int(height)) == 0 {
		return nil, ErrUnavailable
	}
	return &nativeTray{id: id}, nil
}

func (t *nativeTray) setIcon(iconPNG []byte) error {
	pixels, width, height := windowsIconPixels(iconPNG)
	if pixels == nil {
		return ErrInvalidIcon
	}
	if C.fltk2go_tray_set_icon(C.int(t.id), (*C.uchar)(unsafe.Pointer(&pixels[0])), C.int(width), C.int(height)) == 0 {
		return ErrUnavailable
	}
	return nil
}

func windowsIconPixels(iconPNG []byte) ([]byte, int, int) {
	image := decodeIcon(iconPNG, 32)
	if image == nil {
		return nil, 0, 0
	}
	packed := make([]byte, 32*32*4)
	for index := 0; index < len(image.Pix); index += 4 {
		packed[index] = image.Pix[index+2]
		packed[index+1] = image.Pix[index+1]
		packed[index+2] = image.Pix[index]
		packed[index+3] = image.Pix[index+3]
	}
	return packed, 32, 32
}
