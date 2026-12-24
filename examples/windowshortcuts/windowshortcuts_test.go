package windowshortcuts

import (
	"testing"

	"github.com/0xdevelop/fltk2go/fltk_bridge"
)

func TestSearchShortcutUsesNativeControlK(t *testing.T) {
	if want := fltk_bridge.CTRL + int('k'); SearchShortcut != want || want == 0 {
		t.Fatalf("search shortcut = %d, want native Ctrl+K %d", SearchShortcut, want)
	}
}
