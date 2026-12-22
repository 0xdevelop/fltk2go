//go:build !darwin && !windows && !linux

package tray

func openNativeTray(id int, iconPNG []byte) (trayNative, error) {
	return nil, ErrUnavailable
}
