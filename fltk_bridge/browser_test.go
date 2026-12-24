package fltk_bridge

import (
	"testing"

	"github.com/0xdevelop/fltk2go/internal/guitest"
)

func TestBrowserRemoveKeepsIconsWithTheirLines(t *testing.T) { guitest.Run(t, testBrowserIcons) }

func testBrowserIcons(t *testing.T) {
	b := NewBrowser(0, 0, 100, 100)
	defer b.Destroy()
	icons := map[string]Image{}
	for i, name := range []string{"a", "b", "c", "d"} {
		b.AddWithData(name, name)
		if name == "a" || name == "c" {
			icon, err := NewRgbImage(make([]byte, 4), 1, 1, 4)
			if err != nil {
				t.Fatal(err)
			}
			icons[name] = icon
			b.SetIcon(i+1, icon)
		}
	}
	if err := b.Remove(2); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"a", "c", "d"} {
		if got := b.Data(i + 1); got != name {
			t.Errorf("data of line %d = %v, want %s", i+1, got, name)
		}
		if got := b.Icon(i + 1); got != icons[name] {
			t.Errorf("icon of line %d belongs to another line", i+1)
		}
	}
	if err := b.Remove(4); err != ErrInvalidLine {
		t.Errorf("Remove(4) = %v", err)
	}
}
